package uiapp

import (
	"testing"

	"github.com/InfSein/xiv-data-viewer/internal/backup"
	"github.com/InfSein/xiv-data-viewer/internal/config"
	"github.com/InfSein/xiv-data-viewer/internal/gamedata"
	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
	"github.com/egoist/mygo/ui"
)

func TestCollectiblesSidebarNavigationFavoritesRecentAndDiff(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	rowItemMount := make(sqpack.Row, 95)
	rowItemMount[9] = "雷迦利亚G型认证密钥"
	rowItemMount[10] = 26002

	mount1 := gamedata.MountEntry{
		ID:          1,
		NameCn:      "专属陆行鸟",
		NameEn:      "Company Chocobo",
		IconID:      4001,
		Seats:       1,
		Description: "大国防联军配发的陆行鸟。",
	}
	mount2 := gamedata.MountEntry{
		ID:          2,
		NameCn:      "雷迦利亚G型",
		NameEn:      "Regalia Type-G",
		IconID:      4102,
		Seats:       4,
		ExtraSeats:  3,
		IsAirborne:  true,
		ItemID:      10002,
		ItemName:    "雷迦利亚G型认证密钥",
		ItemIconID:  26002,
		Description: "四人座黑色跑车。",
		Tooltip:     "向着远方的王都疾驰吧！",
		Actions:     []gamedata.MountActionInfo{{ID: 5001, Name: "车灯闪烁", IconID: 2501}},
	}

	comp1 := gamedata.CompanionEntry{
		ID:           1,
		NameCn:       "雏陆行鸟",
		NameEn:       "Wayward Hatchling",
		IconID:       4401,
		RaceID:       1,
		RaceName:     "动物",
		BehaviorID:   1,
		BehaviorName: "跟从",
		Cost:         10,
		HP:           360,
		Attack:       30,
		Defense:      25,
		Speed:        3,
	}
	comp2 := gamedata.CompanionEntry{
		ID:                       2,
		NameCn:                   "魔导复仇者",
		NameEn:                   "Clockwork Avenger",
		IconID:                   4502,
		RaceID:                   4,
		RaceName:                 "机件",
		BehaviorID:               2,
		BehaviorName:             "自主",
		Cost:                     25,
		HP:                       520,
		Attack:                   75,
		Defense:                  60,
		Speed:                    2,
		HasAreaAttack:            true,
		StrengthArcana:           true,
		SpecialActionName:        "魔导加农炮",
		SpecialActionDescription: "对范围敌方造成伤害。",
	}

	card1 := gamedata.TripleTriadCardEntry{
		ID:              1,
		NameCn:          "渡渡鸟",
		NameEn:          "Dodo",
		IconID:          82101,
		CardNumberLabel: "No.001",
		Rarity:          1,
		Top:             4,
		Right:           2,
		Bottom:          3,
		Left:            4,
		SaleValue:       100,
	}
	card2 := gamedata.TripleTriadCardEntry{
		ID:              2,
		NameCn:          "巴哈姆特",
		NameEn:          "Bahamut",
		IconID:          82105,
		CardNumberLabel: "EX.12",
		Rarity:          5,
		UIPriority:      1,
		CardTypeID:      1,
		CardTypeName:    "蛮神",
		Top:             9,
		Right:           5,
		Bottom:          6,
		Left:            10,
		SaleValue:       1500,
		Opponents: []gamedata.TripleTriadOpponent{
			{NpcID: 1001234, NpcName: "金碟幻卡大师", Fee: 30, Rules: []string{"全明牌"}},
		},
	}

	storeV1 := &gamedata.Store{
		PrimaryVersion:      "2026.10.01",
		Mounts:              []gamedata.MountEntry{mount1},
		MountByID:           map[int]gamedata.MountEntry{1: mount1},
		Companions:          []gamedata.CompanionEntry{comp1},
		CompanionByID:       map[int]gamedata.CompanionEntry{1: comp1},
		TripleTriadCards:    []gamedata.TripleTriadCardEntry{card1},
		TripleTriadCardByID: map[int]gamedata.TripleTriadCardEntry{1: card1},
	}

	storeV2 := &gamedata.Store{
		PrimaryVersion: "2026.11.01",
		ItemsPrimary:   map[int]sqpack.Row{10002: rowItemMount},
		ItemSummaries: []gamedata.ItemSummary{
			{ID: 10002, NameCn: "雷迦利亚G型认证密钥", CategoryName: "杂货", ItemLevel: 1},
		},
		ItemSummaryByID: map[int]gamedata.ItemSummary{
			10002: {ID: 10002, NameCn: "雷迦利亚G型认证密钥", CategoryName: "杂货", ItemLevel: 1},
		},
		Mounts:        []gamedata.MountEntry{mount1, mount2},
		MountByID:     map[int]gamedata.MountEntry{1: mount1, 2: mount2},
		MountByItemID: map[int]int{10002: 2},
		Companions:    []gamedata.CompanionEntry{comp1, comp2},
		CompanionByID: map[int]gamedata.CompanionEntry{1: comp1, 2: comp2},
		CompanionRaceList: []gamedata.CompanionRaceInfo{
			{ID: 1, Name: "动物", Count: 1},
			{ID: 4, Name: "机件", Count: 1},
		},
		CompanionBehaviorList: []gamedata.CompanionBehaviorInfo{
			{ID: 1, Name: "跟从", Count: 1},
			{ID: 2, Name: "自主", Count: 1},
		},
		TripleTriadCards:    []gamedata.TripleTriadCardEntry{card1, card2},
		TripleTriadCardByID: map[int]gamedata.TripleTriadCardEntry{1: card1, 2: card2},
		TripleTriadCardTypes: []gamedata.TripleTriadCardTypeInfo{
			{ID: 1, Name: "蛮神", Count: 1},
		},
	}

	svc := gamedata.NewService(storeV2)
	bSvc := backup.NewService(storeV2, dataDir+"/snapshots")
	bSvc.RegisterMemorySnapshot(backup.MemorySnapshot{
		Region:  "cn",
		Patch:   "7.55",
		Version: "2026.10.01",
		Store:   storeV1,
	})
	vst := bSvc.GetVersionStatus()
	app.activateLangState(&langSessionCache{
		service:       svc,
		backupSvc:     bSvc,
		status:        svc.GetSystemStatus(),
		versionStatus: vst,
	}, false)
	app.mode = modeReady

	tt := ui.NewTester(app.View, 1366, 768)

	// 1. 验证侧边栏「坐骑」「宠物」「幻卡」位于「数据」分组下、「副本」之后、「资源」之前
	dutyNav, okDu := tt.Find(app.t("nav.duties"))
	mountNav, okM := tt.Find(app.t("nav.mounts"))
	compNav, okC := tt.Find(app.t("nav.companions"))
	ttNav, okT := tt.Find(app.t("nav.tripletriad"))
	resHdr, okR := tt.Find(app.t("nav.section.resources"))
	if !okDu || !okM || !okC || !okT || !okR {
		t.Fatalf("侧边栏菜单项缺失: %v", tt.Texts())
	}
	if !(dutyNav.Y < mountNav.Y && mountNav.Y < compNav.Y && compNav.Y < ttNav.Y && ttNav.Y < resHdr.Y) {
		t.Fatalf("坐骑/宠物/幻卡菜单顺序异常: duty=%.1f mount=%.1f comp=%.1f tt=%.1f res=%.1f",
			dutyNav.Y, mountNav.Y, compNav.Y, ttNav.Y, resHdr.Y)
	}

	// 2. 坐骑：打开、选中、收藏
	if err := tt.Click(app.t("nav.mounts")); err != nil {
		t.Fatalf("点击坐骑导航失败: %v", err)
	}
	if app.tab != tabMounts || app.mountRes.Total != 2 {
		t.Fatalf("打开坐骑页失败: tab=%v total=%d", app.tab, app.mountRes.Total)
	}
	if err := tt.Click("雷迦利亚G型"); err != nil {
		t.Fatalf("点击坐骑列表项失败: %v", err)
	}
	if app.selectedMountID != 2 {
		t.Fatalf("期望选中坐骑 #2，实际 %d", app.selectedMountID)
	}
	if err := tt.Click(app.t("favorites.add_btn")); err != nil {
		t.Fatalf("收藏坐骑失败: %v", err)
	}
	if !app.isFavorite(config.RecordKindMount, 2) {
		t.Fatalf("坐骑 #2 未成功加入收藏")
	}
	// 验证基础说明与风味引言在同一行，且风味引言在右侧
	descRect, okDesc := tt.Find("四人座黑色跑车。")
	tipRect, okTip := tt.Find("向着远方的王都疾驰吧！")
	if !okDesc || !okTip {
		t.Fatalf("坐骑说明与风味引言未渲染: desc=%v tip=%v", okDesc, okTip)
	}
	if tipRect.X <= descRect.X || tipRect.Y < descRect.Y-8 || tipRect.Y > descRect.Y+8 {
		t.Fatalf("风味引言应与基础说明同行且位于右侧: desc=%+v tip=%+v", descRect, tipRect)
	}

	// 3. 宠物：打开、选中、收藏
	if err := tt.Click(app.t("nav.companions")); err != nil {
		t.Fatalf("点击宠物导航失败: %v", err)
	}
	if app.tab != tabCompanions || app.companionRes.Total != 2 {
		t.Fatalf("打开宠物页失败: tab=%v total=%d", app.tab, app.companionRes.Total)
	}
	if err := tt.Click("魔导复仇者"); err != nil {
		t.Fatalf("点击宠物列表项失败: %v", err)
	}
	if app.selectedCompanionID != 2 {
		t.Fatalf("期望选中宠物 #2，实际 %d", app.selectedCompanionID)
	}
	if err := tt.Click(app.t("favorites.add_btn")); err != nil {
		t.Fatalf("收藏宠物失败: %v", err)
	}
	if !app.isFavorite(config.RecordKindCompanion, 2) {
		t.Fatalf("宠物 #2 未成功加入收藏")
	}

	// 4. 九宫幻卡：打开、选中、收藏，并在最小窗口 1024×640 下渲染无报错
	if err := tt.Click(app.t("nav.tripletriad")); err != nil {
		t.Fatalf("点击幻卡导航失败: %v", err)
	}
	if app.tab != tabTripleTriad || app.ttRes.Total != 2 {
		t.Fatalf("打开幻卡页失败: tab=%v total=%d", app.tab, app.ttRes.Total)
	}
	if err := tt.Click("巴哈姆特"); err != nil {
		t.Fatalf("点击幻卡列表项失败: %v", err)
	}
	if app.selectedTTCardID != 2 {
		t.Fatalf("期望选中幻卡 #2，实际 %d", app.selectedTTCardID)
	}
	if err := tt.Click(app.t("favorites.add_btn")); err != nil {
		t.Fatalf("收藏幻卡失败: %v", err)
	}
	if !app.isFavorite(config.RecordKindTripleTriadCard, 2) {
		t.Fatalf("幻卡 #2 未成功加入收藏")
	}
	// 验证幻卡列表使用五角星展示星级，且详情页四向数值按上/左右/下十字空间排布
	if !tt.HasText("★★★★★") {
		t.Fatalf("幻卡列表未以五角星展示星级: %v", tt.Texts())
	}
	topRect, okTop := tt.Find("9")
	rightRect, okRight := tt.Find("5")
	botRect, okBot := tt.Find("6")
	leftRect, okLeft := tt.Find("A")
	if !okTop || !okRight || !okBot || !okLeft {
		t.Fatalf("幻卡四向数值未完整渲染: top=%v right=%v bot=%v left=%v", okTop, okRight, okBot, okLeft)
	}
	if !(topRect.Y < leftRect.Y && leftRect.Y < botRect.Y && leftRect.X < topRect.X && topRect.X < rightRect.X) {
		t.Fatalf("幻卡四向数值未按十字排布: top=%+v left=%+v right=%+v bot=%+v", topRect, leftRect, rightRect, botRect)
	}
	ttSmall := ui.NewTester(app.View, 1024, 640)
	if !ttSmall.HasText("巴哈姆特") || !ttSmall.HasText("金碟幻卡大师") {
		t.Fatalf("1024×640 下未正常渲染幻卡详情")
	}

	// 5. 「最近」与「收藏」页均正常显示与切换三类记录
	if err := tt.Click(app.t("nav.recent")); err != nil {
		t.Fatalf("打开最近浏览失败: %v", err)
	}
	if !tt.HasText("雷迦利亚G型") || !tt.HasText("魔导复仇者") || !tt.HasText("巴哈姆特") {
		t.Fatalf("最近浏览页面未展示坐骑/宠物/幻卡记录")
	}

	if err := tt.Click(app.t("nav.favorites")); err != nil {
		t.Fatalf("打开收藏页失败: %v", err)
	}
	if err := tt.Click(app.t("favorites.tab_mount_a11y")); err != nil {
		t.Fatalf("切换收藏坐骑标签页失败: %v", err)
	}
	if app.favTab != "mount" || app.favSelectedMountID != 2 {
		t.Fatalf("收藏坐骑标签页状态异常: tab=%q sel=%d", app.favTab, app.favSelectedMountID)
	}
	if err := tt.Click(app.t("favorites.tab_companion_a11y")); err != nil {
		t.Fatalf("切换收藏宠物标签页失败: %v", err)
	}
	if app.favTab != "companion" || app.favSelectedCompanionID != 2 {
		t.Fatalf("收藏宠物标签页状态异常: tab=%q sel=%d", app.favTab, app.favSelectedCompanionID)
	}
	if err := tt.Click(app.t("favorites.tab_tripletriad_a11y")); err != nil {
		t.Fatalf("切换收藏幻卡标签页失败: %v", err)
	}
	if app.favTab != "tripletriad" || app.favSelectedTTCardID != 2 {
		t.Fatalf("收藏幻卡标签页状态异常: tab=%q sel=%d", app.favTab, app.favSelectedTTCardID)
	}

	// 6. 版本对比分别筛选坐骑/宠物/幻卡并直跳详情
	if err := tt.Click(app.t("nav.diff")); err != nil {
		t.Fatalf("打开版本对比失败: %v", err)
	}
	for _, tc := range []struct {
		entity   string
		wantTab  activeTab
		checkSel func() bool
	}{
		{"mount", tabMounts, func() bool { return app.selectedMountID == 2 }},
		{"companion", tabCompanions, func() bool { return app.selectedCompanionID == 2 }},
		{"tripletriad", tabTripleTriad, func() bool { return app.selectedTTCardID == 2 }},
	} {
		app.diffEntity = tc.entity
		app.refreshDiff()
		tt.Frame()
		if app.diffRes == nil || len(app.diffRes.Items) != 1 {
			t.Fatalf("版本对比 %s 差异异常: %+v", tc.entity, app.diffRes)
		}
		app.inspectDiffEntry(app.diffRes.Items[0])
		if app.tab != tc.wantTab || !tc.checkSel() {
			t.Fatalf("从版本对比直跳 %s 详情失败: tab=%v", tc.entity, app.tab)
		}
	}
}
