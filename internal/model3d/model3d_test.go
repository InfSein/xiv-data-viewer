package model3d

import (
	"bufio"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

func loadEnvGamePathForModelTest(t *testing.T) string {
	t.Helper()
	for _, p := range []string{"../../.env", ".env"} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		var cn, global string
		for sc.Scan() {
			line := sc.Text()
			if len(line) == 0 || line[0] == '#' {
				continue
			}
			for i := 0; i < len(line); i++ {
				if line[i] == '=' {
					k, v := line[:i], line[i+1:]
					if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
						v = v[1 : len(v)-1]
					}
					if k == "FFXIV_CN_PATH" {
						cn = v
					} else if k == "FFXIV_GLOBAL_PATH" {
						global = v
					}
					break
				}
			}
		}
		_ = f.Close()
		for _, root := range []string{global, cn} {
			if root == "" {
				continue
			}
			gp := filepath.Join(root, "game")
			if st, err := os.Stat(filepath.Join(gp, "sqpack")); err == nil && st.IsDir() {
				return gp
			}
			if st, err := os.Stat(filepath.Join(root, "sqpack")); err == nil && st.IsDir() {
				return root
			}
		}
	}
	return ""
}

func TestCharacterRaceCodeMapping(t *testing.T) {
	cases := []struct {
		cfg  CharacterConfig
		want uint16
	}{
		{CharacterConfig{RaceID: 1, TribeID: 1, Female: false}, 101},
		{CharacterConfig{RaceID: 1, TribeID: 1, Female: true}, 201},
		{CharacterConfig{RaceID: 1, TribeID: 2, Female: false}, 301},
		{CharacterConfig{RaceID: 1, TribeID: 2, Female: true}, 401},
		{CharacterConfig{RaceID: 3, TribeID: 5, Female: false}, 1101},
		{CharacterConfig{RaceID: 4, TribeID: 7, Female: true}, 801},
		{CharacterConfig{RaceID: 6, TribeID: 11, Female: true}, 1401},
		{CharacterConfig{RaceID: 7, TribeID: 13, Female: false}, 1501},
		{CharacterConfig{RaceID: 8, TribeID: 15, Female: true}, 1801},
	}
	for _, tc := range cases {
		if got := tc.cfg.GenderRaceCode(); got != tc.want {
			t.Fatalf("GenderRaceCode(%+v) = %d, want %d", tc.cfg, got, tc.want)
		}
	}
}

func TestBuildScenesLive(t *testing.T) {
	gp := loadEnvGamePathForModelTest(t)
	if gp == "" {
		t.Skip("未配置本地客户端路径，跳过 3D 场景装配集成测试")
	}
	gr := sqpack.NewGameReader(gp)
	defer func() { _ = gr.Close() }()

	loader := NewLoader(gr)

	// 1. 单独装备 + 染色
	equipSpec := &gamedata.ModelPreviewSpec{
		Kind:      gamedata.ModelKindEquipment,
		EquipSlot: "top",
		CanTryOn:  true,
		DyeCount:  2,
		ModelMain: 1 | (1 << 16), // e0001 v1
	}
	scStandalone, err := loader.BuildScene(equipSpec, BuildOptions{
		TryOn:     false,
		Stain1:    31,
		Character: DefaultCharacterConfig(),
	})
	if err != nil || len(scStandalone.Meshes) == 0 {
		t.Fatalf("装配单独装备失败: %v", err)
	}
	t.Logf("Standalone Equip OK: meshes=%d verts=%d tris=%d radius=%.3f", len(scStandalone.Meshes), scStandalone.TotalVertices, scStandalone.TotalTris, scStandalone.Radius)

	// 2. 多族试穿（中原女、拉拉菲尔男、猫魅女、维埃拉女）
	for _, cfg := range []CharacterConfig{
		{RaceID: 1, TribeID: 1, Female: true, FaceID: 1, HairID: 1},
		{RaceID: 3, TribeID: 5, Female: false, FaceID: 1, HairID: 1},
		{RaceID: 4, TribeID: 7, Female: true, FaceID: 1, HairID: 1},
		{RaceID: 8, TribeID: 15, Female: true, FaceID: 1, HairID: 1},
	} {
		scTryOn, err := loader.BuildScene(equipSpec, BuildOptions{
			TryOn:     true,
			Stain1:    43,
			Character: cfg,
		})
		if err != nil || len(scTryOn.Meshes) < 4 {
			t.Fatalf("种族 %d 试穿装备失败: err=%v meshes=%d", cfg.GenderRaceCode(), err, len(scTryOn.Meshes))
		}
		t.Logf("TryOn c%04d OK: meshes=%d verts=%d tris=%d boundsY=[%.2f, %.2f]",
			cfg.GenderRaceCode(), len(scTryOn.Meshes), scTryOn.TotalVertices, scTryOn.TotalTris, scTryOn.BoundsMin[1], scTryOn.BoundsMax[1])
	}

	// 3. 武器单独 & 角色配戴
	weapSpec := &gamedata.ModelPreviewSpec{
		Kind:      gamedata.ModelKindWeapon,
		EquipSlot: "main",
		CanTryOn:  true,
		ModelMain: 101 | (1 << 16) | (1 << 32), // w0101 b0001 v1
	}
	scWeap, err := loader.BuildScene(weapSpec, BuildOptions{TryOn: false, Character: DefaultCharacterConfig()})
	if err != nil || len(scWeap.Meshes) == 0 {
		t.Fatalf("装配单独武器失败: %v", err)
	}
	t.Logf("Standalone Weapon OK: meshes=%d tris=%d", len(scWeap.Meshes), scWeap.TotalTris)

	// 4. 怪物/坐骑/宠物
	monSpec := &gamedata.ModelPreviewSpec{
		Kind:              gamedata.ModelKindMonster,
		ModelCharaType:    3,
		ModelCharaModel:   1,
		ModelCharaBase:    1,
		ModelCharaVariant: 1,
	}
	scMon, err := loader.BuildScene(monSpec, BuildOptions{})
	if err != nil || len(scMon.Meshes) == 0 {
		t.Fatalf("装配怪物/坐骑失败: %v", err)
	}
	t.Logf("Monster OK: meshes=%d tris=%d", len(scMon.Meshes), scMon.TotalTris)

	// 5. 家具 (.sgb)
	houSpec := &gamedata.ModelPreviewSpec{
		Kind:            gamedata.ModelKindFurniture,
		HousingModelKey: 1,
	}
	scHou, err := loader.BuildScene(houSpec, BuildOptions{})
	if err != nil || len(scHou.Meshes) == 0 {
		t.Fatalf("装配家具失败: %v", err)
	}
	t.Logf("Furniture OK: meshes=%d tris=%d", len(scHou.Meshes), scHou.TotalTris)
}

func TestParseCharaDat(t *testing.T) {
	// 构造一份标准 212 字节 FF14 外观预设（猫魅族·逐日之民·女·带挑染与注释）
	raw := make([]byte, charaDatStdLen)
	binary.LittleEndian.PutUint32(raw[0:4], charaDatMagic)
	binary.LittleEndian.PutUint32(raw[4:8], 7)
	raw[16+0] = 4     // Race = Miqo'te
	raw[16+1] = 1     // Gender = Female
	raw[16+2] = 1     // BodyType
	raw[16+4] = 7     // Tribe = Seeker of the Sun
	raw[16+5] = 2     // Face = 2
	raw[16+6] = 18    // Hair = 18
	raw[16+7] = 0x80  // Highlights enabled
	raw[16+8] = 35    // SkinColor
	raw[16+9] = 44    // EyeColorRight
	raw[16+10] = 66   // HairColor
	raw[16+11] = 12   // HighlightColor
	raw[16+12] = 0x05 // FacialFeatures bit0 + bit2
	raw[16+13] = 21   // FacialFeatureColor
	raw[16+15] = 44   // EyeColorLeft
	raw[16+22] = 3    // TailShape = 3
	copy(raw[48:], []byte("我的猫魅外观"))
	binary.LittleEndian.PutUint32(raw[8:12], ComputeCharaDatChecksum(raw[16:]))

	p, err := ParseCharaDat(raw)
	if err != nil {
		t.Fatalf("解析合法 .dat 失败: %v", err)
	}
	if p.Version != 7 || p.Comment != "我的猫魅外观" {
		t.Fatalf("版本或备注解析异常: ver=%d comment=%q", p.Version, p.Comment)
	}
	c := p.Config
	if c.RaceID != 4 || c.TribeID != 7 || !c.Female || c.FaceID != 2 || c.HairID != 18 || !c.HighlightsEnabled ||
		c.SkinColorIdx != 35 || c.HairColorIdx != 66 || c.HighlightColorIdx != 12 || c.EyeColorIdx != 44 ||
		c.FacialFeatures != 0x05 || c.FacialFeatureColorIdx != 21 || c.TailID != 3 {
		t.Fatalf("CustomizeData 字段解析不符合预期: %+v", c)
	}

	// 校验和损坏应报错
	badSum := append([]byte(nil), raw...)
	badSum[16+10] ^= 1
	if _, err := ParseCharaDat(badSum); err == nil {
		t.Fatalf("校验和损坏的 .dat 应拒绝解析")
	}

	// 魔数错误应报错
	badMagic := append([]byte(nil), raw...)
	badMagic[0] = 0
	if _, err := ParseCharaDat(badMagic); err == nil {
		t.Fatalf("非 FF14 魔数的文件应拒绝解析")
	}

	// 右眼为 0 号色时不应被忽略，硌狮族 Byte 20 不应开启唇彩
	rawOdd := append([]byte(nil), raw...)
	rawOdd[16+9] = 5  // RightEye = 5
	rawOdd[16+15] = 0 // LeftEye = 0
	rawOdd[16+19] |= 0x80
	binary.LittleEndian.PutUint32(rawOdd[8:12], ComputeCharaDatChecksum(rawOdd[16:]))
	pOdd, err := ParseCharaDat(rawOdd)
	if err != nil {
		t.Fatalf("解析异色瞳 .dat 失败: %v", err)
	}
	if !pOdd.Config.OddEyeEnabled || pOdd.Config.EyeColorIdx != 5 || pOdd.Config.LeftEyeColorIdx != 0 || !pOdd.Config.LipEnabled {
		t.Fatalf("异色瞳含 0 号色或唇彩解析异常: %+v", pOdd.Config)
	}

	rawHroth := append([]byte(nil), raw...)
	rawHroth[16+0] = 7  // Race = Hrothgar
	rawHroth[16+4] = 13 // Tribe = Helions
	rawHroth[16+19] |= 0x80
	binary.LittleEndian.PutUint32(rawHroth[8:12], ComputeCharaDatChecksum(rawHroth[16:]))
	pHroth, err := ParseCharaDat(rawHroth)
	if err != nil {
		t.Fatalf("解析硌狮族 .dat 失败: %v", err)
	}
	if pHroth.Config.LipEnabled {
		t.Fatalf("硌狮族不应开启唇彩标志: %+v", pHroth.Config)
	}
}
