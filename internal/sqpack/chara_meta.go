package sqpack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// ---------- PBD (Pre-Bone Deformer) 种族体型变形表 ----------

const PBDHumanPath = "chara/xls/boneDeformer/human.pbd"

// Mat3x4 表示行优先 3×4 仿射变换矩阵（前 3 列为线性部分，第 4 列为平移）。
type Mat3x4 [12]float32

// Mat3x4Identity 返回单位 3×4 矩阵。
func Mat3x4Identity() Mat3x4 {
	return Mat3x4{
		1, 0, 0, 0,
		0, 1, 0, 0,
		0, 0, 1, 0,
	}
}

// Mul3x4 计算两个 3×4 仿射矩阵的乘积 a * b。
func Mul3x4(a, b Mat3x4) Mat3x4 {
	var r Mat3x4
	for row := 0; row < 3; row++ {
		a0, a1, a2, a3 := a[row*4], a[row*4+1], a[row*4+2], a[row*4+3]
		r[row*4+0] = a0*b[0] + a1*b[4] + a2*b[8]
		r[row*4+1] = a0*b[1] + a1*b[5] + a2*b[9]
		r[row*4+2] = a0*b[2] + a1*b[6] + a2*b[10]
		r[row*4+3] = a0*b[3] + a1*b[7] + a2*b[11] + a3
	}
	return r
}

// Invert3x4 求 3×4 仿射矩阵的逆矩阵（奇异时返回单位矩阵）。
func Invert3x4(m Mat3x4) Mat3x4 {
	a00, a01, a02, tx := float64(m[0]), float64(m[1]), float64(m[2]), float64(m[3])
	a10, a11, a12, ty := float64(m[4]), float64(m[5]), float64(m[6]), float64(m[7])
	a20, a21, a22, tz := float64(m[8]), float64(m[9]), float64(m[10]), float64(m[11])

	c00 := a11*a22 - a12*a21
	c01 := a12*a20 - a10*a22
	c02 := a10*a21 - a11*a20
	det := a00*c00 + a01*c01 + a02*c02
	if math.Abs(det) < 1e-10 {
		return Mat3x4Identity()
	}
	invDet := 1.0 / det
	i00 := c00 * invDet
	i01 := (a02*a21 - a01*a22) * invDet
	i02 := (a01*a12 - a02*a11) * invDet
	i10 := c01 * invDet
	i11 := (a00*a22 - a02*a20) * invDet
	i12 := (a02*a10 - a00*a12) * invDet
	i20 := c02 * invDet
	i21 := (a01*a20 - a00*a21) * invDet
	i22 := (a00*a11 - a01*a10) * invDet

	itx := -(i00*tx + i01*ty + i02*tz)
	ity := -(i10*tx + i11*ty + i12*tz)
	itz := -(i20*tx + i21*ty + i22*tz)
	return Mat3x4{
		float32(i00), float32(i01), float32(i02), float32(itx),
		float32(i10), float32(i11), float32(i12), float32(ity),
		float32(i20), float32(i21), float32(i22), float32(itz),
	}
}

// TransformPoint 用 3×4 矩阵变换空间点。
func (m Mat3x4) TransformPoint(p [3]float32) [3]float32 {
	return [3]float32{
		m[0]*p[0] + m[1]*p[1] + m[2]*p[2] + m[3],
		m[4]*p[0] + m[5]*p[1] + m[6]*p[2] + m[7],
		m[8]*p[0] + m[9]*p[1] + m[10]*p[2] + m[11],
	}
}

// TransformDir 用 3×4 矩阵的线性部分变换方向向量。
func (m Mat3x4) TransformDir(v [3]float32) [3]float32 {
	return [3]float32{
		m[0]*v[0] + m[1]*v[1] + m[2]*v[2],
		m[4]*v[0] + m[5]*v[1] + m[6]*v[2],
		m[8]*v[0] + m[9]*v[1] + m[10]*v[2],
	}
}

type pbdDeformer struct {
	raceCode       uint16
	treeEntryIndex int16
	scale          float32
	matrices       map[string]Mat3x4
}

type pbdTreeEntry struct {
	parentIndex   int16
	firstChild    int16
	nextSibling   int16
	deformerIndex int16
}

// PBDFile 保存解析后的 human.pbd 种族骨骼变形树。
type PBDFile struct {
	deformers  []pbdDeformer
	byRace     map[uint16]int
	racialTree []pbdTreeEntry
}

// ParsePBD 解析 FF14 .pbd 种族变形表文件。
func ParsePBD(raw []byte) (*PBDFile, error) {
	if len(raw) < 4 {
		return nil, errors.New("PBD 文件过短")
	}
	count := int(binary.LittleEndian.Uint32(raw[0:4]))
	pos := 4
	if pos+count*12+count*8 > len(raw) {
		return nil, fmt.Errorf("PBD 头表越界: count=%d, len=%d", count, len(raw))
	}

	p := &PBDFile{
		deformers:  make([]pbdDeformer, count),
		byRace:     make(map[uint16]int, count),
		racialTree: make([]pbdTreeEntry, count),
	}

	for i := 0; i < count; i++ {
		raceCode := binary.LittleEndian.Uint16(raw[pos : pos+2])
		treeIdx := int16(binary.LittleEndian.Uint16(raw[pos+2 : pos+4]))
		dataOff := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		scale := math.Float32frombits(binary.LittleEndian.Uint32(raw[pos+8 : pos+12]))
		pos += 12

		var mats map[string]Mat3x4
		if dataOff > 0 && dataOff < len(raw) {
			mats = parseRacialDeformer(raw[dataOff:])
		}
		p.deformers[i] = pbdDeformer{
			raceCode:       raceCode,
			treeEntryIndex: treeIdx,
			scale:          scale,
			matrices:       mats,
		}
		p.byRace[raceCode] = i
	}

	for i := 0; i < count; i++ {
		p.racialTree[i] = pbdTreeEntry{
			parentIndex:   int16(binary.LittleEndian.Uint16(raw[pos : pos+2])),
			firstChild:    int16(binary.LittleEndian.Uint16(raw[pos+2 : pos+4])),
			nextSibling:   int16(binary.LittleEndian.Uint16(raw[pos+4 : pos+6])),
			deformerIndex: int16(binary.LittleEndian.Uint16(raw[pos+6 : pos+8])),
		}
		pos += 8
	}
	return p, nil
}

func parseRacialDeformer(data []byte) map[string]Mat3x4 {
	if len(data) < 4 {
		return nil
	}
	boneCount := int(binary.LittleEndian.Uint32(data[0:4]))
	pos := 4
	if boneCount <= 0 || boneCount > 2048 || pos+boneCount*2 > len(data) {
		return nil
	}
	names := make([]string, boneCount)
	for i := 0; i < boneCount; i++ {
		off := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if off >= 0 && off < len(data) {
			nul := bytes.IndexByte(data[off:], 0)
			if nul < 0 {
				names[i] = string(data[off:])
			} else {
				names[i] = string(data[off : off+nul])
			}
		}
	}
	if (boneCount & 1) != 0 {
		pos += 2
	}
	if pos+boneCount*48 > len(data) {
		return nil
	}
	mats := make(map[string]Mat3x4, boneCount)
	for i := 0; i < boneCount; i++ {
		var m Mat3x4
		for k := 0; k < 12; k++ {
			m[k] = math.Float32frombits(binary.LittleEndian.Uint32(data[pos+k*4 : pos+k*4+4]))
		}
		pos += 48
		if names[i] != "" {
			mats[names[i]] = m
		}
	}
	return mats
}

// ParentRace 返回指定种族代码在 PBD 树中的父级种族代码（根节点返回 0, false）。
func (p *PBDFile) ParentRace(raceCode uint16) (uint16, bool) {
	if p == nil {
		return 0, false
	}
	idx, ok := p.byRace[raceCode]
	if !ok {
		return 0, false
	}
	ti := int(p.deformers[idx].treeEntryIndex)
	if ti < 0 || ti >= len(p.racialTree) {
		return 0, false
	}
	pi := int(p.racialTree[ti].parentIndex)
	if pi < 0 || pi >= len(p.racialTree) {
		return 0, false
	}
	di := int(p.racialTree[pi].deformerIndex)
	if di < 0 || di >= len(p.deformers) {
		return 0, false
	}
	return p.deformers[di].raceCode, true
}

// GetDeformMatrices 计算将源种族模型骨骼变形到目标种族体型的逐骨骼 3×4 变换矩阵。
func (p *PBDFile) GetDeformMatrices(targetRace, sourceRace uint16) map[string]Mat3x4 {
	if p == nil || targetRace == sourceRace {
		return nil
	}
	// 构建源种族与目标种族到根节点的祖先链
	buildChain := func(code uint16) []uint16 {
		var chain []uint16
		seen := make(map[uint16]bool, 8)
		cur := code
		for cur != 0 && !seen[cur] {
			seen[cur] = true
			chain = append(chain, cur)
			parent, ok := p.ParentRace(cur)
			if !ok {
				break
			}
			cur = parent
		}
		return chain
	}

	srcChain := buildChain(sourceRace)
	dstChain := buildChain(targetRace)
	dstIdx := make(map[uint16]int, len(dstChain))
	for i, c := range dstChain {
		dstIdx[c] = i
	}

	commonSrc, commonDst := -1, -1
	for i, c := range srcChain {
		if j, ok := dstIdx[c]; ok {
			commonSrc, commonDst = i, j
			break
		}
	}
	if commonSrc < 0 {
		return nil
	}

	result := make(map[string]Mat3x4)
	applyEdge := func(race uint16, invert bool) {
		idx, ok := p.byRace[race]
		if !ok {
			return
		}
		mats := p.deformers[idx].matrices
		for bone, m := range mats {
			if invert {
				m = Invert3x4(m)
			}
			if cur, exists := result[bone]; exists {
				result[bone] = Mul3x4(m, cur)
			} else {
				result[bone] = m
			}
		}
	}

	// 从 sourceRace 向上逆变换到公共祖先
	for i := 0; i < commonSrc; i++ {
		applyEdge(srcChain[i], true)
	}
	// 从公共祖先向下正变换到 targetRace
	for i := commonDst - 1; i >= 0; i-- {
		applyEdge(dstChain[i], false)
	}
	return result
}

// ---------- EQDP (Equipment Deformer Parameters) 种族模型存在查询 ----------

// EQDPFile 保存单个种族性别的装备/首饰专属模型标志表。
type EQDPFile struct {
	blockSize  int
	blockCount int
	entries    map[int]uint16
}

// ParseEQDP 解析 FF14 .eqdp 文件（如 chara/xls/charadb/equipmentdeformerparameter/c0101.eqdp）。
func ParseEQDP(raw []byte) (*EQDPFile, error) {
	if len(raw) < 6 {
		return nil, errors.New("EQDP 文件过短")
	}
	// raw[0:2]: version
	blockSize := int(binary.LittleEndian.Uint16(raw[2:4]))
	blockCount := int(binary.LittleEndian.Uint16(raw[4:6]))
	if blockSize <= 0 || 6+blockCount*2 > len(raw) {
		return nil, fmt.Errorf("EQDP 头部参数无效: blockSize=%d, blockCount=%d", blockSize, blockCount)
	}

	f := &EQDPFile{
		blockSize:  blockSize,
		blockCount: blockCount,
		entries:    make(map[int]uint16),
	}
	offsetsStart := 6
	dataStart := 6 + blockCount*2
	for b := 0; b < blockCount; b++ {
		blkOff := binary.LittleEndian.Uint16(raw[offsetsStart+b*2 : offsetsStart+b*2+2])
		if blkOff == 0xFFFF {
			continue
		}
		pos := dataStart + int(blkOff)*2
		for i := 0; i < blockSize; i++ {
			if pos+2 > len(raw) {
				break
			}
			val := binary.LittleEndian.Uint16(raw[pos : pos+2])
			pos += 2
			if val != 0 {
				f.entries[b*blockSize+i] = val
			}
		}
	}
	return f, nil
}

// Entry 返回指定装备集合 ID 的 16 位 EQDP 掩码。
func (f *EQDPFile) Entry(setID int) uint16 {
	if f == nil {
		return 0
	}
	return f.entries[setID]
}

// HasModel 判断指定装备集合在指定部位索引（0..4：头/身/手/腿/脚 或 耳/颈/腕/右戒/左戒）是否具备该种族专属模型。
func (f *EQDPFile) HasModel(setID, slotBitIndex int) bool {
	if f == nil || slotBitIndex < 0 || slotBitIndex > 4 {
		return false
	}
	val := f.entries[setID]
	return (val & (1 << uint(slotBitIndex*2+1))) != 0
}

// ---------- EQP (Equipment Parameter) 装备显隐遮挡标志 ----------

const EQPFilePath = "chara/xls/equipmentparameter/equipmentparameter.eqp"

// EQPFile 保存 eqp.eqp 中各装备集合的 64 位部件遮挡/显隐标志。
type EQPFile struct {
	entries map[int]uint64
}

// ParseEQP 解析 chara/xls/equipmentparameter/eqp.eqp 文件。
func ParseEQP(raw []byte) (*EQPFile, error) {
	if len(raw) < 8 {
		return nil, errors.New("EQP 文件过短")
	}
	const entriesPerBlock = 160
	const entrySize = 8
	const blockBytes = entriesPerBlock * entrySize

	mask := binary.LittleEndian.Uint64(raw[0:8])
	f := &EQPFile{entries: make(map[int]uint64)}
	blockIdx := 0
	for bit := 0; bit < 64; bit++ {
		if (mask & (1 << uint(bit))) == 0 {
			continue
		}
		start := blockIdx * blockBytes
		blockIdx++
		if start+blockBytes > len(raw) {
			break
		}
		for i := 0; i < entriesPerBlock; i++ {
			id := bit*entriesPerBlock + i
			if id == 0 {
				// 第 0 块的第 0 条被用作 64 位块位图本身
				continue
			}
			val := binary.LittleEndian.Uint64(raw[start+i*entrySize : start+i*entrySize+entrySize])
			if val != 0 {
				f.entries[id] = val
			}
		}
	}
	return f, nil
}

// Entry 返回装备集合 ID 对应的 64 位 EQP 参数。
func (f *EQPFile) Entry(setID int) uint64 {
	if f == nil {
		return 0
	}
	return f.entries[setID]
}

// ---------- CMP (CharaMakeParams) 种族调色板 ----------

const CMPHumanPath = "chara/xls/charamake/human.cmp"

// CMPFile 封装 chara/xls/charamake/human.cmp 中的角色创建调色板。
type CMPFile struct {
	raw []byte
}

// ParseCMP 解析 human.cmp 原始字节。
func ParseCMP(raw []byte) (*CMPFile, error) {
	if len(raw) < 20480 {
		return nil, fmt.Errorf("CMP 文件长度不足: %d 字节", len(raw))
	}
	return &CMPFile{raw: raw}, nil
}

func (c *CMPFile) readRGBA(off int) [4]uint8 {
	if c == nil || off < 0 || off+4 > len(c.raw) {
		return [4]uint8{220, 190, 170, 255}
	}
	return [4]uint8{c.raw[off], c.raw[off+1], c.raw[off+2], c.raw[off+3]}
}

// SkinColor 返回指定部族（1..16）、性别（0=男, 1=女）和色号（0..191）的肤色 RGBA。
func (c *CMPFile) SkinColor(tribe int, female bool, index int) [4]uint8 {
	if tribe < 1 {
		tribe = 1
	}
	g := 0
	if female {
		g = 1
	}
	// 与 Penumbra CmpData 内存布局严格一致：
	// ColorParameters 占 11*1024 - 4*512 = 9216 字节，Parameters + Interface 共 18432 字节；
	// 每个 GenderClanColorParameters 占 256*4 + 256*8 + 256*4 + 256*4 = 5120 字节。
	base := 18432 + ((tribe-1)*2+g)*5120
	if index < 0 {
		index = 0
	}
	if index > 255 {
		index = 255
	}
	return c.readRGBA(base + index*4)
}

// HairColor 返回指定部族、性别和色号的发色 RGBA。
func (c *CMPFile) HairColor(tribe int, female bool, index int) [4]uint8 {
	if tribe < 1 {
		tribe = 1
	}
	g := 0
	if female {
		g = 1
	}
	base := 18432 + ((tribe-1)*2+g)*5120 + 1024
	if index < 0 {
		index = 0
	}
	if index > 255 {
		index = 255
	}
	return c.readRGBA(base + index*8)
}

// EyeColor 返回瞳色调色板中的指定色号 RGBA。
func (c *CMPFile) EyeColor(index int) [4]uint8 {
	if index < 0 {
		index = 0
	}
	if index > 255 {
		index = 255
	}
	return c.readRGBA(index * 4)
}

// HighlightColor 返回头发挑染色调色板中的指定色号 RGBA（偏移 1024，每项 4 字节）。
func (c *CMPFile) HighlightColor(index int) [4]uint8 {
	if index < 0 {
		index = 0
	}
	if index > 255 {
		index = 255
	}
	return c.readRGBA(1024 + index*4)
}

// FacialFeatureColor 返回面部特征/纹身色调色板中的指定色号 RGBA（偏移 3072，每项 4 字节）。
func (c *CMPFile) FacialFeatureColor(index int) [4]uint8 {
	return c.readPaletteRGBA(3072, index)
}

// LipColor 返回通用唇色调色板中的指定色号 RGBA（偏移 2048，每项 4 字节；0~95 深色/128~223 浅色）。
func (c *CMPFile) LipColor(index int) [4]uint8 {
	return c.readPaletteRGBA(2048, index)
}

// FacePaintColor 返回面部彩绘调色板中的指定色号 RGBA（偏移 4096，每项 4 字节）。
func (c *CMPFile) FacePaintColor(index int) [4]uint8 {
	return c.readPaletteRGBA(4096, index)
}

func (c *CMPFile) readPaletteRGBA(baseOffset, index int) [4]uint8 {
	if index < 0 {
		index = 0
	}
	if index > 255 {
		index = 255
	}
	return c.readRGBA(baseOffset + index*4)
}

// ---------- SGB (Shared Group Binary) 家具/庭具场景组合模型引用提取 ----------

// SGBModelRef 描述 .sgb 家具/庭具内引用的单个 .mdl 路径与局部变换。
type SGBModelRef struct {
	ModelPath   string
	Translation [3]float32
	Rotation    [3]float32 // 欧拉角（弧度）
	Scale       [3]float32
}

// ParseSGBModels 解析 .sgb 文件并提取所有 BG/模型实例路径及变换（兼容复杂嵌套结构，并带字符串扫描兜底）。
func ParseSGBModels(raw []byte) ([]SGBModelRef, error) {
	if len(raw) < 20 || string(raw[0:4]) != "SGB1" {
		return nil, errors.New("无效的 SGB 文件头")
	}

	var refs []SGBModelRef
	seen := make(map[string]bool)

	// 扫描 SCN1 -> LGP1 -> Layer -> InstanceObject 中 type == 1 (BG) 的实例对象
	// SGB 文件结构：FileHeader(12) + SCN1 Header(8) + SCN1 Body
	if len(raw) >= 48 && string(raw[12:16]) == "SCN1" {
		scnStart := 20
		// SceneChunk: LayerGroupOffset(4), LayerGroupCount(4)...
		lgOff := int(binary.LittleEndian.Uint32(raw[scnStart : scnStart+4]))
		lgCount := int(binary.LittleEndian.Uint32(raw[scnStart+4 : scnStart+8]))
		cur := scnStart + lgOff
		for gi := 0; gi < lgCount && cur+24 <= len(raw); gi++ {
			if string(raw[cur:cur+4]) != "LGP1" {
				break
			}
			chunkSize := int(binary.LittleEndian.Uint32(raw[cur+4 : cur+8]))
			lgBase := cur + 8
			layersOff := int(binary.LittleEndian.Uint32(raw[lgBase+8 : lgBase+12]))
			layersCnt := int(binary.LittleEndian.Uint32(raw[lgBase+12 : lgBase+16]))
			for li := 0; li < layersCnt; li++ {
				offPos := lgBase + layersOff + li*4
				if offPos+4 > len(raw) {
					break
				}
				layerRel := int(binary.LittleEndian.Uint32(raw[offPos : offPos+4]))
				layerBase := lgBase + layersOff + layerRel
				if layerBase+24 > len(raw) {
					continue
				}
				instOff := int(binary.LittleEndian.Uint32(raw[layerBase+8 : layerBase+12]))
				instCnt := int(binary.LittleEndian.Uint32(raw[layerBase+12 : layerBase+16]))
				instTable := layerBase + instOff
				for ii := 0; ii < instCnt; ii++ {
					if instTable+ii*4+4 > len(raw) {
						break
					}
					objRel := int(binary.LittleEndian.Uint32(raw[instTable+ii*4 : instTable+ii*4+4]))
					objBase := instTable + objRel
					// InstanceObject: AssetType(4), InstanceID(4), NameOff(4), Transform(36) => 48 bytes
					if objBase+52 > len(raw) {
						continue
					}
					assetType := binary.LittleEndian.Uint32(raw[objBase : objBase+4])
					if assetType != 1 { // 1 = BG (3D 模型)
						continue
					}
					tx := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+12 : objBase+16]))
					ty := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+16 : objBase+20]))
					tz := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+20 : objBase+24]))
					rx := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+24 : objBase+28]))
					ry := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+28 : objBase+32]))
					rz := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+32 : objBase+36]))
					sx := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+36 : objBase+40]))
					sy := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+40 : objBase+44]))
					sz := math.Float32frombits(binary.LittleEndian.Uint32(raw[objBase+44 : objBase+48]))
					if sx == 0 && sy == 0 && sz == 0 {
						sx, sy, sz = 1, 1, 1
					}
					assetPathOff := int(binary.LittleEndian.Uint32(raw[objBase+48 : objBase+52]))
					strPos := objBase + assetPathOff
					if strPos > objBase && strPos < len(raw) {
						nul := bytes.IndexByte(raw[strPos:], 0)
						if nul > 4 {
							p := strings.ToLower(string(raw[strPos : strPos+nul]))
							if strings.HasSuffix(p, ".mdl") {
								key := fmt.Sprintf("%s|%.3f,%.3f,%.3f", p, tx, ty, tz)
								if !seen[key] {
									seen[key] = true
									refs = append(refs, SGBModelRef{
										ModelPath:   p,
										Translation: [3]float32{tx, ty, tz},
										Rotation:    [3]float32{rx, ry, rz},
										Scale:       [3]float32{sx, sy, sz},
									})
								}
							}
						}
					}
				}
			}
			if chunkSize <= 0 {
				break
			}
			cur += 8 + chunkSize
		}
	}

	// 兜底：若 LGP1 层级结构因扩展变体未命中，直接扫描内嵌字符串中的 .mdl 路径
	if len(refs) == 0 {
		for _, p := range scanEmbeddedMDLPaths(raw) {
			if !seen[p] {
				seen[p] = true
				refs = append(refs, SGBModelRef{
					ModelPath: p,
					Scale:     [3]float32{1, 1, 1},
				})
			}
		}
	}
	return refs, nil
}

func scanEmbeddedMDLPaths(raw []byte) []string {
	var out []string
	search := raw
	needle := []byte(".mdl")
	for {
		idx := bytes.Index(search, needle)
		if idx < 0 {
			break
		}
		end := idx + len(needle)
		// 仅匹配以 0 结尾的路径串
		if end < len(search) && search[end] != 0 {
			search = search[end:]
			continue
		}
		start := idx
		for start > 0 {
			b := search[start-1]
			if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '/' || b == '_' || b == '-' || b == '.' {
				start--
			} else {
				break
			}
		}
		cand := strings.ToLower(string(search[start:end]))
		if strings.Contains(cand, "/") && (strings.HasPrefix(cand, "bg") || strings.HasPrefix(cand, "chara/")) {
			out = append(out, cand)
		}
		search = search[end:]
	}
	return out
}
