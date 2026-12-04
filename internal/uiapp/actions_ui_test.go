package uiapp

import (
	"fmt"
	"math"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/backup"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/exporter"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

func TestActionsSidebarPvEPvPFavoritesRecentAndDiff(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	brdJob := gamedata.JobSkillGroup{
		ID:              23,
		NameCn:          "吟游诗人",
		NameEn:          "Bard",
		NameJa:          "吟遊詩人",
		Abbreviation:    "BRD",
		IconID:          62123,
		ParentID:        5,
		ParentNameCn:    "弓箭手",
		RoleGroup:       gamedata.JobRoleRanged,
		HasPvP:          true,
		PvPHastePercent: 4,
		PvEBaseCount:    1,
		PvEJobCount:     2,
		PvERoleCount:    1,
		PvETraitCount:   1,
		PvPCount:        4,
	}
	crpJob := gamedata.JobSkillGroup{
		ID:           8,
		NameCn:       "刻木匠",
		NameEn:       "Carpenter",
		Abbreviation: "CRP",
		IconID:       62108,
		RoleGroup:    gamedata.JobRoleCrafter,
		HasPvP:       false,
		PvEJobCount:  1,
	}

	actHeavy := gamedata.JobActionEntry{
		ID:               97,
		Source:           "action",
		NameCn:           "强力射击",
		NameEn:           "Heavy Shot",
		IconID:           351,
		Description:      "对目标发动物理攻击 威力：160",
		ClassJobID:       5,
		ClassJobName:     "弓箭手",
		ClassJobCategory: "弓箭手 吟游诗人",
		CategoryID:       3,
		CategoryName:     "战技",
		Level:            1,
		IsPlayerAction:   true,
		CastTime100ms:    0,
		RecastTime100ms:  25,
		Range:            -1,
		EffectiveRange:   25,
		CastType:         1,
		PrimaryJobID:     23,
		ApplicableJobs:   []int{23},
	}
	actApexOld := gamedata.JobActionEntry{
		ID:               16496,
		Source:           "action",
		NameCn:           "绝峰箭",
		NameEn:           "Apex Arrow",
		IconID:           2617,
		Description:      "向目标所在方向发出直线范围物理攻击 威力：100～500",
		ClassJobID:       23,
		ClassJobName:     "吟游诗人",
		ClassJobCategory: "吟游诗人",
		CategoryID:       3,
		CategoryName:     "战技",
		Level:            80,
		IsPlayerAction:   true,
		RecastTime100ms:  25,
		Range:            25,
		EffectiveRange:   25,
		EffectRange:      25,
		CastType:         4,
		XAxisModifier:    4,
		PrimaryJobID:     23,
		ApplicableJobs:   []int{23},
	}
	actApexNew := actApexOld
	actApexNew.Description = "向目标所在方向发出直线范围物理攻击 威力：140～700"

	actBlast := gamedata.JobActionEntry{
		ID:                 25784,
		Source:             "action",
		NameCn:             "爆破箭",
		NameEn:             "Blast Arrow",
		IconID:             2620,
		Description:        "向目标所在方向发出直线范围物理攻击 威力：700",
		ClassJobID:         23,
		ClassJobName:       "吟游诗人",
		ClassJobCategory:   "吟游诗人",
		CategoryID:         3,
		CategoryName:       "战技",
		Level:              86,
		IsDerived:          true,
		RecastTime100ms:    25,
		Range:              25,
		EffectiveRange:     25,
		EffectRange:        25,
		CastType:           4,
		XAxisModifier:      4,
		PreviousActionID:   16496,
		PreviousActionName: "绝峰箭",
		PrimaryJobID:       23,
		ApplicableJobs:     []int{23},
	}
	actPeloton := gamedata.JobActionEntry{
		ID:              7557,
		Source:          "action",
		NameCn:          "速行",
		NameEn:          "Peloton",
		IconID:          830,
		Description:     "一定时间内，令自身及周围队员的移动速度提高",
		ClassJobID:      -1,
		CategoryID:      4,
		CategoryName:    "能力",
		Level:           20,
		IsRoleAction:    true,
		IsPlayerAction:  true,
		RecastTime100ms: 50,
		EffectRange:     30,
		CastType:        2,
		PrimaryJobID:    23,
		ApplicableJobs:  []int{23},
	}
	actPvPShot := gamedata.JobActionEntry{
		ID:              29391,
		Source:          "action",
		NameCn:          "强劲射击",
		NameEn:          "Powerful Shot",
		IconID:          2601,
		Description:     "对目标发动远距离物理攻击 威力：6000",
		ClassJobID:      23,
		ClassJobName:    "吟游诗人",
		CategoryID:      3,
		CategoryName:    "战技",
		IsPvP:           true,
		IsPlayerAction:  true,
		CastTime100ms:   15,
		RecastTime100ms: 25,
		Range:           25,
		EffectiveRange:  25,
		CastType:        1,
		PrimaryJobID:    23,
		ApplicableJobs:  []int{23},
	}
	actPvPLB := gamedata.JobActionEntry{
		ID:              29401,
		Source:          "action",
		NameCn:          "英雄的幻想曲",
		IconID:          2619,
		Description:     "为自身附加英雄的幻想曲状态",
		ClassJobID:      23,
		ClassJobName:    "吟游诗人",
		CategoryID:      15,
		CategoryName:    "极限技",
		IsPvP:           true,
		IsPlayerAction:  true,
		RecastTime100ms: 100,
		PrimaryJobID:    23,
		ApplicableJobs:  []int{23},
	}
	actPvPCommon := gamedata.JobActionEntry{
		ID:              29055,
		Source:          "action",
		NameCn:          "军用圣灵药",
		IconID:          29055,
		Description:     "完全恢复自身体力与魔力",
		ClassJobID:      0,
		CategoryID:      4,
		CategoryName:    "能力",
		IsPvP:           true,
		IsPlayerAction:  true,
		CastTime100ms:   45,
		RecastTime100ms: 50,
		PrimaryJobID:    23,
		ApplicableJobs:  []int{23},
	}
	actPvPRole := gamedata.JobActionEntry{
		ID:              43249,
		Source:          "action",
		NameCn:          "速度之星",
		IconID:          43249,
		Description:     "令自身及周围队员咏唱与复唱缩短10%",
		ClassJobID:      -1,
		CategoryID:      4,
		CategoryName:    "能力",
		IsPvP:           true,
		IsRoleAction:    true,
		RecastTime100ms: 450,
		EffectRange:     15,
		CastType:        2,
		PrimaryJobID:    23,
		ApplicableJobs:  []int{23},
	}
	actCraft := gamedata.JobActionEntry{
		ID:             100001,
		Source:         "craft",
		NameCn:         "制作",
		IconID:         1501,
		Description:    "推动作业进展",
		ClassJobID:     8,
		ClassJobName:   "刻木匠",
		CategoryID:     7,
		CategoryName:   "制作能力",
		Level:          1,
		IsPlayerAction: true,
		CostLabel:      "",
		PrimaryJobID:   8,
		ApplicableJobs: []int{8},
	}

	brdTrait := gamedata.JobTraitEntry{
		ID:           446,
		NameCn:       "绝峰箭效果提高",
		Level:        86,
		ClassJobID:   23,
		ClassJobName: "吟游诗人",
		Description:  "对自身附加爆破箭预备状态，该状态附加后绝峰箭变为爆破箭",
	}

	rosterBRD := &gamedata.JobSkillRoster{
		Job:                  brdJob,
		PvEBaseActions:       []int{97},
		PvEJobActions:        []int{16496, 25784},
		PvERoleActions:       []int{7557},
		PvETraits:            []gamedata.JobTraitEntry{brdTrait},
		PvPGeneralActions:    []int{29391},
		PvPLimitBreakActions: []int{29401},
		PvPCommonActions:     []int{29055},
		PvPRoleActions:       []int{43249},
	}
	rosterCRP := &gamedata.JobSkillRoster{
		Job:           crpJob,
		PvEJobActions: []int{100001},
	}

	storeV1 := &gamedata.Store{
		PrimaryVersion: "2026.10.01",
		JobSkillGroups: []gamedata.JobSkillGroup{brdJob, crpJob},
		JobRosterByID:  map[int]*gamedata.JobSkillRoster{23: rosterBRD, 8: rosterCRP},
		Actions:        []gamedata.JobActionEntry{actHeavy, actApexOld},
		ActionByID:     map[int]gamedata.JobActionEntry{97: actHeavy, 16496: actApexOld},
	}

	allV2Actions := []gamedata.JobActionEntry{
		actHeavy, actApexNew, actBlast, actPeloton, actPvPShot, actPvPLB, actPvPCommon, actPvPRole, actCraft,
	}
	v2Map := make(map[int]gamedata.JobActionEntry, len(allV2Actions))
	for _, a := range allV2Actions {
		v2Map[a.ID] = a
	}
	storeV2 := &gamedata.Store{
		PrimaryVersion: "2026.11.01",
		JobSkillGroups: []gamedata.JobSkillGroup{brdJob, crpJob},
		JobRosterByID:  map[int]*gamedata.JobSkillRoster{23: rosterBRD, 8: rosterCRP},
		Actions:        allV2Actions,
		ActionByID:     v2Map,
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

	// 1. 验证侧栏「技能」位于「数据」分组下、「幻卡」之后、「资源」之前
	ttNav, okTT := tt.Find(app.t("nav.tripletriad"))
	actNav, okAct := tt.Find(app.t("nav.actions"))
	resHdr, okRes := tt.Find(app.t("nav.section.resources"))
	if !okTT || !okAct || !okRes {
		t.Fatalf("侧边栏菜单缺失: tt=%v act=%v res=%v", okTT, okAct, okRes)
	}
	if !(ttNav.Y < actNav.Y && actNav.Y < resHdr.Y) {
		t.Fatalf("技能菜单位置异常: tt=%.1f act=%.1f res=%.1f", ttNav.Y, actNav.Y, resHdr.Y)
	}

	// 2. 点击「技能」，验证吟游诗人 PvE 分组（职业技能（弓箭手）+ 特职技能）及技能详情
	if err := tt.Click(app.t("nav.actions")); err != nil {
		t.Fatalf("点击技能导航失败: %v", err)
	}
	if app.tab != tabActions || app.selectedActionJobID != 23 {
		t.Fatalf("进入技能页状态异常: tab=%v job=%d", app.tab, app.selectedActionJobID)
	}
	if !tt.HasText("强力射击") || !tt.HasText("绝峰箭") || !tt.HasText("爆破箭") {
		t.Fatalf("未渲染吟游诗人 PvE 技能卡片: %v", tt.Texts())
	}

	// 选中「爆破箭」并校验直线范围与衍生来源跳转
	if err := tt.Click("爆破箭"); err != nil {
		t.Fatalf("点击爆破箭失败: %v", err)
	}
	if app.selectedActionID != 25784 {
		t.Fatalf("期望选中爆破箭 #25784，实际 %d", app.selectedActionID)
	}
	if !tt.HasText("直线 25米 × 4米") || !tt.HasText("25米") || !tt.HasText("2.5秒") {
		t.Fatalf("爆破箭参数渲染异常: %v", tt.Texts())
	}

	// 收藏爆破箭
	if err := tt.Click(app.t("favorites.add_btn")); err != nil {
		t.Fatalf("收藏技能失败: %v", err)
	}
	if !app.isFavorite(config.RecordKindAction, 25784) {
		t.Fatalf("爆破箭未成功加入收藏")
	}

	// 3. 切换到 PvP 技能，校验 4% 加速提示与四分组（一般/极限技相关/共通/职能）
	if err := tt.Click(app.t("actions.mode_pvp")); err != nil {
		t.Fatalf("切换 PvP 技能失败: %v", err)
	}
	if app.actionMode != "pvp" {
		t.Fatalf("期望切换至 pvp 模式，实际 %q", app.actionMode)
	}
	if !tt.HasText("强劲射击") || !tt.HasText("英雄的幻想曲") || !tt.HasText("军用圣灵药") || !tt.HasText("速度之星") {
		t.Fatalf("PvP 技能四分组渲染不完整: %v", tt.Texts())
	}
	if !tt.HasText(app.tf("actions.pvp_haste_notice", "job", "吟游诗人", "pct", "4")) {
		t.Fatalf("未显示吟游诗人 PvP 4%% 加速提示")
	}

	// 4. 在最小窗口 1024×640 下渲染无报错，且右侧详情「加入收藏/已收藏」按钮完全位于视口内不溢出
	ttSmall := ui.NewTester(app.View, 1024, 640)
	ttSmall.Frame()
	if !ttSmall.HasText("强劲射击") || !ttSmall.HasText("英雄的幻想曲") {
		t.Fatalf("1024×640 下技能界面渲染异常")
	}
	if favBtn, okFav := ttSmall.Find(app.t("favorites.add_btn")); okFav {
		if favBtn.X+favBtn.W > 1024 {
			t.Fatalf("1024×640 下右侧收藏按钮溢出视口: %+v", favBtn)
		}
	}

	// 验证 1366×768 默认宽下布局列数计算为 4 列，且 1024 下自动降为 2 列
	_, _, _, cols1366 := computeActionLayoutWidths(1114, 0, 0)
	if cols1366 != 4 {
		t.Fatalf("1366×768 默认应为 4 列，实际 %d", cols1366)
	}
	effJobs1024, effDet1024, grid1024, cols1024 := computeActionLayoutWidths(780, 0, 0)
	if effJobs1024+effDet1024+grid1024+actionSplitterGap*2 > 780.5 || cols1024 != 2 {
		t.Fatalf("1024×640 响应式布局异常: jobs=%.1f det=%.1f grid=%.1f cols=%d", effJobs1024, effDet1024, grid1024, cols1024)
	}

	// 5. 切回 PvE 并验证「最近」与「收藏」页均正确展示技能
	if err := tt.Click(app.t("nav.recent")); err != nil {
		t.Fatalf("打开最近浏览失败: %v", err)
	}
	if !tt.HasText("爆破箭") {
		t.Fatalf("最近浏览未显示爆破箭")
	}
	if err := tt.Click(app.t("nav.favorites")); err != nil {
		t.Fatalf("打开收藏页失败: %v", err)
	}
	if err := tt.Click(app.t("favorites.tab_action_a11y")); err != nil {
		t.Fatalf("切换收藏技能标签失败: %v", err)
	}
	if app.favTab != "action" || app.favSelectedActionID != 25784 {
		t.Fatalf("收藏技能标签状态异常: tab=%q sel=%d", app.favTab, app.favSelectedActionID)
	}

	// 6. 版本对比筛选「技能」并直跳详情
	if err := tt.Click(app.t("nav.diff")); err != nil {
		t.Fatalf("打开版本对比失败: %v", err)
	}
	app.diffEntity = "action"
	app.refreshDiff()
	tt.Frame()
	if app.diffRes == nil || app.diffRes.Summary.ModifiedActions != 1 || app.diffRes.Summary.AddedActions != 7 {
		t.Fatalf("版本对比技能统计异常: %+v", app.diffRes)
	}
	app.inspectDiffEntry(backup.DiffItemEntry{
		ID:         29401,
		EntityType: "action",
		ChangeType: "added",
	})
	if app.tab != tabActions || app.selectedActionID != 29401 || app.actionMode != "pvp" {
		t.Fatalf("版本对比直跳 PvP 技能失败: tab=%v id=%d mode=%q", app.tab, app.selectedActionID, app.actionMode)
	}
}

func TestActionAndTraitCardWidthsUniformAcrossIncompleteRows(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	pldJob := gamedata.JobSkillGroup{
		ID:            19,
		NameCn:        "骑士",
		NameEn:        "Paladin",
		Abbreviation:  "PLD",
		IconID:        62119,
		RoleGroup:     gamedata.JobRoleTank,
		HasPvP:        true,
		PvEJobCount:   5,
		PvETraitCount: 5,
		PvPCount:      8,
	}

	var allActions []gamedata.JobActionEntry
	actionByID := make(map[int]gamedata.JobActionEntry)
	addAct := func(id int, name string, isPvP bool) {
		e := gamedata.JobActionEntry{
			ID:              id,
			Source:          "action",
			NameCn:          name,
			Description:     "测试技能说明",
			ClassJobID:      19,
			ClassJobName:    "骑士",
			CategoryID:      3,
			CategoryName:    "战技",
			Level:           1,
			IsPvP:           isPvP,
			IsPlayerAction:  true,
			RecastTime100ms: 25,
			PrimaryJobID:    19,
			ApplicableJobs:  []int{19},
		}
		allActions = append(allActions, e)
		actionByID[id] = e
	}

	// 构造 5 个一般技能（4+1 尾行单卡）与 3 个职能技能（单行 3 卡）
	var pveIDs, pvpGenIDs, pvpRoleIDs []int
	for i := 1; i <= 5; i++ {
		id := 29000 + i
		addAct(id, fmt.Sprintf("测试技能%d", i), true)
		pvpGenIDs = append(pvpGenIDs, id)
		pveIDs = append(pveIDs, id)
	}
	for i := 1; i <= 3; i++ {
		id := 29100 + i
		addAct(id, fmt.Sprintf("职能技能%d", i), true)
		pvpRoleIDs = append(pvpRoleIDs, id)
	}

	var traits []gamedata.JobTraitEntry
	for i := 1; i <= 5; i++ {
		traits = append(traits, gamedata.JobTraitEntry{
			ID:           500 + i,
			NameCn:       fmt.Sprintf("测试特性%d", i),
			Level:        10 * i,
			ClassJobID:   19,
			ClassJobName: "骑士",
			Description:  "特性说明",
		})
	}

	roster := &gamedata.JobSkillRoster{
		Job:               pldJob,
		PvEJobActions:     pveIDs,
		PvETraits:         traits,
		PvPGeneralActions: pvpGenIDs,
		PvPRoleActions:    pvpRoleIDs,
	}
	store := &gamedata.Store{
		PrimaryVersion: "2026.11.01",
		JobSkillGroups: []gamedata.JobSkillGroup{pldJob},
		JobRosterByID:  map[int]*gamedata.JobSkillRoster{19: roster},
		Actions:        allActions,
		ActionByID:     actionByID,
	}
	svc := gamedata.NewService(store)
	app.activateLangState(&langSessionCache{
		service: svc,
		status:  svc.GetSystemStatus(),
	}, false)
	app.mode = modeReady
	app.tab = tabActions
	app.selectedActionJobID = 19
	app.actionMode = "pvp"

	tt := ui.NewTester(app.View, 1366, 768)
	tt.Frame()
	tt.Frame()

	firstCard, ok := tt.Find("测试技能1")
	if !ok {
		t.Fatalf("未找到测试技能1: %v", tt.Texts())
	}
	if firstCard.H < 40 {
		t.Fatalf("技能卡片高度异常: %+v", firstCard)
	}
	// 尾行单卡（测试技能5）与 3 卡未满行（职能技能1..3）必须与满行 4 卡宽度完全一致
	for _, label := range []string{"测试技能2", "测试技能3", "测试技能4", "测试技能5", "职能技能1", "职能技能2", "职能技能3"} {
		b, found := tt.Find(label)
		if !found {
			t.Fatalf("未找到卡片 %q", label)
		}
		if math.Abs(float64(b.W-firstCard.W)) > 0.5 {
			t.Fatalf("卡片 %q 宽度 %.2f 与首卡 %.2f 不一致", label, b.W, firstCard.W)
		}
		if b.H < 40 {
			t.Fatalf("卡片 %q 高度异常: %.2f", label, b.H)
		}
	}

	// 切换到 PvE 职业特性，校验特性卡片尾行单卡与满行 4 卡宽度一致
	app.actionMode = "pve"
	app.actionPvESubTab = "trait"
	tt.Frame()
	tt.Frame()

	firstTrait, ok := tt.Find("测试特性1")
	if !ok {
		t.Fatalf("未找到测试特性1: %v", tt.Texts())
	}
	for _, label := range []string{"测试特性2", "测试特性3", "测试特性4", "测试特性5"} {
		b, found := tt.Find(label)
		if !found {
			t.Fatalf("未找到特性卡片 %q", label)
		}
		if math.Abs(float64(b.W-firstTrait.W)) > 0.5 {
			t.Fatalf("特性卡片 %q 宽度 %.2f 与首卡 %.2f 不一致", label, b.W, firstTrait.W)
		}
		if b.H < 40 {
			t.Fatalf("特性卡片 %q 高度异常: %.2f", label, b.H)
		}
	}
}

func TestActionsExportModalInteractionAndViewport(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	pldJob := gamedata.JobSkillGroup{
		ID:            19,
		NameCn:        "骑士",
		NameEn:        "Paladin",
		Abbreviation:  "PLD",
		IconID:        62119,
		RoleGroup:     gamedata.JobRoleTank,
		HasPvP:        true,
		PvEJobCount:   2,
		PvERoleCount:  1,
		PvETraitCount: 1,
		PvPCount:      1,
	}
	actions := []gamedata.JobActionEntry{
		{ID: 9, Source: "action", NameCn: "先锋剑", IconID: 158, ClassJobID: 19, CategoryName: "战技", Level: 1, RecastTime100ms: 25, EffectiveRange: 3, CastType: 1, Description: "物理攻击"},
		{ID: 3538, Source: "action", NameCn: "沥血剑", IconID: 2506, ClassJobID: 19, CategoryName: "战技", Level: 54, RecastTime100ms: 25, EffectiveRange: 3, CastType: 1, Description: "强力攻击"},
		{ID: 7531, Source: "action", NameCn: "铁壁", IconID: 801, ClassJobID: -1, IsRoleAction: true, CategoryName: "能力", Level: 8, RecastTime100ms: 900, Description: "减伤20%"},
		{ID: 29054, Source: "action", NameCn: "神圣领域", IconID: 2508, ClassJobID: 19, IsPvP: true, CategoryName: "能力", RecastTime100ms: 300, EffectiveRange: 20, Description: "PvP 守护"},
	}
	actionByID := make(map[int]gamedata.JobActionEntry, len(actions))
	for _, a := range actions {
		actionByID[a.ID] = a
	}
	roster := &gamedata.JobSkillRoster{
		Job:               pldJob,
		PvEJobActions:     []int{9, 3538},
		PvERoleActions:    []int{7531},
		PvPGeneralActions: []int{29054},
		PvETraits: []gamedata.JobTraitEntry{
			{ID: 101, NameCn: "忠义之心", IconID: 5001, Level: 35, ClassJobID: 19, Description: "积累忠义值"},
		},
	}
	store := &gamedata.Store{
		PrimaryVersion: "2026.12.04",
		JobSkillGroups: []gamedata.JobSkillGroup{pldJob},
		JobRosterByID:  map[int]*gamedata.JobSkillRoster{19: roster},
		Actions:        actions,
		ActionByID:     actionByID,
	}
	svc := gamedata.NewService(store)
	app.activateLangState(&langSessionCache{
		service:           svc,
		actionExporterSvc: exporter.NewActionService(svc),
		status:            svc.GetSystemStatus(),
	}, false)
	app.mode = modeReady
	app.tab = tabActions
	app.selectedActionJobID = 19

	tt := ui.NewTester(app.View, 1366, 768)
	tt.Frame()

	// 点击顶栏「导出」按钮打开技能导出弹窗
	if err := tt.Click("导出"); err != nil {
		t.Fatalf("点击技能导出按钮失败: %v", err)
	}
	if !app.actionExportOpen || app.actionExportFormat != exporter.ActionExportImage || app.actionExportMode != exporter.ActionExportPvE {
		t.Fatalf("技能导出弹窗默认状态异常: open=%v fmt=%q mode=%q", app.actionExportOpen, app.actionExportFormat, app.actionExportMode)
	}
	if !tt.HasText("导出职业技能表") || !tt.HasText("完整长图：骑士_PLD_PvE_完整.png") || !tt.HasText("均匀切分：骑士_PLD_PvE_01.png（每张 ≤ 4 MB，保持技能完整）") {
		t.Fatalf("图片导出预览文案异常: %v", tt.Texts())
	}

	// 切换至 Excel 格式：应展示 .xlsx 示例与「保存 Excel」按钮
	if err := tt.Click("Excel 表格 (.xlsx)"); err != nil {
		t.Fatalf("切换 Excel 格式失败: %v", err)
	}
	if app.actionExportFormat != exporter.ActionExportExcel || !tt.HasText("文件名示例：骑士_PLD_PvE_技能表.xlsx") || !tt.HasText("保存 Excel") {
		t.Fatalf("Excel 格式弹窗展示异常: fmt=%q texts=%v", app.actionExportFormat, tt.Texts())
	}

	// 切换至「图片 + Excel」与 PvP 模式，并验证最小窗口 1024×640 下渲染无溢出报错
	if err := tt.Click("图片 + Excel"); err != nil {
		t.Fatalf("切换组合导出失败: %v", err)
	}
	if err := tt.Click("PvP 技能"); err != nil {
		t.Fatalf("切换 PvP 模式失败: %v", err)
	}
	if app.actionExportMode != exporter.ActionExportPvP || !tt.HasText("完整长图：骑士_PLD_PvP_完整.png") || !tt.HasText("文件名示例：骑士_PLD_PvP_技能表.xlsx") {
		t.Fatalf("PvP 组合导出预览异常: mode=%q texts=%v", app.actionExportMode, tt.Texts())
	}

	tt.SetSize(1024, 640)
	tt.Frame()
	if !tt.HasText("导出到目录") || !tt.HasText("打包为 ZIP") {
		t.Fatalf("1024×640 下导出弹窗底部按钮缺失: %v", tt.Texts())
	}
}
