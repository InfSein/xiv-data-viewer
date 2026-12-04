package sqpack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// HkQsTransform 表示 Havok 骨骼局部空间 TRS 变换（位置、四元数旋转 xyzw、缩放）。
type HkQsTransform struct {
	Translation [3]float32
	Rotation    [4]float32 // xyzw
	Scale       [3]float32
}

// HkSkeleton 表示从 .sklb 解析出的角色骨架层级与参考姿势。
type HkSkeleton struct {
	Name          string
	BoneNames     []string
	ParentIndices []int16
	ReferencePose []HkQsTransform
}

// HkAnimTrack 描述单个动画轨道的压缩数据或帧序列。
type HkAnimTrack struct {
	NumFrames               int
	NumBlocks               int
	MaxFramesPerBlock       int
	MaskAndQuantizationSize int
	BlockDuration           float32
	BlockInverseDuration    float32
	FrameDuration           float32
	Duration                float32
	NumTransformTracks      int
	BlockOffsets            []uint32
	Data                    []byte
	RawTransforms           []HkQsTransform // InterleavedUncompressed 帧 0（若为未压缩动画）
}

// PAPFile 表示解析后的 FF14 .pap 动作包（含绑定表与动画数据）。
type PAPFile struct {
	SkeletonID            uint16
	AnimationIDs          []string
	AnimationHavokIndices []int
	Skeleton              *HkSkeleton // 部分新版 .pap 若内嵌可空
	BoneBindings          [][]int16   // 每个 Havok 动画对应骨架骨骼索引（trackToBone）
	BlendHints            []int       // 每个 Havok 动画的混成标志（0=常规替换，1=叠加）
	Animations            []HkAnimTrack
}

var havokTagfileMagic = [8]byte{0x1E, 0x0D, 0xB0, 0xCA, 0xCE, 0xFA, 0x11, 0xD0}

// ParseSKLB 解析 FF14 .sklb 骨架文件，提取骨骼名、父级索引和参考姿势。
func ParseSKLB(raw []byte) (*HkSkeleton, error) {
	if len(raw) < 16 || string(raw[0:4]) != "blks" {
		return nil, errors.New("无效 SKLB 魔数")
	}
	ver := binary.LittleEndian.Uint32(raw[4:8])
	var havokOff int
	switch ver {
	case 0x31323030: // "0021"
		havokOff = int(binary.LittleEndian.Uint16(raw[10:12]))
	case 0x31333030: // "0031"
		havokOff = int(binary.LittleEndian.Uint32(raw[12:16]))
	default:
		// 兜底搜索 Havok Tagfile 魔数
		idx := bytes.Index(raw, havokTagfileMagic[:])
		if idx < 0 {
			return nil, fmt.Errorf("未知 SKLB 版本 0x%08X", ver)
		}
		havokOff = idx
	}
	if havokOff <= 0 || havokOff >= len(raw) {
		return nil, fmt.Errorf("SKLB Havok 偏移越界: %d", havokOff)
	}
	objs, err := parseHavokTagfile(raw[havokOff:])
	if err != nil {
		return nil, fmt.Errorf("解析 SKLB Havok 数据失败: %w", err)
	}
	return extractSkeletonFromTagObjects(objs)
}

// ParsePAP 解析 FF14 .pap 动画文件（支持 SplineCompressed 与 InterleavedUncompressed）。
func ParsePAP(raw []byte) (*PAPFile, error) {
	if len(raw) < 26 || string(raw[0:4]) != "pap " {
		return nil, errors.New("无效 PAP 魔数")
	}
	numAnim := int(binary.LittleEndian.Uint16(raw[8:10]))
	modelID := binary.LittleEndian.Uint16(raw[10:12])
	infoOff := int(binary.LittleEndian.Uint32(raw[14:18]))
	havokOff := int(binary.LittleEndian.Uint32(raw[18:22]))
	timelineOff := int(binary.LittleEndian.Uint32(raw[22:26]))

	if havokOff <= 0 || havokOff >= len(raw) {
		idx := bytes.Index(raw, havokTagfileMagic[:])
		if idx < 0 {
			return nil, fmt.Errorf("PAP Havok 偏移越界: %d", havokOff)
		}
		havokOff = idx
	}
	havokEnd := len(raw)
	if timelineOff > havokOff && timelineOff <= len(raw) {
		havokEnd = timelineOff
	}

	out := &PAPFile{
		SkeletonID: modelID,
	}
	if infoOff > 0 && infoOff+numAnim*40 <= len(raw) {
		out.AnimationIDs = make([]string, numAnim)
		out.AnimationHavokIndices = make([]int, numAnim)
		for i := 0; i < numAnim; i++ {
			entry := raw[infoOff+i*40 : infoOff+(i+1)*40]
			nameBytes := entry[:32]
			if nul := bytes.IndexByte(nameBytes, 0); nul >= 0 {
				nameBytes = nameBytes[:nul]
			}
			out.AnimationIDs[i] = strings.ToLower(string(nameBytes))
			out.AnimationHavokIndices[i] = int(binary.LittleEndian.Uint16(entry[34:36]))
		}
	}

	objs, err := parseHavokTagfile(raw[havokOff:havokEnd])
	if err != nil {
		return nil, fmt.Errorf("解析 PAP Havok 数据失败: %w", err)
	}
	if err := extractPAPFromTagObjects(objs, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SelectIdleAnimIndex 从 idle.pap 中挑选基础站姿动画索引（按 Havok 索引映射，优先匹配 cbnm_id0 / *_id0 且非叠加动作）。
func (p *PAPFile) SelectIdleAnimIndex() int {
	if p == nil || len(p.Animations) == 0 {
		return -1
	}
	resolve := func(infoIdx int) int {
		hIdx := infoIdx
		if infoIdx < len(p.AnimationHavokIndices) {
			hIdx = p.AnimationHavokIndices[infoIdx]
		}
		if hIdx >= 0 && hIdx < len(p.Animations) {
			return hIdx
		}
		return -1
	}
	for i, id := range p.AnimationIDs {
		if (id == "cbnm_id0" || strings.HasSuffix(id, "_id0")) && !strings.Contains(id, "add") {
			if hIdx := resolve(i); hIdx >= 0 && (hIdx >= len(p.BlendHints) || p.BlendHints[hIdx] == 0) {
				return hIdx
			}
		}
	}
	for i, id := range p.AnimationIDs {
		if strings.Contains(id, "id0") && !strings.Contains(id, "add") {
			if hIdx := resolve(i); hIdx >= 0 && (hIdx >= len(p.BlendHints) || p.BlendHints[hIdx] == 0) {
				return hIdx
			}
		}
	}
	for i, hint := range p.BlendHints {
		if hint == 0 && i < len(p.Animations) {
			return i
		}
	}
	return 0
}

// ComputeStandingSkinMatrices 结合 SKLB 参考骨架与 PAP 第 0 帧动画计算蒙皮矩阵（局部->模型空间 * invBindPose）。
// 返回按 mesh.BoneNames 索引或按骨架骨骼名查表的 模型空间骨骼当前矩阵 与 逆绑定矩阵。
func ComputeStandingSkinMatrices(skel *HkSkeleton, pap *PAPFile, animIdx int) (map[string]Mat3x4, error) {
	if skel == nil || len(skel.BoneNames) == 0 {
		return nil, errors.New("骨架为空")
	}
	nBones := len(skel.BoneNames)
	bindWorld := computeWorldTransforms(skel.ParentIndices, skel.ReferencePose)

	poseLocal := make([]HkQsTransform, nBones)
	copy(poseLocal, skel.ReferencePose)

	if pap != nil && animIdx >= 0 && animIdx < len(pap.Animations) {
		anim := pap.Animations[animIdx]
		tracks, err := decodeAnimFrame0(anim)
		if err != nil {
			return nil, fmt.Errorf("解码动画第 0 帧失败: %w", err)
		}
		if len(tracks) > 0 {
			var binding []int16
			if animIdx < len(pap.BoneBindings) {
				binding = pap.BoneBindings[animIdx]
			}
			for ti, tr := range tracks {
				boneIdx := ti
				if len(binding) > 0 {
					if ti >= len(binding) {
						continue
					}
					boneIdx = int(binding[ti])
				}
				if boneIdx < 0 || boneIdx >= nBones {
					continue
				}
				// Havok 中缩放保持合理正值，防止零缩放塌陷
				if tr.Scale[0] == 0 && tr.Scale[1] == 0 && tr.Scale[2] == 0 {
					tr.Scale = skel.ReferencePose[boneIdx].Scale
				}
				poseLocal[boneIdx] = tr
			}
		}
	}

	poseWorld := computeWorldTransforms(skel.ParentIndices, poseLocal)
	skinMats := make(map[string]Mat3x4, nBones)
	for i, name := range skel.BoneNames {
		invBind := Invert3x4(bindWorld[i])
		// 蒙皮矩阵: M_skin = M_poseWorld * M_bindWorld^-1
		skinMats[name] = Mul3x4(poseWorld[i], invBind)
	}
	return skinMats, nil
}

func computeWorldTransforms(parents []int16, locals []HkQsTransform) []Mat3x4 {
	n := len(locals)
	world := make([]Mat3x4, n)
	for i := 0; i < n; i++ {
		localM := qsTransformToMat3x4(locals[i])
		p := int(parents[i])
		if p >= 0 && p < i {
			world[i] = Mul3x4(world[p], localM)
		} else if p >= 0 && p < n {
			// 若父骨骼在后方则先递归，不过 Havok 骨架均为拓扑序
			world[i] = localM
		} else {
			world[i] = localM
		}
	}
	return world
}

func qsTransformToMat3x4(t HkQsTransform) Mat3x4 {
	qx, qy, qz, qw := t.Rotation[0], t.Rotation[1], t.Rotation[2], t.Rotation[3]
	n := float32(math.Sqrt(float64(qx*qx + qy*qy + qz*qz + qw*qw)))
	if n > 1e-6 {
		qx /= n
		qy /= n
		qz /= n
		qw /= n
	} else {
		qx, qy, qz, qw = 0, 0, 0, 1
	}
	sx, sy, sz := t.Scale[0], t.Scale[1], t.Scale[2]
	if sx == 0 && sy == 0 && sz == 0 {
		sx, sy, sz = 1, 1, 1
	}

	xx, yy, zz := qx*qx, qy*qy, qz*qz
	xy, xz, yz := qx*qy, qx*qz, qy*qz
	wx, wy, wz := qw*qx, qw*qy, qw*qz

	r00 := (1 - 2*(yy+zz)) * sx
	r01 := 2 * (xy - wz) * sy
	r02 := 2 * (xz + wy) * sz
	r10 := 2 * (xy + wz) * sx
	r11 := (1 - 2*(xx+zz)) * sy
	r12 := 2 * (yz - wx) * sz
	r20 := 2 * (xz - wy) * sx
	r21 := 2 * (yz + wx) * sy
	r22 := (1 - 2*(xx+yy)) * sz

	return Mat3x4{
		r00, r01, r02, t.Translation[0],
		r10, r11, r12, t.Translation[1],
		r20, r21, r22, t.Translation[2],
	}
}

// ---------- Havok Binary Tagfile v3 读取器 ----------

const (
	hkTagEOF      = 0
	hkTagFileInfo = 1
	hkTagType     = 2
	hkTagObject   = 3
	hkTagPatch    = 4
	hkTagMeta     = 5
)

const (
	hkTypeVoid    = 0
	hkTypeBool    = 1
	hkTypeInt     = 2
	hkTypeReal    = 3
	hkTypeVec4    = 4
	hkTypeVec8    = 5
	hkTypeVec12   = 6
	hkTypeVec16   = 7
	hkTypeObject  = 8
	hkTypeStruct  = 9
	hkTypeCString = 10
)

type hkMemberDef struct {
	Name       string
	TypeCode   int
	BaseType   int
	IsArray    bool
	IsTuple    bool
	TupleCount int
	ClassName  string
}

type hkTypeDef struct {
	Name       string
	Version    int
	ParentIdx  int
	OwnMembers []hkMemberDef
	AllMembers []hkMemberDef
}

type hkTagObjectVal struct {
	TypeName string
	Fields   map[string]any
}

type tagReader struct {
	data    []byte
	pos     int
	strings []string
	types   []*hkTypeDef
	objects []*hkTagObjectVal
}

func parseHavokTagfile(data []byte) ([]*hkTagObjectVal, error) {
	if len(data) < 8 || !bytes.Equal(data[:8], havokTagfileMagic[:]) {
		return nil, errors.New("Havok Tagfile 魔数不匹配")
	}
	r := &tagReader{
		data:    data,
		pos:     8,
		strings: []string{"", "string"},
		types:   []*hkTypeDef{nil},
		objects: []*hkTagObjectVal{nil},
	}

	for r.pos < len(r.data) {
		tag, err := r.readPackedInt()
		if err != nil {
			return nil, err
		}
		switch tag {
		case hkTagEOF, 7:
			return r.objects[1:], nil
		case hkTagFileInfo:
			ver, err := r.readPackedInt()
			if err != nil {
				return nil, err
			}
			if ver != 3 {
				return nil, fmt.Errorf("不支持的 Havok Tagfile 版本: %d", ver)
			}
		case hkTagType:
			if err := r.readTypeDecl(); err != nil {
				return nil, err
			}
		case hkTagObject, hkTagPatch:
			if err := r.readObjectRecord(); err != nil {
				return nil, err
			}
		default:
			start := max(0, r.pos-16)
			end := min(len(r.data), r.pos+32)
			return nil, fmt.Errorf("未知 Tagfile 标签 %d @ 0x%X (objs=%d types=%d bytes=%x)", tag, r.pos, len(r.objects)-1, len(r.types)-1, r.data[start:end])
		}
	}
	return r.objects[1:], nil
}

func (r *tagReader) readByte() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, errors.New("Havok Tagfile 意外到达文件末尾")
	}
	b := r.data[r.pos]
	r.pos++
	return b, nil
}

func (r *tagReader) readBytes(n int) ([]byte, error) {
	if n < 0 || r.pos+n > len(r.data) {
		return nil, fmt.Errorf("Havok Tagfile 读取越界: pos=%d len=%d need=%d", r.pos, len(r.data), n)
	}
	b := r.data[r.pos : r.pos+n]
	r.pos += n
	return b, nil
}

func (r *tagReader) readPackedInt() (int, error) {
	a, err := r.readByte()
	if err != nil {
		return 0, err
	}
	neg := (a & 1) != 0
	val := int(a>>1) & 0x3F
	shift := uint(6)
	c := a
	for (c & 0x80) != 0 {
		c, err = r.readByte()
		if err != nil {
			return 0, err
		}
		val |= int(c&0x7F) << shift
		shift += 7
	}
	if neg {
		return -val, nil
	}
	return val, nil
}

func (r *tagReader) readString() (string, error) {
	l, err := r.readPackedInt()
	if err != nil {
		return "", err
	}
	if l == 0 {
		return "", nil
	}
	if l < 0 {
		idx := -l
		if idx >= len(r.strings) {
			return "", fmt.Errorf("字符串反向引用越界 @0x%X: %d/%d (%q)", r.pos, idx, len(r.strings), r.strings)
		}
		return r.strings[idx], nil
	}
	b, err := r.readBytes(l)
	if err != nil {
		return "", err
	}
	s := string(b)
	r.strings = append(r.strings, s)
	return s, nil
}

func (r *tagReader) readTypeDecl() error {
	name, err := r.readString()
	if err != nil {
		return err
	}
	ver, err := r.readPackedInt()
	if err != nil {
		return err
	}
	parentIdx, err := r.readPackedInt()
	if err != nil {
		return err
	}
	numMembers, err := r.readPackedInt()
	if err != nil {
		return err
	}
	td := &hkTypeDef{
		Name:       name,
		Version:    ver,
		ParentIdx:  parentIdx,
		OwnMembers: make([]hkMemberDef, numMembers),
	}
	for i := 0; i < numMembers; i++ {
		mName, err := r.readString()
		if err != nil {
			return err
		}
		tCode, err := r.readPackedInt()
		if err != nil {
			return err
		}
		baseT := tCode & 0x0F
		m := hkMemberDef{
			Name:     mName,
			TypeCode: tCode,
			BaseType: baseT,
			IsArray:  (tCode & 0x10) != 0,
			IsTuple:  (tCode & 0x20) != 0,
		}
		if m.IsTuple {
			tc, err := r.readPackedInt()
			if err != nil {
				return err
			}
			m.TupleCount = tc
		}
		if baseT == hkTypeObject || baseT == hkTypeStruct {
			cn, err := r.readString()
			if err != nil {
				return err
			}
			m.ClassName = cn
		}
		td.OwnMembers[i] = m
	}

	if parentIdx > 0 && parentIdx < len(r.types) && r.types[parentIdx] != nil {
		td.AllMembers = append(td.AllMembers, r.types[parentIdx].AllMembers...)
	}
	td.AllMembers = append(td.AllMembers, td.OwnMembers...)
	r.types = append(r.types, td)
	return nil
}

func (r *tagReader) findTypeByName(name string) *hkTypeDef {
	for i := len(r.types) - 1; i >= 1; i-- {
		if r.types[i].Name == name {
			return r.types[i]
		}
	}
	return nil
}

func (r *tagReader) readObjectRecord() error {
	typeIdx, err := r.readPackedInt()
	if err != nil {
		return err
	}
	if typeIdx <= 0 || typeIdx >= len(r.types) || r.types[typeIdx] == nil {
		return fmt.Errorf("无效类型索引 %d", typeIdx)
	}
	td := r.types[typeIdx]
	fields, err := r.readStructBody(td)
	if err != nil {
		return err
	}
	r.objects = append(r.objects, &hkTagObjectVal{
		TypeName: td.Name,
		Fields:   fields,
	})
	return nil
}

func (r *tagReader) readStructBody(td *hkTypeDef) (map[string]any, error) {
	n := len(td.AllMembers)
	maskBytes, err := r.readBytes((n + 7) / 8)
	if err != nil {
		return nil, err
	}
	fields := make(map[string]any, n)
	for i, m := range td.AllMembers {
		if (maskBytes[i/8] & (1 << uint(i%8))) == 0 {
			continue
		}
		val, err := r.readMemberValue(m)
		if err != nil {
			return nil, fmt.Errorf("读取字段 %s.%s 失败: %w", td.Name, m.Name, err)
		}
		fields[m.Name] = val
	}
	return fields, nil
}

func (r *tagReader) readMemberValue(m hkMemberDef) (any, error) {
	if m.IsArray {
		cnt, err := r.readPackedInt()
		if err != nil {
			return nil, err
		}
		if cnt < 0 {
			return nil, fmt.Errorf("非法数组长度 %d", cnt)
		}
		if m.IsTuple {
			cnt *= m.TupleCount
		}
		return r.readArrayElements(m.BaseType, m.ClassName, cnt)
	}
	if m.IsTuple {
		return r.readArrayElements(m.BaseType, m.ClassName, m.TupleCount)
	}
	return r.readSingleValue(m.BaseType, m.ClassName)
}

func (r *tagReader) readArrayElements(baseT int, className string, cnt int) (any, error) {
	if cnt == 0 {
		switch baseT {
		case hkTypeBool:
			b, err := r.readBytes(cnt)
			if err != nil {
				return nil, err
			}
			out := make([]byte, cnt)
			copy(out, b)
			return out, nil

		case hkTypeInt:
			return []int(nil), nil
		case hkTypeReal:
			return []float32(nil), nil
		case hkTypeCString:
			return []string(nil), nil
		case hkTypeStruct:
			return []map[string]any(nil), nil
		default:
			return []any(nil), nil
		}
	}
	switch baseT {
	case hkTypeBool:
		b, err := r.readBytes(cnt)
		if err != nil {
			return nil, err
		}
		out := make([]byte, cnt)
		copy(out, b)
		return out, nil

	case hkTypeInt:
		bitW, err := r.readPackedInt()
		if err != nil {
			return nil, err
		}
		out := make([]int, cnt)
		switch bitW {
		case 8:
			b, err := r.readBytes(cnt)
			if err != nil {
				return nil, err
			}
			for i, v := range b {
				out[i] = int(v)
			}
		case 16:
			b, err := r.readBytes(cnt * 2)
			if err != nil {
				return nil, err
			}
			for i := 0; i < cnt; i++ {
				out[i] = int(int16(binary.LittleEndian.Uint16(b[i*2 : i*2+2])))
			}
		case 32:
			b, err := r.readBytes(cnt * 4)
			if err != nil {
				return nil, err
			}
			for i := 0; i < cnt; i++ {
				out[i] = int(int32(binary.LittleEndian.Uint32(b[i*4 : i*4+4])))
			}
		case 64:
			b, err := r.readBytes(cnt * 8)
			if err != nil {
				return nil, err
			}
			for i := 0; i < cnt; i++ {
				out[i] = int(int64(binary.LittleEndian.Uint64(b[i*8 : i*8+8])))
			}
		default:
			for i := 0; i < cnt; i++ {
				v, err := r.readPackedInt()
				if err != nil {
					return nil, err
				}
				out[i] = v
			}
		}
		return out, nil

	case hkTypeStruct:
		// 列式结构体数组（SoA）
		td := r.findTypeByName(className)
		if td == nil {
			return nil, fmt.Errorf("未找到结构体定义: %s", className)
		}
		n := len(td.AllMembers)
		maskBytes, err := r.readBytes((n + 7) / 8)
		if err != nil {
			return nil, err
		}
		rows := make([]map[string]any, cnt)
		for i := range rows {
			rows[i] = make(map[string]any, n)
		}
		for i, colMember := range td.AllMembers {
			if (maskBytes[i/8] & (1 << uint(i%8))) == 0 {
				continue
			}
			colElemCnt := cnt
			if colMember.IsTuple {
				colElemCnt *= colMember.TupleCount
			}
			// 列式结构体内若为嵌套数组或单值列：
			if colMember.IsArray {
				for rowIdx := 0; rowIdx < cnt; rowIdx++ {
					v, err := r.readMemberValue(colMember)
					if err != nil {
						return nil, err
					}
					rows[rowIdx][colMember.Name] = v
				}
				continue
			}
			colVals, err := r.readArrayElements(colMember.BaseType, colMember.ClassName, colElemCnt)
			if err != nil {
				return nil, err
			}
			switch s := colVals.(type) {
			case []int:
				for rIdx := 0; rIdx < cnt; rIdx++ {
					rows[rIdx][colMember.Name] = s[rIdx]
				}
			case []float32:
				for rIdx := 0; rIdx < cnt; rIdx++ {
					rows[rIdx][colMember.Name] = s[rIdx]
				}
			case []string:
				for rIdx := 0; rIdx < cnt; rIdx++ {
					rows[rIdx][colMember.Name] = s[rIdx]
				}
			case []map[string]any:
				for rIdx := 0; rIdx < cnt; rIdx++ {
					rows[rIdx][colMember.Name] = s[rIdx]
				}
			case []any:
				for rIdx := 0; rIdx < cnt; rIdx++ {
					rows[rIdx][colMember.Name] = s[rIdx]
				}
			}
		}
		return rows, nil

	case hkTypeReal:
		out := make([]float32, cnt)
		b, err := r.readBytes(cnt * 4)
		if err != nil {
			return nil, err
		}
		for i := 0; i < cnt; i++ {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4 : i*4+4]))
		}
		return out, nil

	case hkTypeCString:
		out := make([]string, cnt)
		for i := 0; i < cnt; i++ {
			s, err := r.readString()
			if err != nil {
				return nil, err
			}
			out[i] = s
		}
		return out, nil

	default:
		out := make([]any, cnt)
		for i := 0; i < cnt; i++ {
			v, err := r.readSingleValue(baseT, className)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	}
}

func (r *tagReader) readSingleValue(baseT int, className string) (any, error) {
	switch baseT {
	case hkTypeVoid:
		return nil, nil
	case hkTypeBool:
		b, err := r.readByte()
		return b != 0, err
	case hkTypeInt:
		return r.readPackedInt()
	case hkTypeReal:
		b, err := r.readBytes(4)
		if err != nil {
			return nil, err
		}
		return math.Float32frombits(binary.LittleEndian.Uint32(b)), nil
	case hkTypeVec4, hkTypeVec8, hkTypeVec12, hkTypeVec16:
		count := (baseT - hkTypeVec4 + 1) * 4
		b, err := r.readBytes(count * 4)
		if err != nil {
			return nil, err
		}
		out := make([]float32, count)
		for i := 0; i < count; i++ {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4 : i*4+4]))
		}
		return out, nil
	case hkTypeObject:
		return r.readPackedInt()
	case hkTypeStruct:
		td := r.findTypeByName(className)
		if td == nil {
			return nil, fmt.Errorf("未找到内联结构体类型 %s", className)
		}
		return r.readStructBody(td)
	case hkTypeCString:
		return r.readString()
	default:
		return nil, fmt.Errorf("未知 Tagfile 字段类型 %d", baseT)
	}
}

// ---------- 从 Tagfile 对象提取骨架与动画 ----------

func extractSkeletonFromTagObjects(objs []*hkTagObjectVal) (*HkSkeleton, error) {
	for _, obj := range objs {
		if obj == nil || obj.TypeName != "hkaSkeleton" {
			continue
		}
		skel := &HkSkeleton{}
		if name, ok := obj.Fields["name"].(string); ok {
			skel.Name = name
		}
		if parents, ok := obj.Fields["parentIndices"].([]int); ok {
			skel.ParentIndices = make([]int16, len(parents))
			for i, p := range parents {
				skel.ParentIndices[i] = int16(p)
			}
		}
		if bones, ok := obj.Fields["bones"].([]map[string]any); ok {
			skel.BoneNames = make([]string, len(bones))
			for i, bm := range bones {
				if bn, ok := bm["name"].(string); ok {
					skel.BoneNames[i] = bn
				}
			}
		}
		if refPose, ok := obj.Fields["referencePose"].([]any); ok {
			skel.ReferencePose = make([]HkQsTransform, len(refPose))
			for i, item := range refPose {
				if vec, ok := item.([]float32); ok {
					skel.ReferencePose[i] = vec12ToQsTransform(vec)
				}
			}
		}
		if len(skel.BoneNames) > 0 && len(skel.ReferencePose) == len(skel.BoneNames) {
			return skel, nil
		}
	}
	return nil, errors.New("Tagfile 中未找到有效 hkaSkeleton 对象")
}

func extractPAPFromTagObjects(objs []*hkTagObjectVal, out *PAPFile) error {
	parseAnimObj := func(obj *hkTagObjectVal) (HkAnimTrack, bool) {
		if obj == nil {
			return HkAnimTrack{}, false
		}
		switch obj.TypeName {
		case "hkaSplineCompressedAnimation":
			tr := HkAnimTrack{
				NumFrames:               asInt(obj.Fields["numFrames"]),
				NumBlocks:               asInt(obj.Fields["numBlocks"]),
				MaxFramesPerBlock:       asInt(obj.Fields["maxFramesPerBlock"]),
				MaskAndQuantizationSize: asInt(obj.Fields["maskAndQuantizationSize"]),
				BlockDuration:           asFloat32(obj.Fields["blockDuration"]),
				BlockInverseDuration:    asFloat32(obj.Fields["blockInverseDuration"]),
				FrameDuration:           asFloat32(obj.Fields["frameDuration"]),
				Duration:                asFloat32(obj.Fields["duration"]),
				NumTransformTracks:      asInt(obj.Fields["numberOfTransformTracks"]),
			}
			if bo, ok := obj.Fields["blockOffsets"].([]int); ok {
				tr.BlockOffsets = make([]uint32, len(bo))
				for i, v := range bo {
					tr.BlockOffsets[i] = uint32(v)
				}
			}
			switch db := obj.Fields["data"].(type) {
			case []byte:
				tr.Data = db
			case []int:
				tr.Data = make([]byte, len(db))
				for i, v := range db {
					tr.Data[i] = byte(v)
				}
			}
			return tr, true
		case "hkaInterleavedUncompressedAnimation":
			numTracks := asInt(obj.Fields["numberOfTransformTracks"])
			if rawT, ok := obj.Fields["transforms"].([]any); ok && numTracks > 0 && len(rawT) >= numTracks {
				tr := HkAnimTrack{
					NumFrames:          1,
					NumTransformTracks: numTracks,
					RawTransforms:      make([]HkQsTransform, numTracks),
				}
				for i := 0; i < numTracks; i++ {
					if vec, ok := rawT[i].([]float32); ok {
						tr.RawTransforms[i] = vec12ToQsTransform(vec)
					}
				}
				return tr, true
			}
		}
		return HkAnimTrack{}, false
	}

	// 优先按 hkaAnimationContainer.bindings 声明顺序配对（Tagfile 对象存储序与 InfoTable.HavokIndex 对应）
	matchedAnimIdx := make(map[int]bool)
	appendBinding := func(bindObj *hkTagObjectVal, fallbackAnimObjIdx int) bool {
		if bindObj == nil || bindObj.TypeName != "hkaAnimationBinding" {
			return false
		}
		animObjIdx := asInt(bindObj.Fields["animation"])
		if animObjIdx <= 0 || animObjIdx > len(objs) {
			animObjIdx = fallbackAnimObjIdx
		}
		if animObjIdx <= 0 || animObjIdx > len(objs) {
			return false
		}
		tr, ok := parseAnimObj(objs[animObjIdx-1])
		if !ok {
			return false
		}
		matchedAnimIdx[animObjIdx] = true
		out.Animations = append(out.Animations, tr)
		out.BlendHints = append(out.BlendHints, asInt(bindObj.Fields["blendHint"]))
		if bindSlice, ok := bindObj.Fields["transformTrackToBoneIndices"].([]int); ok {
			b := make([]int16, len(bindSlice))
			for i, v := range bindSlice {
				b[i] = int16(v)
			}
			out.BoneBindings = append(out.BoneBindings, b)
		} else {
			out.BoneBindings = append(out.BoneBindings, nil)
		}
		return true
	}

	var containerBindings []any
	var containerAnims []any
	for _, obj := range objs {
		if obj != nil && obj.TypeName == "hkaAnimationContainer" {
			if bs, ok := obj.Fields["bindings"].([]any); ok {
				containerBindings = bs
			}
			if as, ok := obj.Fields["animations"].([]any); ok {
				containerAnims = as
			}
			break
		}
	}
	for i, bRef := range containerBindings {
		bObjIdx := asInt(bRef)
		if bObjIdx <= 0 || bObjIdx > len(objs) {
			continue
		}
		fallbackA := 0
		if i < len(containerAnims) {
			fallbackA = asInt(containerAnims[i])
		}
		appendBinding(objs[bObjIdx-1], fallbackA)
	}
	if len(out.Animations) == 0 {
		for _, obj := range objs {
			if obj != nil && obj.TypeName == "hkaAnimationBinding" {
				appendBinding(obj, 0)
			}
		}
	}

	// 兜底：若文件内未包含 binding 引用，直接收集所有动画对象
	for idx, obj := range objs {
		if matchedAnimIdx[idx+1] {
			continue
		}
		if tr, ok := parseAnimObj(obj); ok {
			out.Animations = append(out.Animations, tr)
			out.BoneBindings = append(out.BoneBindings, nil)
			out.BlendHints = append(out.BlendHints, 0)
		}
	}
	if len(out.Animations) == 0 {
		return errors.New("PAP 中未找到任何动画轨道对象")
	}
	return nil
}

func vec12ToQsTransform(vec []float32) HkQsTransform {
	qt := HkQsTransform{
		Rotation: [4]float32{0, 0, 0, 1},
		Scale:    [3]float32{1, 1, 1},
	}
	if len(vec) >= 3 {
		qt.Translation = [3]float32{vec[0], vec[1], vec[2]}
	}
	if len(vec) >= 8 {
		qt.Rotation = [4]float32{vec[4], vec[5], vec[6], vec[7]}
	}
	if len(vec) >= 11 {
		qt.Scale = [3]float32{vec[8], vec[9], vec[10]}
	}
	return qt
}

func asInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	default:
		return 0
	}
}

func asFloat32(v any) float32 {
	switch f := v.(type) {
	case float32:
		return f
	case int:
		return float32(f)
	default:
		return 0
	}
}

// ---------- hkaSplineCompressedAnimation 第 0 帧解码 ----------

func decodeAnimFrame0(anim HkAnimTrack) ([]HkQsTransform, error) {
	if len(anim.RawTransforms) > 0 {
		return anim.RawTransforms, nil
	}
	nTracks := anim.NumTransformTracks
	if nTracks <= 0 || len(anim.Data) < nTracks*4 {
		return nil, errors.New("动画轨道数据为空")
	}
	startOff := 0
	if len(anim.BlockOffsets) > 0 && int(anim.BlockOffsets[0]) < len(anim.Data) {
		startOff = int(anim.BlockOffsets[0])
	}
	buf := anim.Data[startOff:]
	pos := 0
	align2 := func() {
		pos = (pos + 1) &^ 1
	}
	align4 := func() {
		pos = (pos + 3) &^ 3
	}

	type trackMask struct {
		quant byte
		posT  byte
		rotT  byte
		sclT  byte
	}
	if pos+nTracks*4 > len(buf) {
		return nil, errors.New("TransformMask 越界")
	}
	masks := make([]trackMask, nTracks)
	for i := 0; i < nTracks; i++ {
		masks[i] = trackMask{
			quant: buf[pos],
			posT:  buf[pos+1],
			rotT:  buf[pos+2],
			sclT:  buf[pos+3],
		}
		pos += 4
	}
	align4()

	readF32 := func() float32 {
		if pos+4 > len(buf) {
			return 0
		}
		v := math.Float32frombits(binary.LittleEndian.Uint32(buf[pos : pos+4]))
		pos += 4
		return v
	}

	readScalarTrack0 := func(tByte, scalarQuant byte, defaultVal float32) [3]float32 {
		vals := [3]float32{defaultVal, defaultVal, defaultVal}
		isStatic := [3]bool{(tByte & 0x01) != 0, (tByte & 0x02) != 0, (tByte & 0x04) != 0}
		isSpline := [3]bool{(tByte & 0x10) != 0, (tByte & 0x20) != 0, (tByte & 0x40) != 0}
		anySpline := isSpline[0] || isSpline[1] || isSpline[2]

		if !anySpline {
			for c := 0; c < 3; c++ {
				if isStatic[c] {
					vals[c] = readF32()
				}
			}
			align4()
			return vals
		}

		if pos+3 > len(buf) {
			return vals
		}
		numItems := int(binary.LittleEndian.Uint16(buf[pos : pos+2]))
		degree := int(buf[pos+2])
		pos += 3
		numCtrl := numItems + 1
		pos += numItems + degree + 2 // knots 长度 = numItems + degree + 2
		align4()

		var mins, maxs [3]float32
		for c := 0; c < 3; c++ {
			if isStatic[c] {
				vals[c] = readF32()
			} else if isSpline[c] {
				mins[c] = readF32()
				maxs[c] = readF32()
			}
		}

		// 控制点按帧交错存放：第 0 帧即为各动态分量的首控制点
		for f := 0; f < numCtrl; f++ {
			for c := 0; c < 3; c++ {
				if !isSpline[c] {
					continue
				}
				var norm float32
				if scalarQuant == 1 {
					if pos+2 <= len(buf) {
						u := binary.LittleEndian.Uint16(buf[pos : pos+2])
						norm = float32(u) / 65535.0
					}
					pos += 2
				} else {
					if pos < len(buf) {
						norm = float32(buf[pos]) / 255.0
					}
					pos++
				}
				if f == 0 {
					vals[c] = mins[c] + (maxs[c]-mins[c])*norm
				}
			}
		}
		align4()
		return vals
	}

	readQuatAt := func(qType byte) [4]float32 {
		switch qType {
		case 0: // POLAR32 (4B)
			if pos+4 > len(buf) {
				return [4]float32{0, 0, 0, 1}
			}
			v := binary.LittleEndian.Uint32(buf[pos : pos+4])
			pos += 4
			return decodeQuat32(v)
		case 1: // THREECOMP40 (5B)
			if pos+5 > len(buf) {
				return [4]float32{0, 0, 0, 1}
			}
			q := decodeQuat40(buf[pos : pos+5])
			pos += 5
			return q
		case 2: // THREECOMP48 (6B)
			if pos+6 > len(buf) {
				return [4]float32{0, 0, 0, 1}
			}
			q := decodeQuat48(buf[pos : pos+6])
			pos += 6
			return q
		case 3: // THREECOMP24 (3B)
			if pos+3 > len(buf) {
				return [4]float32{0, 0, 0, 1}
			}
			q := decodeQuat24(buf[pos : pos+3])
			pos += 3
			return q
		case 4: // STRAIGHT16 (2B)
			pos += 2
			return [4]float32{0, 0, 0, 1}
		case 5: // UNCOMPRESSED (16B)
			if pos+16 > len(buf) {
				return [4]float32{0, 0, 0, 1}
			}
			q := [4]float32{readF32(), readF32(), readF32(), readF32()}
			return q
		default:
			return [4]float32{0, 0, 0, 1}
		}
	}

	out := make([]HkQsTransform, nTracks)
	for i := 0; i < nTracks; i++ {
		m := masks[i]
		posQType := m.quant & 0x03
		rotQType := (m.quant >> 2) & 0x0F
		sclQType := (m.quant >> 6) & 0x03

		// 1. 平移
		tr := HkQsTransform{
			Rotation: [4]float32{0, 0, 0, 1},
			Scale:    [3]float32{1, 1, 1},
		}
		tr.Translation = readScalarTrack0(m.posT, posQType, 0.0)

		// 2. 旋转
		if (m.rotT & 0xF0) != 0 {
			// 动态旋转样条：numItems(u16), degree(u8), knots... 按四元数自身对齐后紧接 numCtrl 个四元数（第 0 帧即控制点 0）
			if pos+3 <= len(buf) {
				numItems := int(binary.LittleEndian.Uint16(buf[pos : pos+2]))
				degree := int(buf[pos+2])
				pos += 3
				numCtrl := numItems + 1
				pos += numItems + degree + 2
				switch rotQType {
				case 0, 5:
					align4()
				case 2, 4:
					align2()
				}
				tr.Rotation = readQuatAt(rotQType)
				qSize := quatByteSize(rotQType)
				if numCtrl > 1 {
					pos += (numCtrl - 1) * qSize
				}
			}
		} else if (m.rotT & 0x0F) != 0 {
			// 静态旋转（非单位元）
			tr.Rotation = readQuatAt(rotQType)
		}
		align4()

		// 3. 缩放（默认未出现位则保持 1,1,1）
		tr.Scale = readScalarTrack0(m.sclT, sclQType, 1.0)

		out[i] = tr
	}
	return out, nil
}

func quatByteSize(qType byte) int {
	switch qType {
	case 0:
		return 4
	case 1:
		return 5
	case 2:
		return 6
	case 3:
		return 3
	case 4:
		return 2
	case 5:
		return 16
	default:
		return 0
	}
}

func decodeQuat24(b []byte) [4]float32 {
	v := uint32(b[0]) | (uint32(b[1]) << 8) | (uint32(b[2]) << 16)
	const invSqrt2 = float32(1.0 / math.Sqrt2)
	c0 := float32(int32(v&0x7F)-64) * (1.0 / 63.0) * invSqrt2
	c1 := float32(int32((v>>7)&0x7F)-64) * (1.0 / 63.0) * invSqrt2
	c2 := float32(int32((v>>14)&0x7F)-64) * (1.0 / 63.0) * invSqrt2
	sumSq := c0*c0 + c1*c1 + c2*c2
	var missing float32
	if sumSq < 1 {
		missing = float32(math.Sqrt(float64(1 - sumSq)))
	}
	if ((v >> 21) & 1) != 0 {
		missing = -missing
	}
	return [4]float32{c0, c1, c2, missing}
}

func decodeQuat32(v uint32) [4]float32 {
	const rFrac = 1.0 / 1023.0
	const fPI2 = 0.5 * math.Pi
	const fPI4 = 0.5 * fPI2
	const phiFrac = fPI2 / 511.0

	// 参照 HavokLib Read32Quat (POLAR32)：
	// bit 18..27 为 r=(R/1023)^2 对应的 W=1-r^2；bit 0..17 为三角编号化的 (phi, theta) 球面极角。
	r := float64((v>>18)&0x3FF) * rFrac
	w := 1.0 - r*r

	phiTheta := float64(v & 0x3FFFF)
	phi := math.Floor(math.Sqrt(phiTheta))
	var theta float64
	if phi > 0.0 {
		theta = fPI4 * (phiTheta - phi*phi) / phi
		phi = phiFrac * phi
	}

	magnitude := math.Sqrt(math.Max(0.0, 1.0-w*w))
	sPhi, cPhi := math.Sin(phi), math.Cos(phi)
	sTheta, cTheta := math.Sin(theta), math.Cos(theta)

	x := magnitude * sPhi * cTheta
	y := magnitude * sPhi * sTheta
	z := magnitude * cPhi

	if ((v >> 28) & 1) != 0 {
		x = -x
	}
	if ((v >> 29) & 1) != 0 {
		y = -y
	}
	if ((v >> 30) & 1) != 0 {
		z = -z
	}
	if ((v >> 31) & 1) != 0 {
		w = -w
	}
	return normalizeQuat([4]float32{float32(x), float32(y), float32(z), float32(w)})
}

func decodeQuat40(b []byte) [4]float32 {
	const fractal = 1.0 / (2047.5 * math.Sqrt2)
	val := uint64(b[0]) | (uint64(b[1]) << 8) | (uint64(b[2]) << 16) | (uint64(b[3]) << 24) | (uint64(b[4]) << 32)
	const mask12 = (1 << 12) - 1
	c0 := (float32(val&mask12) - 2047.5) * float32(fractal)
	c1 := (float32((val>>12)&mask12) - 2047.5) * float32(fractal)
	c2 := (float32((val>>24)&mask12) - 2047.5) * float32(fractal)
	shiftIdx := int((val >> 36) & 3)
	isNeg := ((val >> 38) & 1) != 0

	sumSq := c0*c0 + c1*c1 + c2*c2
	var missing float32
	if sumSq < 1 {
		missing = float32(math.Sqrt(float64(1 - sumSq)))
	}
	if isNeg {
		missing = -missing
	}
	return reinsertQuatComponent([3]float32{c0, c1, c2}, missing, shiftIdx)
}

func decodeQuat48(b []byte) [4]float32 {
	const fractal = 1.0 / (16383.0 * math.Sqrt2)
	const mask15 = (1 << 15) - 1
	s0 := uint16(b[0]) | (uint16(b[1]) << 8)
	s1 := uint16(b[2]) | (uint16(b[3]) << 8)
	s2 := uint16(b[4]) | (uint16(b[5]) << 8)

	c0 := float32(int32(s0&mask15)-16383) * float32(fractal)
	c1 := float32(int32(s1&mask15)-16383) * float32(fractal)
	c2 := float32(int32(s2&mask15)-16383) * float32(fractal)
	shiftIdx := int(((s1 >> 14) & 2) | ((s0 >> 15) & 1))
	isNeg := (s2 >> 15) != 0

	sumSq := c0*c0 + c1*c1 + c2*c2
	var missing float32
	if sumSq < 1 {
		missing = float32(math.Sqrt(float64(1 - sumSq)))
	}
	if isNeg {
		missing = -missing
	}
	return reinsertQuatComponent([3]float32{c0, c1, c2}, missing, shiftIdx)
}

func reinsertQuatComponent(c [3]float32, missing float32, idx int) [4]float32 {
	var q [4]float32
	switch idx {
	case 0:
		q = [4]float32{missing, c[0], c[1], c[2]}
	case 1:
		q = [4]float32{c[0], missing, c[1], c[2]}
	case 2:
		q = [4]float32{c[0], c[1], missing, c[2]}
	default:
		q = [4]float32{c[0], c[1], c[2], missing}
	}
	return normalizeQuat(q)
}

func normalizeQuat(q [4]float32) [4]float32 {
	l := float32(math.Sqrt(float64(q[0]*q[0] + q[1]*q[1] + q[2]*q[2] + q[3]*q[3])))
	if l < 1e-6 {
		return [4]float32{0, 0, 0, 1}
	}
	inv := 1 / l
	return [4]float32{q[0] * inv, q[1] * inv, q[2] * inv, q[3] * inv}
}
