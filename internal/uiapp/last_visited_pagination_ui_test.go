package uiapp

import (
	"fmt"
	"testing"

	"github.com/InfSein/xiv-data-viewer/internal/backup"
	"github.com/InfSein/xiv-data-viewer/internal/config"
	"github.com/InfSein/xiv-data-viewer/internal/gamedata"
	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
	"github.com/egoist/mygo/ui"
)

func buildMultiPagePersistenceStore() *gamedata.Store {
	base := buildSyntheticIconTestStore()

	itemsPrimary := make(map[int]sqpack.Row, 35)
	itemSummaries := make([]gamedata.ItemSummary, 0, 35)
	itemByID := make(map[int]gamedata.ItemSummary, 35)
	for i := 1; i <= 35; i++ {
		name := fmt.Sprintf("测试物品_%02d", i)
		row := make(sqpack.Row, 95)
		row[9] = name
		row[11] = 100 + i
		itemsPrimary[i] = row
		sum := gamedata.ItemSummary{
			ID:           i,
			NameCn:       name,
			NameZh:       name,
			CategoryName: "材料",
			ItemLevel:    100 + i,
		}
		itemSummaries = append(itemSummaries, sum)
		itemByID[i] = sum
	}

	quests := make([]gamedata.QuestEntry, 0, 35)
	questByID := make(map[int]gamedata.QuestEntry, 35)
	for i := 1; i <= 35; i++ {
		q := gamedata.QuestEntry{
			ID:     i,
			NameCn: fmt.Sprintf("测试任务_%02d", i),
			NameZh: fmt.Sprintf("测试任务_%02d", i),
			Level:  i,
		}
		quests = append(quests, q)
		questByID[i] = q
	}

	leves := make([]gamedata.LeveEntry, 0, 35)
	leveByID := make(map[int]gamedata.LeveEntry, 35)
	for i := 1; i <= 35; i++ {
		lv := gamedata.LeveEntry{
			ID:            i,
			NameCn:        fmt.Sprintf("测试理符_%02d", i),
			NameZh:        fmt.Sprintf("测试理符_%02d", i),
			LeveKind:      "craft",
			LeveKindLabel: "制作理符",
			ClassJobLevel: i,
		}
		leves = append(leves, lv)
		leveByID[i] = lv
	}

	achs := make([]gamedata.AchievementEntry, 0, 35)
	achByID := make(map[int]gamedata.AchievementEntry, 35)
	for i := 1; i <= 35; i++ {
		ach := gamedata.AchievementEntry{
			ID:            i,
			NameCn:        fmt.Sprintf("测试成就_%02d", i),
			NameZh:        fmt.Sprintf("测试成就_%02d", i),
			DescriptionCn: fmt.Sprintf("完成测试条件 %02d", i),
			Points:        10,
		}
		achs = append(achs, ach)
		achByID[i] = ach
	}

	bgm10 := gamedata.MusicEntry{
		Key:        "bgm:10",
		Kind:       gamedata.MusicKindBGM,
		ID:         10,
		Title:      "BGM_Test_Title",
		File:       "music/ffxiv/BGM_Test_Title.scd",
		FileStem:   "BGM_Test_Title",
		FileExists: true,
	}
	orch100 := gamedata.MusicEntry{
		Key:        "orchestrion:100",
		Kind:       gamedata.MusicKindOrchestrion,
		ID:         100,
		Title:      "测试乐谱曲目",
		NameCn:     "测试乐谱曲目",
		File:       "music/ffxiv/BGM_Orch_100.scd",
		FileStem:   "BGM_Orch_100",
		FileExists: true,
	}

	base.PrimaryVersion = "2026.11.28"
	base.ItemsPrimary = itemsPrimary
	base.ItemSummaries = itemSummaries
	base.ItemSummaryByID = itemByID
	base.Quests = quests
	base.QuestByID = questByID
	base.Leves = leves
	base.LeveByID = leveByID
	base.Achievements = achs
	base.AchievementByID = achByID
	base.Music = []gamedata.MusicEntry{bgm10, orch100}
	base.BGMs = []gamedata.MusicEntry{bgm10}
	base.Orchestrions = []gamedata.MusicEntry{orch100}
	base.MusicByKey = map[string]gamedata.MusicEntry{
		bgm10.Key:   bgm10,
		orch100.Key: orch100,
	}
	base.BGMByID = map[int]gamedata.MusicEntry{10: bgm10}
	base.OrchByID = map[int]gamedata.MusicEntry{100: orch100}
	return base
}

func attachTestStore(app *App, store *gamedata.Store) {
	svc := gamedata.NewService(store)
	bSvc := backup.NewService(store, app.dataDir+"/snapshots")
	vst := bSvc.GetVersionStatus()
	app.activateLangState(&langSessionCache{
		service:       svc,
		backupSvc:     bSvc,
		status:        svc.GetSystemStatus(),
		versionStatus: vst,
	}, false)
	app.mode = modeReady
}

func TestLastVisitedPersistenceAcrossAllPages(t *testing.T) {
	dataDir := t.TempDir()
	store := buildMultiPagePersistenceStore()

	// 1. 首次启动并在各个页面访问特定项目
	app1 := newZHApp(t, dataDir)
	attachTestStore(app1, store)
	tt1 := ui.NewTester(app1.View, 1366, 768)

	// 物品：选择第 2 页的 #35
	app1.jumpToItem(35)
	// 任务：切换至任务页并选择第 2 页的 #35
	if err := tt1.Click(app1.t("nav.quests")); err != nil {
		t.Fatalf("点击任务菜单失败: %v", err)
	}
	app1.jumpToQuest(35)
	// 理符：切换至理符页并选择第 2 页的 #35
	if err := tt1.Click(app1.t("nav.leves")); err != nil {
		t.Fatalf("点击理符菜单失败: %v", err)
	}
	app1.jumpToLeve(35)
	// 成就：切换至成就页并翻到第 2 页
	if err := tt1.Click(app1.t("nav.achievements")); err != nil {
		t.Fatalf("点击成就菜单失败: %v", err)
	}
	if err := tt1.Click(app1.t("common.next_page")); err != nil {
		t.Fatalf("成就页点击下一页失败: %v", err)
	}
	if app1.achRes.Page != 2 {
		t.Fatalf("成就页期望位于第 2 页，实际: %d", app1.achRes.Page)
	}
	// 音乐：切换至音乐页并选择管弦乐琴 #100
	if err := tt1.Click(app1.t("nav.music")); err != nil {
		t.Fatalf("点击音乐菜单失败: %v", err)
	}
	app1.selectMusic(gamedata.MusicKindOrchestrion, 100)
	// 图标：切换至图标页，选择 037000 组并定位到 #37619
	if err := tt1.Click(app1.t("nav.icons")); err != nil {
		t.Fatalf("点击图标菜单失败: %v", err)
	}
	app1.selectIconGroup(37000)
	app1.inspectIconFromOtherTab(37619)
	// 收藏：分别收藏两个条目并选中各自第二个，最后停留在「收藏音乐」标签页
	app1.toggleFavorite(config.RecordKindItem, 1)
	app1.toggleFavorite(config.RecordKindItem, 35)
	app1.toggleFavorite(config.RecordKindQuest, 1)
	app1.toggleFavorite(config.RecordKindQuest, 35)
	app1.toggleFavorite(config.RecordKindLeve, 1)
	app1.toggleFavorite(config.RecordKindLeve, 35)
	app1.toggleFavorite(config.RecordKindBGM, 10)
	app1.toggleFavorite(config.RecordKindOrchestrion, 100)
	if err := tt1.Click(app1.t("nav.favorites")); err != nil {
		t.Fatalf("点击收藏菜单失败: %v", err)
	}
	app1.selectFavoriteItem(35, true)
	app1.selectFavoriteQuest(35, true)
	app1.selectFavoriteLeve(35, true)
	if err := tt1.Click(app1.t("favorites.tab_music_a11y")); err != nil {
		t.Fatalf("切换收藏音乐标签页失败: %v", err)
	}
	app1.selectFavoriteMusic(gamedata.MusicKindOrchestrion, 100, true)

	// 最近：点击最近列表中的任务 #35（非首条）
	if err := tt1.Click(app1.t("nav.recent")); err != nil {
		t.Fatalf("点击最近菜单失败: %v", err)
	}
	if err := tt1.Click("测试任务_35"); err != nil {
		t.Fatalf("在最近列表点击测试任务_35失败: %v", err)
	}
	if app1.recentSelectedKind != config.RecordKindQuest || app1.recentSelectedID != 35 {
		t.Fatalf("最近页选中异常: kind=%q id=%d", app1.recentSelectedKind, app1.recentSelectedID)
	}

	app1.Close()

	// 2. 模拟关闭程序后重启，加载同一数据目录并依次点击菜单校验全部恢复
	app2 := newZHApp(t, dataDir)
	defer app2.Close()
	attachTestStore(app2, store)
	tt2 := ui.NewTester(app2.View, 1366, 768)

	// 默认进入物品页应直接恢复 #35 且定位在第 2 页
	if app2.selectedItemID != 35 || app2.itemRes.Page != 2 {
		t.Fatalf("重启后物品页未恢复上次访问项目: id=%d page=%d", app2.selectedItemID, app2.itemRes.Page)
	}

	// 点击任务菜单应恢复 #35 且位于第 2 页
	if err := tt2.Click(app2.t("nav.quests")); err != nil {
		t.Fatalf("重启后点击任务菜单失败: %v", err)
	}
	if app2.selectedQuestID != 35 || app2.questRes.Page != 2 || !tt2.HasText("测试任务_35") {
		t.Fatalf("重启后任务页未恢复上次访问项目: id=%d page=%d", app2.selectedQuestID, app2.questRes.Page)
	}

	// 点击理符菜单应恢复 #35 且位于第 2 页
	if err := tt2.Click(app2.t("nav.leves")); err != nil {
		t.Fatalf("重启后点击理符菜单失败: %v", err)
	}
	if app2.selectedLeveID != 35 || app2.leveRes.Page != 2 || !tt2.HasText("测试理符_35") {
		t.Fatalf("重启后理符页未恢复上次访问项目: id=%d page=%d", app2.selectedLeveID, app2.leveRes.Page)
	}

	// 点击成就菜单应恢复第 2 页
	if err := tt2.Click(app2.t("nav.achievements")); err != nil {
		t.Fatalf("重启后点击成就菜单失败: %v", err)
	}
	if app2.achRes.Page != 2 || !tt2.HasText("测试成就_35") {
		t.Fatalf("重启后成就页未恢复上次访问页码: page=%d", app2.achRes.Page)
	}

	// 点击音乐菜单应恢复管弦乐琴 #100
	if err := tt2.Click(app2.t("nav.music")); err != nil {
		t.Fatalf("重启后点击音乐菜单失败: %v", err)
	}
	if app2.selectedMusicKind != gamedata.MusicKindOrchestrion || app2.selectedMusicID != 100 {
		t.Fatalf("重启后音乐页未恢复上次访问曲目: kind=%q id=%d", app2.selectedMusicKind, app2.selectedMusicID)
	}

	// 点击图标菜单应恢复 037000 组与 #37619
	if err := tt2.Click(app2.t("nav.icons")); err != nil {
		t.Fatalf("重启后点击图标菜单失败: %v", err)
	}
	if app2.iconQuery.GroupID != 37000 || app2.selectedIconID != 37619 {
		t.Fatalf("重启后图标页未恢复上次访问图标: group=%d id=%d", app2.iconQuery.GroupID, app2.selectedIconID)
	}

	// 点击最近菜单应恢复任务 #35
	if err := tt2.Click(app2.t("nav.recent")); err != nil {
		t.Fatalf("重启后点击最近菜单失败: %v", err)
	}
	if app2.recentSelectedKind != config.RecordKindQuest || app2.recentSelectedID != 35 {
		t.Fatalf("重启后最近页未恢复上次选中记录: kind=%q id=%d", app2.recentSelectedKind, app2.recentSelectedID)
	}

	// 点击收藏菜单应恢复收藏音乐标签页及各子页上次选中项
	if err := tt2.Click(app2.t("nav.favorites")); err != nil {
		t.Fatalf("重启后点击收藏菜单失败: %v", err)
	}
	if app2.favTab != "music" || app2.favSelectedMusicKey != "orchestrion:100" ||
		app2.favSelectedItemID != 35 || app2.favSelectedQuestID != 35 || app2.favSelectedLeveID != 35 {
		t.Fatalf("重启后收藏页未恢复上次访问状态: tab=%q music=%q item=%d quest=%d leve=%d",
			app2.favTab, app2.favSelectedMusicKey, app2.favSelectedItemID, app2.favSelectedQuestID, app2.favSelectedLeveID)
	}
}

func TestPaginationButtonsIconOnlyVsWideIconAndText(t *testing.T) {
	dataDir := t.TempDir()
	store := buildMultiPagePersistenceStore()
	app := newZHApp(t, dataDir)
	defer app.Close()
	attachTestStore(app, store)

	// 注入少量全文检索数据以验证文本检索宽幅分页
	textIdx := gamedata.NewTextSearchIndexFromRecords("chs",
		[]gamedata.TextIndexSheetInput{{Name: "Item", IsLocalized: true, ColNames: []string{"Name"}}},
		[]gamedata.TextIndexRowInput{
			{SheetIdx: 0, RowID: 1, SubRowID: -1, ColIdx: 0, Text: "光之战士测试文本一"},
			{SheetIdx: 0, RowID: 2, SubRowID: -1, ColIdx: 0, Text: "光之战士测试文本二"},
		},
		nil, nil,
	)
	app.textIndexCache["chs"] = textIdx
	app.service.SetTextSearchIndex("chs", textIdx)

	tt := ui.NewTester(app.View, 1366, 768)

	// 1. 窄列表页（物品/任务/理符）：分页按钮仅显示图标（24×24 正方形图标按钮），且可正常按标签点击翻页
	for _, tc := range []struct {
		name    string
		navKey  string
		getPage func() int
	}{
		{"物品", "nav.items", func() int { return app.itemRes.Page }},
		{"任务", "nav.quests", func() int { return app.questRes.Page }},
		{"理符", "nav.leves", func() int { return app.leveRes.Page }},
	} {
		if err := tt.Click(app.t(tc.navKey)); err != nil {
			t.Fatalf("切换至 %s 页失败: %v", tc.name, err)
		}
		for _, lblKey := range []string{"common.first_page", "common.prev_page", "common.next_page", "common.last_page"} {
			rect, ok := tt.Find(app.t(lblKey))
			if !ok {
				t.Fatalf("%s 窄列表未找到分页图标按钮 %q", tc.name, app.t(lblKey))
			}
			if rect.W > 26 || rect.H > 26 {
				t.Fatalf("%s 窄列表底部分页按钮 %q 应为 24×24 纯图标按钮，实际 %.1f×%.1f", tc.name, app.t(lblKey), rect.W, rect.H)
			}
		}
		if err := tt.Click(app.t("common.next_page")); err != nil {
			t.Fatalf("%s 页点击仅图标下一页按钮失败: %v", tc.name, err)
		}
		if tc.getPage() != 2 {
			t.Fatalf("%s 页点击下一页后期望第 2 页，实际第 %d 页", tc.name, tc.getPage())
		}
		if err := tt.Click(app.t("common.first_page")); err != nil {
			t.Fatalf("%s 页点击仅图标首页按钮失败: %v", tc.name, err)
		}
		if tc.getPage() != 1 {
			t.Fatalf("%s 页点击首页后期望第 1 页，实际第 %d 页", tc.name, tc.getPage())
		}
	}

	// 2. 宽幅页面（成就、收藏·成就）：分页按钮采用图标 + 文字（宽度明显大于纯图标按钮）
	if err := tt.Click(app.t("nav.achievements")); err != nil {
		t.Fatalf("切换至成就页失败: %v", err)
	}
	for _, lblKey := range []string{"common.first_page", "common.prev_page", "common.next_page", "common.last_page"} {
		rect, ok := tt.Find(app.t(lblKey))
		if !ok || rect.W <= 40 {
			t.Fatalf("成就宽幅页面底部分页按钮 %q 应为图标 + 文字按钮，实际 ok=%v rect=%.1f×%.1f", app.t(lblKey), ok, rect.W, rect.H)
		}
	}
	if err := tt.Click(app.t("common.last_page")); err != nil {
		t.Fatalf("成就页点击末页失败: %v", err)
	}
	if app.achRes.Page != 2 {
		t.Fatalf("成就页点击末页后期望第 2 页，实际 %d", app.achRes.Page)
	}

	// 收藏·成就同样采用图标 + 文字，而收藏·物品采用仅图标
	app.toggleFavorite(config.RecordKindItem, 1)
	app.toggleFavorite(config.RecordKindAchievement, 1)
	if err := tt.Click(app.t("nav.favorites")); err != nil {
		t.Fatalf("切换至收藏页失败: %v", err)
	}
	if err := tt.Click(app.t("favorites.tab_item_a11y")); err != nil {
		t.Fatalf("切换至收藏物品失败: %v", err)
	}
	if rect, ok := tt.Find(app.t("common.next_page")); !ok || rect.W > 26 {
		t.Fatalf("收藏物品窄列表底部分页按钮应为仅图标按钮，实际 ok=%v rect=%.1f×%.1f", ok, rect.W, rect.H)
	}
	if err := tt.Click(app.t("favorites.tab_ach_a11y")); err != nil {
		t.Fatalf("切换至收藏成就失败: %v", err)
	}
	if rect, ok := tt.Find(app.t("common.next_page")); !ok || rect.W <= 40 {
		t.Fatalf("收藏成就宽幅页面底部分页按钮应为图标 + 文字，实际 ok=%v rect=%.1f×%.1f", ok, rect.W, rect.H)
	}

	// 文本检索宽幅页面采用图标 + 文字
	if err := tt.Click(app.t("nav.text_search")); err != nil {
		t.Fatalf("切换至文本检索失败: %v", err)
	}
	app.textSearchQ = "光之战士"
	app.runTextSearch(false)
	tt.Frame()
	if rect, ok := tt.Find(app.t("common.next_page")); !ok || rect.W <= 40 {
		t.Fatalf("文本检索宽幅页面底部分页按钮应为图标 + 文字，实际 ok=%v rect=%.1f×%.1f", ok, rect.W, rect.H)
	}
}
