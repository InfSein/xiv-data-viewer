package uiapp

import (
	"testing"

	"github.com/InfSein/xiv-explorer/internal/backup"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/egoist/mygo/ui"
)

func TestDutiesSidebarNavigationFavoritesRecentAndDiff(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	rowTome := make(sqpack.Row, 95)
	rowTome[9] = "亚拉戈诗学神典石"
	rowTome[20] = 999

	duty4 := gamedata.DutyEntry{
		ID:                     4,
		ShortCode:              "s1d1",
		NameCn:                 "天然要害沙斯塔夏溶洞",
		NameEn:                 "Sastasha",
		NameJa:                 "天然要害 サスタシャ浸食洞",
		Description:            "海盗盘踞的天然溶洞。",
		IconID:                 61801,
		ContentTypeID:          2,
		ContentTypeName:        "迷宫挑战",
		UICategoryName:         "迷宫挑战（重生之境）",
		ExpansionID:            0,
		ExpansionName:          "重生之境",
		PlaceName:              "沙斯塔夏溶洞",
		RegionName:             "拉诺西亚",
		ZoneName:               "西拉诺西亚",
		TerritoryID:            1036,
		ClassJobLevelRequired:  15,
		ClassJobLevelSync:      18,
		AcceptClassJobCategory: "战斗精英 魔法导师",
		PartyCount:             1,
		MembersPerParty:        4,
		TotalPlayers:           4,
		TanksPerParty:          1,
		HealersPerParty:        1,
		MeleesPerParty:         1,
		RangedPerParty:         1,
		TimeLimitMin:           90,
		AllowUndersized:        true,
		AllowMinimumIL:         true,
		AllowExplorerMode:      true,
		HasDutySupport:         true,
		Roulettes:              []string{"随机任务：练级迷宫"},
		ClearExp:               23500,
		ClearGil:               400,
		TomestoneRewards: []gamedata.DutyCurrencyReward{
			{ItemID: 28, ItemName: "亚拉戈诗学神典石", IconID: 65023, Amount: 100},
		},
		UnlockQuests: []gamedata.DutyLinkRef{
			{ID: 65536, Name: "沙斯塔夏的挑战", IconID: gamedata.QuestIconMSQ},
		},
		BGMs: []gamedata.DutyBGMRef{
			{BGMID: 10, Title: "深邃洞窟", Role: "副本音乐"},
		},
	}

	duty1006 := gamedata.DutyEntry{
		ID:                    1006,
		ShortCode:             "r7u1",
		NameCn:                "光暗未来绝境战",
		NameEn:                "Futures Rewritten (Ultimate)",
		NameJa:                "絶もうひとつの未来",
		IconID:                61832,
		ContentTypeID:         28,
		ContentTypeName:       "绝境战",
		ExpansionID:           5,
		ExpansionName:         "金曦之遗辉",
		ClassJobLevelRequired: 100,
		ItemLevelRequired:     730,
		ItemLevelSync:         735,
		FixedItemLevelSync:    true,
		PartyCount:            1,
		MembersPerParty:       8,
		TotalPlayers:          8,
		TanksPerParty:         2,
		HealersPerParty:       2,
		MeleesPerParty:        2,
		RangedPerParty:        2,
		SeparatedDpsRoles:     true,
		TimeLimitMin:          120,
		HighEndDuty:           true,
		DutyRecorderAllowed:   true,
		PrerequisiteDuties: []gamedata.DutyLinkRef{
			{ID: 4, Name: "天然要害沙斯塔夏溶洞", IconID: 61801},
		},
	}

	storeV1 := &gamedata.Store{
		PrimaryVersion: "2026.10.01",
		Duties:         []gamedata.DutyEntry{duty4},
		DutyByID:       map[int]gamedata.DutyEntry{4: duty4},
	}

	bgm10 := gamedata.MusicEntry{
		Key:    "bgm:10",
		Kind:   gamedata.MusicKindBGM,
		ID:     10,
		Title:  "深邃洞窟",
		File:   "music/ffxiv/BGM_Sastasha.scd",
		Usages: []gamedata.MusicUsage{{Kind: "duty", Role: "副本音乐", Label: "天然要害沙斯塔夏溶洞", RefID: 4}},
	}
	storeV2 := &gamedata.Store{
		PrimaryVersion: "2026.11.01",
		ItemsPrimary:   map[int]sqpack.Row{28: rowTome},
		ItemSummaries: []gamedata.ItemSummary{
			{ID: 28, NameCn: "亚拉戈诗学神典石", CategoryName: "货币", ItemLevel: 1},
		},
		ItemSummaryByID: map[int]gamedata.ItemSummary{
			28: {ID: 28, NameCn: "亚拉戈诗学神典石", CategoryName: "货币", ItemLevel: 1},
		},
		Quests: []gamedata.QuestEntry{
			{ID: 65536, NameCn: "沙斯塔夏的挑战", Level: 15, IconID: gamedata.QuestIconMSQ},
		},
		QuestByID: map[int]gamedata.QuestEntry{
			65536: {ID: 65536, NameCn: "沙斯塔夏的挑战", Level: 15, IconID: gamedata.QuestIconMSQ},
		},
		Duties: []gamedata.DutyEntry{duty4, duty1006},
		DutyByID: map[int]gamedata.DutyEntry{
			4:    duty4,
			1006: duty1006,
		},
		DutyTypeList: []gamedata.DutyTypeInfo{
			{ID: 2, Name: "迷宫挑战", IconID: 61801, Count: 1},
			{ID: 28, Name: "绝境战", IconID: 61832, Count: 1},
		},
		DutyExpansionList: []gamedata.DutyExpansionInfo{
			{ID: 0, Name: "重生之境", Count: 1},
			{ID: 5, Name: "金曦之遗辉", Count: 1},
		},
		Music:      []gamedata.MusicEntry{bgm10},
		BGMs:       []gamedata.MusicEntry{bgm10},
		MusicByKey: map[string]gamedata.MusicEntry{bgm10.Key: bgm10},
		BGMByID:    map[int]gamedata.MusicEntry{10: bgm10},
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

	// 1. 验证侧边栏「副本」位于「数据」分组下、「成就」之后、「资源」之前
	dataHdr, okD := tt.Find(app.t("nav.section.data"))
	achNav, okA := tt.Find(app.t("nav.achievements"))
	dutyNav, okDu := tt.Find(app.t("nav.duties"))
	resHdr, okR := tt.Find(app.t("nav.section.resources"))
	if !okD || !okA || !okDu || !okR {
		t.Fatalf("侧边栏菜单项缺失: %v", tt.Texts())
	}
	if !(dataHdr.Y < achNav.Y && achNav.Y < dutyNav.Y && dutyNav.Y < resHdr.Y) {
		t.Fatalf("「副本」菜单位置异常: data=%.1f ach=%.1f duty=%.1f res=%.1f", dataHdr.Y, achNav.Y, dutyNav.Y, resHdr.Y)
	}

	// 2. 点击「副本」导航，验证默认列表、筛选、收藏与最近浏览记录
	if err := tt.Click(app.t("nav.duties")); err != nil {
		t.Fatalf("点击副本导航失败: %v", err)
	}
	if app.tab != tabDuties || app.dutyRes.Total != 2 {
		t.Fatalf("打开副本页失败: tab=%v total=%d", app.tab, app.dutyRes.Total)
	}
	if err := tt.Click("光暗未来绝境战"); err != nil {
		t.Fatalf("点击副本列表项失败: %v", err)
	}
	if app.selectedDutyID != 1006 {
		t.Fatalf("期望选中副本 #1006，实际 %d", app.selectedDutyID)
	}
	if err := tt.Click(app.t("favorites.add_btn")); err != nil {
		t.Fatalf("点击收藏副本失败: %v", err)
	}
	if !app.isFavorite(config.RecordKindDuty, 1006) {
		t.Fatalf("副本 #1006 未成功加入收藏")
	}

	// 3. 在最小窗口尺寸 1024×640 下渲染无报错
	ttSmall := ui.NewTester(app.View, 1024, 640)
	if !ttSmall.HasText("光暗未来绝境战") {
		t.Fatalf("1024×640 下未正常渲染副本详情")
	}

	// 4. 验证「最近」与「收藏」页面包含副本记录并可正常渲染
	if err := tt.Click(app.t("nav.recent")); err != nil {
		t.Fatalf("打开最近浏览失败: %v", err)
	}
	if !tt.HasText("光暗未来绝境战") {
		t.Fatalf("最近浏览页面未展示副本记录")
	}
	if err := tt.Click(app.t("nav.favorites")); err != nil {
		t.Fatalf("打开收藏页失败: %v", err)
	}
	if err := tt.Click(app.t("favorites.tab_duty_a11y")); err != nil {
		t.Fatalf("切换收藏副本标签页失败: %v", err)
	}
	if app.favTab != "duty" || app.favSelectedDutyID != 1006 {
		t.Fatalf("收藏副本标签页状态异常: tab=%q sel=%d", app.favTab, app.favSelectedDutyID)
	}

	// 5. 验证版本对比「副本」分类与点击直跳副本详情
	if err := tt.Click(app.t("nav.diff")); err != nil {
		t.Fatalf("打开版本对比失败: %v", err)
	}
	app.diffEntity = "duty"
	app.refreshDiff()
	tt.Frame()
	if app.diffRes == nil || app.diffRes.Summary.AddedDuties != 1 || len(app.diffRes.Items) != 1 {
		t.Fatalf("版本对比副本差异异常: %+v", app.diffRes)
	}
	app.inspectDiffEntry(app.diffRes.Items[0])
	if app.tab != tabDuties || app.selectedDutyID != 1006 {
		t.Fatalf("从版本对比直跳副本详情失败: tab=%v id=%d", app.tab, app.selectedDutyID)
	}
}

func TestFormatDutyPartyComposition(t *testing.T) {
	app := newZHApp(t, t.TempDir())
	defer app.Close()

	cases := []struct {
		name     string
		duty     gamedata.DutyEntry
		wantMain string
		wantSub  string
	}{
		{
			name: "优雷卡自由编组公共区",
			duty: gamedata.DutyEntry{
				PartyCount:      144,
				MembersPerParty: 8,
				TotalPlayers:    144,
				FreePartyZone:   true,
				RoleIndependent: true,
			},
			wantMain: "最多 144 人（1～8人组队）",
			wantSub:  "不限职能",
		},
		{
			name: "24人团队任务固定编队",
			duty: gamedata.DutyEntry{
				PartyCount:      3,
				MembersPerParty: 8,
				TotalPlayers:    24,
				TanksPerParty:   1,
				HealersPerParty: 2,
				MeleesPerParty:  3,
				RangedPerParty:  2,
			},
			wantMain: "3×8 人（共 24 人）",
			wantSub:  "1防护 / 2治疗 / 5进攻",
		},
		{
			name: "标准4人迷宫含RoleIndependent标记仍显示职能构成",
			duty: gamedata.DutyEntry{
				PartyCount:      1,
				MembersPerParty: 4,
				TotalPlayers:    4,
				TanksPerParty:   1,
				HealersPerParty: 1,
				MeleesPerParty:  1,
				RangedPerParty:  1,
				RoleIndependent: true,
			},
			wantMain: "4 人",
			wantSub:  "1防护 / 1治疗 / 2进攻",
		},
		{
			name: "异闻迷宫区分近远DPS且含RoleIndependent标记",
			duty: gamedata.DutyEntry{
				PartyCount:        1,
				MembersPerParty:   4,
				TotalPlayers:      4,
				TanksPerParty:     1,
				HealersPerParty:   1,
				MeleesPerParty:    1,
				RangedPerParty:    1,
				SeparatedDpsRoles: true,
				RoleIndependent:   true,
			},
			wantMain: "4 人",
			wantSub:  "1防 / 1治 / 1近 / 1远",
		},
		{
			name: "单人副本无职能说明",
			duty: gamedata.DutyEntry{
				PartyCount:      1,
				MembersPerParty: 1,
				TotalPlayers:    1,
			},
			wantMain: "1 人",
			wantSub:  "",
		},
	}

	for _, tc := range cases {
		gotMain, gotSub := app.formatDutyPartyComposition(&tc.duty)
		if gotMain != tc.wantMain || gotSub != tc.wantSub {
			t.Errorf("[%s] got (%q, %q), want (%q, %q)", tc.name, gotMain, gotSub, tc.wantMain, tc.wantSub)
		}
	}
}
