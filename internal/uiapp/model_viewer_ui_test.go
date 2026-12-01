package uiapp

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/backup"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/model3d"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/egoist/mygo/ui"
)

func TestModelViewerItemTryOnMountCompanionAndPresetPersistence(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	// 1. 构造含建模的可染色上衣装备、无建模消耗品、含建模坐骑与含建模宠物
	rowArmor := make(sqpack.Row, 95)
	rowArmor[9] = "冒险者外套"
	rowArmor[10] = 40001
	rowArmor[17] = 4 // EquipSlotCategory = 4 (Body)
	rowArmor[28] = 2 // DyeCount = 2
	rowArmor[47] = uint64(0x000100000001)

	rowPotion := make(sqpack.Row, 95)
	rowPotion[9] = "恢复药"
	rowPotion[10] = 20001

	rowWeapon := make(sqpack.Row, 95)
	rowWeapon[9] = "长剑"
	rowWeapon[10] = 30001
	rowWeapon[17] = 1 // EquipSlotCategory = 1 (MainHand)
	rowWeapon[28] = 1 // DyeCount = 1
	rowWeapon[47] = uint64(0x000100010065)

	mount := gamedata.MountEntry{
		ID:           10,
		NameCn:       "陆行鸟坐骑",
		IconID:       4001,
		Seats:        1,
		ModelCharaID: 1001,
		Description:  "用于测试的坐骑。",
	}
	comp := gamedata.CompanionEntry{
		ID:           20,
		NameCn:       "雏陆行鸟宠物",
		IconID:       4401,
		ModelCharaID: 2001,
		Scale:        1.0,
		RaceID:       1,
		RaceName:     "动物",
		BehaviorID:   1,
		BehaviorName: "跟从",
	}

	store := &gamedata.Store{
		PrimaryVersion: "2026.11.01",
		ItemsPrimary: map[int]sqpack.Row{
			1001: rowArmor,
			1002: rowPotion,
			1003: rowWeapon,
		},
		ItemSummaries: []gamedata.ItemSummary{
			{ID: 1001, NameCn: "冒险者外套", CategoryName: "身体防具", ItemLevel: 100},
			{ID: 1002, NameCn: "恢复药", CategoryName: "药品", ItemLevel: 1},
			{ID: 1003, NameCn: "长剑", CategoryName: "单手剑", ItemLevel: 100},
		},
		ItemSummaryByID: map[int]gamedata.ItemSummary{
			1001: {ID: 1001, NameCn: "冒险者外套", CategoryName: "身体防具", ItemLevel: 100},
			1002: {ID: 1002, NameCn: "恢复药", CategoryName: "药品", ItemLevel: 1},
			1003: {ID: 1003, NameCn: "长剑", CategoryName: "单手剑", ItemLevel: 100},
		},
		ItemModelCols: gamedata.ItemModelCols{
			ModelMain:         47,
			ModelSub:          -1,
			EquipSlotCategory: 17,
			DyeCount:          28,
		},
		EquipSlotMeta: map[int]gamedata.EquipSlotMeta{
			1: {Kind: gamedata.ModelKindWeapon, SlotCode: "main"},
			4: {Kind: gamedata.ModelKindEquipment, SlotCode: "top"},
		},
		ModelCharas: map[int]gamedata.ModelCharaRecord{
			1001: {Type: 3, Model: 1, Base: 1, Variant: 1},
			2001: {Type: 3, Model: 2, Base: 1, Variant: 1},
		},
		Stains: []gamedata.StainInfo{
			{ID: 1, Name: "素雪白", ColorRGB: 0xECECE8, Shade: 1, SubOrder: 1},
			{ID: 2, Name: "煤玉黑", ColorRGB: 0x1A1A1A, Shade: 1, SubOrder: 2},
		},
		Races: []gamedata.RaceOption{
			{ID: 1, Name: "人族", Tribes: []gamedata.TribeOption{{ID: 1, Name: "中原之民"}, {ID: 2, Name: "高地之民"}}},
			{ID: 4, Name: "猫魅族", Tribes: []gamedata.TribeOption{{ID: 7, Name: "逐日之民"}, {ID: 8, Name: "护月之民"}}},
		},
		Mounts:        []gamedata.MountEntry{mount},
		MountByID:     map[int]gamedata.MountEntry{10: mount},
		Companions:    []gamedata.CompanionEntry{comp},
		CompanionByID: map[int]gamedata.CompanionEntry{20: comp},
	}

	svc := gamedata.NewService(store)
	bSvc := backup.NewService(store, dataDir+"/snapshots")
	app.activateLangState(&langSessionCache{
		service:       svc,
		backupSvc:     bSvc,
		status:        svc.GetSystemStatus(),
		versionStatus: bSvc.GetVersionStatus(),
	}, false)
	app.mode = modeReady

	tt := ui.NewTester(app.View, 1366, 768)

	// 2. 选中无建模消耗品：不应出现 3D 模型区块
	app.selectItem(1002)
	tt.Frame()
	if tt.HasText(app.t("model3d.section_title")) {
		t.Fatalf("无建模道具不应渲染 3D 模型区块")
	}

	// 2b. 选中武器：应仅展示单独 3D 模型与染色，不出现角色试穿切换
	app.selectItem(1003)
	tt.Frame()
	if !tt.HasText(app.t("model3d.section_title")) {
		t.Fatalf("武器详情页未渲染 3D 模型区块")
	}
	if tt.HasText(app.t("model3d.mode_tryon")) {
		t.Fatalf("武器不应显示角色试穿切换按钮")
	}

	// 3. 选中可染色装备：应出现 3D 模型区块、单件/试穿切换与双通道染色，且 3D 模型区块位于详情页最后
	app.selectItem(1001)
	tt.Frame()
	if !tt.HasText(app.t("model3d.section_title")) {
		t.Fatalf("装备详情页未渲染 3D 模型区块")
	}
	modelSecBounds, okModel := tt.Find(app.t("model3d.section_title"))
	noSrcBounds, okNoSrc := tt.Find(app.t("detail.no_source"))
	if !okModel || !okNoSrc {
		t.Fatalf("未找到 3D 模型标题或无来源提示: okModel=%v okNoSrc=%v", okModel, okNoSrc)
	}
	if modelSecBounds.Y <= noSrcBounds.Y {
		t.Fatalf("物品详情页 3D 模型区块应位于详情最后，实际 modelY=%.1f <= noSourceY=%.1f", modelSecBounds.Y, noSrcBounds.Y)
	}
	if !tt.HasText(app.t("model3d.mode_item")) || !tt.HasText(app.t("model3d.mode_tryon")) {
		t.Fatalf("装备 3D 区块缺少单件/角色试穿切换按钮")
	}
	if !tt.HasText(app.t("model3d.dye_slot1")) || !tt.HasText(app.t("model3d.dye_slot2")) {
		t.Fatalf("双通道可染色装备未渲染染色 1/2 选择器")
	}

	// 3b. 模拟切换语言导致底层 GameReader 在国服/国际服间切换：应标记清理 GPU 纹理缓存并保留当前染料状态
	cnReader := sqpack.NewGameReader(t.TempDir())
	defer func() { _ = cnReader.Close() }()
	glReader := sqpack.NewGameReader(t.TempDir())
	defer func() { _ = glReader.Close() }()
	specArmor := app.selectedDetail.ModelSpec
	app.modelViewer.selectTarget("item:1001", "冒险者外套", specArmor, cnReader, nil, false)
	app.modelViewer.mu.Lock()
	app.modelViewer.stain1 = 1
	app.modelViewer.stain2 = 2
	app.modelViewer.clearRenderCache = false
	app.modelViewer.mu.Unlock()

	app.modelViewer.selectTarget("item:1001", "Adventurer's Coat", specArmor, glReader, nil, false)
	app.modelViewer.mu.Lock()
	clearedOnSwitch := app.modelViewer.clearRenderCache
	keptStain1, keptStain2 := app.modelViewer.stain1, app.modelViewer.stain2
	app.modelViewer.mu.Unlock()
	if !clearedOnSwitch {
		t.Fatalf("切换客户端读取器后未标记清空 3D 渲染器贴图缓存")
	}
	if keptStain1 != 1 || keptStain2 != 2 {
		t.Fatalf("同物品切换语言/读取器不应清空已选染料: got (%d,%d), want (1,2)", keptStain1, keptStain2)
	}
	// 切回原读取器同样应标记清理缓存
	app.modelViewer.mu.Lock()
	app.modelViewer.clearRenderCache = false
	app.modelViewer.mu.Unlock()
	app.modelViewer.selectTarget("item:1001", "冒险者外套", specArmor, cnReader, nil, false)
	app.modelViewer.mu.Lock()
	clearedOnBack := app.modelViewer.clearRenderCache
	app.modelViewer.mu.Unlock()
	if !clearedOnBack {
		t.Fatalf("切回原客户端读取器后未标记清空 3D 渲染器贴图缓存")
	}
	// 还原为测试态 nil reader，避免影响后续无窗口界面测试
	app.modelViewer.resetReader(nil)
	tt.Frame()

	// 4. 点击「配置角色」应直接复用放大预览弹窗并自动切入试穿模式，且展示导入 .dat 按钮
	if err := tt.Click(app.t("model3d.config_character")); err != nil {
		t.Fatalf("点击配置角色按钮失败: %v", err)
	}
	if !app.modelViewer.modalOpen || !app.modelViewer.tryOn {
		t.Fatalf("点击配置角色应打开放大预览弹窗并启用角色试穿: modal=%v tryOn=%v", app.modelViewer.modalOpen, app.modelViewer.tryOn)
	}
	if !tt.HasText(app.t("model3d.character_panel_title")) || !tt.HasText(app.t("model3d.import_dat")) {
		t.Fatalf("3D 放大弹窗未展示右侧角色外观面板或导入 .dat 按钮")
	}
	if !tt.HasText(app.t("model3d.char_race")) || !tt.HasText(app.t("model3d.gender_male")) {
		t.Fatalf("弹窗角色配置面板未渲染种族或性别选项")
	}
	if err := tt.Click(app.t("model3d.gender_male")); err != nil {
		t.Fatalf("切换为男性角色失败: %v", err)
	}
	if app.modelViewer.charCfg.Female {
		t.Fatalf("切换为男性后 charCfg.Female 仍为 true")
	}
	if app.cfg.CharacterPreset == nil || app.cfg.CharacterPreset.Female {
		t.Fatalf("角色预设配置未同步到 AppConfig")
	}

	// 4b. 导入游戏 FFXIV_CHARA_*.dat 外观预设并验证立即生效与提示渲染
	datRaw := make([]byte, 212)
	binary.LittleEndian.PutUint32(datRaw[0:4], 0x2013FF14)
	binary.LittleEndian.PutUint32(datRaw[4:8], 7)
	datRaw[16+0] = 4    // 猫魅族
	datRaw[16+1] = 1    // 女
	datRaw[16+4] = 8    // 护月之民
	datRaw[16+5] = 3    // 脸型 3
	datRaw[16+6] = 15   // 发型 15
	datRaw[16+7] = 0x80 // 启用挑染
	datRaw[16+8] = 20   // 肤色
	datRaw[16+9] = 55   // 瞳色
	datRaw[16+10] = 77  // 发色
	datRaw[16+11] = 11  // 挑染色
	datRaw[16+12] = 0x02
	datRaw[16+22] = 2 // 尾型
	copy(datRaw[48:], []byte("测试猫魅"))
	binary.LittleEndian.PutUint32(datRaw[8:12], model3d.ComputeCharaDatChecksum(datRaw[16:]))
	datPath := filepath.Join(dataDir, "FFXIV_CHARA_01.dat")
	if err := os.WriteFile(datPath, datRaw, 0o600); err != nil {
		t.Fatalf("写出测试 .dat 文件失败: %v", err)
	}
	if err := app.applyCharacterDatFile(datPath); err != nil {
		t.Fatalf("导入 .dat 角色外观失败: %v", err)
	}
	tt.Frame()
	if app.modelViewer.charCfg.RaceID != 4 || app.modelViewer.charCfg.TribeID != 8 || !app.modelViewer.charCfg.HighlightsEnabled {
		t.Fatalf("导入 .dat 后角色参数未更新: %+v", app.modelViewer.charCfg)
	}
	if !tt.HasText("测试猫魅") {
		t.Fatalf("导入 .dat 后未展示成功提示")
	}

	// 5. 最小尺寸 1024×640 下渲染弹窗无异常，然后关闭弹窗
	ttSmall := ui.NewTester(app.View, 1024, 640)
	if !ttSmall.HasText("冒险者外套") {
		t.Fatalf("1024×640 下 3D 弹窗渲染异常")
	}
	app.modelViewer.mu.Lock()
	app.modelViewer.modalOpen = false
	app.modelViewer.mu.Unlock()
	tt.Frame()

	// 6. 坐骑页：含建模坐骑应展示 3D 模型区块且不出现装备试穿按钮
	if err := tt.Click(app.t("nav.mounts")); err != nil {
		t.Fatalf("切换至坐骑页失败: %v", err)
	}
	if err := tt.Click("陆行鸟坐骑"); err != nil {
		t.Fatalf("选中坐骑失败: %v", err)
	}
	if !tt.HasText(app.t("model3d.section_title")) {
		t.Fatalf("坐骑详情页未展示 3D 模型区块")
	}
	if tt.HasText(app.t("model3d.mode_tryon")) {
		t.Fatalf("坐骑 3D 预览不应显示角色试穿切换")
	}

	// 7. 宠物页：含建模宠物应展示 3D 模型区块
	if err := tt.Click(app.t("nav.companions")); err != nil {
		t.Fatalf("切换至宠物页失败: %v", err)
	}
	if err := tt.Click("雏陆行鸟宠物"); err != nil {
		t.Fatalf("选中宠物失败: %v", err)
	}
	if !tt.HasText(app.t("model3d.section_title")) {
		t.Fatalf("宠物详情页未展示 3D 模型区块")
	}

	// 8. 角色预设持久化读写与重启恢复校验
	cfg := config.AppConfig{
		Language: "zh",
		CharacterPreset: &config.CharacterPresetConfig{
			RaceID:       4,
			TribeID:      7,
			Female:       false,
			FaceID:       2,
			HairID:       12,
			TailID:       3,
			SkinColorIdx: 15,
			HairColorIdx: 30,
			EyeColorIdx:  42,
		},
	}
	if err := config.SaveAppConfig(dataDir, cfg); err != nil {
		t.Fatalf("保存含角色预设的配置失败: %v", err)
	}
	app2 := NewApp("test", dataDir, nil)
	defer app2.Close()
	got := app2.modelViewer.charCfg
	if got.RaceID != 4 || got.TribeID != 7 || got.Female || got.FaceID != 2 || got.HairID != 12 || got.TailID != 3 || got.SkinColorIdx != 15 || got.HairColorIdx != 30 || got.EyeColorIdx != 42 {
		t.Fatalf("重启后未能完整恢复角色预设: %+v", got)
	}
}
