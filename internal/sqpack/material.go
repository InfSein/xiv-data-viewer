package sqpack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// FF14 材质采样器 ID（CRC32，参照 Lumina / Penumbra ShpkFile）。
const (
	SamplerIDDiffuse      uint32 = 0x115306BE
	SamplerIDNormal       uint32 = 0x0C5EC1F1
	SamplerIDMask         uint32 = 0x8A4E82B6
	SamplerIDSpecular     uint32 = 0x2B99E025
	SamplerIDIndex        uint32 = 0x565F8FD8
	SamplerIDTable        uint32 = 0x2005679F
	SamplerIDColorMap0    uint32 = 0x1E6FEF9C
	SamplerIDColorMap1    uint32 = 0x6968DF0A
	SamplerIDNormalMap0   uint32 = 0xAAB4D9E9
	SamplerIDNormalMap1   uint32 = 0xDDB3E97F
	SamplerIDSpecularMap0 uint32 = 0x1BBC2F12
	SamplerIDSpecularMap1 uint32 = 0x6CBB1F84
	SamplerIDReflection   uint32 = 0x87F6474D
	SamplerIDCatchlight   uint32 = 0xFEA0F3D2
	SamplerIDEnvMap       uint32 = 0xF8D7957A
	SamplerIDDecal        uint32 = 0x295A1584
)

// 常用材质常量 CRC32 标识（ShaderCRC32：FF14 材质参数/采样器名使用的无偏置 IEEE CRC32）。
var (
	constIDDiffuseColor        = ShaderCRC32([]byte("g_DiffuseColor"))
	constIDSpecularColor       = ShaderCRC32([]byte("g_SpecularColor"))
	constIDEmissiveColor       = ShaderCRC32([]byte("g_EmissiveColor"))
	constIDAlphaThreshold      = ShaderCRC32([]byte("g_AlphaThreshold"))
	constIDTransparency        = ShaderCRC32([]byte("g_Transparency"))
	constIDSpecularPower       = ShaderCRC32([]byte("g_SpecularPower"))
	constIDSpecularMask        = ShaderCRC32([]byte("g_SpecularMask"))
	constIDNormalScale         = ShaderCRC32([]byte("g_NormalScale"))
	constIDLipRoughnessScale   = ShaderCRC32([]byte("g_LipRoughnessScale"))
	constIDWhiteEyeColor       = ShaderCRC32([]byte("g_WhiteEyeColor"))
	constIDShaderID            = ShaderCRC32([]byte("g_ShaderID"))
	constIDSheenRate           = ShaderCRC32([]byte("g_SheenRate"))
	constIDSheenTintRate       = ShaderCRC32([]byte("g_SheenTintRate"))
	constIDSheenAperture       = ShaderCRC32([]byte("g_SheenAperture"))
	constIDIrisThickness       = ShaderCRC32([]byte("g_IrisThickness"))
	constIDIrisOptionColorRate = ShaderCRC32([]byte("g_IrisOptionColorRate"))
	constIDAlphaOffset         = ShaderCRC32([]byte("g_AlphaOffset"))
	constIDTextureMipBias      = ShaderCRC32([]byte("g_TextureMipBias"))
)

// ColorTableRow 表示归一化后的单行 PBR ColorSet 参数（兼容 Dawntrail 7.0 32 行与 Legacy 16 行）。
type ColorTableRow struct {
	DiffuseColor  [3]float32
	SpecularColor [3]float32
	EmissiveColor [3]float32
	Roughness     float32
	Metalness     float32
	SheenRate     float32
	SheenTint     float32
	SheenAperture float32
	SpecularMask  float32
	Shininess     float32
	Exposure      float32
}

// ColorDyeTableRow 描述 ColorSet 单行的染色模板、通道（0=主染, 1=副染）及可染色属性掩码。
type ColorDyeTableRow struct {
	Template      uint16
	Channel       uint8
	DiffuseColor  bool
	SpecularColor bool
	EmissiveColor bool
	Exposure      bool
	Metalness     bool
	Roughness     bool
	SheenRate     bool
	SheenTintRate bool
	SheenAperture bool
}

// MTRLTexture 描述 .mtrl 中引用的单张贴图路径及其标志。
type MTRLTexture struct {
	Path  string
	Flags uint16
}

// MTRLSampler 描述采样器 ID 与贴图索引的绑定。
type MTRLSampler struct {
	SamplerID    uint32
	Flags        uint32
	TextureIndex uint8
}

// MTRLConstant 描述材质常量名哈希与值区间。
type MTRLConstant struct {
	ID         uint32
	ByteOffset uint16
	ByteSize   uint16
}

// MTRLFile 保存完整解析后的 FF14 .mtrl 材质文件。
type MTRLFile struct {
	Version            uint32
	ShaderPackageName  string
	ShaderFlags        uint32
	HideBackfaces      bool
	EnableTransparency bool
	IsDawntrail        bool
	IsLegacyShader     bool // characterlegacy.shpk 等旧着色器（即便位于 7.0 32 行容器中仍使用 Shininess/SpecularMask）
	MaskIsSpecular     bool // MaskPath 实为旧版 _s 镜面强度贴图
	HasColorTable      bool
	ColorTableRows     int // 16 或 32
	ColorTable         [32]ColorTableRow
	HasDyeTable        bool
	DyeTable           [32]ColorDyeTableRow
	Textures           []MTRLTexture
	ShaderKeys         map[uint32]uint32
	Samplers           []MTRLSampler
	Constants          []MTRLConstant
	ShaderValues       []byte

	// 解析后的常用贴图路径（空字符串表示未绑定）
	DiffusePath  string
	NormalPath   string
	MaskPath     string
	IndexPath    string
	SpecularPath string

	// 解析后的常量参数
	DiffuseFactor       [3]float32
	SpecularFactor      [3]float32
	EmissiveFactor      [3]float32
	WhiteEyeColor       [3]float32
	AlphaThreshold      float32
	HasAlphaThreshold   bool
	Transparency        float32
	NormalScale         float32
	LipRoughnessScale   float32
	ShaderID            uint32
	SheenRate           float32
	SheenTintRate       float32
	SheenAperture       float32
	IrisThickness       float32
	IrisOptionColorRate float32
	AlphaOffset         float32
	TextureMipBias      float32
}

// Clone 深拷贝材质（供实时应用染料修改 ColorTable 而不污染缓存）。
func (m *MTRLFile) Clone() *MTRLFile {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

// ParseMTRL 解析 FF14 .mtrl 二进制文件（兼容旧版 16 行与 Dawntrail 7.0 32 行 ColorTable）。
func ParseMTRL(raw []byte) (*MTRLFile, error) {
	if len(raw) < 16 {
		return nil, fmt.Errorf("MTRL 文件长度不足: %d 字节", len(raw))
	}

	version := binary.LittleEndian.Uint32(raw[0:4])
	// raw[4:6]: fileSize
	dataSetSize := int(binary.LittleEndian.Uint16(raw[6:8]))
	stringTableSize := int(binary.LittleEndian.Uint16(raw[8:10]))
	shaderPkgNameOff := int(binary.LittleEndian.Uint16(raw[10:12]))
	texCount := int(raw[12])
	uvSetCount := int(raw[13])
	colorSetCount := int(raw[14])
	additionalDataSize := int(raw[15])

	pos := 16
	if pos+texCount*4+uvSetCount*4+colorSetCount*4 > len(raw) {
		return nil, errors.New("MTRL 头部索引表越界")
	}

	texOffsets := make([]uint16, texCount)
	texFlags := make([]uint16, texCount)
	for i := 0; i < texCount; i++ {
		texOffsets[i] = binary.LittleEndian.Uint16(raw[pos : pos+2])
		texFlags[i] = binary.LittleEndian.Uint16(raw[pos+2 : pos+4])
		pos += 4
	}
	pos += uvSetCount*4 + colorSetCount*4

	if pos+stringTableSize > len(raw) {
		return nil, errors.New("MTRL 字符串表越界")
	}
	strTable := raw[pos : pos+stringTableSize]
	pos += stringTableSize

	readCStr := func(off int) string {
		if off < 0 || off >= len(strTable) {
			return ""
		}
		nul := bytes.IndexByte(strTable[off:], 0)
		if nul < 0 {
			return string(strTable[off:])
		}
		return string(strTable[off : off+nul])
	}

	m := &MTRLFile{
		Version:           version,
		ShaderPackageName: strings.ToLower(readCStr(shaderPkgNameOff)),
		Textures:          make([]MTRLTexture, texCount),
		ShaderKeys:        make(map[uint32]uint32, 4),
		DiffuseFactor:     [3]float32{1, 1, 1},
		SpecularFactor:    [3]float32{1, 1, 1},
		WhiteEyeColor:     [3]float32{0.8, 0.77, 0.764},
		AlphaThreshold:    0.5,
		Transparency:      1.0,
		NormalScale:       1.0,
		LipRoughnessScale: 0.7,
		SheenAperture:     1.0,
		IrisThickness:     0.5,
	}
	m.IsLegacyShader = strings.Contains(m.ShaderPackageName, "legacy")
	for i := 0; i < texCount; i++ {
		m.Textures[i] = MTRLTexture{
			Path:  strings.ToLower(readCStr(int(texOffsets[i]))),
			Flags: texFlags[i],
		}
	}

	if pos+additionalDataSize > len(raw) {
		return nil, errors.New("MTRL AdditionalData 越界")
	}
	addData := raw[pos : pos+additionalDataSize]
	pos += additionalDataSize

	var tableFlags uint32
	for i := 0; i < len(addData) && i < 4; i++ {
		tableFlags |= uint32(addData[i]) << uint(8*i)
	}
	hasTable := (tableFlags & 0x4) != 0
	hasDye := (tableFlags & 0x8) != 0
	dimLogs := uint8(tableFlags >> 4)
	widthLog := (tableFlags >> 4) & 0xF
	heightLog := (tableFlags >> 8) & 0xF
	m.IsDawntrail = !hasTable || (widthLog != 0 && heightLog != 0)

	if pos+dataSetSize > len(raw) {
		return nil, errors.New("MTRL DataSet 越界")
	}
	dataSet := raw[pos : pos+dataSetSize]
	pos += dataSetSize

	if dataSetSize > 0 {
		parseMTRLColorTable(m, dataSet, hasTable, hasDye, dimLogs)
	}

	// MaterialHeader (12 字节)
	if pos+12 > len(raw) {
		return m, nil
	}
	shaderValSize := int(binary.LittleEndian.Uint16(raw[pos : pos+2]))
	shaderKeyCount := int(binary.LittleEndian.Uint16(raw[pos+2 : pos+4]))
	constCount := int(binary.LittleEndian.Uint16(raw[pos+4 : pos+6]))
	samplerCount := int(binary.LittleEndian.Uint16(raw[pos+6 : pos+8]))
	m.ShaderFlags = binary.LittleEndian.Uint32(raw[pos+8 : pos+12])
	m.HideBackfaces = (m.ShaderFlags & 0x1) != 0
	m.EnableTransparency = (m.ShaderFlags & 0x10) != 0
	pos += 12

	// 解析 ShaderKeys (每个 8 字节：keyID uint32 + value uint32)
	if pos+shaderKeyCount*8 > len(raw) {
		return m, nil
	}
	for i := 0; i < shaderKeyCount; i++ {
		keyID := binary.LittleEndian.Uint32(raw[pos : pos+4])
		keyVal := binary.LittleEndian.Uint32(raw[pos+4 : pos+8])
		m.ShaderKeys[keyID] = keyVal
		pos += 8
	}

	// Constants (每个 8 字节)
	if pos+constCount*8 <= len(raw) {
		m.Constants = make([]MTRLConstant, constCount)
		for i := 0; i < constCount; i++ {
			m.Constants[i] = MTRLConstant{
				ID:         binary.LittleEndian.Uint32(raw[pos : pos+4]),
				ByteOffset: binary.LittleEndian.Uint16(raw[pos+4 : pos+6]),
				ByteSize:   binary.LittleEndian.Uint16(raw[pos+6 : pos+8]),
			}
			pos += 8
		}
	}

	// Samplers (每个 12 字节)
	if pos+samplerCount*12 <= len(raw) {
		m.Samplers = make([]MTRLSampler, samplerCount)
		for i := 0; i < samplerCount; i++ {
			m.Samplers[i] = MTRLSampler{
				SamplerID:    binary.LittleEndian.Uint32(raw[pos : pos+4]),
				Flags:        binary.LittleEndian.Uint32(raw[pos+4 : pos+8]),
				TextureIndex: raw[pos+8],
			}
			pos += 12
		}
	}

	if pos+shaderValSize <= len(raw) {
		m.ShaderValues = append([]byte(nil), raw[pos:pos+shaderValSize]...)
	}

	m.resolveSamplersAndConstants()
	return m, nil
}

func parseMTRLColorTable(m *MTRLFile, ds []byte, hasTable, hasDye bool, dimLogs uint8) {
	// Dawntrail 7.0: 32 行 × 32 half = 2048 字节 ColorTable (+ 128 字节 DyeTable)
	if dimLogs == 0x53 && len(ds) >= 2048 {
		m.HasColorTable = true
		m.ColorTableRows = 32
		m.IsDawntrail = true
		for r := 0; r < 32; r++ {
			rowOff := r * 64
			var h [32]float32
			for k := 0; k < 32; k++ {
				h[k] = HalfToFloat32(binary.LittleEndian.Uint16(ds[rowOff+k*2 : rowOff+k*2+2]))
			}
			if m.IsLegacyShader {
				// 7.0 容器中的 characterlegacy.shpk：采用 Specular-Glossiness 管线，
				// h[3]=Shininess, h[7]=SpecularMask, h[16] 常为 0；保持 Metalness=0 由高光色与 _s 图驱动反射，避免骨角/羽毛/布料泛白金属化
				shininess := h[3]
				specStr := clamp01(h[7])
				rough := roughnessFromShininess(shininess)
				if shininess <= 0.01 {
					rough = 0.72
					if specStr <= 0.01 {
						specStr = 0.30
					}
				}
				m.ColorTable[r] = ColorTableRow{
					DiffuseColor:  [3]float32{h[0], h[1], h[2]},
					SpecularColor: [3]float32{h[4], h[5], h[6]},
					EmissiveColor: [3]float32{h[8], h[9], h[10]},
					Shininess:     shininess,
					SpecularMask:  specStr,
					Roughness:     rough,
					Metalness:     0.0,
					Exposure:      1.0,
				}
			} else {
				rough := clamp01(h[16])
				// 兜底：部分未标注 legacy 的旧表迁移行若 h[16]==0 且 h[3]>0.5，按 Shininess 换算
				if rough <= 0.001 && h[3] > 0.5 {
					rough = roughnessFromShininess(h[3])
				} else if rough <= 0.001 && h[18] <= 0.05 {
					rough = 0.58
				}
				m.ColorTable[r] = ColorTableRow{
					DiffuseColor:  [3]float32{h[0], h[1], h[2]},
					SpecularColor: [3]float32{h[4], h[5], h[6]},
					EmissiveColor: [3]float32{h[8], h[9], h[10]},
					Exposure:      h[11],
					SheenRate:     clamp01(h[12]),
					SheenTint:     clamp01(h[13]),
					SheenAperture: h[14],
					Roughness:     rough,
					Metalness:     clamp01(h[18]),
					SpecularMask:  1.0,
				}
			}
		}
		if hasDye && len(ds) >= 2048+128 {
			m.HasDyeTable = true
			for r := 0; r < 32; r++ {
				v := binary.LittleEndian.Uint32(ds[2048+r*4 : 2048+r*4+4])
				m.DyeTable[r] = ColorDyeTableRow{
					Template:      uint16((v >> 16) & 0x7FF),
					Channel:       uint8((v >> 27) & 0x3),
					DiffuseColor:  (v & 0x0001) != 0,
					SpecularColor: (v & 0x0002) != 0,
					EmissiveColor: (v & 0x0004) != 0,
					Exposure:      (v & 0x0008) != 0,
					Metalness:     (v & 0x0010) != 0,
					Roughness:     (v & 0x0020) != 0,
					SheenRate:     (v & 0x0040) != 0,
					SheenTintRate: (v & 0x0080) != 0,
					SheenAperture: (v & 0x0100) != 0,
				}
			}
		}
		return
	}

	// Legacy (旧版 16 行 × 16 half = 512 字节 ColorTable + 32 字节 DyeTable)
	if (hasTable || len(ds) >= 512) && len(ds) >= 512 {
		m.HasColorTable = true
		m.ColorTableRows = 16
		m.IsDawntrail = false
		for r := 0; r < 16; r++ {
			rowOff := r * 32
			var h [16]float32
			for k := 0; k < 16; k++ {
				h[k] = HalfToFloat32(binary.LittleEndian.Uint16(ds[rowOff+k*2 : rowOff+k*2+2]))
			}
			specStr := clamp01(h[3])
			gloss := h[7]
			rough := roughnessFromShininess(gloss)
			if gloss <= 0.01 {
				rough = 0.72
			}
			m.ColorTable[r] = ColorTableRow{
				DiffuseColor:  [3]float32{h[0], h[1], h[2]},
				SpecularMask:  specStr,
				SpecularColor: [3]float32{h[4], h[5], h[6]},
				Shininess:     gloss,
				EmissiveColor: [3]float32{h[8], h[9], h[10]},
				Roughness:     rough,
				Metalness:     0.0,
				Exposure:      1.0,
			}
		}
		if len(ds) >= 512+32 {
			m.HasDyeTable = true
			for r := 0; r < 16; r++ {
				v := binary.LittleEndian.Uint16(ds[512+r*2 : 512+r*2+2])
				m.DyeTable[r] = ColorDyeTableRow{
					Template:      v >> 5,
					Channel:       0,
					DiffuseColor:  (v & 0x01) != 0,
					SpecularColor: (v & 0x02) != 0,
					EmissiveColor: (v & 0x04) != 0,
					Exposure:      (v & 0x08) != 0,
					Metalness:     (v & 0x10) != 0,
				}
			}
		}
	}
}

func roughnessFromShininess(shininess float32) float32 {
	if shininess <= 0.1 {
		return 0.85
	}
	mip := -0.75*float32(math.Log2(float64(shininess))) + 6.25
	inner := 1.0 - mip/6.0
	if inner < 0 {
		inner = 0
	}
	return clamp01(1.0 - float32(math.Sqrt(float64(inner))))
}

func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (m *MTRLFile) resolveSamplersAndConstants() {
	for _, s := range m.Samplers {
		if int(s.TextureIndex) >= len(m.Textures) {
			continue
		}
		p := m.Textures[s.TextureIndex].Path
		if p == "" || p == "dummy.tex" {
			continue
		}
		switch s.SamplerID {
		case SamplerIDDiffuse, SamplerIDColorMap0:
			if m.DiffusePath == "" {
				m.DiffusePath = p
			}
		case SamplerIDNormal, SamplerIDNormalMap0:
			if m.NormalPath == "" {
				m.NormalPath = p
			}
		case SamplerIDMask:
			if m.MaskPath == "" {
				m.MaskPath = p
			}
		case SamplerIDIndex:
			if m.IndexPath == "" {
				m.IndexPath = p
			}
		case SamplerIDSpecular, SamplerIDSpecularMap0:
			if m.SpecularPath == "" {
				m.SpecularPath = p
			}
		}
	}

	// 按常见 FF14 贴图后缀兜底补全未命中的槽位（兼容家具/怪物/皮肤/头发等特化着色器）
	for _, tx := range m.Textures {
		p := tx.Path
		if p == "" || strings.HasSuffix(p, "dummy.tex") {
			continue
		}
		base := strings.TrimSuffix(p, ".tex")
		switch {
		case m.NormalPath == "" && (strings.HasSuffix(base, "_n") || strings.HasSuffix(base, "_norm") || strings.Contains(base, "_n_")):
			m.NormalPath = p
		case m.IndexPath == "" && (strings.HasSuffix(base, "_id") || strings.HasSuffix(base, "_id_")):
			m.IndexPath = p
		case m.MaskPath == "" && (strings.HasSuffix(base, "_m") || strings.HasSuffix(base, "_mask")):
			m.MaskPath = p
		case m.MaskPath == "" && strings.HasSuffix(base, "_s"):
			m.MaskPath = p
			m.MaskIsSpecular = true
		case m.DiffusePath == "" && (strings.HasSuffix(base, "_d") || strings.HasSuffix(base, "_base") || strings.HasSuffix(base, "_dif")):
			m.DiffusePath = p
		}
	}

	// 若未绑定 PBR _m 贴图但绑定了旧版 Specular 采样器 (_s)，作为独立镜面强度图送入着色器，不误当 AO
	if m.MaskPath == "" && m.SpecularPath != "" {
		m.MaskPath = m.SpecularPath
		m.MaskIsSpecular = true
	}

	// 若依然没有漫反射且材质无 ColorTable，取第一张非 dummy/非 normal 贴图作兜底
	if m.DiffusePath == "" && !m.HasColorTable {
		for _, tx := range m.Textures {
			p := tx.Path
			if p != "" && p != m.NormalPath && p != m.MaskPath && p != m.IndexPath && !strings.HasSuffix(p, "dummy.tex") {
				m.DiffusePath = p
				break
			}
		}
	}

	// 解析常用材质常量
	readFloat := func(off int) (float32, bool) {
		if off < 0 || off+4 > len(m.ShaderValues) {
			return 0, false
		}
		return math.Float32frombits(binary.LittleEndian.Uint32(m.ShaderValues[off : off+4])), true
	}
	for _, c := range m.Constants {
		off := int(c.ByteOffset)
		switch c.ID {
		case constIDDiffuseColor:
			if c.ByteSize >= 12 {
				r, ok1 := readFloat(off)
				g, ok2 := readFloat(off + 4)
				b, ok3 := readFloat(off + 8)
				if ok1 && ok2 && ok3 {
					m.DiffuseFactor = [3]float32{r, g, b}
				}
			}
		case constIDSpecularColor:
			if c.ByteSize >= 12 {
				r, ok1 := readFloat(off)
				g, ok2 := readFloat(off + 4)
				b, ok3 := readFloat(off + 8)
				if ok1 && ok2 && ok3 {
					m.SpecularFactor = [3]float32{r, g, b}
				}
			}
		case constIDEmissiveColor:
			if c.ByteSize >= 12 {
				r, ok1 := readFloat(off)
				g, ok2 := readFloat(off + 4)
				b, ok3 := readFloat(off + 8)
				if ok1 && ok2 && ok3 {
					m.EmissiveFactor = [3]float32{r, g, b}
				}
			}
		case constIDAlphaThreshold:
			if v, ok := readFloat(off); ok && v >= 0 && v <= 1 {
				m.AlphaThreshold = v
				m.HasAlphaThreshold = true
			}
		case constIDTransparency:
			if v, ok := readFloat(off); ok && v >= 0 && v <= 1 {
				m.Transparency = v
			}
		case constIDNormalScale:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.NormalScale = v
			}
		case constIDLipRoughnessScale:
			if v, ok := readFloat(off); ok && v >= 0 && v <= 2 {
				m.LipRoughnessScale = v
			}
		case constIDWhiteEyeColor:
			if c.ByteSize >= 12 {
				r, ok1 := readFloat(off)
				g, ok2 := readFloat(off + 4)
				b, ok3 := readFloat(off + 8)
				if ok1 && ok2 && ok3 {
					m.WhiteEyeColor = [3]float32{r, g, b}
				}
			}
		case constIDShaderID:
			if off+4 <= len(m.ShaderValues) {
				u := binary.LittleEndian.Uint32(m.ShaderValues[off : off+4])
				if u < 256 {
					m.ShaderID = u
				} else {
					f := math.Float32frombits(u)
					if !math.IsNaN(float64(f)) && f >= 0 && f < 256 {
						m.ShaderID = uint32(math.Round(float64(f)))
					}
				}
			}
		case constIDSheenRate:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.SheenRate = v
			}
		case constIDSheenTintRate:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.SheenTintRate = v
			}
		case constIDSheenAperture:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) && v > 0 {
				m.SheenAperture = v
			}
		case constIDIrisThickness:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.IrisThickness = v
			}
		case constIDIrisOptionColorRate:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.IrisOptionColorRate = v
			}
		case constIDAlphaOffset:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.AlphaOffset = v
			}
		case constIDTextureMipBias:
			if v, ok := readFloat(off); ok && !math.IsNaN(float64(v)) {
				m.TextureMipBias = v
			}
		}
	}
}

// ---------- STM 染色模板解析（支持 Dawntrail 7.0 GUD 与 Legacy 格式） ----------

const (
	STMPathGUD    = "chara/base_material/stainingtemplate_gud.stm"
	STMPathLegacy = "chara/base_material/stainingtemplate.stm"
	stmNumStains  = 254
)

// STMDyePack 表示从染色模板查出的单条染料完整材质参数包。
type STMDyePack struct {
	IsGUD         bool
	DiffuseColor  [3]float32
	SpecularColor [3]float32
	EmissiveColor [3]float32
	Exposure      float32
	Metalness     float32
	Roughness     float32
	SheenRate     float32
	SheenTint     float32
	SheenAperture float32
	Shininess     float32
	SpecularMask  float32
}

type stmTemplateEntry struct {
	isGUD   bool
	colors  [3][stmNumStains][3]float32
	scalars [][]float32 // 每个 scalar 长度为 stmNumStains
}

// STMFile 保存完整解析后的 FF14 染色模板表。
type STMFile struct {
	IsGUD   bool
	Entries map[uint32]*stmTemplateEntry
}

// Lookup 查询指定染色模板与 Stain ID（1..254）对应的染料参数包。
func (s *STMFile) Lookup(templateID uint16, stainID uint16) (STMDyePack, bool) {
	if s == nil || stainID == 0 || stainID > stmNumStains {
		return STMDyePack{}, false
	}
	entry, ok := s.Entries[uint32(templateID)]
	if !ok {
		return STMDyePack{}, false
	}
	idx := int(stainID - 1)
	pack := STMDyePack{
		IsGUD:         entry.isGUD,
		DiffuseColor:  entry.colors[0][idx],
		SpecularColor: entry.colors[1][idx],
		EmissiveColor: entry.colors[2][idx],
	}
	if entry.isGUD && len(entry.scalars) >= 6 {
		pack.Exposure = entry.scalars[0][idx]
		pack.Metalness = entry.scalars[1][idx]
		pack.Roughness = entry.scalars[2][idx]
		pack.SheenRate = entry.scalars[3][idx]
		pack.SheenTint = entry.scalars[4][idx]
		pack.SheenAperture = entry.scalars[5][idx]
	} else if !entry.isGUD && len(entry.scalars) >= 2 {
		pack.Shininess = entry.scalars[0][idx]
		pack.SpecularMask = entry.scalars[1][idx]
	}
	return pack, true
}

// ParseSTM 解析 FF14 .stm 染色模板文件（自动识别 Legacy v1.1 与 Dawntrail GUD v2.0/v2.1）。
func ParseSTM(raw []byte) (*STMFile, error) {
	if len(raw) < 8 {
		return nil, errors.New("STM 文件过短")
	}
	magic := binary.LittleEndian.Uint16(raw[0:2])
	if magic != 0x534D {
		return nil, fmt.Errorf("无效的 STM 魔数: 0x%04X", magic)
	}
	version := binary.LittleEndian.Uint16(raw[2:4])
	numEntries := int(binary.LittleEndian.Uint16(raw[4:6]))
	numColors := int(raw[6])
	numScalars := int(raw[7])

	isGUD := false
	switch version {
	case 0x0101:
		numColors = 3
		numScalars = 2
	case 0x0200, 0x0201:
		isGUD = true
	default:
		return nil, fmt.Errorf("不支持的 STM 版本: 0x%04X", version)
	}
	if numColors != 3 {
		return nil, fmt.Errorf("非预期的 STM 颜色列数: %d", numColors)
	}

	pos := 8
	if pos+numEntries*8 > len(raw) {
		return nil, errors.New("STM 索引表越界")
	}
	keys := make([]uint32, numEntries)
	offsets := make([]int, numEntries)
	for i := 0; i < numEntries; i++ {
		keys[i] = binary.LittleEndian.Uint32(raw[pos+i*4 : pos+i*4+4])
	}
	pos += numEntries * 4
	for i := 0; i < numEntries; i++ {
		offsets[i] = int(binary.LittleEndian.Uint32(raw[pos+i*4 : pos+i*4+4]))
	}
	pos += numEntries * 4

	entries := make(map[uint32]*stmTemplateEntry, numEntries)
	if numEntries == 0 {
		return &STMFile{IsGUD: isGUD, Entries: entries}, nil
	}

	dataBase := pos
	for i := 0; i < numEntries; i++ {
		start := dataBase + offsets[i]*2
		end := len(raw)
		if i+1 < numEntries {
			end = dataBase + offsets[i+1]*2
		}
		if start < dataBase || start > end || end > len(raw) {
			continue
		}
		if entry, err := parseSTMEntry(raw[start:end], numColors, numScalars, isGUD); err == nil {
			entries[keys[i]] = entry
		}
	}
	return &STMFile{IsGUD: isGUD, Entries: entries}, nil
}

func parseSTMEntry(buf []byte, numColors, numScalars int, isGUD bool) (*stmTemplateEntry, error) {
	totalCols := numColors + numScalars
	if len(buf) < totalCols*2 {
		return nil, errors.New("STM 条目头过短")
	}
	byteCounts := make([]int, totalCols)
	lastEnd := 0
	for i := 0; i < totalCols; i++ {
		nextEnd := int(binary.LittleEndian.Uint16(buf[i*2:i*2+2])) * 2
		if nextEnd < lastEnd {
			return nil, errors.New("STM 列结束偏移倒退")
		}
		byteCounts[i] = nextEnd - lastEnd
		lastEnd = nextEnd
	}
	pos := totalCols * 2
	entry := &stmTemplateEntry{
		isGUD:   isGUD,
		scalars: make([][]float32, numScalars),
	}

	for c := 0; c < numColors; c++ {
		n := byteCounts[c]
		if pos+n > len(buf) {
			return nil, errors.New("STM 颜色列越界")
		}
		decodeSTMColorArray(buf[pos:pos+n], &entry.colors[c])
		pos += n
	}
	for s := 0; s < numScalars; s++ {
		n := byteCounts[numColors+s]
		if pos+n > len(buf) {
			return nil, errors.New("STM 标量列越界")
		}
		arr := make([]float32, stmNumStains)
		decodeSTMScalarArray(buf[pos:pos+n], arr)
		entry.scalars[s] = arr
		pos += n
	}
	return entry, nil
}

func readHalfRGB(b []byte) [3]float32 {
	return [3]float32{
		HalfToFloat32(binary.LittleEndian.Uint16(b[0:2])),
		HalfToFloat32(binary.LittleEndian.Uint16(b[2:4])),
		HalfToFloat32(binary.LittleEndian.Uint16(b[4:6])),
	}
}

func decodeSTMColorArray(src []byte, dst *[stmNumStains][3]float32) {
	const elemSz = 6
	cnt := len(src) / elemSz
	switch {
	case cnt == 0:
		return
	case cnt == 1:
		v := readHalfRGB(src[:6])
		for i := range dst {
			dst[i] = v
		}
	case cnt == stmNumStains:
		for i := 0; i < stmNumStains; i++ {
			dst[i] = readHalfRGB(src[i*elemSz : i*elemSz+elemSz])
		}
	case len(src) > stmNumStains:
		valCount := (len(src) - stmNumStains) / elemSz
		if valCount <= 0 {
			return
		}
		vals := make([][3]float32, valCount+1)
		for i := 0; i < valCount; i++ {
			vals[i+1] = readHalfRGB(src[i*elemSz : i*elemSz+elemSz])
		}
		idxStart := valCount * elemSz
		// 参照 Penumbra StainingTemplateEntry.IndexedList：跳过首字节 0xFF 标记
		indices := src[idxStart:]
		for i := 0; i < stmNumStains && i+1 < len(indices); i++ {
			idx := int(indices[i+1])
			if idx > 0 && idx <= valCount {
				dst[i] = vals[idx]
			}
		}
	}
}

func decodeSTMScalarArray(src []byte, dst []float32) {
	const elemSz = 2
	cnt := len(src) / elemSz
	switch {
	case cnt == 0:
		return
	case cnt == 1:
		v := HalfToFloat32(binary.LittleEndian.Uint16(src[:2]))
		for i := range dst {
			dst[i] = v
		}
	case cnt == stmNumStains:
		for i := 0; i < stmNumStains; i++ {
			dst[i] = HalfToFloat32(binary.LittleEndian.Uint16(src[i*elemSz : i*elemSz+elemSz]))
		}
	case len(src) > stmNumStains:
		valCount := (len(src) - stmNumStains) / elemSz
		if valCount <= 0 {
			return
		}
		vals := make([]float32, valCount+1)
		for i := 0; i < valCount; i++ {
			vals[i+1] = HalfToFloat32(binary.LittleEndian.Uint16(src[i*elemSz : i*elemSz+elemSz]))
		}
		indices := src[valCount*elemSz:]
		for i := 0; i < stmNumStains && i+1 < len(indices); i++ {
			idx := int(indices[i+1])
			if idx > 0 && idx <= valCount {
				dst[i] = vals[idx]
			}
		}
	}
}

// ApplyDye 对材质的 ColorTable 原地应用 1 号/2 号染料（stainID 为 0 表示保持原色）。
func (m *MTRLFile) ApplyDye(stmGUD, stmLegacy *STMFile, stain1, stain2 uint16) bool {
	if m == nil || !m.HasColorTable || !m.HasDyeTable || (stain1 == 0 && stain2 == 0) {
		return false
	}
	stains := [2]uint16{stain1, stain2}
	changed := false

	for r := 0; r < m.ColorTableRows; r++ {
		d := m.DyeTable[r]
		ch := int(d.Channel)
		if ch < 0 || ch >= len(stains) {
			continue
		}
		sid := stains[ch]
		if sid == 0 {
			continue
		}

		var pack STMDyePack
		var ok bool
		if m.IsDawntrail && !m.IsLegacyShader && stmGUD != nil {
			pack, ok = stmGUD.Lookup(d.Template, sid)
		}
		if !ok && stmLegacy != nil {
			pack, ok = stmLegacy.Lookup(d.Template, sid)
		}
		if !ok {
			continue
		}

		row := &m.ColorTable[r]
		if d.DiffuseColor {
			row.DiffuseColor = pack.DiffuseColor
			changed = true
		}
		if d.SpecularColor && (pack.SpecularColor[0] != 0 || pack.SpecularColor[1] != 0 || pack.SpecularColor[2] != 0) {
			row.SpecularColor = pack.SpecularColor
			changed = true
		}
		if d.EmissiveColor {
			row.EmissiveColor = pack.EmissiveColor
			changed = true
		}
		if pack.IsGUD {
			if d.Exposure {
				row.Exposure = pack.Exposure
				changed = true
			}
			if d.Metalness {
				row.Metalness = clamp01(pack.Metalness)
				changed = true
			}
			if d.Roughness {
				row.Roughness = clamp01(pack.Roughness)
				changed = true
			}
			if d.SheenRate {
				row.SheenRate = pack.SheenRate
				changed = true
			}
			if d.SheenTintRate {
				row.SheenTint = pack.SheenTint
				changed = true
			}
			if d.SheenAperture {
				row.SheenAperture = pack.SheenAperture
				changed = true
			}
		} else {
			if d.Exposure {
				row.Shininess = pack.Shininess
				row.Roughness = roughnessFromShininess(pack.Shininess)
				changed = true
			}
			if d.Metalness {
				row.SpecularMask = pack.SpecularMask
				changed = true
			}
		}
	}
	return changed
}
