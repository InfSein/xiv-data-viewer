package sqpack

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadEnvClientGamePath(t *testing.T) string {
	t.Helper()
	candidates := []string{"../../.env", ".env"}
	for _, p := range candidates {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		var cn, global string
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch strings.TrimSpace(k) {
			case "FFXIV_CN_PATH":
				cn = v
			case "FFXIV_GLOBAL_PATH":
				global = v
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

func TestHalfToFloat32(t *testing.T) {
	cases := []struct {
		in   uint16
		want float32
	}{
		{0x0000, 0},
		{0x3C00, 1.0},
		{0xBC00, -1.0},
		{0x3800, 0.5},
		{0x4000, 2.0},
	}
	for _, tc := range cases {
		got := HalfToFloat32(tc.in)
		if math.Abs(float64(got-tc.want)) > 1e-5 {
			t.Fatalf("HalfToFloat32(0x%04X) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestModelAndMaterialPipelineLive(t *testing.T) {
	gp := loadEnvClientGamePath(t)
	if gp == "" {
		t.Skip("未配置本地客户端路径，跳过真实模型解包集成测试")
	}
	gr := NewGameReader(gp)
	defer func() { _ = gr.Close() }()

	// 1. 测试人物体型、装备、武器、怪物（坐骑/宠物）多种 .mdl 解压与几何提取
	mdlPaths := []string{
		"chara/human/c0101/obj/body/b0001/model/c0101b0001_top.mdl",
		"chara/equipment/e0001/model/c0101e0001_top.mdl",
		"chara/weapon/w0101/obj/body/b0001/model/w0101b0001.mdl",
		"chara/monster/m0001/obj/body/b0001/model/m0001b0001.mdl",
	}
	for _, p := range mdlPaths {
		raw, err := gr.ReadFile(p)
		if err != nil {
			t.Fatalf("读取模型 %s 失败: %v", p, err)
		}
		if len(raw) == 0 {
			t.Fatalf("模型 %s 不存在或为空", p)
		}
		mdl, err := ParseMDL(raw)
		if err != nil {
			t.Fatalf("解析模型 %s 失败: %v", p, err)
		}
		meshes, err := mdl.ExtractLOD(0)
		if err != nil {
			t.Fatalf("提取模型 %s LOD0 失败: %v", p, err)
		}
		if len(meshes) == 0 {
			t.Fatalf("模型 %s LOD0 无有效网格", p)
		}
		t.Logf("MDL OK: %s (ver=0x%X, meshes=%d, verts[0]=%d, tris[0]=%d, mats=%v, bones=%d)",
			p, mdl.Version, len(meshes), len(meshes[0].Vertices), len(meshes[0].Indices)/3, mdl.Materials, len(mdl.Bones))
	}

	// 2. 测试 .imc 与 .mtrl 解析
	imcRaw, err := gr.ReadFile("chara/equipment/e0001/e0001.imc")
	if err != nil || len(imcRaw) == 0 {
		t.Fatalf("读取 e0001.imc 失败: %v", err)
	}
	imc, err := ParseIMC(imcRaw)
	if err != nil || len(imc.Parts) == 0 {
		t.Fatalf("解析 e0001.imc 失败: %v", err)
	}
	v := imc.GetVariant(1, 1)
	t.Logf("IMC OK: parts=%d count=%d bodyMatID=%d", len(imc.Parts), imc.Count, v.MaterialID)

	mtrlPath := "chara/equipment/e0001/material/v0001/mt_c0101e0001_top_a.mtrl"
	mtrlRaw, err := gr.ReadFile(mtrlPath)
	if err != nil || len(mtrlRaw) == 0 {
		t.Fatalf("读取材质 %s 失败: %v", mtrlPath, err)
	}
	mtrl, err := ParseMTRL(mtrlRaw)
	if err != nil {
		t.Fatalf("解析材质 %s 失败: %v", mtrlPath, err)
	}
	t.Logf("MTRL OK: shader=%s dt=%v rows=%d hasDye=%v diff=%s norm=%s mask=%s idx=%s",
		mtrl.ShaderPackageName, mtrl.IsDawntrail, mtrl.ColorTableRows, mtrl.HasDyeTable,
		mtrl.DiffusePath, mtrl.NormalPath, mtrl.MaskPath, mtrl.IndexPath)

	// 3. 测试 STM 染色模板
	stmGUDRaw, _ := gr.ReadFile(STMPathGUD)
	stmLegRaw, _ := gr.ReadFile(STMPathLegacy)
	var stmGUD, stmLeg *STMFile
	if len(stmGUDRaw) > 0 {
		stmGUD, err = ParseSTM(stmGUDRaw)
		if err != nil {
			t.Fatalf("解析 GUD STM 失败: %v", err)
		}
		t.Logf("STM GUD OK: entries=%d", len(stmGUD.Entries))
	}
	if len(stmLegRaw) > 0 {
		stmLeg, err = ParseSTM(stmLegRaw)
		if err != nil {
			t.Fatalf("解析 Legacy STM 失败: %v", err)
		}
		t.Logf("STM Legacy OK: entries=%d", len(stmLeg.Entries))
	}
	if stmGUD != nil || stmLeg != nil {
		cp := mtrl.Clone()
		cp.ApplyDye(stmGUD, stmLeg, 31, 43) // 煤玉黑 / 卫月红
	}

	// 4. 测试 PBD、EQDP、EQP、CMP、SGB
	pbdRaw, err := gr.ReadFile(PBDHumanPath)
	if err != nil || len(pbdRaw) == 0 {
		t.Fatalf("读取 human.pbd 失败: %v", err)
	}
	pbd, err := ParsePBD(pbdRaw)
	if err != nil {
		t.Fatalf("解析 human.pbd 失败: %v", err)
	}
	deform := pbd.GetDeformMatrices(1101, 101) // 拉拉菲尔男 <- 中原男
	if len(deform) == 0 {
		t.Fatalf("PBD 未生成拉拉菲尔变形矩阵")
	}
	t.Logf("PBD OK: races=%d lalaDeformBones=%d", len(pbd.deformers), len(deform))

	eqdpRaw, err := gr.ReadFile("chara/xls/charadb/equipmentdeformerparameter/c0201.eqdp")
	if err != nil || len(eqdpRaw) == 0 {
		t.Fatalf("读取 c0201.eqdp 失败: %v", err)
	}
	eqdp, err := ParseEQDP(eqdpRaw)
	if err != nil {
		t.Fatalf("解析 c0201.eqdp 失败: %v", err)
	}
	t.Logf("EQDP OK: entries=%d e0001_body=%v", len(eqdp.entries), eqdp.HasModel(1, 1))

	eqpRaw, err := gr.ReadFile(EQPFilePath)
	if err != nil || len(eqpRaw) == 0 {
		t.Fatalf("读取 eqp.eqp 失败: %v", err)
	}
	eqp, err := ParseEQP(eqpRaw)
	if err != nil {
		t.Fatalf("解析 eqp.eqp 失败: %v", err)
	}
	t.Logf("EQP OK: entries=%d", len(eqp.entries))

	cmpRaw, err := gr.ReadFile(CMPHumanPath)
	if err != nil || len(cmpRaw) == 0 {
		t.Fatalf("读取 human.cmp 失败: %v", err)
	}
	cmp, err := ParseCMP(cmpRaw)
	if err != nil {
		t.Fatalf("解析 human.cmp 失败: %v", err)
	}
	t.Logf("CMP OK: midlander_f_skin0=%v hair0=%v eye0=%v", cmp.SkinColor(1, true, 0), cmp.HairColor(1, true, 0), cmp.EyeColor(0))

	sgbRaw, err := gr.ReadFile("bgcommon/hou/indoor/general/0001/asset/fun_b0_m0001.sgb")
	if err == nil && len(sgbRaw) > 0 {
		refs, err := ParseSGBModels(sgbRaw)
		if err != nil {
			t.Fatalf("解析家具 SGB 失败: %v", err)
		}
		t.Logf("SGB OK: refs=%+v", refs)
	}
}
