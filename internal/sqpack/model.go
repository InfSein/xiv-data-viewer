package sqpack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// FF14 .mdl 文件版本号常量。
const (
	MDLVersionV5 uint32 = 0x01000005
	MDLVersionV6 uint32 = 0x01000006
)

// FF14 顶点属性数据类型枚举（与 Penumbra / Lumina 对齐）。
const (
	VertexTypeSingle1 uint8 = 0
	VertexTypeSingle2 uint8 = 1
	VertexTypeSingle3 uint8 = 2
	VertexTypeSingle4 uint8 = 3
	VertexTypeUByte4  uint8 = 5
	VertexTypeShort2  uint8 = 6
	VertexTypeShort4  uint8 = 7
	VertexTypeNByte4  uint8 = 8
	VertexTypeNShort2 uint8 = 9
	VertexTypeNShort4 uint8 = 10
	VertexTypeHalf2   uint8 = 13
	VertexTypeHalf4   uint8 = 14
	VertexTypeUShort2 uint8 = 16
	VertexTypeUShort4 uint8 = 17
)

// FF14 顶点属性语义用途枚举。
const (
	VertexUsagePosition     uint8 = 0
	VertexUsageBlendWeights uint8 = 1
	VertexUsageBlendIndices uint8 = 2
	VertexUsageNormal       uint8 = 3
	VertexUsageUV           uint8 = 4
	VertexUsageTangent2     uint8 = 5
	VertexUsageTangent1     uint8 = 6
	VertexUsageColor        uint8 = 7
)

// HalfToFloat32 将 IEEE 754 binary16 半精度浮点数转为 float32。
func HalfToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1F
	frac := uint32(h) & 0x3FF

	var bits uint32
	switch exp {
	case 0:
		if frac == 0 {
			bits = sign << 31
		} else {
			// 非规格化数
			exp32 := uint32(127 - 14)
			for (frac & 0x400) == 0 {
				frac <<= 1
				exp32--
			}
			frac &= 0x3FF
			bits = (sign << 31) | (exp32 << 23) | (frac << 13)
		}
	case 31:
		// Inf / NaN
		bits = (sign << 31) | (0xFF << 23) | (frac << 13)
	default:
		bits = (sign << 31) | ((exp + (127 - 15)) << 23) | (frac << 13)
	}
	return math.Float32frombits(bits)
}

// MDLVertexElement 描述单个顶点流字段的偏移、类型与语义。
type MDLVertexElement struct {
	Stream     uint8
	Offset     uint8
	Type       uint8
	Usage      uint8
	UsageIndex uint8
}

// MDLLod 描述单个细节层级（LOD 0..2）的网格与缓冲区范围。
type MDLLod struct {
	MeshIndex        uint16
	MeshCount        uint16
	VertexBufferSize uint32
	IndexBufferSize  uint32
	VertexDataOffset uint32 // 相对于 RemainingData 起点
	IndexDataOffset  uint32 // 相对于 RemainingData 起点
}

// MDLMesh 描述模型内的单个网格（对应一个材质槽与一组顶点声明）。
type MDLMesh struct {
	VertexCount        uint16
	IndexCount         uint32
	MaterialIndex      uint16
	SubMeshIndex       uint16
	SubMeshCount       uint16
	BoneTableIndex     uint16
	StartIndex         uint32
	VertexBufferOffset [3]uint32
	VertexBufferStride [3]uint8
	VertexStreamCount  uint8
}

// MDLSubMesh 描述网格内的子网格（带部位属性隐藏位掩码）。
type MDLSubMesh struct {
	IndexOffset        uint32
	IndexCount         uint32
	AttributeIndexMask uint32
	BoneStartIndex     uint16
	BoneCount          uint16
}

// MDLBoneTable 将网格局部骨骼索引映射到模型全局 Bones 数组索引。
type MDLBoneTable struct {
	BoneIndices []uint16
}

// MDLBoundingBox 描述模型三维轴对齐包围盒。
type MDLBoundingBox struct {
	Min [3]float32
	Max [3]float32
}

// MDLFile 保存完整解析后的 FF14 .mdl 模型结构（同时兼容 v5 与 Dawntrail v6）。
type MDLFile struct {
	Version            uint32
	LodCount           uint8
	Radius             float32
	Flags1             uint8
	Flags2             uint8
	VertexOffset       [3]uint32
	IndexOffset        [3]uint32
	VertexBufferSize   [3]uint32
	IndexBufferSize    [3]uint32
	VertexDeclarations [][]MDLVertexElement
	Lods               [3]MDLLod
	Meshes             []MDLMesh
	Attributes         []string
	SubMeshes          []MDLSubMesh
	Materials          []string
	Bones              []string
	BoneTables         []MDLBoneTable
	BoundingBox        MDLBoundingBox
	ModelBoundingBox   MDLBoundingBox
	RemainingData      []byte
}

// ParseMDL 解析 FF14 .mdl 原始二进制字节（兼容 v5 与 Dawntrail 7.0 v6）。
func ParseMDL(raw []byte) (*MDLFile, error) {
	const fileHeaderSize = 0x44
	if len(raw) < fileHeaderSize {
		return nil, fmt.Errorf("MDL 文件过短: %d 字节", len(raw))
	}

	m := &MDLFile{
		Version:  binary.LittleEndian.Uint32(raw[0:4]),
		LodCount: raw[64],
	}
	stackSize := binary.LittleEndian.Uint32(raw[4:8])
	runtimeSize := binary.LittleEndian.Uint32(raw[8:12])
	vertexDeclCount := int(binary.LittleEndian.Uint16(raw[12:14]))
	for i := 0; i < 3; i++ {
		m.VertexOffset[i] = binary.LittleEndian.Uint32(raw[16+i*4 : 20+i*4])
		m.IndexOffset[i] = binary.LittleEndian.Uint32(raw[28+i*4 : 32+i*4])
		m.VertexBufferSize[i] = binary.LittleEndian.Uint32(raw[40+i*4 : 44+i*4])
		m.IndexBufferSize[i] = binary.LittleEndian.Uint32(raw[52+i*4 : 56+i*4])
	}

	dataOffset := uint32(fileHeaderSize) + runtimeSize + stackSize
	if int(dataOffset) > len(raw) {
		return nil, fmt.Errorf("MDL 数据区偏移越界: offset=%d, len=%d", dataOffset, len(raw))
	}
	for i := 0; i < int(m.LodCount) && i < 3; i++ {
		if m.VertexOffset[i] >= dataOffset {
			m.VertexOffset[i] -= dataOffset
		}
		if m.IndexOffset[i] >= dataOffset {
			m.IndexOffset[i] -= dataOffset
		}
	}

	pos := fileHeaderSize
	// 1. 顶点声明表：每个声明固定 17 * 8 = 136 字节
	const declSlotSize = 17 * 8
	if pos+vertexDeclCount*declSlotSize > len(raw) {
		return nil, errors.New("MDL 顶点声明表越界")
	}
	m.VertexDeclarations = make([][]MDLVertexElement, vertexDeclCount)
	for i := 0; i < vertexDeclCount; i++ {
		slotStart := pos + i*declSlotSize
		var elems []MDLVertexElement
		for j := 0; j < 17; j++ {
			eOff := slotStart + j*8
			stream := raw[eOff]
			if stream == 0xFF {
				break
			}
			elems = append(elems, MDLVertexElement{
				Stream:     stream,
				Offset:     raw[eOff+1],
				Type:       raw[eOff+2],
				Usage:      raw[eOff+3],
				UsageIndex: raw[eOff+4],
			})
		}
		m.VertexDeclarations[i] = elems
	}
	pos += vertexDeclCount * declSlotSize

	// 2. 字符串表
	if pos+8 > len(raw) {
		return nil, errors.New("MDL 字符串表头越界")
	}
	stringCount := int(binary.LittleEndian.Uint16(raw[pos : pos+2]))
	stringSize := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
	pos += 8
	if pos+stringSize > len(raw) {
		return nil, errors.New("MDL 字符串区越界")
	}
	stringData := raw[pos : pos+stringSize]
	pos += stringSize

	strByOffset := make(map[uint32]string, stringCount)
	curStrOff := 0
	for i := 0; i < stringCount && curStrOff < len(stringData); i++ {
		nul := bytes.IndexByte(stringData[curStrOff:], 0)
		if nul < 0 {
			strByOffset[uint32(curStrOff)] = string(stringData[curStrOff:])
			break
		}
		strByOffset[uint32(curStrOff)] = string(stringData[curStrOff : curStrOff+nul])
		curStrOff += nul + 1
	}

	// 3. ModelHeader (固定 56 字节，参照 Penumbra ModelHeader.cs)
	const modelHeaderSize = 56
	if pos+modelHeaderSize > len(raw) {
		return nil, errors.New("MDL ModelHeader 越界")
	}
	mh := raw[pos : pos+modelHeaderSize]
	pos += modelHeaderSize

	m.Radius = math.Float32frombits(binary.LittleEndian.Uint32(mh[0:4]))
	meshCount := int(binary.LittleEndian.Uint16(mh[4:6]))
	attrCount := int(binary.LittleEndian.Uint16(mh[6:8]))
	subMeshCount := int(binary.LittleEndian.Uint16(mh[8:10]))
	matCount := int(binary.LittleEndian.Uint16(mh[10:12]))
	boneCount := int(binary.LittleEndian.Uint16(mh[12:14]))
	boneTableCount := int(binary.LittleEndian.Uint16(mh[14:16]))
	shapeCount := int(binary.LittleEndian.Uint16(mh[16:18]))
	shapeMeshCount := int(binary.LittleEndian.Uint16(mh[18:20]))
	shapeValCount := int(binary.LittleEndian.Uint16(mh[20:22]))
	// mh[22]: LodCount
	m.Flags1 = mh[23]
	elemIDCount := int(binary.LittleEndian.Uint16(mh[24:26]))
	terrainShadowMeshCount := int(mh[26])
	m.Flags2 = mh[27]
	// mh[28:36]: ModelClipOutDistance, ShadowClipOutDistance
	// mh[36:38]: CullingGridCount
	terrainShadowSubMeshCount := int(binary.LittleEndian.Uint16(mh[38:40]))
	// mh[40:44]: Flags3, BGChangeMaterialIndex, BGCrestChangeMaterialIndex, NeckMorphCount
	boneTableArrayCountTotal := int(binary.LittleEndian.Uint16(mh[44:46]))

	// 4. ElementIds (每个 32 字节)
	if pos+elemIDCount*32 > len(raw) {
		return nil, errors.New("MDL ElementId 区越界")
	}
	pos += elemIDCount * 32

	// 5. Lods[3] (每个 60 字节)
	const lodStructSize = 60
	if pos+3*lodStructSize > len(raw) {
		return nil, errors.New("MDL LOD 区越界")
	}
	for i := 0; i < 3; i++ {
		lb := raw[pos : pos+lodStructSize]
		pos += lodStructSize
		vOff := binary.LittleEndian.Uint32(lb[52:56])
		iOff := binary.LittleEndian.Uint32(lb[56:60])
		if i < int(m.LodCount) {
			if vOff >= dataOffset {
				vOff -= dataOffset
			}
			if iOff >= dataOffset {
				iOff -= dataOffset
			}
		}
		m.Lods[i] = MDLLod{
			MeshIndex:        binary.LittleEndian.Uint16(lb[0:2]),
			MeshCount:        binary.LittleEndian.Uint16(lb[2:4]),
			VertexBufferSize: binary.LittleEndian.Uint32(lb[44:48]),
			IndexBufferSize:  binary.LittleEndian.Uint32(lb[48:52]),
			VertexDataOffset: vOff,
			IndexDataOffset:  iOff,
		}
	}

	// 6. ExtraLods (如果 Flags2 & 0x10 != 0，3 * 40 = 120 字节)
	if (m.Flags2 & 0x10) != 0 {
		if pos+120 > len(raw) {
			return nil, errors.New("MDL ExtraLod 区越界")
		}
		pos += 120
	}

	// 7. Meshes (每个 36 字节)
	const meshStructSize = 36
	if pos+meshCount*meshStructSize > len(raw) {
		return nil, errors.New("MDL Mesh 区越界")
	}
	m.Meshes = make([]MDLMesh, meshCount)
	for i := 0; i < meshCount; i++ {
		mb := raw[pos : pos+meshStructSize]
		pos += meshStructSize
		m.Meshes[i] = MDLMesh{
			VertexCount:    binary.LittleEndian.Uint16(mb[0:2]),
			IndexCount:     binary.LittleEndian.Uint32(mb[4:8]),
			MaterialIndex:  binary.LittleEndian.Uint16(mb[8:10]),
			SubMeshIndex:   binary.LittleEndian.Uint16(mb[10:12]),
			SubMeshCount:   binary.LittleEndian.Uint16(mb[12:14]),
			BoneTableIndex: binary.LittleEndian.Uint16(mb[14:16]),
			StartIndex:     binary.LittleEndian.Uint32(mb[16:20]),
			VertexBufferOffset: [3]uint32{
				binary.LittleEndian.Uint32(mb[20:24]),
				binary.LittleEndian.Uint32(mb[24:28]),
				binary.LittleEndian.Uint32(mb[28:32]),
			},
			VertexBufferStride: [3]uint8{mb[32], mb[33], mb[34]},
			VertexStreamCount:  mb[35] & 3,
		}
	}

	// 8. Attributes 字符串偏移
	if pos+attrCount*4 > len(raw) {
		return nil, errors.New("MDL Attribute 区越界")
	}
	m.Attributes = make([]string, attrCount)
	for i := 0; i < attrCount; i++ {
		off := binary.LittleEndian.Uint32(raw[pos : pos+4])
		pos += 4
		m.Attributes[i] = strByOffset[off]
	}

	// 9. TerrainShadowMeshes (每个 20 字节)
	if pos+terrainShadowMeshCount*20 > len(raw) {
		return nil, errors.New("MDL TerrainShadowMesh 区越界")
	}
	pos += terrainShadowMeshCount * 20

	// 10. SubMeshes (每个 16 字节)
	if pos+subMeshCount*16 > len(raw) {
		return nil, errors.New("MDL SubMesh 区越界")
	}
	m.SubMeshes = make([]MDLSubMesh, subMeshCount)
	for i := 0; i < subMeshCount; i++ {
		sb := raw[pos : pos+16]
		pos += 16
		m.SubMeshes[i] = MDLSubMesh{
			IndexOffset:        binary.LittleEndian.Uint32(sb[0:4]),
			IndexCount:         binary.LittleEndian.Uint32(sb[4:8]),
			AttributeIndexMask: binary.LittleEndian.Uint32(sb[8:12]),
			BoneStartIndex:     binary.LittleEndian.Uint16(sb[12:14]),
			BoneCount:          binary.LittleEndian.Uint16(sb[14:16]),
		}
	}

	// 11. TerrainShadowSubMeshes (每个 12 字节)
	if pos+terrainShadowSubMeshCount*12 > len(raw) {
		return nil, errors.New("MDL TerrainShadowSubMesh 区越界")
	}
	pos += terrainShadowSubMeshCount * 12

	// 12. Materials 字符串偏移
	if pos+matCount*4 > len(raw) {
		return nil, errors.New("MDL Material 名表越界")
	}
	m.Materials = make([]string, matCount)
	for i := 0; i < matCount; i++ {
		off := binary.LittleEndian.Uint32(raw[pos : pos+4])
		pos += 4
		m.Materials[i] = strByOffset[off]
	}

	// 13. Bones 字符串偏移
	if pos+boneCount*4 > len(raw) {
		return nil, errors.New("MDL Bone 名表越界")
	}
	m.Bones = make([]string, boneCount)
	for i := 0; i < boneCount; i++ {
		off := binary.LittleEndian.Uint32(raw[pos : pos+4])
		pos += 4
		m.Bones[i] = strByOffset[off]
	}

	// 14. BoneTables (v5 与 v6 结构不同)
	m.BoneTables = make([]MDLBoneTable, boneTableCount)
	if m.Version == MDLVersionV6 {
		if pos+boneTableCount*4 > len(raw) {
			return nil, errors.New("MDL v6 BoneTable 头越界")
		}
		for i := 0; i < boneTableCount; i++ {
			startPos := pos
			relOff := int(binary.LittleEndian.Uint16(raw[pos : pos+2]))
			cnt := int(binary.LittleEndian.Uint16(raw[pos+2 : pos+4]))
			pos += 4
			arrStart := startPos + relOff*4
			if arrStart+cnt*2 <= len(raw) {
				indices := make([]uint16, cnt)
				for j := 0; j < cnt; j++ {
					indices[j] = binary.LittleEndian.Uint16(raw[arrStart+j*2 : arrStart+j*2+2])
				}
				m.BoneTables[i] = MDLBoneTable{BoneIndices: indices}
			}
		}
		pos += boneTableArrayCountTotal * 2
	} else {
		// v5: 每个 BoneTable 为 64*2 + 4 = 132 字节
		if pos+boneTableCount*132 > len(raw) {
			return nil, errors.New("MDL v5 BoneTable 区越界")
		}
		for i := 0; i < boneTableCount; i++ {
			cnt := int(binary.LittleEndian.Uint32(raw[pos+128 : pos+132]))
			if cnt > 64 {
				cnt = 64
			}
			indices := make([]uint16, cnt)
			for j := 0; j < cnt; j++ {
				indices[j] = binary.LittleEndian.Uint16(raw[pos+j*2 : pos+j*2+2])
			}
			m.BoneTables[i] = MDLBoneTable{BoneIndices: indices}
			pos += 132
		}
	}

	// 15. Shapes / ShapeMeshes / ShapeValues / SubMeshBoneMap / Padding / BoundingBoxes
	shapeBytes := shapeCount*16 + shapeMeshCount*12 + shapeValCount*4
	if pos+shapeBytes+4 <= int(dataOffset) {
		pos += shapeBytes
		submeshBoneMapSize := int(binary.LittleEndian.Uint32(raw[pos : pos+4]))
		pos += 4 + submeshBoneMapSize
		if pos < int(dataOffset) {
			pad := int(raw[pos])
			pos += 1 + pad
		}
		if pos+64 <= int(dataOffset) {
			m.BoundingBox = readMDLBoundingBox(raw[pos : pos+32])
			m.ModelBoundingBox = readMDLBoundingBox(raw[pos+32 : pos+64])
		}
	}

	m.RemainingData = raw[dataOffset:]
	return m, nil
}

func readMDLBoundingBox(b []byte) MDLBoundingBox {
	return MDLBoundingBox{
		Min: [3]float32{
			math.Float32frombits(binary.LittleEndian.Uint32(b[0:4])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[4:8])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[8:12])),
		},
		Max: [3]float32{
			math.Float32frombits(binary.LittleEndian.Uint32(b[16:20])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[20:24])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[24:28])),
		},
	}
}

// MDLVertex 表示解码后的统一标准 3D 顶点结构。
type MDLVertex struct {
	Position    [3]float32
	Normal      [3]float32
	Tangent     [4]float32 // VertexUsageTangent1（FF14 着色器中对应 BINORMAL0，w 为手性符号 +1/-1）
	Tangent2    [4]float32 // VertexUsageTangent2（发丝流向等第二切线方向，无数据时由 N×B 推算）
	UV0         [2]float32
	UV1         [2]float32
	Color       [4]float32
	BoneIndices [4]uint8
	BoneWeights [4]float32
}

// MDLDecodedMesh 表示解码后的单个网格（含顶点、索引、子网格、材质及骨骼名称）。
type MDLDecodedMesh struct {
	MeshIndex     int
	MaterialIndex int
	MaterialName  string
	Vertices      []MDLVertex
	Indices       []uint16
	SubMeshes     []MDLSubMesh
	BoneNames     []string
}

// ExtractLOD 解码指定 LOD（通常为 0）的全部网格几何体。
func (m *MDLFile) ExtractLOD(lodIdx int) ([]MDLDecodedMesh, error) {
	if m == nil || m.LodCount == 0 {
		return nil, errors.New("模型不包含任何 LOD 层级")
	}
	if lodIdx < 0 || lodIdx >= int(m.LodCount) || lodIdx >= 3 {
		lodIdx = 0
	}
	lod := m.Lods[lodIdx]
	vBase := int(m.VertexOffset[lodIdx])
	iBase := int(m.IndexOffset[lodIdx])
	if vBase == 0 && lod.VertexDataOffset > 0 {
		vBase = int(lod.VertexDataOffset)
	}
	if iBase == 0 && lod.IndexDataOffset > 0 {
		iBase = int(lod.IndexDataOffset)
	}

	out := make([]MDLDecodedMesh, 0, lod.MeshCount)
	startMesh := int(lod.MeshIndex)
	endMesh := min(startMesh+int(lod.MeshCount), len(m.Meshes))

	for mi := startMesh; mi < endMesh; mi++ {
		mesh := m.Meshes[mi]
		if mesh.VertexCount == 0 || mesh.IndexCount == 0 {
			continue
		}
		if mi >= len(m.VertexDeclarations) {
			continue
		}
		decls := m.VertexDeclarations[mi]
		verts := make([]MDLVertex, mesh.VertexCount)
		for vi := range verts {
			verts[vi].Color = [4]float32{1, 1, 1, 1}
			verts[vi].Tangent = [4]float32{1, 0, 0, 1}
			verts[vi].Tangent2 = [4]float32{0, 1, 0, 1}
		}

		hasNormal := false
		hasTangent := false
		hasTangent2 := false
		hasUV1 := false

		for _, el := range decls {
			stream := int(el.Stream)
			if stream >= 3 {
				continue
			}
			stride := int(mesh.VertexBufferStride[stream])
			if stride <= 0 {
				continue
			}
			streamBase := vBase + int(mesh.VertexBufferOffset[stream]) + int(el.Offset)
			elemSize := vertexTypeSize(el.Type)
			if elemSize <= 0 {
				continue
			}
			if streamBase < 0 || streamBase+(int(mesh.VertexCount)-1)*stride+elemSize > len(m.RemainingData) {
				continue
			}

			switch el.Usage {
			case VertexUsagePosition:
				if el.UsageIndex != 0 {
					continue
				}
				for vi := 0; vi < int(mesh.VertexCount); vi++ {
					v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
					verts[vi].Position = [3]float32{v[0], v[1], v[2]}
				}
			case VertexUsageNormal:
				if el.UsageIndex != 0 {
					continue
				}
				hasNormal = true
				for vi := 0; vi < int(mesh.VertexCount); vi++ {
					v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
					if el.Type == VertexTypeNByte4 || el.Type == VertexTypeUByte4 {
						v[0] = v[0]/127.5 - 1
						v[1] = v[1]/127.5 - 1
						v[2] = v[2]/127.5 - 1
					}
					verts[vi].Normal = normalize3([3]float32{v[0], v[1], v[2]})
				}
			case VertexUsageTangent1, VertexUsageTangent2:
				if el.UsageIndex != 0 {
					continue
				}
				if el.Usage == VertexUsageTangent1 {
					hasTangent = true
				} else {
					hasTangent2 = true
				}
				for vi := 0; vi < int(mesh.VertexCount); vi++ {
					v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
					if el.Type == VertexTypeNByte4 || el.Type == VertexTypeUByte4 {
						v[0] = v[0]/127.5 - 1
						v[1] = v[1]/127.5 - 1
						v[2] = v[2]/127.5 - 1
						v[3] = v[3]/127.5 - 1
					}
					t := normalize3([3]float32{v[0], v[1], v[2]})
					w := float32(1)
					if v[3] < 0 {
						w = -1
					}
					val := [4]float32{t[0], t[1], t[2], w}
					if el.Usage == VertexUsageTangent1 {
						verts[vi].Tangent = val
					} else {
						verts[vi].Tangent2 = val
					}
				}
			case VertexUsageUV:
				switch el.UsageIndex {
				case 0:
					for vi := 0; vi < int(mesh.VertexCount); vi++ {
						v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
						verts[vi].UV0 = [2]float32{v[0], v[1]}
						if !math.IsNaN(float64(v[2])) && !math.IsNaN(float64(v[3])) {
							verts[vi].UV1 = [2]float32{v[2], v[3]}
							hasUV1 = true
						}
					}
				case 1:
					hasUV1 = true
					for vi := 0; vi < int(mesh.VertexCount); vi++ {
						v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
						verts[vi].UV1 = [2]float32{v[0], v[1]}
					}
				}
			case VertexUsageColor:
				if el.UsageIndex != 0 {
					continue
				}
				for vi := 0; vi < int(mesh.VertexCount); vi++ {
					v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
					if el.Type == VertexTypeNByte4 || el.Type == VertexTypeUByte4 {
						v[0] /= 255
						v[1] /= 255
						v[2] /= 255
						v[3] /= 255
					}
					verts[vi].Color = v
				}
			case VertexUsageBlendIndices:
				if el.UsageIndex != 0 {
					continue
				}
				for vi := 0; vi < int(mesh.VertexCount); vi++ {
					v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
					verts[vi].BoneIndices = [4]uint8{uint8(v[0]), uint8(v[1]), uint8(v[2]), uint8(v[3])}
				}
			case VertexUsageBlendWeights:
				if el.UsageIndex != 0 {
					continue
				}
				for vi := 0; vi < int(mesh.VertexCount); vi++ {
					v := readVertexAttr(m.RemainingData[streamBase+vi*stride:], el.Type)
					if el.Type == VertexTypeNByte4 || el.Type == VertexTypeUByte4 {
						v[0] /= 255
						v[1] /= 255
						v[2] /= 255
						v[3] /= 255
					} else if el.Type == VertexTypeNShort4 || el.Type == VertexTypeUShort4 {
						v[0] /= 65535
						v[1] /= 65535
						v[2] /= 65535
						v[3] /= 65535
					}
					verts[vi].BoneWeights = v
				}
			}
		}

		// 读取索引缓冲区（uint16）
		idxByteStart := iBase + int(mesh.StartIndex)*2
		idxByteLen := int(mesh.IndexCount) * 2
		if idxByteStart < 0 || idxByteStart+idxByteLen > len(m.RemainingData) {
			continue
		}
		indices := make([]uint16, mesh.IndexCount)
		for ii := 0; ii < int(mesh.IndexCount); ii++ {
			off := idxByteStart + ii*2
			indices[ii] = binary.LittleEndian.Uint16(m.RemainingData[off : off+2])
		}

		if !hasUV1 {
			for vi := range verts {
				verts[vi].UV1 = verts[vi].UV0
			}
		}
		if !hasNormal {
			computeSmoothNormals(verts, indices)
		}
		if !hasTangent {
			computeTangents(verts, indices)
		}
		if !hasTangent2 {
			// 默认由 N × B * w 推算正交主切线方向作为 Tangent2 兜底
			for vi := range verts {
				n := verts[vi].Normal
				b := verts[vi].Tangent
				t := normalize3([3]float32{
					(n[1]*b[2] - n[2]*b[1]) * b[3],
					(n[2]*b[0] - n[0]*b[2]) * b[3],
					(n[0]*b[1] - n[1]*b[0]) * b[3],
				})
				verts[vi].Tangent2 = [4]float32{t[0], t[1], t[2], 1}
			}
		}

		// 子网格范围（将 IndexOffset 转为相对于本网格 Indices 起点）
		var subMeshes []MDLSubMesh
		if mesh.SubMeshCount > 0 && int(mesh.SubMeshIndex)+int(mesh.SubMeshCount) <= len(m.SubMeshes) {
			subMeshes = make([]MDLSubMesh, mesh.SubMeshCount)
			for si := 0; si < int(mesh.SubMeshCount); si++ {
				sm := m.SubMeshes[int(mesh.SubMeshIndex)+si]
				if sm.IndexOffset >= mesh.StartIndex {
					sm.IndexOffset -= mesh.StartIndex
				}
				subMeshes[si] = sm
			}
		} else {
			subMeshes = []MDLSubMesh{{IndexOffset: 0, IndexCount: mesh.IndexCount}}
		}

		matName := ""
		if int(mesh.MaterialIndex) < len(m.Materials) {
			matName = m.Materials[mesh.MaterialIndex]
		}

		var boneNames []string
		if int(mesh.BoneTableIndex) < len(m.BoneTables) {
			bt := m.BoneTables[mesh.BoneTableIndex]
			boneNames = make([]string, len(bt.BoneIndices))
			for bi, globalIdx := range bt.BoneIndices {
				if int(globalIdx) < len(m.Bones) {
					boneNames[bi] = m.Bones[globalIdx]
				}
			}
		}

		out = append(out, MDLDecodedMesh{
			MeshIndex:     mi,
			MaterialIndex: int(mesh.MaterialIndex),
			MaterialName:  matName,
			Vertices:      verts,
			Indices:       indices,
			SubMeshes:     subMeshes,
			BoneNames:     boneNames,
		})
	}
	return out, nil
}

func vertexTypeSize(t uint8) int {
	switch t {
	case VertexTypeSingle1, VertexTypeUByte4, VertexTypeShort2, VertexTypeNByte4, VertexTypeNShort2, VertexTypeHalf2, VertexTypeUShort2:
		return 4
	case VertexTypeSingle2, VertexTypeShort4, VertexTypeNShort4, VertexTypeHalf4, VertexTypeUShort4:
		return 8
	case VertexTypeSingle3:
		return 12
	case VertexTypeSingle4:
		return 16
	default:
		return 0
	}
}

func readVertexAttr(b []byte, t uint8) [4]float32 {
	nan := float32(math.NaN())
	switch t {
	case VertexTypeSingle1:
		return [4]float32{math.Float32frombits(binary.LittleEndian.Uint32(b[0:4])), nan, nan, nan}
	case VertexTypeSingle2:
		return [4]float32{
			math.Float32frombits(binary.LittleEndian.Uint32(b[0:4])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[4:8])),
			nan, nan,
		}
	case VertexTypeSingle3:
		return [4]float32{
			math.Float32frombits(binary.LittleEndian.Uint32(b[0:4])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[4:8])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[8:12])),
			nan,
		}
	case VertexTypeSingle4:
		return [4]float32{
			math.Float32frombits(binary.LittleEndian.Uint32(b[0:4])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[4:8])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[8:12])),
			math.Float32frombits(binary.LittleEndian.Uint32(b[12:16])),
		}
	case VertexTypeUByte4, VertexTypeNByte4:
		return [4]float32{float32(b[0]), float32(b[1]), float32(b[2]), float32(b[3])}
	case VertexTypeShort2:
		return [4]float32{float32(int16(binary.LittleEndian.Uint16(b[0:2]))), float32(int16(binary.LittleEndian.Uint16(b[2:4]))), nan, nan}
	case VertexTypeShort4:
		return [4]float32{
			float32(int16(binary.LittleEndian.Uint16(b[0:2]))),
			float32(int16(binary.LittleEndian.Uint16(b[2:4]))),
			float32(int16(binary.LittleEndian.Uint16(b[4:6]))),
			float32(int16(binary.LittleEndian.Uint16(b[6:8]))),
		}
	case VertexTypeNShort2, VertexTypeUShort2:
		return [4]float32{float32(binary.LittleEndian.Uint16(b[0:2])), float32(binary.LittleEndian.Uint16(b[2:4])), nan, nan}
	case VertexTypeNShort4, VertexTypeUShort4:
		return [4]float32{
			float32(binary.LittleEndian.Uint16(b[0:2])),
			float32(binary.LittleEndian.Uint16(b[2:4])),
			float32(binary.LittleEndian.Uint16(b[4:6])),
			float32(binary.LittleEndian.Uint16(b[6:8])),
		}
	case VertexTypeHalf2:
		return [4]float32{HalfToFloat32(binary.LittleEndian.Uint16(b[0:2])), HalfToFloat32(binary.LittleEndian.Uint16(b[2:4])), nan, nan}
	case VertexTypeHalf4:
		return [4]float32{
			HalfToFloat32(binary.LittleEndian.Uint16(b[0:2])),
			HalfToFloat32(binary.LittleEndian.Uint16(b[2:4])),
			HalfToFloat32(binary.LittleEndian.Uint16(b[4:6])),
			HalfToFloat32(binary.LittleEndian.Uint16(b[6:8])),
		}
	default:
		return [4]float32{}
	}
}

func normalize3(v [3]float32) [3]float32 {
	l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
	if l < 1e-6 {
		return [3]float32{0, 1, 0}
	}
	inv := 1 / l
	return [3]float32{v[0] * inv, v[1] * inv, v[2] * inv}
}

func computeSmoothNormals(verts []MDLVertex, indices []uint16) {
	for i := 0; i+2 < len(indices); i += 3 {
		i0, i1, i2 := int(indices[i]), int(indices[i+1]), int(indices[i+2])
		if i0 >= len(verts) || i1 >= len(verts) || i2 >= len(verts) {
			continue
		}
		p0, p1, p2 := verts[i0].Position, verts[i1].Position, verts[i2].Position
		e1 := [3]float32{p1[0] - p0[0], p1[1] - p0[1], p1[2] - p0[2]}
		e2 := [3]float32{p2[0] - p0[0], p2[1] - p0[1], p2[2] - p0[2]}
		n := [3]float32{
			e1[1]*e2[2] - e1[2]*e2[1],
			e1[2]*e2[0] - e1[0]*e2[2],
			e1[0]*e2[1] - e1[1]*e2[0],
		}
		for _, idx := range [3]int{i0, i1, i2} {
			verts[idx].Normal[0] += n[0]
			verts[idx].Normal[1] += n[1]
			verts[idx].Normal[2] += n[2]
		}
	}
	for i := range verts {
		verts[i].Normal = normalize3(verts[i].Normal)
	}
}

func computeTangents(verts []MDLVertex, indices []uint16) {
	tan1 := make([][3]float32, len(verts))
	tan2 := make([][3]float32, len(verts))
	for i := 0; i+2 < len(indices); i += 3 {
		i0, i1, i2 := int(indices[i]), int(indices[i+1]), int(indices[i+2])
		if i0 >= len(verts) || i1 >= len(verts) || i2 >= len(verts) {
			continue
		}
		p0, p1, p2 := verts[i0].Position, verts[i1].Position, verts[i2].Position
		w0, w1, w2 := verts[i0].UV0, verts[i1].UV0, verts[i2].UV0

		x1, x2 := p1[0]-p0[0], p2[0]-p0[0]
		y1, y2 := p1[1]-p0[1], p2[1]-p0[1]
		z1, z2 := p1[2]-p0[2], p2[2]-p0[2]
		s1, s2 := w1[0]-w0[0], w2[0]-w0[0]
		t1, t2 := w1[1]-w0[1], w2[1]-w0[1]

		det := s1*t2 - s2*t1
		if math.Abs(float64(det)) < 1e-8 {
			continue
		}
		r := 1.0 / det
		sdir := [3]float32{(t2*x1 - t1*x2) * r, (t2*y1 - t1*y2) * r, (t2*z1 - t1*z2) * r}
		tdir := [3]float32{(s1*x2 - s2*x1) * r, (s1*y2 - s2*y1) * r, (s1*z2 - s2*z1) * r}
		for _, idx := range [3]int{i0, i1, i2} {
			tan1[idx][0] += sdir[0]
			tan1[idx][1] += sdir[1]
			tan1[idx][2] += sdir[2]
			tan2[idx][0] += tdir[0]
			tan2[idx][1] += tdir[1]
			tan2[idx][2] += tdir[2]
		}
	}
	for i := range verts {
		n := verts[i].Normal
		b := tan2[i]
		dotNB := n[0]*b[0] + n[1]*b[1] + n[2]*b[2]
		orthoB := normalize3([3]float32{b[0] - n[0]*dotNB, b[1] - n[1]*dotNB, b[2] - n[2]*dotNB})
		cross := [3]float32{
			n[1]*orthoB[2] - n[2]*orthoB[1],
			n[2]*orthoB[0] - n[0]*orthoB[2],
			n[0]*orthoB[1] - n[1]*orthoB[0],
		}
		// 对齐 FFXIV VertexUsageTangent1 (BINORMAL0)：令 cross(N, B) * w 与主切线 tan1(+U) 同向
		w := float32(1)
		if cross[0]*tan1[i][0]+cross[1]*tan1[i][1]+cross[2]*tan1[i][2] < 0 {
			w = -1
		}
		verts[i].Tangent = [4]float32{orthoB[0], orthoB[1], orthoB[2], w}
	}
}
