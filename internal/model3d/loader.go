package model3d

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

// globalTexID 为所有 Loader 实例共享的全局单调递增贴图 ID，防止切换客户端或重建 Loader 时与 GPU 贴图缓存发生 ID 冲突。
var globalTexID atomic.Uint64

// Loader 管理本地客户端 3D 模型、材质、贴图、染色模板与角色元数据的只读加载与有界缓存。
type Loader struct {
	reader *sqpack.GameReader

	metaOnce  sync.Once
	pbd       *sqpack.PBDFile
	cmp       *sqpack.CMPFile
	eqp       *sqpack.EQPFile
	stmGUD    *sqpack.STMFile
	stmLegacy *sqpack.STMFile

	mu        sync.Mutex
	eqdpCache map[string]*sqpack.EQDPFile
	imcCache  map[string]*sqpack.IMCFile
	mtrlCache map[string]*sqpack.MTRLFile
	poseCache map[uint16]map[string]sqpack.Mat3x4
	texOrder  []string
	texCache  map[string]*TextureData
	maxTex    int
}

// NewLoader 创建基于给定只读 GameReader 的 3D 模型资源加载器。
func NewLoader(reader *sqpack.GameReader) *Loader {
	return &Loader{
		reader:    reader,
		eqdpCache: make(map[string]*sqpack.EQDPFile),
		imcCache:  make(map[string]*sqpack.IMCFile),
		mtrlCache: make(map[string]*sqpack.MTRLFile),
		poseCache: make(map[uint16]map[string]sqpack.Mat3x4),
		texCache:  make(map[string]*TextureData, 256),
		maxTex:    256,
	}
}

// Reader 返回底层只读 SqPack 读取器。
func (l *Loader) Reader() *sqpack.GameReader {
	if l == nil {
		return nil
	}
	return l.reader
}

func (l *Loader) ensureMeta() {
	if l == nil || l.reader == nil {
		return
	}
	l.metaOnce.Do(func() {
		if raw, err := l.reader.ReadFile(sqpack.PBDHumanPath); err == nil && len(raw) > 0 {
			l.pbd, _ = sqpack.ParsePBD(raw)
		}
		if raw, err := l.reader.ReadFile(sqpack.CMPHumanPath); err == nil && len(raw) > 0 {
			l.cmp, _ = sqpack.ParseCMP(raw)
		}
		if raw, err := l.reader.ReadFile(sqpack.EQPFilePath); err == nil && len(raw) > 0 {
			l.eqp, _ = sqpack.ParseEQP(raw)
		}
		if raw, err := l.reader.ReadFile(sqpack.STMPathGUD); err == nil && len(raw) > 0 {
			l.stmGUD, _ = sqpack.ParseSTM(raw)
		}
		if raw, err := l.reader.ReadFile(sqpack.STMPathLegacy); err == nil && len(raw) > 0 {
			l.stmLegacy, _ = sqpack.ParseSTM(raw)
		}
	})
}

// CMP 返回已解析的 human.cmp 调色板数据（供 UI 展示角色肤色/发色/瞳色色块）。
func (l *Loader) CMP() *sqpack.CMPFile {
	if l == nil {
		return nil
	}
	l.ensureMeta()
	return l.cmp
}

func (l *Loader) loadEQDP(raceCode uint16, accessory bool) *sqpack.EQDPFile {
	if l == nil || l.reader == nil {
		return nil
	}
	dir := "equipmentdeformerparameter"
	if accessory {
		dir = "accessorydeformerparameter"
	}
	path := fmt.Sprintf("chara/xls/charadb/%s/c%04d.eqdp", dir, raceCode)
	l.mu.Lock()
	if f, ok := l.eqdpCache[path]; ok {
		l.mu.Unlock()
		return f
	}
	l.mu.Unlock()

	var parsed *sqpack.EQDPFile
	if raw, err := l.reader.ReadFile(path); err == nil && len(raw) > 0 {
		parsed, _ = sqpack.ParseEQDP(raw)
	}
	l.mu.Lock()
	l.eqdpCache[path] = parsed
	l.mu.Unlock()
	return parsed
}

func (l *Loader) loadIMC(path string) *sqpack.IMCFile {
	if l == nil || l.reader == nil || path == "" {
		return nil
	}
	key := strings.ToLower(path)
	l.mu.Lock()
	if f, ok := l.imcCache[key]; ok {
		l.mu.Unlock()
		return f
	}
	l.mu.Unlock()

	var parsed *sqpack.IMCFile
	if raw, err := l.reader.ReadFile(key); err == nil && len(raw) > 0 {
		parsed, _ = sqpack.ParseIMC(raw)
	}
	l.mu.Lock()
	if len(l.imcCache) > 512 {
		l.imcCache = make(map[string]*sqpack.IMCFile)
	}
	l.imcCache[key] = parsed
	l.mu.Unlock()
	return parsed
}

func (l *Loader) loadMTRL(path string) *sqpack.MTRLFile {
	if l == nil || l.reader == nil || path == "" {
		return nil
	}
	key := strings.ToLower(strings.TrimPrefix(path, "/"))
	l.mu.Lock()
	if f, ok := l.mtrlCache[key]; ok {
		l.mu.Unlock()
		return f
	}
	l.mu.Unlock()

	var parsed *sqpack.MTRLFile
	if raw, err := l.reader.ReadFile(key); err == nil && len(raw) > 0 {
		parsed, _ = sqpack.ParseMTRL(raw)
	}
	l.mu.Lock()
	if len(l.mtrlCache) > 1024 {
		l.mtrlCache = make(map[string]*sqpack.MTRLFile)
	}
	l.mtrlCache[key] = parsed
	l.mu.Unlock()
	return parsed
}

func (l *Loader) loadTexture(path string) *TextureData {
	if l == nil || l.reader == nil || path == "" {
		return nil
	}
	key := strings.ToLower(strings.TrimPrefix(path, "/"))
	if strings.HasSuffix(key, "dummy.tex") {
		return nil
	}

	l.mu.Lock()
	if tex, ok := l.texCache[key]; ok {
		l.touchTexOrderLocked(key)
		l.mu.Unlock()
		return tex
	}
	l.mu.Unlock()

	raw, err := l.reader.ReadFile(key)
	if err != nil || len(raw) == 0 {
		return nil
	}
	img, err := sqpack.DecodeTexToNRGBA(raw)
	if err != nil || img == nil {
		return nil
	}
	tex := &TextureData{
		ID:     globalTexID.Add(1),
		Path:   key,
		Width:  img.Rect.Dx(),
		Height: img.Rect.Dy(),
		Pix:    img.Pix,
	}

	l.mu.Lock()
	if existing, exists := l.texCache[key]; exists {
		l.touchTexOrderLocked(key)
		l.mu.Unlock()
		return existing
	}
	if len(l.texOrder) >= l.maxTex {
		oldest := l.texOrder[0]
		l.texOrder = l.texOrder[1:]
		delete(l.texCache, oldest)
	}
	l.texOrder = append(l.texOrder, key)
	l.texCache[key] = tex
	l.mu.Unlock()
	return tex
}

func (l *Loader) touchTexOrderLocked(key string) {
	n := len(l.texOrder)
	if n <= 1 || l.texOrder[n-1] == key {
		return
	}
	for i := 0; i < n-1; i++ {
		if l.texOrder[i] == key {
			copy(l.texOrder[i:], l.texOrder[i+1:])
			l.texOrder[n-1] = key
			return
		}
	}
}

func (l *Loader) readMDL(path string) (*sqpack.MDLFile, error) {
	if l == nil || l.reader == nil {
		return nil, fmt.Errorf("未挂载客户端读取器")
	}
	raw, err := l.reader.ReadFile(strings.ToLower(path))
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("未找到模型文件: %s", path)
	}
	return sqpack.ParseMDL(raw)
}

func (l *Loader) hasFile(path string) bool {
	if l == nil || l.reader == nil || path == "" {
		return false
	}
	ok, err := l.reader.HasFile(path)
	return err == nil && ok
}

// AvailableFaces 探测指定种族性别在本地客户端中实际存在的脸型编号列表。
func (l *Loader) AvailableFaces(raceCode uint16) []int {
	if l == nil || l.reader == nil {
		return []int{1, 2, 3, 4}
	}
	var out []int
	for id := 1; id <= 12; id++ {
		p := fmt.Sprintf("chara/human/c%04d/obj/face/f%04d/model/c%04df%04d_fac.mdl", raceCode, id, raceCode, id)
		if l.hasFile(p) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return []int{1}
	}
	return out
}

// AvailableHairs 探测指定种族性别（含共享回退）可用的代表性发型编号列表。
func (l *Loader) AvailableHairs(raceCode uint16) []int {
	if l == nil || l.reader == nil {
		return []int{1, 2, 3, 4, 5, 6, 7, 8}
	}
	var out []int
	for id := 1; id <= 250; id++ {
		if l.findHairMDLPath(raceCode, id) != "" {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return []int{1}
	}
	return out
}

func (l *Loader) findHairMDLPath(raceCode uint16, hairID int) string {
	if l == nil || l.reader == nil {
		return ""
	}
	cur := raceCode
	for cur != 0 {
		p := fmt.Sprintf("chara/human/c%04d/obj/hair/h%04d/model/c%04dh%04d_hir.mdl", cur, hairID, cur, hairID)
		if l.hasFile(p) {
			return p
		}
		cur = FallbackRaceCode(cur)
	}
	return ""
}

// loadStandingPose 加载并缓存指定种族性别的原生待机站姿蒙皮矩阵（.sklb + idle.pap 第 0 帧）。
func (l *Loader) loadStandingPose(raceCode uint16) map[string]sqpack.Mat3x4 {
	if l == nil || l.reader == nil || raceCode == 0 {
		return nil
	}
	l.mu.Lock()
	if cached, ok := l.poseCache[raceCode]; ok {
		l.mu.Unlock()
		return cached
	}
	l.mu.Unlock()

	var result map[string]sqpack.Mat3x4
	sklbPath := fmt.Sprintf("chara/human/c%04d/skeleton/base/b0001/skl_c%04db0001.sklb", raceCode, raceCode)
	if !l.hasFile(sklbPath) {
		fb := FallbackRaceCode(raceCode)
		if fb != 0 {
			sklbPath = fmt.Sprintf("chara/human/c%04d/skeleton/base/b0001/skl_c%04db0001.sklb", fb, fb)
		}
	}
	var papPath string
	cur := raceCode
	for cur != 0 {
		cand := fmt.Sprintf("chara/human/c%04d/animation/a0001/bt_common/resident/idle.pap", cur)
		if l.hasFile(cand) {
			papPath = cand
			break
		}
		cur = FallbackRaceCode(cur)
	}

	if sklbRaw, err := l.reader.ReadFile(sklbPath); err == nil && len(sklbRaw) > 0 {
		if skel, err := sqpack.ParseSKLB(sklbRaw); err == nil {
			var pap *sqpack.PAPFile
			if papPath != "" {
				if papRaw, err := l.reader.ReadFile(papPath); err == nil && len(papRaw) > 0 {
					pap, _ = sqpack.ParsePAP(papRaw)
				}
			}
			animIdx := 0
			if pap != nil {
				animIdx = pap.SelectIdleAnimIndex()
			}
			if mats, err := sqpack.ComputeStandingSkinMatrices(skel, pap, animIdx); err == nil {
				result = mats
			}
		}
	}

	l.mu.Lock()
	l.poseCache[raceCode] = result
	l.mu.Unlock()
	return result
}

func (l *Loader) loadFacePaintDecal(paintID int) *TextureData {
	if l == nil || l.reader == nil || paintID <= 0 {
		return nil
	}
	cands := []string{
		fmt.Sprintf("chara/common/texture/decal_face/_decal_%d.tex", paintID),
		fmt.Sprintf("chara/common/texture/decal_face/_decal_%02d.tex", paintID),
		fmt.Sprintf("chara/common/texture/decal_face/decal_%03d.tex", paintID),
	}
	for _, p := range cands {
		if l.hasFile(p) {
			return l.loadTexture(p)
		}
	}
	return nil
}
