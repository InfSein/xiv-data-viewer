package model3d

import (
	"math"

	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

// ShaderKind 标识渲染器应采用的 FF14 材质着色分支。
type ShaderKind uint8

const (
	ShaderStandard    ShaderKind = iota // 装备、武器、怪物、家具标准 PBR / ColorSet
	ShaderSkin                          // 角色皮肤（肤色、唇彩、面部彩绘、次表面散射）
	ShaderHair                          // 角色发型（发芯镂空 + 柔化发丝各向异性）
	ShaderIris                          // 角色瞳孔（角膜折射 + 左右异色瞳 + 眼神光）
	ShaderGlass                         // 透明玻璃材质
	ShaderTransparent                   // 半透明布料/特效材质
	ShaderOcclusion                     // 眼眶/泪阜正片叠底环境遮蔽层
	ShaderTattoo                        // 面纹/疤痕/角鳞叠加层
	ShaderStockings                     // 丝袜/透肤织物着色器
)

// Vertex 表示送入 GPU 或软件光栅化器的 88 字节标准 3D 顶点。
type Vertex struct {
	Pos    [3]float32
	Norm   [3]float32
	Binorm [4]float32 // VertexUsageTangent1（FF14 着色器中对应 BINORMAL0，w 为手性符号 +1/-1）
	Flow   [4]float32 // VertexUsageTangent2（发丝流向等第二切线方向，无数据时为主切线 T）
	UV0    [2]float32
	UV1    [2]float32
	Color  [4]float32
}

// TextureData 保存解码后的直通非预乘 RGBA 贴图数据（供 GPU 纹理缓存按 ID 复用）。
type TextureData struct {
	ID     uint64
	Path   string
	Width  int
	Height int
	Pix    []byte // 直通 RGBA（4 * Width * Height）
}

// MaterialData 保存网格绘制所需的完整材质状态、ColorTable 与贴图绑定。
type MaterialData struct {
	Key                  string
	ShaderKind           ShaderKind
	ShaderName           string
	IsDawntrail          bool
	IsLegacyShader       bool // characterlegacy.shpk 等旧着色器（含 7.0 32 行容器中仍使用 Shininess/SpecularMask 的材质）
	MaskIsSpecular       bool // MaskTex 实为旧版 _s 镜面强度贴图而非 PBR _m 遮罩贴图
	HasColorTable        bool
	ColorTableRows       int
	ColorTable           [32]sqpack.ColorTableRow
	DiffuseTex           *TextureData
	NormalTex            *TextureData
	MaskTex              *TextureData
	IndexTex             *TextureData
	DecalTex             *TextureData
	TintColor            [3]float32 // 主色调制（皮肤=肤色, 头发=发色, 瞳孔=右眼瞳色, 其他=DiffuseFactor）
	SecondaryColor       [3]float32 // 副色（如发尾/挑染色）
	DiffuseFactor        [3]float32 // .mtrl 原始漫反射系数（如发丝提亮系数 1.4）
	EmissiveFactor       [3]float32
	NormalScale          float32
	LipColor             [4]float32 // 唇彩颜色与强度（RGBA，RGB 为线性空间）
	LipRoughnessScale    float32
	WhiteEyeColor        [3]float32 // 眼白基础色（线性空间）
	LeftEyeColor         [3]float32 // 左眼瞳色（线性空间，支持异色瞳）
	RightEyeColor        [3]float32 // 右眼瞳色（线性空间）
	DecalColor           [4]float32 // 面部彩绘贴花颜色与强度
	OptionColor          [3]float32 // 纹身/选项/皮肤渗透色
	IrisThickness        float32
	IrisOptionColorRate  float32
	AlphaOffset          float32
	AlphaThreshold       float32
	AlphaTest            bool
	Transparent          bool
	DoubleSided          bool
	Opacity              float32
	HairPass             uint8 // 0=常规, 1=发芯实心镂空, 2=外层柔化发丝/眉睫
	IsMultiplyBlend      bool  // 正片叠底混合（眼周遮蔽层）
	IsOverlayPass        bool  // 眉睫/面纹/遮蔽等轻偏移覆盖层
	NeedsBackToFrontSort bool  // 透明片按三角形重心由远到近排序
}

// DrawMesh 表示单个采用同一材质的可绘制 3D 网格。
type DrawMesh struct {
	Vertices    []Vertex
	Indices     []uint32
	Material    *MaterialData
	Transparent bool
	DoubleSided bool
}

// Scene 表示装配完成的完整 3D 预览场景（含多个网格与自动包围盒）。
type Scene struct {
	Meshes        []DrawMesh
	BoundsMin     [3]float32
	BoundsMax     [3]float32
	Center        [3]float32
	Radius        float32
	TotalVertices int
	TotalTris     int
	ResolvedRace  uint16 // 装备解析实际命中的种族代码
}

// ComputeBounds 根据场景内全部有效网格重新计算包围盒、中心点与包围球半径。
func (s *Scene) ComputeBounds() {
	if s == nil || len(s.Meshes) == 0 {
		s.Center = [3]float32{0, 0.8, 0}
		s.Radius = 1.0
		return
	}
	minV := [3]float32{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}
	maxV := [3]float32{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
	verts := 0
	tris := 0
	for _, m := range s.Meshes {
		verts += len(m.Vertices)
		tris += len(m.Indices) / 3
		for _, v := range m.Vertices {
			for k := 0; k < 3; k++ {
				if v.Pos[k] < minV[k] {
					minV[k] = v.Pos[k]
				}
				if v.Pos[k] > maxV[k] {
					maxV[k] = v.Pos[k]
				}
			}
		}
	}
	if verts == 0 {
		s.Center = [3]float32{0, 0.8, 0}
		s.Radius = 1.0
		return
	}
	s.BoundsMin = minV
	s.BoundsMax = maxV
	s.Center = [3]float32{
		(minV[0] + maxV[0]) * 0.5,
		(minV[1] + maxV[1]) * 0.5,
		(minV[2] + maxV[2]) * 0.5,
	}
	dx := maxV[0] - minV[0]
	dy := maxV[1] - minV[1]
	dz := maxV[2] - minV[2]
	r := float32(math.Sqrt(float64(dx*dx+dy*dy+dz*dz))) * 0.5
	if r < 0.05 {
		r = 0.05
	}
	s.Radius = r
	s.TotalVertices = verts
	s.TotalTris = tris
}

// CharacterConfig 描述角色试穿的外观配置（可持久化至 config.json，并支持导入游戏 FFXIV_CHARA_*.dat）。
type CharacterConfig struct {
	RaceID                int   `json:"raceId"`                // 1..8 (人/精/拉拉/猫/鲁加/敖龙/硌狮/维埃拉)
	TribeID               int   `json:"tribeId"`               // 1..16
	Female                bool  `json:"female"`                // false=男, true=女
	FaceID                int   `json:"faceId"`                // 1..4
	HairID                int   `json:"hairId"`                // 1..200
	TailID                int   `json:"tailId"`                // 1..8 (猫魅/敖龙/硌狮尾巴或维埃拉耳朵)
	SkinColorIdx          int   `json:"skinColorIdx"`          // human.cmp 肤色索引
	HairColorIdx          int   `json:"hairColorIdx"`          // human.cmp 发色索引
	HighlightsEnabled     bool  `json:"highlightsEnabled"`     // 是否启用头发挑染
	HighlightColorIdx     int   `json:"highlightColorIdx"`     // human.cmp 挑染色索引
	EyeColorIdx           int   `json:"eyeColorIdx"`           // human.cmp 瞳色索引（右眼）
	OddEyeEnabled         bool  `json:"oddEyeEnabled"`         // 是否启用异色瞳
	LeftEyeColorIdx       int   `json:"leftEyeColorIdx"`       // human.cmp 左眼瞳色索引
	LipEnabled            bool  `json:"lipEnabled"`            // 是否启用唇彩
	LipColorIdx           int   `json:"lipColorIdx"`           // human.cmp 唇色索引
	FacePaintID           int   `json:"facePaintId"`           // 面部彩绘贴花编号 (0=无)
	FacePaintFlipped      bool  `json:"facePaintFlipped"`      // 面部彩绘水平翻转
	FacePaintColorIdx     int   `json:"facePaintColorIdx"`     // human.cmp 面部彩绘色索引
	FacialFeatures        uint8 `json:"facialFeatures"`        // 面部特征 7 位开关掩码 (atr_fv_a..g)
	FacialFeatureColorIdx int   `json:"facialFeatureColorIdx"` // human.cmp 面部特征颜色索引
}

// DefaultCharacterConfig 返回默认的角色试穿预设（人族·中原之民·女性）。
func DefaultCharacterConfig() CharacterConfig {
	return CharacterConfig{
		RaceID:       1,
		TribeID:      1,
		Female:       true,
		FaceID:       1,
		HairID:       1,
		TailID:       1,
		SkinColorIdx: 24,
		HairColorIdx: 12,
		EyeColorIdx:  36,
	}
}

// Normalized 矫正越界参数，确保总能解析为合法的 FF14 种族与部族组合。
func (c CharacterConfig) Normalized() CharacterConfig {
	if c.RaceID < 1 || c.RaceID > 8 {
		c.RaceID = 1
	}
	minTribe := (c.RaceID-1)*2 + 1
	maxTribe := minTribe + 1
	if c.TribeID < minTribe || c.TribeID > maxTribe {
		c.TribeID = minTribe
	}
	if c.FaceID < 1 {
		c.FaceID = 1
	}
	if c.HairID < 1 {
		c.HairID = 1
	}
	if c.TailID < 1 {
		c.TailID = 1
	}
	if c.SkinColorIdx < 0 || c.SkinColorIdx > 191 {
		c.SkinColorIdx = 24
	}
	if c.HairColorIdx < 0 || c.HairColorIdx > 191 {
		c.HairColorIdx = 12
	}
	if c.HighlightColorIdx < 0 || c.HighlightColorIdx > 191 {
		c.HighlightColorIdx = 0
	}
	if c.EyeColorIdx < 0 || c.EyeColorIdx > 191 {
		c.EyeColorIdx = 36
	}
	if c.LeftEyeColorIdx < 0 || c.LeftEyeColorIdx > 191 || !c.OddEyeEnabled {
		c.LeftEyeColorIdx = c.EyeColorIdx
	}
	if c.LipColorIdx < 0 || c.LipColorIdx > 255 {
		c.LipColorIdx = 0
	}
	if c.FacePaintID < 0 || c.FacePaintID > 127 {
		c.FacePaintID = 0
	}
	if c.FacePaintColorIdx < 0 || c.FacePaintColorIdx > 255 {
		c.FacePaintColorIdx = 0
	}
	if c.FacialFeatureColorIdx < 0 || c.FacialFeatureColorIdx > 191 {
		c.FacialFeatureColorIdx = 0
	}
	c.FacialFeatures &= 0x7F
	return c
}

// GenderRaceCode 返回 FF14 资产路径使用的 4 位种族性别代码（如 101=中原男, 201=中原女, 801=猫魅女）。
func (c CharacterConfig) GenderRaceCode() uint16 {
	n := c.Normalized()
	switch n.RaceID {
	case 1: // Hyur (中原 vs 高地使用不同模型基座)
		if n.TribeID == 2 {
			if n.Female {
				return 401
			}
			return 301
		}
		if n.Female {
			return 201
		}
		return 101
	case 2: // Elezen
		if n.Female {
			return 601
		}
		return 501
	case 3: // Lalafell
		if n.Female {
			return 1201
		}
		return 1101
	case 4: // Miqo'te
		if n.Female {
			return 801
		}
		return 701
	case 5: // Roegadyn
		if n.Female {
			return 1001
		}
		return 901
	case 6: // Au Ra
		if n.Female {
			return 1401
		}
		return 1301
	case 7: // Hrothgar
		if n.Female {
			return 1601
		}
		return 1501
	case 8: // Viera
		if n.Female {
			return 1801
		}
		return 1701
	default:
		if n.Female {
			return 201
		}
		return 101
	}
}

// FallbackRaceCode 返回给定种族性别代码在装备/发型缺失时的官方回退父级代码。
func FallbackRaceCode(code uint16) uint16 {
	switch code {
	case 101:
		return 0
	case 201:
		return 101
	case 1501: // 硌狮男 -> 鲁加男
		return 901
	case 1201: // 拉拉菲尔女 -> 拉拉菲尔男
		return 1101
	default:
		// 偶数百位为女性（0401/0601/0801/1001/1401/1601/1801）回退到中原女 0201，男性回退到中原男 0101
		if ((code / 100) & 1) == 0 {
			return 201
		}
		return 101
	}
}

// BuildOptions 控制 3D 场景构建时的试穿模式、染料与角色外观。
type BuildOptions struct {
	TryOn     bool            // true=角色穿戴模式, false=物品单独建模模式
	Stain1    uint16          // 1 号染料 ID（0=原色）
	Stain2    uint16          // 2 号染料 ID（0=原色）
	Character CharacterConfig // 角色试穿配置
}
