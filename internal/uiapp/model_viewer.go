package uiapp

import (
	"fmt"
	"image"
	"path/filepath"
	"sync"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/model3d"
	"github.com/InfSein/xiv-explorer/internal/render3d"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// modelViewerState 管理全局 3D 模型加载、后台 GPU 渲染、轨道相机交互、染色与角色试穿配置。
type modelViewerState struct {
	mu           sync.Mutex
	reader       *sqpack.GameReader
	loader       *model3d.Loader
	renderer     render3d.Renderer
	renderLoopOn bool
	renderCh     chan struct{}
	stopCh       chan struct{}

	// 当前展示的实体与构建选项
	activeKey      string
	activeTitle    string
	spec           *gamedata.ModelPreviewSpec
	tryOn          bool
	stain1         uint16
	stain2         uint16
	charCfg        model3d.CharacterConfig
	datNotice      string
	datNoticeErr   bool
	studioOverride int // 0=跟随界面主题, 1=深色影棚, 2=浅色影棚
	lastDarkTheme  bool
	modalOpen      bool

	// 按种族缓存的可用脸型与发型列表
	facesCache map[uint16][]int
	hairsCache map[uint16][]int

	// 场景与渲染帧状态
	loadSeq          uint64
	loading          bool
	loadErr          string
	scene            *model3d.Scene
	clearRenderCache bool
	cam              render3d.OrbitCamera
	bmp              *ui.Bitmap
	modalBmp         *ui.Bitmap
	renderW          int
	renderH          int
	modalW           int
	modalH           int
	win              *mygo.Window
	dragging         bool
	dragBtn          int
	lastPtrX         float32
	lastPtrY         float32
	dragInView       bool
}

func newModelViewerState(preset *config.CharacterPresetConfig) *modelViewerState {
	cfg := model3d.DefaultCharacterConfig()
	if preset != nil {
		cfg = model3d.CharacterConfig{
			RaceID:                preset.RaceID,
			TribeID:               preset.TribeID,
			Female:                preset.Female,
			FaceID:                preset.FaceID,
			HairID:                preset.HairID,
			TailID:                preset.TailID,
			SkinColorIdx:          preset.SkinColorIdx,
			HairColorIdx:          preset.HairColorIdx,
			HighlightsEnabled:     preset.HighlightsEnabled,
			HighlightColorIdx:     preset.HighlightColorIdx,
			EyeColorIdx:           preset.EyeColorIdx,
			FacialFeatures:        preset.FacialFeatures,
			FacialFeatureColorIdx: preset.FacialFeatureColorIdx,
		}.Normalized()
	}
	return &modelViewerState{
		charCfg:    cfg,
		cam:        render3d.DefaultCamera(),
		facesCache: make(map[uint16][]int),
		hairsCache: make(map[uint16][]int),
		renderCh:   make(chan struct{}, 1),
		stopCh:     make(chan struct{}),
		renderW:    1152,
		renderH:    688,
		modalW:     1344,
		modalH:     1040,
	}
}

func (mv *modelViewerState) resetReader(reader *sqpack.GameReader) bool {
	if mv == nil {
		return false
	}
	mv.mu.Lock()
	if mv.reader == reader && (reader == nil || mv.loader != nil) {
		mv.mu.Unlock()
		return false
	}
	mv.reader = reader
	if reader != nil {
		mv.loader = model3d.NewLoader(reader)
	} else {
		mv.loader = nil
		mv.activeKey = ""
		mv.spec = nil
		mv.bmp = nil
		mv.modalBmp = nil
	}
	mv.facesCache = make(map[uint16][]int)
	mv.hairsCache = make(map[uint16][]int)
	mv.scene = nil
	mv.loadErr = ""
	mv.loading = false
	mv.clearRenderCache = true
	mv.loadSeq++
	needFlush := reader == nil && mv.renderLoopOn && mv.renderer != nil
	mv.mu.Unlock()
	if needFlush {
		mv.requestRender()
	}
	return true
}

func (mv *modelViewerState) close() {
	if mv == nil {
		return
	}
	mv.mu.Lock()
	if mv.renderLoopOn {
		close(mv.stopCh)
		mv.renderLoopOn = false
	}
	r := mv.renderer
	mv.renderer = nil
	mv.mu.Unlock()
	if r != nil {
		r.Close()
	}
}

func (mv *modelViewerState) ensureRenderLoop(win *mygo.Window) {
	if mv == nil || win == nil {
		return
	}
	mv.mu.Lock()
	mv.win = win
	if mv.renderLoopOn {
		mv.mu.Unlock()
		return
	}
	mv.renderLoopOn = true
	stop := mv.stopCh
	mv.mu.Unlock()

	go func() {
		for {
			select {
			case <-stop:
				return
			case <-mv.renderCh:
				mv.renderOneFrame()
			}
		}
	}()
}

func (mv *modelViewerState) requestRender() {
	if mv == nil {
		return
	}
	select {
	case mv.renderCh <- struct{}{}:
	default:
	}
}

func (mv *modelViewerState) renderOneFrame() {
	mv.mu.Lock()
	scene := mv.scene
	cam := mv.cam
	dark := mv.effectiveDarkLocked()
	forModal := mv.modalOpen
	w, h := mv.renderW, mv.renderH
	if forModal {
		w, h = mv.modalW, mv.modalH
	}
	win := mv.win
	r := mv.renderer
	clearCache := mv.clearRenderCache
	mv.clearRenderCache = false
	mv.mu.Unlock()

	if clearCache && r != nil {
		r.ResetCache()
	}
	if scene == nil || win == nil {
		return
	}
	if r == nil {
		r = render3d.NewRenderer()
		mv.mu.Lock()
		if mv.renderer == nil {
			mv.renderer = r
		} else {
			r.Close()
			r = mv.renderer
		}
		mv.mu.Unlock()
	}

	// 软件回退后端限制最大分辨率以保持流畅；硬件 GPU 后端保留完整 2x 超采样高精画质
	if r.Backend() == "software-cpu" {
		if w > 720 {
			h = max(h*720/w, 128)
			w = 720
		}
		if h > 560 {
			w = max(w*560/h, 128)
			h = 560
		}
	}

	img, err := r.Render(scene, cam, render3d.RenderOptions{
		Width:     w,
		Height:    h,
		DarkTheme: dark,
	})
	if err != nil || img == nil {
		return
	}

	win.Update(func() {
		mv.mu.Lock()
		defer mv.mu.Unlock()
		if forModal {
			mv.modalBmp = updateOrCreateBitmap(mv.modalBmp, img)
		} else {
			mv.bmp = updateOrCreateBitmap(mv.bmp, img)
		}
	})
}

func updateOrCreateBitmap(existing *ui.Bitmap, img *image.RGBA) *ui.Bitmap {
	if existing == nil {
		return ui.NewBitmap(img)
	}
	ew, eh := existing.Size()
	if ew != img.Bounds().Dx() || eh != img.Bounds().Dy() {
		return ui.NewBitmap(img)
	}
	existing.Update(img)
	return existing
}

// syncViewportResolution 根据视口实际布局尺寸自动按 2x 超采样对齐渲染目标，确保 HiDPI 下依然清晰且无裁剪变形。
func (mv *modelViewerState) syncViewportResolution(isModal bool, boxW, boxH float32) {
	if mv == nil || boxW < 80 || boxH < 80 {
		return
	}
	// 对齐到 16 像素倍数以防微幅抖动反复重建 GPU 缓冲，上限 1920×1280 兼顾 2K 细腻度与 100+ FPS 响应
	const ss float32 = 2.0
	tw := int((boxW*ss+8)/16) * 16
	th := int((boxH*ss+8)/16) * 16
	if tw < 320 {
		tw = 320
	}
	if th < 240 {
		th = 240
	}
	if tw > 1920 {
		th = max(th*1920/tw, 240)
		tw = 1920
	}
	if th > 1280 {
		tw = max(tw*1280/th, 320)
		th = 1280
	}
	tw = (tw / 16) * 16
	th = (th / 16) * 16

	mv.mu.Lock()
	var changed bool
	if isModal {
		if absInt(mv.modalW-tw) >= 32 || absInt(mv.modalH-th) >= 32 {
			mv.modalW, mv.modalH = tw, th
			changed = mv.scene != nil
		}
	} else {
		if absInt(mv.renderW-tw) >= 32 || absInt(mv.renderH-th) >= 32 {
			mv.renderW, mv.renderH = tw, th
			changed = mv.scene != nil
		}
	}
	mv.mu.Unlock()
	if changed {
		mv.requestRender()
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (mv *modelViewerState) effectiveDarkLocked() bool {
	switch mv.studioOverride {
	case 1:
		return true
	case 2:
		return false
	default:
		return mv.lastDarkTheme
	}
}

func (mv *modelViewerState) selectTarget(key, title string, spec *gamedata.ModelPreviewSpec, reader *sqpack.GameReader, win *mygo.Window, appDark bool) {
	if mv == nil || spec == nil {
		return
	}
	readerChanged := mv.resetReader(reader)
	mv.ensureRenderLoop(win)

	mv.mu.Lock()
	themeChanged := mv.studioOverride == 0 && mv.lastDarkTheme != appDark
	mv.lastDarkTheme = appDark
	sameTarget := mv.activeKey == key
	if sameTarget && !readerChanged {
		mv.activeTitle = title
		if themeChanged && mv.scene != nil {
			mv.mu.Unlock()
			mv.requestRender()
			return
		}
		mv.mu.Unlock()
		return
	}
	mv.activeKey = key
	mv.activeTitle = title
	mv.spec = spec
	if !sameTarget {
		// 切换至不同物品时重置染料，避免上次染料意外套到新装备上
		mv.stain1 = 0
		mv.stain2 = 0
	}
	if !spec.CanTryOn {
		mv.tryOn = false
	}
	mv.mu.Unlock()

	mv.reloadScene(!sameTarget)
}

func (mv *modelViewerState) reloadScene(resetCam bool) {
	if mv == nil {
		return
	}
	mv.mu.Lock()
	loader := mv.loader
	spec := mv.spec
	win := mv.win
	opts := model3d.BuildOptions{
		TryOn:     mv.tryOn && spec != nil && spec.CanTryOn,
		Stain1:    mv.stain1,
		Stain2:    mv.stain2,
		Character: mv.charCfg,
	}
	mv.loadSeq++
	seq := mv.loadSeq
	mv.loading = true
	mv.loadErr = ""
	mv.mu.Unlock()

	if loader == nil || spec == nil || win == nil {
		mv.mu.Lock()
		if mv.loadSeq == seq {
			mv.loading = false
		}
		mv.mu.Unlock()
		return
	}

	go func() {
		sc, err := loader.BuildScene(spec, opts)
		win.Update(func() {
			mv.mu.Lock()
			if mv.loadSeq != seq {
				mv.mu.Unlock()
				return
			}
			mv.loading = false
			if err != nil {
				mv.scene = nil
				mv.loadErr = err.Error()
				mv.mu.Unlock()
				return
			}
			mv.scene = sc
			mv.loadErr = ""
			if resetCam {
				mv.cam.FitScene(sc)
			}
			mv.mu.Unlock()
			mv.requestRender()
		})
	}()
}

func (a *App) persistCharacterConfig() {
	if a.modelViewer == nil {
		return
	}
	a.modelViewer.mu.Lock()
	ch := a.modelViewer.charCfg
	a.modelViewer.mu.Unlock()
	a.cfg.CharacterPreset = &config.CharacterPresetConfig{
		RaceID:                ch.RaceID,
		TribeID:               ch.TribeID,
		Female:                ch.Female,
		FaceID:                ch.FaceID,
		HairID:                ch.HairID,
		TailID:                ch.TailID,
		SkinColorIdx:          ch.SkinColorIdx,
		HairColorIdx:          ch.HairColorIdx,
		HighlightsEnabled:     ch.HighlightsEnabled,
		HighlightColorIdx:     ch.HighlightColorIdx,
		EyeColorIdx:           ch.EyeColorIdx,
		FacialFeatures:        ch.FacialFeatures,
		FacialFeatureColorIdx: ch.FacialFeatureColorIdx,
	}
	a.saveConfigAsync()
}

// applyCharacterDatFile 从游戏 FFXIV_CHARA_*.dat 文件只读解析并应用角色外观配置。
func (a *App) applyCharacterDatFile(path string) error {
	if a.modelViewer == nil {
		return nil
	}
	preset, err := model3d.ParseCharaDatFile(path)
	if err != nil {
		a.modelViewer.mu.Lock()
		a.modelViewer.datNotice = a.tf("model3d.import_dat_fail", "err", err.Error())
		a.modelViewer.datNoticeErr = true
		a.modelViewer.mu.Unlock()
		return err
	}

	label := preset.Comment
	if label == "" {
		label = filepath.Base(path)
	}
	a.modelViewer.mu.Lock()
	a.modelViewer.charCfg = preset.Config
	a.modelViewer.datNotice = a.tf("model3d.import_dat_ok", "name", label)
	a.modelViewer.datNoticeErr = false
	a.modelViewer.mu.Unlock()

	a.persistCharacterConfig()
	a.modelViewer.reloadScene(false)
	return nil
}

// importCharacterDatAsync 弹出系统原生文件选择器，引导用户只读导入 FFXIV_CHARA_*.dat 外观预设。
func (a *App) importCharacterDatAsync() {
	if a.win == nil {
		return
	}
	title := a.t("model3d.import_dat_dialog")
	filterName := a.t("model3d.import_dat_filter")
	defaultDir := model3d.DefaultCharaDatDir(a.cfg.CNPath, a.cfg.GlobalPath)
	win := a.win

	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      win,
			Title:       title,
			DefaultPath: defaultDir,
			Filters: []mygo.FileFilter{
				{Name: filterName, Extensions: []string{"dat"}},
			},
		})
		if err != nil || len(paths) == 0 || paths[0] == "" {
			return
		}
		picked := paths[0]
		win.Update(func() {
			_ = a.applyCharacterDatFile(picked)
		})
	}()
}

func (mv *modelViewerState) availableFaces(raceCode uint16) []int {
	mv.mu.Lock()
	if list, ok := mv.facesCache[raceCode]; ok {
		mv.mu.Unlock()
		return list
	}
	loader := mv.loader
	mv.mu.Unlock()

	if loader == nil {
		return []int{1, 2, 3, 4}
	}
	list := loader.AvailableFaces(raceCode)
	mv.mu.Lock()
	mv.facesCache[raceCode] = list
	mv.mu.Unlock()
	return list
}

func (mv *modelViewerState) availableHairs(raceCode uint16) []int {
	mv.mu.Lock()
	if list, ok := mv.hairsCache[raceCode]; ok {
		mv.mu.Unlock()
		return list
	}
	loader := mv.loader
	mv.mu.Unlock()

	if loader == nil {
		return []int{1, 2, 3, 4, 5, 6, 7, 8}
	}
	list := loader.AvailableHairs(raceCode)
	mv.mu.Lock()
	mv.hairsCache[raceCode] = list
	mv.mu.Unlock()
	return list
}

// renderModelPreviewSection 在物品、坐骑或宠物详情页内嵌渲染 3D 模型预览区块。
func (a *App) renderModelPreviewSection(c *ui.Context, keyPrefix, targetKey, title string, spec *gamedata.ModelPreviewSpec) {
	if spec == nil || spec.Kind == gamedata.ModelKindNone || a.service == nil || a.modelViewer == nil {
		return
	}
	reader := a.service.ModelReader()
	if reader == nil && a.win != nil {
		return
	}
	t := themeOf(c)
	mv := a.modelViewer
	mv.selectTarget(targetKey, title, spec, reader, a.win, t.dark)

	mv.mu.Lock()
	tryOn := mv.tryOn
	studioOverride := mv.studioOverride
	darkStudio := mv.effectiveDarkLocked()
	mv.mu.Unlock()

	// 标题行右侧快捷操作栏
	rightControls := func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
			if spec.CanTryOn {
				selIdx := 0
				if tryOn {
					selIdx = 1
				}
				if nextIdx, chg := kitSegmentedTabs(c, keyPrefix+"-mode", selIdx, []string{
					a.t("model3d.mode_item"),
					a.t("model3d.mode_tryon"),
				}); chg {
					mv.mu.Lock()
					mv.tryOn = nextIdx == 1
					mv.mu.Unlock()
					mv.reloadScene(true)
				}

				// 点击「配置角色」直接复用放大预览弹窗并自动切入试穿模式
				if kitButton(c, keyPrefix+"-char-cfg-btn", a.t("model3d.config_character"), btnOpts{variant: btnOutline, size: btnSizeSm, icon: icoUser}) {
					mv.mu.Lock()
					needReload := !mv.tryOn
					mv.tryOn = true
					mv.modalOpen = true
					mv.mu.Unlock()
					if needReload {
						mv.reloadScene(true)
					} else {
						mv.requestRender()
					}
				}
			}

			// 切换影棚深/浅背景（方便观察纯白或纯黑模型）
			studioIco := icoMoon
			if darkStudio {
				studioIco = icoSun
			}
			if kitIconButton(c, keyPrefix+"-studio-bg", studioIco, a.t("model3d.toggle_backdrop"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
				mv.mu.Lock()
				if studioOverride == 0 {
					if darkStudio {
						mv.studioOverride = 2
					} else {
						mv.studioOverride = 1
					}
				} else if studioOverride == 1 {
					mv.studioOverride = 2
				} else {
					mv.studioOverride = 1
				}
				mv.mu.Unlock()
				mv.requestRender()
			}

			if kitIconButton(c, keyPrefix+"-reset-cam", icoRefresh, a.t("model3d.reset_view"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
				mv.mu.Lock()
				if mv.scene != nil {
					mv.cam.FitScene(mv.scene)
				}
				mv.mu.Unlock()
				mv.requestRender()
			}

			if kitIconButton(c, keyPrefix+"-expand", icoMaximize, a.t("model3d.expand_view"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
				mv.mu.Lock()
				mv.modalOpen = true
				mv.mu.Unlock()
				mv.requestRender()
			}
		})
	}

	drawDetailSection(c, a.t("model3d.section_title"), "", rightControls, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			// 1. 3D 交互视口画布
			a.renderModelViewportCanvas(c, keyPrefix+"-viewport", false, 340)

			// 2. 染料选择栏（仅可染色装备/武器显示）
			if spec.DyeCount > 0 {
				a.renderModelDyeBar(c, keyPrefix+"-dye", spec.DyeCount)
			}
		})
	})
}

func (a *App) renderModelViewportCanvas(c *ui.Context, key string, isModal bool, height float32) {
	t := themeOf(c)
	mv := a.modelViewer

	mv.mu.Lock()
	bmp := mv.bmp
	if isModal {
		bmp = mv.modalBmp
	}
	loading := mv.loading
	loadErr := mv.loadErr
	scene := mv.scene
	darkStudio := mv.effectiveDarkLocked()
	dragging := mv.dragging
	mv.mu.Unlock()

	bgCol := ui.RGB(238, 241, 246)
	if darkStudio {
		bgCol = ui.RGB(28, 32, 40)
	}

	cursor := ui.CursorGrab
	if dragging {
		cursor = ui.CursorGrabbing
	}

	canvas := ui.Box(c.Key(key)).FillWidth().Height(height).
		Radius(t.radius.xl).Background(bgCol).Border(hairline, t.border).Clip().
		Cursor(cursor)

	// 按视口真实 DIP 宽高同步 2x 超采样渲染分辨率，保证精确 1:1 纵横比与锐利画质
	if b := canvas.Bounds(); b.W > 0 && b.H > 0 {
		mv.syncViewportResolution(isModal, b.W, b.H)
	}

	// 捕获拖拽旋转、右键平移、滚轮缩放与双击复位（消耗滚轮事件，避免外层详情页跟着滚动）
	canvas.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Clicks >= 2 && ev.Button == 0 {
				mv.mu.Lock()
				if mv.scene != nil {
					mv.cam.FitScene(mv.scene)
				}
				mv.dragging = false
				mv.mu.Unlock()
				mv.requestRender()
				return true
			}
			mv.mu.Lock()
			mv.dragging = true
			mv.dragBtn = ev.Button
			mv.lastPtrX = ev.X
			mv.lastPtrY = ev.Y
			mv.mu.Unlock()
			return true

		case ui.InputPointerMove:
			mv.mu.Lock()
			if !mv.dragging {
				mv.mu.Unlock()
				return false
			}
			dx := ev.X - mv.lastPtrX
			dy := ev.Y - mv.lastPtrY
			mv.lastPtrX = ev.X
			mv.lastPtrY = ev.Y
			if mv.dragBtn == 1 || mv.dragBtn == 2 || (ev.Mods&ui.Shift) != 0 {
				mv.cam.Pan(dx, dy, height)
			} else {
				mv.cam.Rotate(dx, dy)
			}
			mv.mu.Unlock()
			mv.requestRender()
			return true

		case ui.InputPointerUp:
			mv.mu.Lock()
			was := mv.dragging
			mv.dragging = false
			mv.mu.Unlock()
			return was

		case ui.InputScroll:
			if ev.DY == 0 {
				return false
			}
			factor := float32(1.0)
			if ev.DY > 0 {
				factor = 1.12
			} else {
				factor = 0.89
			}
			mv.mu.Lock()
			rad := float32(1.0)
			if mv.scene != nil {
				rad = mv.scene.Radius
			}
			mv.cam.Zoom(factor, rad)
			mv.mu.Unlock()
			mv.requestRender()
			return true

		case ui.InputZoom:
			if ev.Scale <= 0 {
				return false
			}
			mv.mu.Lock()
			rad := float32(1.0)
			if mv.scene != nil {
				rad = mv.scene.Radius
			}
			mv.cam.Zoom(1.0/ev.Scale, rad)
			mv.mu.Unlock()
			mv.requestRender()
			return true
		}
		return false
	})

	canvas.Children(func() {
		if bmp != nil && loadErr == "" {
			ui.Image(c, bmp).Fill().Fit(ui.Cover)
		} else if loading {
			ui.Column(c).Fill().Center().Gap(8).Children(func() {
				ui.Spinner(c).FontSize(20).TextColor(t.primary).Label(a.t("model3d.loading"))
				ui.Text(c, a.t("model3d.loading")).FontSize(t.text.xs).TextColor(t.muted)
			})
		} else if loadErr != "" {
			ui.Column(c).Fill().Center().Padding(16).Gap(6).Children(func() {
				ui.Icon(c, icoCube).Size(22, 22).TextColor(t.muted)
				ui.Text(c, a.t("model3d.unavailable")).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground)
				ui.Text(c, loadErr).FontSize(t.text.micro).TextColor(t.muted).TextAlign(ui.Center).MaxWidth(360)
			})
		} else {
			// 无窗口测试模式静态占位
			ui.Column(c).Fill().Center().Gap(6).Children(func() {
				ui.Icon(c, icoCube).Size(24, 24).TextColor(t.muted)
				ui.Text(c, a.t("model3d.section_title")).FontSize(t.text.xs).TextColor(t.muted)
			})
		}

		// 底部极简悬浮交互提示条与加载微指示
		pillBg := ui.RGBA(255, 255, 255, 210)
		pillFg := ui.RGB(52, 60, 74)
		if darkStudio {
			pillBg = ui.RGBA(18, 21, 28, 200)
			pillFg = ui.RGB(205, 213, 225)
		}
		ui.Row(c).Absolute().Left(10).Bottom(10).Padding(4, 9).Radius(t.radius.md).
			Background(pillBg).Gap(6).AlignItems(ui.Center).PassThrough().Children(func() {
			ui.Text(c, a.t("model3d.controls_hint")).FontSize(t.text.micro).TextColor(pillFg).SingleLine()
		})

		if loading && bmp != nil {
			ui.Row(c).Absolute().Right(10).Top(10).Padding(4, 9).Radius(t.radius.md).
				Background(pillBg).Gap(6).AlignItems(ui.Center).PassThrough().Children(func() {
				ui.Spinner(c).FontSize(12).TextColor(t.primary).Label(a.t("model3d.loading"))
				ui.Text(c, a.t("model3d.loading")).FontSize(t.text.micro).TextColor(pillFg).SingleLine()
			})
		} else if scene != nil && scene.TotalTris > 0 {
			ui.Row(c).Absolute().Right(10).Bottom(10).Padding(4, 8).Radius(t.radius.md).
				Background(pillBg).AlignItems(ui.Center).PassThrough().Children(func() {
				numText(c, a.tf("model3d.tris_badge", "count", formatInt(scene.TotalTris))).
					FontSize(t.text.micro).TextColor(pillFg).SingleLine()
			})
		}
	})
}

func (a *App) renderModelDyeBar(c *ui.Context, keyPrefix string, dyeCount int) {
	t := themeOf(c)
	mv := a.modelViewer
	stains := a.service.GetStains()
	if len(stains) == 0 {
		return
	}

	opts := make([]selectOption[uint16], 0, len(stains)+1)
	opts = append(opts, selectOption[uint16]{value: 0, label: a.t("model3d.dye_none")})
	stainColorMap := make(map[uint16]uint32, len(stains))
	for _, st := range stains {
		opts = append(opts, selectOption[uint16]{value: st.ID, label: st.Name})
		stainColorMap[st.ID] = st.ColorRGB
	}

	mv.mu.Lock()
	s1 := mv.stain1
	s2 := mv.stain2
	mv.mu.Unlock()

	drawSwatch := func(id uint16) {
		col := t.card
		if rgb, ok := stainColorMap[id]; ok && id > 0 {
			col = ui.RGB(uint8((rgb>>16)&0xFF), uint8((rgb>>8)&0xFF), uint8(rgb&0xFF))
		}
		ui.Box(c).Size(16, 16).Radius(4).Background(col).Border(hairline, t.border).Shrink(0)
	}

	ui.Row(c).FillWidth().Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("model3d.dye_slot1")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			drawSwatch(s1)
			if kitSelect(c, keyPrefix+"-s1", &s1, opts, 148, 220, true) {
				mv.mu.Lock()
				mv.stain1 = s1
				mv.mu.Unlock()
				mv.reloadScene(false)
			}
		})

		if dyeCount >= 2 {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.t("model3d.dye_slot2")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				drawSwatch(s2)
				if kitSelect(c, keyPrefix+"-s2", &s2, opts, 148, 220, true) {
					mv.mu.Lock()
					mv.stain2 = s2
					mv.mu.Unlock()
					mv.reloadScene(false)
				}
			})
		}

		if s1 > 0 || s2 > 0 {
			if kitButton(c, keyPrefix+"-clear", a.t("model3d.dye_clear"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
				mv.mu.Lock()
				mv.stain1 = 0
				mv.stain2 = 0
				mv.mu.Unlock()
				mv.reloadScene(false)
			}
		}
	})
}

func (a *App) renderCharacterConfigControls(c *ui.Context, keyPrefix string, vertical bool) {
	t := themeOf(c)
	mv := a.modelViewer

	mv.mu.Lock()
	ch := mv.charCfg
	loader := mv.loader
	mv.mu.Unlock()

	races := a.service.GetRaces()
	raceOpts := make([]selectOption[int], 0, len(races))
	var activeTribes []gamedata.TribeOption
	for _, r := range races {
		raceOpts = append(raceOpts, selectOption[int]{value: r.ID, label: r.Name})
		if r.ID == ch.RaceID {
			activeTribes = r.Tribes
		}
	}
	if len(raceOpts) == 0 {
		for id := 1; id <= 8; id++ {
			raceOpts = append(raceOpts, selectOption[int]{value: id, label: fmt.Sprintf("Race %d", id)})
		}
	}
	tribeOpts := make([]selectOption[int], 0, len(activeTribes))
	for _, tr := range activeTribes {
		tribeOpts = append(tribeOpts, selectOption[int]{value: tr.ID, label: tr.Name})
	}
	if len(tribeOpts) == 0 {
		t1 := (ch.RaceID-1)*2 + 1
		tribeOpts = []selectOption[int]{
			{value: t1, label: fmt.Sprintf("#%d", t1)},
			{value: t1 + 1, label: fmt.Sprintf("#%d", t1+1)},
		}
	}

	raceCode := ch.GenderRaceCode()
	faces := mv.availableFaces(raceCode)
	faceOpts := make([]selectOption[int], 0, len(faces))
	for i, fid := range faces {
		faceOpts = append(faceOpts, selectOption[int]{value: fid, label: a.tf("model3d.style_index", "n", formatInt(i+1))})
	}
	hairs := mv.availableHairs(raceCode)
	hairOpts := make([]selectOption[int], 0, len(hairs))
	for _, hid := range hairs {
		hairOpts = append(hairOpts, selectOption[int]{value: hid, label: a.tf("model3d.hair_index", "n", formatInt(hid))})
	}

	changed := false
	raceChanged := false
	selectW := float32(126)
	if vertical {
		selectW = 160
	}

	applyChange := func(next model3d.CharacterConfig, resetCam bool) {
		next = next.Normalized()
		mv.mu.Lock()
		mv.charCfg = next
		mv.mu.Unlock()
		a.persistCharacterConfig()
		mv.reloadScene(resetCam)
	}

	// 基础外观选择器（种族 / 部族 / 性别 / 脸型 / 发型 / 尾耳）
	ui.Row(c).FillWidth().Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
		// 性别
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("model3d.char_gender")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			gIdx := 0
			if ch.Female {
				gIdx = 1
			}
			if nextG, chg := kitSegmentedTabs(c, keyPrefix+"-gender", gIdx, []string{
				a.t("model3d.gender_male"),
				a.t("model3d.gender_female"),
			}); chg {
				ch.Female = nextG == 1
				changed = true
				raceChanged = true
			}
		})

		// 种族
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("model3d.char_race")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			if kitSelect(c, keyPrefix+"-race", &ch.RaceID, raceOpts, selectW, 190, true) {
				ch.TribeID = (ch.RaceID-1)*2 + 1
				ch.FaceID = 1
				ch.HairID = 1
				changed = true
				raceChanged = true
			}
		})

		// 部族
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("model3d.char_tribe")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			if kitSelect(c, keyPrefix+"-tribe", &ch.TribeID, tribeOpts, selectW, 190, true) {
				changed = true
				raceChanged = true
			}
		})

		// 脸型
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("model3d.char_face")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			if kitSelect(c, keyPrefix+"-face", &ch.FaceID, faceOpts, 96, 150, true) {
				changed = true
			}
		})

		// 发型
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("model3d.char_hair")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			if kitSelect(c, keyPrefix+"-hair", &ch.HairID, hairOpts, 108, 170, true) {
				changed = true
			}
		})

		// 尾巴或兔耳（猫魅/敖龙/硌狮/维埃拉）
		if ch.RaceID == 4 || ch.RaceID == 6 || ch.RaceID == 7 || ch.RaceID == 8 {
			lbl := a.t("model3d.char_tail")
			if ch.RaceID == 8 {
				lbl = a.t("model3d.char_ear")
			}
			tailOpts := []selectOption[int]{
				{value: 1, label: a.tf("model3d.style_index", "n", "1")},
				{value: 2, label: a.tf("model3d.style_index", "n", "2")},
				{value: 3, label: a.tf("model3d.style_index", "n", "3")},
				{value: 4, label: a.tf("model3d.style_index", "n", "4")},
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, lbl).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				if kitSelect(c, keyPrefix+"-tail", &ch.TailID, tailOpts, 96, 140, true) {
					changed = true
				}
			})
		}
	})

	// 肤色 / 发色 / 瞳色快捷色盘（直接读取游戏 human.cmp 真实调色板）
	var cmp *sqpack.CMPFile
	if loader != nil {
		cmp = loader.CMP()
	}
	if cmp != nil {
		drawPaletteRow := func(rowKey, label string, curIdx *int, indices []int, lookup func(int) [4]uint8) {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Text(c, label).FontSize(t.text.xs).TextColor(t.muted).Width(44).Shrink(0)
				for _, idx := range indices {
					rgba := lookup(idx)
					selected := *curIdx == idx
					bdr := t.border
					bdrW := hairline
					if selected {
						bdr = t.primary
						bdrW = 2
					}
					sw := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", rowKey, idx))).
						Label(fmt.Sprintf("%s %d", label, idx)).
						Size(18, 18).Radius(4).
						Background(ui.RGB(rgba[0], rgba[1], rgba[2])).
						Border(bdrW, bdr).Cursor(ui.CursorPointer)
					if sw.Clicked() {
						*curIdx = idx
						changed = true
					}
				}
			})
		}

		// 均匀覆盖 human.cmp 192 色板中的代表色
		skinPreset := []int{0, 8, 16, 24, 32, 40, 48, 56, 68, 84, 100, 120, 144, 168}
		hairPreset := []int{0, 6, 12, 20, 32, 48, 64, 80, 96, 112, 128, 144, 160, 184}
		eyePreset := []int{0, 12, 24, 36, 48, 64, 80, 96, 112, 128, 144, 160, 176, 188}

		ui.Column(c).FillWidth().Gap(6).Children(func() {
			drawPaletteRow(keyPrefix+"-skin", a.t("model3d.char_skin"), &ch.SkinColorIdx, skinPreset, func(i int) [4]uint8 {
				return cmp.SkinColor(ch.TribeID, ch.Female, i)
			})
			drawPaletteRow(keyPrefix+"-hairc", a.t("model3d.char_hair_color"), &ch.HairColorIdx, hairPreset, func(i int) [4]uint8 {
				return cmp.HairColor(ch.TribeID, ch.Female, i)
			})
			drawPaletteRow(keyPrefix+"-eyec", a.t("model3d.char_eye_color"), &ch.EyeColorIdx, eyePreset, func(i int) [4]uint8 {
				return cmp.EyeColor(i)
			})
		})
	}

	if changed {
		applyChange(ch, raceChanged)
	}
}

// renderModelModal 渲染放大 3D 检视与角色试穿全功能弹窗。
func (a *App) renderModelModal(c *ui.Context) {
	mv := a.modelViewer
	if mv == nil {
		return
	}
	mv.mu.Lock()
	open := mv.modalOpen
	title := mv.activeTitle
	spec := mv.spec
	tryOn := mv.tryOn
	studioOverride := mv.studioOverride
	darkStudio := mv.effectiveDarkLocked()
	mv.mu.Unlock()
	if !open || spec == nil {
		return
	}

	t := themeOf(c)
	showSidePanel := spec.CanTryOn || spec.DyeCount > 0
	dialogW := float32(780)
	if showSidePanel {
		dialogW = 980
	}

	ui.DialogBase(c.Key("model3d-modal"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(t.scrim)
		applyOverlaySurface(c, panel.Width(dialogW).Radius(t.radius.x2l).Clip(), shadowDialog)

		// 弹窗顶栏
		ui.Row(c).FillWidth().Padding(12, 18).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Icon(c, icoCube).Size(iconMd, iconMd).TextColor(t.primary).Shrink(0)
				ui.Text(c, title).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine().Shrink(1)
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				if spec.CanTryOn {
					selIdx := 0
					if tryOn {
						selIdx = 1
					}
					if nextIdx, chg := kitSegmentedTabs(c, "modal-m3d-mode", selIdx, []string{
						a.t("model3d.mode_item"),
						a.t("model3d.mode_tryon"),
					}); chg {
						mv.mu.Lock()
						mv.tryOn = nextIdx == 1
						mv.mu.Unlock()
						mv.reloadScene(true)
					}
				}
				studioIco := icoMoon
				if darkStudio {
					studioIco = icoSun
				}
				if kitIconButton(c, "modal-m3d-studio", studioIco, a.t("model3d.toggle_backdrop"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					mv.mu.Lock()
					if studioOverride == 1 {
						mv.studioOverride = 2
					} else {
						mv.studioOverride = 1
					}
					mv.mu.Unlock()
					mv.requestRender()
				}
				if kitIconButton(c, "modal-m3d-reset", icoRefresh, a.t("model3d.reset_view"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					mv.mu.Lock()
					if mv.scene != nil {
						mv.cam.FitScene(mv.scene)
					}
					mv.mu.Unlock()
					mv.requestRender()
				}
				if kitIconButton(c, "modal-m3d-close", icoClose, a.t("common.close"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
					open = false
				}
			})
		})

		// 主体区：左侧大画布 + 右侧染色与角色配置面板
		ui.Row(c).FillWidth().Padding(16).Gap(16).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				a.renderModelViewportCanvas(c, "modal-m3d-viewport", true, 520)
			})

			if showSidePanel {
				ui.Scroll(c.Key("modal-m3d-side-scroll")).Width(280).Height(520).Shrink(0).Children(func() {
					ui.Column(c).FillWidth().Gap(14).Padding(2, 4, 2, 0).Children(func() {
						if spec.DyeCount > 0 {
							kitBlock(c, ui.Column(c).FillWidth().Padding(12, 14).Gap(8), toneCard).Children(func() {
								ui.Text(c, a.t("model3d.dye_section_title")).FontSize(t.text.xs).FontWeight(600).TextColor(t.muted)
								a.renderModelDyeBar(c, "modal-m3d-dye", spec.DyeCount)
							})
						}
						if spec.CanTryOn && tryOn {
							kitBlock(c, ui.Column(c).FillWidth().Padding(12, 14).Gap(10), toneCard).Children(func() {
								ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
									ui.Text(c, a.t("model3d.character_panel_title")).FontSize(t.text.xs).FontWeight(600).TextColor(t.muted)
									if kitButton(c, "modal-m3d-import-dat", a.t("model3d.import_dat"), btnOpts{variant: btnOutline, size: btnSizeXs, icon: icoFolder}) {
										a.importCharacterDatAsync()
									}
								})
								mv.mu.Lock()
								notice := mv.datNotice
								isErr := mv.datNoticeErr
								mv.mu.Unlock()
								if notice != "" {
									nCol := t.primary
									if isErr {
										nCol = t.danger
									}
									ui.Text(c, notice).FontSize(t.text.micro).LineHeight(lineProse).TextColor(nCol)
								}
								a.renderCharacterConfigControls(c, "modal-m3d-char", true)
							})
						} else if spec.CanTryOn {
							kitBlock(c, ui.Column(c).FillWidth().Padding(12, 14).Gap(8), toneCard).Children(func() {
								ui.Text(c, a.t("model3d.tryon_promo_title")).FontSize(t.text.xs).FontWeight(600).TextColor(t.foreground)
								ui.Text(c, a.t("model3d.tryon_promo_desc")).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.muted)
								if kitButton(c, "modal-m3d-enter-tryon", a.t("model3d.mode_tryon"), btnOpts{variant: btnDefault, size: btnSizeSm, icon: icoUser}) {
									mv.mu.Lock()
									mv.tryOn = true
									mv.mu.Unlock()
									mv.reloadScene(true)
								}
							})
						}
					})
				})
			}
		})
	})

	if !open {
		mv.mu.Lock()
		mv.modalOpen = false
		mv.mu.Unlock()
		// 关闭弹窗后立即刷新内嵌视口，保持与弹窗调整后的角度和配置一致
		mv.requestRender()
	}
}
