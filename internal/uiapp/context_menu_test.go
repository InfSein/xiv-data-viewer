package uiapp

import (
	"slices"
	"strings"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/egoist/mygo/ui"
)

func linkURLByKey(links []externalSiteLink, key string) string {
	for _, lk := range links {
		if lk.labelKey == key {
			return lk.url
		}
	}
	return ""
}

func TestBuildExternalLinksAllEntityTypes(t *testing.T) {
	// 1. 物品（同时具备市场板、制作配方、垂钓属性）
	item := gamedata.ItemSummary{
		ID:           39727,
		NameCn:       "黄金灵砂",
		NameZh:       "黄金灵砂",
		NameJa:       "黄金の霊砂",
		NameEn:       "Sungilt Aethersand",
		IsMarketable: true,
		IsCraftable:  true,
		IsGatherable: true,
	}
	zhLinks := buildItemExternalLinks(item, 35501, true, i18n.LangZH)
	if len(zhLinks) == 0 || zhLinks[0].labelKey != "ctxmenu.open_huijiwiki" {
		t.Fatalf("中文界面物品首选链接应为灰机维基，实际: %+v", zhLinks)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.open_huijiwiki"); !strings.HasPrefix(got, "https://ff14.huijiwiki.com/wiki/") || !strings.Contains(got, ":") {
		t.Fatalf("物品灰机维基 URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#item/39727" {
		t.Fatalf("中文花环 URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.open_teamcraft"); got != "https://ffxivteamcraft.com/db/zh/item/39727" {
		t.Fatalf("Teamcraft URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.open_gamer_escape"); got != "https://ffxiv.gamerescape.com/wiki/Sungilt_Aethersand" {
		t.Fatalf("GamerEscape URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.open_universalis"); got != "https://universalis.app/market/39727" {
		t.Fatalf("Universalis URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.simulate_bestcraft"); got != "https://tnze.yyyy.games/#/recipe?recipeId=35501" {
		t.Fatalf("BestCraft URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.simulate_teamcraft"); got != "https://ffxivteamcraft.com/simulator/39727/35501" {
		t.Fatalf("Teamcraft 模拟器 URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.search_angler"); !strings.HasPrefix(got, "https://cn.ff14angler.com/?search=") {
		t.Fatalf("饥饿的猫 URL 异常: %s", got)
	}
	if got := linkURLByKey(zhLinks, "ctxmenu.open_ffmomola"); got != "https://fish.ffmomola.com/ng/#/wiki/fish/39727" {
		t.Fatalf("鱼糕 URL 异常: %s", got)
	}

	// 英文界面下首选应为 Garland（www.garlandtools.org），钓鱼站点应切换为 en 子域名
	enLinks := buildItemExternalLinks(item, 0, true, i18n.LangEN)
	if enLinks[0].labelKey != "ctxmenu.open_garland" || enLinks[0].url != "https://www.garlandtools.org/db/#item/39727" {
		t.Fatalf("英文界面首选应为 garlandtools.org，实际: %+v", enLinks[0])
	}
	if got := linkURLByKey(enLinks, "ctxmenu.search_angler"); got != "https://en.ff14angler.com/?search=Sungilt+Aethersand" {
		t.Fatalf("英文钓鱼站点 URL 异常: %s", got)
	}
	if linkURLByKey(enLinks, "ctxmenu.simulate_bestcraft") != "" {
		t.Fatalf("无配方物品不应出现 BestCraft 入口")
	}

	// 2. 任务（剥离私用区前缀字符）
	q := gamedata.QuestEntry{
		ID:     65575,
		NameCn: "\ue0be海之都与森之都",
		NameZh: "\ue0be海之都与森之都",
		NameEn: "\ue0beComing to Gridania",
	}
	qLinks := buildQuestExternalLinks(q, i18n.LangZH)
	if qLinks[0].labelKey != "ctxmenu.open_huijiwiki" || strings.Contains(qLinks[0].url, "%EE%80%BE") {
		t.Fatalf("任务灰机维基 URL 未剥离特殊符号或排序错误: %+v", qLinks[0])
	}
	if got := linkURLByKey(qLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#quest/65575" {
		t.Fatalf("任务花环 URL 异常: %s", got)
	}
	if got := linkURLByKey(qLinks, "ctxmenu.open_gamer_escape"); got != "https://ffxiv.gamerescape.com/wiki/Coming_to_Gridania" {
		t.Fatalf("任务 GamerEscape URL 异常: %s", got)
	}

	// 3. 理符（灰机维基使用「任务:」命名空间）
	lv := gamedata.LeveEntry{ID: 26, NameZh: "制作委托：想吃柿子！！", NameEn: "Gridania's Got Talent"}
	lvLinks := buildLeveExternalLinks(lv, i18n.LangZH)
	if got := linkURLByKey(lvLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#leve/26" {
		t.Fatalf("理符花环 URL 异常: %s", got)
	}
	if got := linkURLByKey(lvLinks, "ctxmenu.open_huijiwiki"); !strings.Contains(got, "%E4%BB%BB%E5%8A%A1:") {
		t.Fatalf("理符灰机维基应使用 任务: 前缀，实际: %s", got)
	}

	// 4. 成就
	ach := gamedata.AchievementEntry{ID: 1, NameZh: "踏遍沙斯塔夏溶洞", NameEn: "To Crush Your Enemies I"}
	achLinks := buildAchievementExternalLinks(ach, i18n.LangZH)
	if achLinks[0].labelKey != "ctxmenu.search_huijiwiki" || !strings.Contains(achLinks[0].url, "Special:Search?search=") {
		t.Fatalf("成就灰机维基应使用搜索入口，实际: %+v", achLinks[0])
	}
	if got := linkURLByKey(achLinks, "ctxmenu.open_ffxivcollect"); got != "https://ffxivcollect.com/achievements/1" {
		t.Fatalf("成就 FFXIV Collect URL 异常: %s", got)
	}
	if got := linkURLByKey(achLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#achievement/1" {
		t.Fatalf("成就花环 URL 异常: %s", got)
	}

	// 5. 副本（InstanceContent vs 非 InstanceContent）
	dutyIC := gamedata.DutyEntry{ID: 10, ContentLinkType: 1, ContentID: 4, NameZh: "天然要害沙斯塔夏溶洞", NameEn: "Sastasha"}
	dutyLinks := buildDutyExternalLinks(dutyIC, i18n.LangZH)
	if got := linkURLByKey(dutyLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#instance/4" {
		t.Fatalf("副本花环应使用 InstanceContent ID，实际: %s", got)
	}
	if got := linkURLByKey(dutyLinks, "ctxmenu.open_teamcraft"); got != "https://ffxivteamcraft.com/db/zh/instance/4" {
		t.Fatalf("副本 Teamcraft 应使用 InstanceContent ID，实际: %s", got)
	}
	dutyNonIC := gamedata.DutyEntry{ID: 500, ContentLinkType: 2, ContentID: 12, NameZh: "优雷卡", NameEn: "Eureka"}
	if linkURLByKey(buildDutyExternalLinks(dutyNonIC, i18n.LangZH), "ctxmenu.open_garland") != "" {
		t.Fatalf("非 InstanceContent 副本不应生成 Garland #instance 链接")
	}

	// 6. 坐骑 / 宠物 / 九宫幻卡
	summonItem := &gamedata.ItemSummary{ID: 26002, NameZh: "机龙魔笛", NameEn: "Omega Identification Key", IsMarketable: true}
	mountLinks := buildMountExternalLinks(gamedata.MountEntry{ID: 1, NameZh: "欧米茄", NameEn: "Omega", ItemID: 26002}, summonItem, i18n.LangZH)
	if got := linkURLByKey(mountLinks, "ctxmenu.open_ffxivcollect"); got != "https://ffxivcollect.com/mounts/1" {
		t.Fatalf("坐骑 FFXIV Collect URL 异常: %s", got)
	}
	if got := linkURLByKey(mountLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#item/26002" {
		t.Fatalf("坐骑花环应指向召唤道具，实际: %s", got)
	}
	if got := linkURLByKey(mountLinks, "ctxmenu.open_gamer_escape"); got != "https://ffxiv.gamerescape.com/wiki/Omega_%28Mount%29" {
		t.Fatalf("坐骑 GamerEscape URL 异常: %s", got)
	}
	if got := linkURLByKey(mountLinks, "ctxmenu.open_universalis"); got != "https://universalis.app/market/26002" {
		t.Fatalf("可交易坐骑召唤道具应包含 Universalis 链接，实际: %s", got)
	}

	compLinks := buildCompanionExternalLinks(gamedata.CompanionEntry{ID: 1, NameZh: "樱桃炸弹", NameEn: "Cherry Bomb"}, nil, i18n.LangEN)
	if compLinks[0].labelKey != "ctxmenu.open_ffxivcollect" || compLinks[0].url != "https://ffxivcollect.com/minions/1" {
		t.Fatalf("宠物英文主入口应为 FFXIV Collect，实际: %+v", compLinks[0])
	}
	if got := linkURLByKey(compLinks, "ctxmenu.open_gamer_escape"); got != "https://ffxiv.gamerescape.com/wiki/Cherry_Bomb_%28Minion%29" {
		t.Fatalf("宠物 GamerEscape URL 异常: %s", got)
	}

	cardLinks := buildTripleTriadExternalLinks(gamedata.TripleTriadCardEntry{ID: 1, NameZh: "渡渡鸟", NameEn: "Dodo", ItemID: 9772}, nil, i18n.LangZH)
	if got := linkURLByKey(cardLinks, "ctxmenu.open_ffxivcollect"); got != "https://ffxivcollect.com/triad/cards/1" {
		t.Fatalf("幻卡 FFXIV Collect URL 异常: %s", got)
	}
	if got := linkURLByKey(cardLinks, "ctxmenu.open_gamer_escape"); got != "https://ffxiv.gamerescape.com/wiki/Dodo_Card" {
		t.Fatalf("幻卡 GamerEscape URL 异常: %s", got)
	}

	// 7. 技能与特性
	actLinks := buildActionExternalLinks(gamedata.JobActionEntry{ID: 9, NameZh: "先锋剑", NameEn: "Fast Blade"}, i18n.LangZH)
	if got := linkURLByKey(actLinks, "ctxmenu.open_huijiwiki"); got != "https://ff14.huijiwiki.com/wiki/Action:9" {
		t.Fatalf("技能灰机维基 URL 异常: %s", got)
	}
	if got := linkURLByKey(actLinks, "ctxmenu.open_garland"); got != "https://garlandtools.cn/db/#action/9" {
		t.Fatalf("技能花环 URL 异常: %s", got)
	}

	trLinks := buildTraitExternalLinks(gamedata.JobTraitEntry{ID: 209, NameZh: "忠义精通", NameEn: "Oath Mastery"}, i18n.LangZH)
	if got := linkURLByKey(trLinks, "ctxmenu.open_huijiwiki"); got != "https://ff14.huijiwiki.com/wiki/Action:200209" {
		t.Fatalf("特性灰机维基 URL 应偏移 +200000，实际: %s", got)
	}
	if got := linkURLByKey(trLinks, "ctxmenu.open_teamcraft"); got != "https://ffxivteamcraft.com/db/zh/trait/209" {
		t.Fatalf("特性 Teamcraft URL 异常: %s", got)
	}

	// 8. 音乐（管弦乐琴）
	orchItem := &gamedata.ItemSummary{ID: 14165, NameZh: "管弦乐琴乐谱：寒风", NameEn: "A Cold Wind Orchestrion Roll", IsMarketable: true}
	orchLinks := buildMusicExternalLinks(gamedata.MusicEntry{ID: 1, Kind: gamedata.MusicKindOrchestrion, Title: "寒风", NameZh: "寒风", NameEn: "A Cold Wind", ItemID: 14165}, orchItem, i18n.LangJA)
	if got := linkURLByKey(orchLinks, "ctxmenu.open_ffxivcollect"); got != "https://ffxivcollect.com/orchestrions/1" {
		t.Fatalf("乐谱 FFXIV Collect URL 异常: %s", got)
	}
	if got := linkURLByKey(orchLinks, "ctxmenu.open_teamcraft"); got != "https://ffxivteamcraft.com/db/ja/item/14165" {
		t.Fatalf("乐谱 Teamcraft URL 异常: %s", got)
	}
	if got := linkURLByKey(orchLinks, "ctxmenu.open_gamer_escape"); got != "https://ffxiv.gamerescape.com/wiki/A_Cold_Wind_Orchestrion_Roll" {
		t.Fatalf("乐谱 GamerEscape URL 异常: %s", got)
	}
}

func TestContextMenuUIInteractionAcrossPages(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	item := gamedata.ItemSummary{
		ID:           39727,
		NameCn:       "黄金灵砂",
		NameZh:       "黄金灵砂",
		NameJa:       "黄金の霊砂",
		NameEn:       "Sungilt Aethersand",
		CategoryName: "炼金术材",
		ItemLevel:    690,
		IsMarketable: true,
		IsCraftable:  true,
	}
	quest := gamedata.QuestEntry{
		ID:     65575,
		NameCn: "海之都与森之都",
		NameZh: "海之都与森之都",
		NameEn: "Coming to Gridania",
		Level:  15,
	}
	ach := gamedata.AchievementEntry{
		ID:            1,
		NameCn:        "踏遍沙斯塔夏溶洞",
		NameZh:        "踏遍沙斯塔夏溶洞",
		NameEn:        "Mapping the Realm: Sastasha",
		Points:        10,
		KindName:      "探索",
		CategoryName:  "迷宫",
		DescriptionCn: "探索沙斯塔夏溶洞的全部区域。",
	}
	act := gamedata.JobActionEntry{
		ID:           9,
		Source:       "action",
		NameCn:       "先锋剑",
		NameZh:       "先锋剑",
		NameEn:       "Fast Blade",
		ClassJobID:   19,
		ClassJobName: "骑士",
		Level:        1,
		PrimaryJobID: 19,
	}
	tr := gamedata.JobTraitEntry{
		ID:         209,
		NameCn:     "忠义精通",
		NameZh:     "忠义精通",
		NameEn:     "Oath Mastery",
		ClassJobID: 19,
		Level:      35,
	}
	job := gamedata.JobSkillGroup{
		ID:            19,
		NameCn:        "骑士",
		Abbreviation:  "PLD",
		RoleGroup:     gamedata.JobRoleTank,
		PvEJobCount:   1,
		PvETraitCount: 1,
	}

	rowItem := make(sqpack.Row, 95)
	rowItem[9] = item.NameCn
	rowItem[10] = 20001

	store := &gamedata.Store{
		HasCN:               true,
		HasGlobal:           true,
		CNVersion:           "2026.01.01.0000.0000",
		GlobalVersion:       "2026.01.01.0000.0000",
		PrimaryVersion:      "2026.01.01.0000.0000",
		ItemsPrimary:        map[int]sqpack.Row{item.ID: rowItem},
		ItemSummaries:       []gamedata.ItemSummary{item},
		ItemSummaryByID:     map[int]gamedata.ItemSummary{item.ID: item},
		RecipesByResultItem: map[int][]int{item.ID: {35501}},
		Quests:              []gamedata.QuestEntry{quest},
		QuestByID:           map[int]gamedata.QuestEntry{quest.ID: quest},
		Achievements:        []gamedata.AchievementEntry{ach},
		AchievementByID:     map[int]gamedata.AchievementEntry{ach.ID: ach},
		JobSkillGroups:      []gamedata.JobSkillGroup{job},
		JobRosterByID: map[int]*gamedata.JobSkillRoster{
			job.ID: {
				Job:           job,
				PvEJobActions: []int{act.ID},
				PvETraits:     []gamedata.JobTraitEntry{tr},
			},
		},
		Actions:    []gamedata.JobActionEntry{act},
		ActionByID: map[int]gamedata.JobActionEntry{act.ID: act},
	}

	svc := gamedata.NewService(store)
	app.activateLangState(&langSessionCache{
		service: svc,
		status:  svc.GetSystemStatus(),
	}, false)
	app.mode = modeReady
	tt := ui.NewTester(app.View, 1366, 768)

	// 1. 物品页：右键打开菜单 -> 验证菜单项 -> 点击复制物品名
	itemRect, ok := tt.Find("黄金灵砂")
	if !ok {
		t.Fatalf("未找到物品列表行「黄金灵砂」")
	}
	tt.RightClickAt(itemRect.X+20, itemRect.Y+itemRect.H/2)
	for _, want := range []string{"复制物品名", "复制...", "加入收藏", "在灰机维基中打开", "打开于..."} {
		if !tt.HasText(want) {
			t.Fatalf("物品右键菜单缺少「%s」，当前文本: %v", want, tt.Texts())
		}
	}
	if err := tt.Click("复制物品名"); err != nil {
		t.Fatalf("点击复制物品名失败: %v", err)
	}
	if got := tt.Clipboard(); got != "黄金灵砂" {
		t.Fatalf("剪贴板内容应为「黄金灵砂」，实际: %q", got)
	}

	// 2. 物品页：再次右键 -> 点击加入收藏 -> 验证收藏状态变更
	tt.RightClickAt(itemRect.X+20, itemRect.Y+itemRect.H/2)
	if err := tt.Click("加入收藏"); err != nil {
		t.Fatalf("点击加入收藏失败: %v", err)
	}
	if !app.isFavorite(config.RecordKindItem, item.ID) {
		t.Fatalf("通过右键菜单加入收藏后物品未标记为已收藏")
	}

	// 3. 物品页：再次右键 -> 点击「在灰机维基中打开」 -> 验证打开外部链接
	tt.RightClickAt(itemRect.X+20, itemRect.Y+itemRect.H/2)
	if !tt.HasText("取消收藏") {
		t.Fatalf("已收藏物品右键菜单应切换为「取消收藏」")
	}
	if err := tt.Click("在灰机维基中打开"); err != nil {
		t.Fatalf("点击在灰机维基中打开失败: %v", err)
	}
	wantHuijiItem := huijiWikiPageURL("物品:黄金灵砂")
	if !slices.Contains(tt.OpenedURLs(), wantHuijiItem) {
		t.Fatalf("期望打开 %q，实际 OpenedURLs=%v", wantHuijiItem, tt.OpenedURLs())
	}

	// 4. 任务页：右键打开菜单并点击在灰机维基中打开
	app.navigateTab(tabQuests)
	tt.Frame()
	questRect, ok := tt.Find("海之都与森之都")
	if !ok {
		t.Fatalf("未找到任务列表行「海之都与森之都」")
	}
	tt.RightClickAt(questRect.X+20, questRect.Y+questRect.H/2)
	if !tt.HasText("在灰机维基中打开") {
		t.Fatalf("任务右键菜单未展示「在灰机维基中打开」")
	}
	if err := tt.Click("在灰机维基中打开"); err != nil {
		t.Fatalf("任务右键打开灰机维基失败: %v", err)
	}
	wantHuijiQuest := huijiWikiPageURL("任务:海之都与森之都")
	if app.lastOpenedURL != wantHuijiQuest {
		t.Fatalf("任务外部链接应为 %q，实际 %q", wantHuijiQuest, app.lastOpenedURL)
	}

	// 5. 成就页（Selectable 表格内）：右键打开菜单并点击在灰机维基中搜索
	app.navigateTab(tabAchievements)
	tt.Frame()
	achRect, ok := tt.Find("踏遍沙斯塔夏溶洞")
	if !ok {
		t.Fatalf("未找到成就表格行「踏遍沙斯塔夏溶洞」")
	}
	tt.RightClickAt(achRect.X+20, achRect.Y+achRect.H/2)
	if !tt.HasText("在灰机维基中搜索") {
		t.Fatalf("成就右键菜单未展示「在灰机维基中搜索」，当前文本: %v", tt.Texts())
	}
	if err := tt.Click("在灰机维基中搜索"); err != nil {
		t.Fatalf("成就右键打开灰机维基搜索失败: %v", err)
	}
	if !strings.HasPrefix(app.lastOpenedURL, "https://ff14.huijiwiki.com/wiki/Special:Search?search=") {
		t.Fatalf("成就外部链接异常: %q", app.lastOpenedURL)
	}

	// 6. 技能页：分别右键技能卡和特性卡验证外部链接
	app.navigateTab(tabActions)
	tt.Frame()
	actRect, ok := tt.Find("先锋剑")
	if !ok {
		t.Fatalf("未找到技能卡片「先锋剑」")
	}
	tt.RightClickAt(actRect.X+16, actRect.Y+actRect.H/2)
	if err := tt.Click("在灰机维基中打开"); err != nil {
		t.Fatalf("技能右键打开灰机维基失败: %v", err)
	}
	if app.lastOpenedURL != "https://ff14.huijiwiki.com/wiki/Action:9" {
		t.Fatalf("技能灰机维基 URL 异常: %q", app.lastOpenedURL)
	}

	app.actionPvESubTab = "trait"
	tt.Frame()
	trRect, ok := tt.Find("忠义精通")
	if !ok {
		t.Fatalf("未找到特性卡片「忠义精通」")
	}
	tt.RightClickAt(trRect.X+16, trRect.Y+trRect.H/2)
	if err := tt.Click("在灰机维基中打开"); err != nil {
		t.Fatalf("特性右键打开灰机维基失败: %v", err)
	}
	if app.lastOpenedURL != "https://ff14.huijiwiki.com/wiki/Action:200209" {
		t.Fatalf("特性灰机维基 URL 异常: %q", app.lastOpenedURL)
	}
}

func TestContextMenuPrimaryChineseFallbackWhenNameZhEmpty(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	store := &gamedata.Store{
		HasCN:       true,
		PrimaryLang: sqpack.LangChineseSimplified,
		ItemSummaryByID: map[int]gamedata.ItemSummary{
			39727: {ID: 39727, NameCn: "黄金灵砂", NameEn: "Sungilt Aethersand"},
		},
	}
	svc := gamedata.NewService(store)
	app.activateLangState(&langSessionCache{
		service: svc,
		status:  svc.GetSystemStatus(),
	}, false)

	spec := app.buildItemContextSpec(store.ItemSummaryByID[39727])
	if len(spec.links) == 0 || spec.links[0].labelKey != "ctxmenu.open_huijiwiki" {
		t.Fatalf("中文主数据下即使 NameZh 为空也应回退生成灰机维基入口，实际: %+v", spec.links)
	}
	qSpec := app.buildQuestContextSpec(gamedata.QuestEntry{ID: 65575, NameCn: "海之都与森之都", NameEn: "Coming to Gridania"})
	if len(qSpec.links) == 0 || qSpec.links[0].labelKey != "ctxmenu.open_huijiwiki" {
		t.Fatalf("中文主数据下任务也应回退生成灰机维基入口，实际: %+v", qSpec.links)
	}
}
