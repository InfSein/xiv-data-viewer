package render3d

import (
	"bufio"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/model3d"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

func buildTestCubeScene() *model3d.Scene {
	mat := &model3d.MaterialData{
		Key:            "cube-mat",
		ShaderKind:     model3d.ShaderStandard,
		TintColor:      [3]float32{0.85, 0.35, 0.25},
		Opacity:        1.0,
		DoubleSided:    true,
		AlphaThreshold: 0.5,
	}
	verts := []model3d.Vertex{
		{Pos: [3]float32{-0.5, 0, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Pos: [3]float32{0.5, 0, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{1, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Pos: [3]float32{0.5, 1, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{1, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Pos: [3]float32{-0.5, 1, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}},
	}
	sc := &model3d.Scene{
		Meshes: []model3d.DrawMesh{
			{
				Vertices:    verts,
				Indices:     []uint32{0, 1, 2, 0, 2, 3},
				Material:    mat,
				DoubleSided: true,
			},
		},
	}
	sc.ComputeBounds()
	return sc
}

func TestRenderersBasic(t *testing.T) {
	sc := buildTestCubeScene()
	cam := DefaultCamera()
	cam.FitScene(sc)

	// 1. 软件渲染器测试（所有平台必过）
	sw := NewSoftwareRenderer()
	defer sw.Close()
	img, err := sw.Render(sc, cam, RenderOptions{Width: 256, Height: 256, DarkTheme: false})
	if err != nil {
		t.Fatalf("软件渲染失败: %v", err)
	}
	if img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Fatalf("软件渲染输出尺寸异常: %v", img.Bounds())
	}
	// 检查中心像素被几何体着上非纯背景色
	c := img.RGBAAt(128, 128)
	bg := img.RGBAAt(4, 4)
	if c == bg {
		t.Fatalf("软件渲染中心像素与背景色一致，模型未绘制: center=%v bg=%v", c, bg)
	}

	// 2. 平台默认渲染器测试（Windows 上应命中 D3D11 GPU）
	r := NewRenderer()
	defer r.Close()
	t.Logf("Active 3D renderer backend: %s", r.Backend())
	gpuImg, err := r.Render(sc, cam, RenderOptions{Width: 256, Height: 256, DarkTheme: true})
	if err != nil {
		t.Fatalf("平台渲染器渲染失败: %v", err)
	}
	gc := gpuImg.RGBAAt(128, 128)
	gbg := gpuImg.RGBAAt(4, 4)
	if gc == gbg {
		t.Fatalf("平台渲染器中心像素与背景色一致，模型未绘制: center=%v bg=%v", gc, gbg)
	}
}

func makeSolidTexture(id uint64, path string, r, g, b byte) *model3d.TextureData {
	const w, h = 8, 8
	pix := make([]byte, w*h*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i] = r
		pix[i+1] = g
		pix[i+2] = b
		pix[i+3] = 255
	}
	return &model3d.TextureData{
		ID:     id,
		Path:   path,
		Width:  w,
		Height: h,
		Pix:    pix,
	}
}

func buildTexturedQuadScene(tex *model3d.TextureData) *model3d.Scene {
	mat := &model3d.MaterialData{
		Key:            "quad-" + tex.Path,
		ShaderKind:     model3d.ShaderStandard,
		TintColor:      [3]float32{1, 1, 1},
		DiffuseTex:     tex,
		Opacity:        1.0,
		DoubleSided:    true,
		AlphaThreshold: 0.5,
	}
	verts := []model3d.Vertex{
		{Pos: [3]float32{-0.5, 0, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Pos: [3]float32{0.5, 0, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{1, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Pos: [3]float32{0.5, 1, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{1, 0}, Color: [4]float32{1, 1, 1, 1}},
		{Pos: [3]float32{-0.5, 1, 0.5}, Norm: [3]float32{0, 0, 1}, Tan: [4]float32{1, 0, 0, 1}, UV0: [2]float32{0, 0}, Color: [4]float32{1, 1, 1, 1}},
	}
	sc := &model3d.Scene{
		Meshes: []model3d.DrawMesh{
			{
				Vertices:    verts,
				Indices:     []uint32{0, 1, 2, 0, 2, 3},
				Material:    mat,
				DoubleSided: true,
			},
		},
	}
	sc.ComputeBounds()
	return sc
}

func TestRendererTextureCacheResetAndNoCollision(t *testing.T) {
	r := NewRenderer()
	defer r.Close()

	// 1. 先渲染红色贴图（ID=1）
	scRed := buildTexturedQuadScene(makeSolidTexture(1, "chara/a_d.tex", 240, 20, 20))
	cam := DefaultCamera()
	cam.FitScene(scRed)
	cam.Yaw = 0
	cam.Pitch = 0
	imgRed, err := r.Render(scRed, cam, RenderOptions{Width: 160, Height: 160, DarkTheme: false})
	if err != nil {
		t.Fatalf("渲染红色贴图场景失败: %v", err)
	}
	cr := imgRed.RGBAAt(80, 80)
	if int(cr.R) <= int(cr.G)+40 || int(cr.R) <= int(cr.B)+40 {
		t.Fatalf("首次红色贴图渲染异常: center=%v", cr)
	}

	// 2. 模拟切换语言/重建 Loader 后复用同 ID 但不同路径的绿色贴图：缓存元信息校验应避免误命中旧红色贴图
	scGreen := buildTexturedQuadScene(makeSolidTexture(1, "chara/b_d.tex", 20, 240, 20))
	imgGreen, err := r.Render(scGreen, cam, RenderOptions{Width: 160, Height: 160, DarkTheme: false})
	if err != nil {
		t.Fatalf("渲染绿色贴图场景失败: %v", err)
	}
	cg := imgGreen.RGBAAt(80, 80)
	if int(cg.G) <= int(cg.R)+40 || int(cg.G) <= int(cg.B)+40 {
		t.Fatalf("同 ID 不同路径贴图发生缓存错乱: center=%v", cg)
	}

	// 3. 调用 ResetCache 后即使同 ID 同路径也应重新上传新蓝色贴图
	r.ResetCache()
	scBlue := buildTexturedQuadScene(makeSolidTexture(1, "chara/b_d.tex", 20, 40, 240))
	imgBlue, err := r.Render(scBlue, cam, RenderOptions{Width: 160, Height: 160, DarkTheme: false})
	if err != nil {
		t.Fatalf("ResetCache 后渲染蓝色贴图场景失败: %v", err)
	}
	cb := imgBlue.RGBAAt(80, 80)
	if int(cb.B) <= int(cb.R)+40 || int(cb.B) <= int(cb.G)+40 {
		t.Fatalf("ResetCache 后仍命中旧贴图缓存: center=%v", cb)
	}
}

func loadEnvGamePathForRenderTest(t *testing.T) string {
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

func TestLiveClientRenderBenchmarkAndPreview(t *testing.T) {
	gp := loadEnvGamePathForRenderTest(t)
	if gp == "" {
		t.Skip("未配置本地客户端路径，跳过真实客户端渲染验证")
	}
	gr := sqpack.NewGameReader(gp)
	defer func() { _ = gr.Close() }()

	loader := model3d.NewLoader(gr)
	r := NewRenderer()
	defer r.Close()

	// 装配猫魅女试穿装备，测量连续旋转 20 帧的平均渲染耗时
	spec := &gamedata.ModelPreviewSpec{
		Kind:      gamedata.ModelKindEquipment,
		EquipSlot: "top",
		CanTryOn:  true,
		DyeCount:  2,
		ModelMain: 1 | (1 << 16),
	}
	sc, err := loader.BuildScene(spec, model3d.BuildOptions{
		TryOn:     true,
		Stain1:    43,
		Character: model3d.CharacterConfig{RaceID: 4, TribeID: 7, Female: true, FaceID: 1, HairID: 1, SkinColorIdx: 24, HairColorIdx: 12, EyeColorIdx: 36},
	})
	if err != nil {
		t.Fatalf("装配试穿场景失败: %v", err)
	}
	cam := DefaultCamera()
	cam.FitScene(sc)

	// 预热首帧（上传 GPU 缓冲区与纹理）
	img, err := r.Render(sc, cam, RenderOptions{Width: 640, Height: 640, DarkTheme: false})
	if err != nil {
		t.Fatalf("首帧渲染失败: %v", err)
	}

	start := time.Now()
	const frames = 20
	for i := 0; i < frames; i++ {
		cam.Rotate(12, 0)
		img, err = r.Render(sc, cam, RenderOptions{Width: 640, Height: 640, DarkTheme: false})
		if err != nil {
			t.Fatalf("第 %d 帧渲染失败: %v", i, err)
		}
	}
	avgMs := float64(time.Since(start).Microseconds()) / 1000.0 / frames
	t.Logf("Backend=%s | 640x640 | tris=%d | avg=%.2f ms/frame (%.1f FPS)", r.Backend(), sc.TotalTris, avgMs, 1000.0/avgMs)

	// 若设置了 XIV_PREVIEW_DIR，则写出检查用预览图
	if outDir := os.Getenv("XIV_PREVIEW_DIR"); outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
		save := func(name string, im *image.RGBA) {
			f, err := os.Create(filepath.Join(outDir, name))
			if err == nil {
				_ = png.Encode(f, im)
				_ = f.Close()
			}
		}
		cam.FitScene(sc)
		if im, err := r.Render(sc, cam, RenderOptions{Width: 960, Height: 960, DarkTheme: true}); err == nil {
			save("tryon_miqote.png", im)
		}
		// 再渲染一张怪物/坐骑与一张武器
		if monSc, err := loader.BuildScene(&gamedata.ModelPreviewSpec{
			Kind: gamedata.ModelKindMonster, ModelCharaType: 3, ModelCharaModel: 1, ModelCharaBase: 1, ModelCharaVariant: 1,
		}, model3d.BuildOptions{}); err == nil {
			cam.FitScene(monSc)
			if im, err := r.Render(monSc, cam, RenderOptions{Width: 960, Height: 960, DarkTheme: false}); err == nil {
				save("monster_m0001.png", im)
			}
		}
		if wSc, err := loader.BuildScene(&gamedata.ModelPreviewSpec{
			Kind: gamedata.ModelKindWeapon, EquipSlot: "main", CanTryOn: false, ModelMain: 101 | (1 << 16) | (1 << 32),
		}, model3d.BuildOptions{}); err == nil {
			cam.FitScene(wSc)
			if im, err := r.Render(wSc, cam, RenderOptions{Width: 960, Height: 960, DarkTheme: true}); err == nil {
				save("weapon_w0101.png", im)
			}
		}
		// 中原女脸部特写（复现并验证脸部与刘海渲染）
		if mfSc, err := loader.BuildScene(spec, model3d.BuildOptions{
			TryOn:     true,
			Character: model3d.CharacterConfig{RaceID: 1, TribeID: 1, Female: true, FaceID: 1, HairID: 1, SkinColorIdx: 24, HairColorIdx: 120, EyeColorIdx: 36},
		}); err == nil {
			headCam := DefaultCamera()
			headCam.Target = [3]float32{0, mfSc.BoundsMax[1] - 0.14, 0}
			headCam.Distance = 0.62
			headCam.Yaw = -0.35
			headCam.Pitch = 0.05
			if im, err := r.Render(mfSc, headCam, RenderOptions{Width: 640, Height: 640, DarkTheme: false}); err == nil {
				save("midlander_face.png", im)
			}
		}
	}
	_ = img
}
