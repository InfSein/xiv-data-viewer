package sqpack

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// IMCVariant 表示 .imc 中单个部位的单个变体条目（6 字节）。
type IMCVariant struct {
	MaterialID          uint8
	DecalID             uint8
	AttributeMask       uint16 // 低 10 位，用于控制模型子网格 atr_* 的显示/隐藏
	SoundID             uint8
	VfxID               uint8
	MaterialAnimationID uint8
}

// IMCPart 表示 .imc 中的单个部件（如头/身/手/腿/脚各占一个 Part）。
type IMCPart struct {
	Default  IMCVariant
	Variants []IMCVariant
}

// IMCFile 保存解析后的 FF14 .imc 变体映射文件。
type IMCFile struct {
	Count    uint16
	PartMask uint16
	Parts    []IMCPart
}

// ParseIMC 解析 FF14 .imc 原始二进制字节。
func ParseIMC(raw []byte) (*IMCFile, error) {
	if len(raw) < 4 {
		return nil, errors.New("IMC 文件过短")
	}
	count := binary.LittleEndian.Uint16(raw[0:2])
	partMask := binary.LittleEndian.Uint16(raw[2:4])

	partCount := 0
	for i := 0; i < 8; i++ {
		if (partMask & (1 << uint(i))) != 0 {
			partCount++
		}
	}
	if partCount == 0 {
		partCount = 1
	}

	readEntry := func(off int) (IMCVariant, error) {
		if off+6 > len(raw) {
			return IMCVariant{}, fmt.Errorf("IMC 条目偏移越界: %d/%d", off, len(raw))
		}
		attrSound := binary.LittleEndian.Uint16(raw[off+2 : off+4])
		return IMCVariant{
			MaterialID:          raw[off],
			DecalID:             raw[off+1],
			AttributeMask:       attrSound & 0x3FF,
			SoundID:             uint8(attrSound >> 10),
			VfxID:               raw[off+4],
			MaterialAnimationID: raw[off+5] & 0x0F,
		}, nil
	}

	parts := make([]IMCPart, partCount)
	pos := 4
	for p := 0; p < partCount; p++ {
		v, err := readEntry(pos)
		if err != nil {
			return nil, err
		}
		parts[p].Default = v
		parts[p].Variants = make([]IMCVariant, 0, count)
		pos += 6
	}
	for i := 0; i < int(count); i++ {
		for p := 0; p < partCount; p++ {
			if pos+6 > len(raw) {
				break
			}
			v, err := readEntry(pos)
			if err != nil {
				break
			}
			parts[p].Variants = append(parts[p].Variants, v)
			pos += 6
		}
	}
	return &IMCFile{
		Count:    count,
		PartMask: partMask,
		Parts:    parts,
	}, nil
}

// GetVariant 按部件序号与 1-based 变体编号查询对应变体（未命中或为 0 时回退默认变体）。
func (f *IMCFile) GetVariant(partIdx int, variantID int) IMCVariant {
	if f == nil || len(f.Parts) == 0 {
		return IMCVariant{MaterialID: 1}
	}
	if partIdx < 0 || partIdx >= len(f.Parts) {
		partIdx = 0
	}
	part := f.Parts[partIdx]
	if variantID > 0 && variantID-1 < len(part.Variants) {
		v := part.Variants[variantID-1]
		if v.MaterialID == 0 {
			v.MaterialID = part.Default.MaterialID
		}
		return v
	}
	return part.Default
}
