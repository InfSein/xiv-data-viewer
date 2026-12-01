package gamedata

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

func TestDutyParserAndSearch(t *testing.T) {
	items := map[int]struct {
		name string
		icon int
	}{
		28: {"亚拉戈诗学神典石", 65023},
		48: {"亚拉戈数理神典石", 65107},
		49: {"亚拉戈记忆神典石", 65108},
	}

	idx := buildDutyData(dutyLoaderInput{
		appLang: i18n.LangZH,
		cfcPrimary: makeSchemaSheet(map[int]map[string]any{
			4: {
				"Name":                   "天然要害沙斯塔夏溶洞",
				"NameShort":              "沙斯塔夏溶洞",
				"ShortCode":              "s1d1",
				"LevelingRoulette":       true,
				"MentorRoulette":         true,
				"Image":                  112001,
				"Icon":                   0,
				"TerritoryType":          1036,
				"Content":                4,
				"ContentLinkType":        1,
				"ItemLevelRequired":      0,
				"ItemLevelSync":          0,
				"SortKey":                1,
				"RequiredExVersion":      0,
				"AcceptClassJobCategory": 30,
				"ContentMemberType":      2,
				"ClassJobLevelRequired":  15,
				"ClassJobLevelSync":      18,
				"ContentType":            2,
				"ContentUICategory":      6,
				"AllowUndersized":        true,
				"AllowMinimumIL":         true,
				"AllowExplorerMode":      true,
				"AllowReplacement":       true,
				"IsInDutyFinder":         true,
			},
			1006: {
				"Name":                   "光暗未来绝境战",
				"ShortCode":              "r7u1",
				"Image":                  112587,
				"Icon":                   0,
				"TerritoryType":          1238,
				"Content":                30143,
				"ContentLinkType":        1,
				"ItemLevelRequired":      730,
				"ItemLevelSync":          735,
				"FixedItemLevelSync":     true,
				"SortKey":                10,
				"RequiredExVersion":      5,
				"AcceptClassJobCategory": 31,
				"ContentMemberType":      3,
				"ClassJobLevelRequired":  100,
				"ClassJobLevelSync":      100,
				"ContentType":            28,
				"HighEndDuty":            true,
				"DutyRecorderAllowed":    true,
			},
			888: {
				"Name":                  "水晶冲突（休闲赛）",
				"Content":               5001,
				"ContentLinkType":       3,
				"RequiredExVersion":     0,
				"ContentMemberType":     4,
				"ClassJobLevelRequired": 30,
				"ContentType":           6,
				"PvP":                   true,
			},
		}),
		cfcEn: makeSchemaSheet(map[int]map[string]any{
			4:    {"Name": "Sastasha"},
			1006: {"Name": "Futures Rewritten (Ultimate)"},
		}),
		cfcJa: makeSchemaSheet(map[int]map[string]any{
			4:    {"Name": "天然要害 サスタシャ浸食洞"},
			1006: {"Name": "絶もうひとつの未来"},
		}),
		cfcTransients: makeSchemaSheet(map[int]map[string]any{
			4: {"Description": "探索海盗藏身其中的天然溶洞。"},
		}),
		contentTypes: makeSchemaSheet(map[int]map[string]any{
			2:  {"Name": "迷宫挑战", "Icon": 61801, "IconDutyFinder": 60831},
			6:  {"Name": "对战", "Icon": 61806, "IconDutyFinder": 60836},
			28: {"Name": "绝境战", "Icon": 61832, "IconDutyFinder": 60855},
		}),
		contentUICategories: makeSchemaSheet(map[int]map[string]any{
			6: {"Name": "迷宫挑战（重生之境）"},
		}),
		contentMemberTypes: makeSchemaSheet(map[int]map[string]any{
			2: {"PartyCount": 1, "MembersPerParty": 4, "TanksPerParty": 1, "HealersPerParty": 1, "MeleesPerParty": 1, "RangedPerParty": 1},
			3: {"PartyCount": 1, "MembersPerParty": 8, "TanksPerParty": 2, "HealersPerParty": 2, "MeleesPerParty": 2, "RangedPerParty": 2, "SeparatedDpsRoles": true},
			4: {"PartyCount": 2, "MembersPerParty": 5, "RoleIndependent": true},
		}),
		contentRoulettes: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "随机任务：练级迷宫", "Category": "练级迷宫"},
			9: {"Name": "随机任务：指导者任务", "Category": "指导者任务"},
		}),
		instanceContents: makeSchemaSheet(map[int]map[string]any{
			4: {
				"ContentFinderCondition": 4,
				"TimeLimitmin":           90,
				"InstanceClearExp":       23500,
				"FinalBossExp":           12925,
				"InstanceClearGil":       400,
				"BGM":                    101,
				"WinBGM":                 18,
				"AllowPhoenixDown":       true,
			},
			30143: {
				"ContentFinderCondition": 1006,
				"TimeLimitmin":           120,
				"NewPlayerBonusB":        100,
				"FinalBossCurrencyC":     30,
				"BossCurrencyB[0]":       10,
				"BGM":                    201,
				"WinBGM":                 18,
				"ReqInstance":            4,
				"InstanceContentBuff":    1,
				"WeekRestriction":        1,
			},
		}),
		instanceContentBuffs: makeSchemaSheet(map[int]map[string]any{
			1: {"EchoStart": 10, "EchoDeath": 5},
		}),
		publicContents: makeSchemaSheet(map[int]map[string]any{
			5001: {"TimeLimit": 5},
		}),
		dawnContents: makeSchemaSheet(map[int]map[string]any{
			1: {"Content": 4},
		}),
		exVersions: makeSchemaSheet(map[int]map[string]any{
			0: {"Name": "重生之境"},
			5: {"Name": "金曦之遗辉"},
		}),
		questsPrimary: makeSchemaSheet(map[int]map[string]any{
			65536: {"InstanceContentUnlock": 4},
		}),
		questByID: map[int]QuestEntry{
			65536: {ID: 65536, NameCn: "沙斯塔夏的挑战", IconID: QuestIconMSQ},
		},
		classJobCategories: map[int]string{
			30: "战斗精英 魔法导师",
			31: "战斗精英 魔法导师（限定职业除外）",
		},
		territoryTypes: map[int]sqpack.Row{
			1036: {0, 0, 0, 10, 11, 12, 50},
		},
		maps: map[int]sqpack.Row{
			50: {0, 0, 0, 0, 0, 0, "s1d1/00", 200, 0.0, 0.0},
		},
		placeNames: map[int]string{
			10: "拉诺西亚",
			12: "沙斯塔夏溶洞",
		},
		tomestoneByType: map[int]int{1: 28, 2: 48, 3: 49},
		itemMeta: func(id int) (string, int) {
			it := items[id]
			return it.name, it.icon
		},
		bgmByID: map[int]MusicEntry{
			18:  {ID: 18, Title: "胜利之歌", File: "music/ffxiv/BGM_Victory.scd", FileStem: "BGM_Victory"},
			101: {ID: 101, Title: "深邃洞窟", File: "music/ffxiv/BGM_Sastasha.scd", FileStem: "BGM_Sastasha"},
			201: {ID: 201, Title: "绝境交响", File: "music/ex5/BGM_Ultimate.scd", FileStem: "BGM_Ultimate"},
		},
	})

	if len(idx.duties) != 3 {
		t.Fatalf("期望解析 3 个副本，实际 %d", len(idx.duties))
	}

	d4 := idx.dutyByID[4]
	if d4.IconID != 61801 || !d4.HasDutySupport || d4.TimeLimitMin != 90 || d4.TotalPlayers != 4 {
		t.Fatalf("沙斯塔夏溶洞基础字段解析异常: %+v", d4)
	}
	if len(d4.Roulettes) != 2 || len(d4.UnlockQuests) != 1 || d4.UnlockQuests[0].ID != 65536 {
		t.Fatalf("沙斯塔夏随机任务/开放任务关联异常: roulettes=%v unlock=%+v", d4.Roulettes, d4.UnlockQuests)
	}
	if d4.MapLocation == nil || d4.MapLocation.MapPath != "s1d1/00" {
		t.Fatalf("沙斯塔夏地图路径解析异常: %+v", d4.MapLocation)
	}
	if len(d4.BGMs) != 2 {
		t.Fatalf("期望 2 首 BGM，实际 %+v", d4.BGMs)
	}

	d1006 := idx.dutyByID[1006]
	if !d1006.HighEndDuty || d1006.EchoStart != 10 || d1006.EchoDeath != 5 {
		t.Fatalf("光暗未来绝境战特性解析异常: %+v", d1006)
	}
	if len(d1006.TomestoneRewards) != 2 || len(d1006.BonusTomestoneRewards) != 1 {
		t.Fatalf("神典石奖励解析异常: reg=%+v bonus=%+v", d1006.TomestoneRewards, d1006.BonusTomestoneRewards)
	}
	if len(d1006.PrerequisiteDuties) != 1 || d1006.PrerequisiteDuties[0].ID != 4 {
		t.Fatalf("前置副本解析异常: %+v", d1006.PrerequisiteDuties)
	}

	svc := NewService(&Store{
		Duties:            idx.duties,
		DutyByID:          idx.dutyByID,
		DutyTypeList:      idx.typeList,
		DutyExpansionList: idx.expList,
	})
	svc.SetLatestAdditions(&LatestPatchAdditions{
		PrevPatch:    "7.57",
		CurrentPatch: "7.58",
		Duties:       map[int]bool{1006: true},
	})

	if res := svc.SearchDuties(DutySearchQuery{Filter: "highend", ExpansionID: -1}); res.Total != 1 || res.Items[0].ID != 1006 {
		t.Fatalf("高难度筛选失败: %+v", res)
	}
	if res := svc.SearchDuties(DutySearchQuery{Filter: "duty_support", ExpansionID: -1}); res.Total != 1 || res.Items[0].ID != 4 {
		t.Fatalf("剧情辅助器筛选失败: %+v", res)
	}
	if res := svc.SearchDuties(DutySearchQuery{Filter: "pvp", ExpansionID: -1}); res.Total != 1 || res.Items[0].ID != 888 {
		t.Fatalf("PvP 筛选失败: %+v", res)
	}
	if res := svc.SearchDuties(DutySearchQuery{Q: "Sastasha", ExpansionID: -1}); res.Total != 1 || res.Items[0].ID != 4 {
		t.Fatalf("英文检索失败: %+v", res)
	}
	if res := svc.SearchDuties(DutySearchQuery{NewOnly: true, ExpansionID: -1}); res.Total != 1 || res.Items[0].ID != 1006 {
		t.Fatalf("仅看新增筛选失败: %+v", res)
	}
	if global := svc.SearchGlobal("绝境战", 10); global.TotalMatched != 1 || global.Hits[0].Kind != GlobalHitDuty || global.Hits[0].ID != 1006 {
		t.Fatalf("全局搜索副本失败: %+v", global)
	}
	if pageRes, ok := svc.LocateDutyPage(DutySearchQuery{ExpansionID: -1, PageSize: 2}, 1006); !ok || pageRes.Page != 2 {
		t.Fatalf("LocateDutyPage 失败: ok=%v page=%d", ok, pageRes.Page)
	}
}

func TestDutyPlayerCountFreePartyZoneAndAlliance(t *testing.T) {
	idx := buildDutyData(dutyLoaderInput{
		appLang: i18n.LangZH,
		cfcPrimary: makeSchemaSheet(map[int]map[string]any{
			92:   {"Name": "水晶塔 古代人迷宫", "ContentMemberType": 4, "ContentType": 5},
			283:  {"Name": "禁地优雷卡 常风之地", "ContentMemberType": 19, "ContentType": 26, "ContentLinkType": 3},
			735:  {"Name": "南方博兹雅战线", "ContentMemberType": 12, "ContentType": 29, "ContentLinkType": 3},
			958:  {"Name": "金碟巨豆中心", "ContentMemberType": 32, "ContentType": 19, "ContentLinkType": 3},
			1018: {"Name": "蜃景幻界新月岛 南征之章", "ContentMemberType": 35, "ContentType": 38, "ContentLinkType": 3},
		}),
		contentMemberTypes: makeSchemaSheet(map[int]map[string]any{
			4:  {"Unknown3": 24, "PartyCount": 3, "MembersPerParty": 8, "TanksPerParty": 1, "HealersPerParty": 2, "MeleesPerParty": 3, "RangedPerParty": 2, "AllowAllianceRegistration": true},
			12: {"Unknown3": 72, "PartyCount": 72, "MembersPerParty": 8, "RoleIndependent": true, "Unknown12": true},
			19: {"Unknown3": 144, "PartyCount": 144, "MembersPerParty": 8, "RoleIndependent": true, "Unknown12": true},
			32: {"Unknown3": 24, "PartyCount": 24, "MembersPerParty": 8, "AllowAllianceRegistration": true, "RoleIndependent": true, "Unknown12": true},
			35: {"Unknown3": 72, "PartyCount": 72, "MembersPerParty": 8, "AlliancePartyCount": 6, "AllowAllianceRegistration": true, "RoleIndependent": true, "Unknown12": true},
		}),
	})

	cases := []struct {
		id              int
		wantTotal       int
		wantMembers     int
		wantFreePartyZn bool
	}{
		{92, 24, 8, false},
		{283, 144, 8, true},
		{735, 72, 8, true},
		{958, 24, 8, true},
		{1018, 72, 8, true},
	}
	for _, tc := range cases {
		d, ok := idx.dutyByID[tc.id]
		if !ok {
			t.Fatalf("未找到副本 #%d", tc.id)
		}
		if d.TotalPlayers != tc.wantTotal || d.MembersPerParty != tc.wantMembers || d.FreePartyZone != tc.wantFreePartyZn {
			t.Errorf("副本 #%d(%s) 人数解析异常: got total=%d per=%d free=%v, want total=%d per=%d free=%v",
				tc.id, d.NameCn, d.TotalPlayers, d.MembersPerParty, d.FreePartyZone, tc.wantTotal, tc.wantMembers, tc.wantFreePartyZn)
		}
	}
}

func TestRealDutyData(t *testing.T) {
	cfg := config.LoadAppConfigFromEnv(filepath.Join("..", "..", ".env"))
	resolved, err := config.ValidateAndResolve(cfg)
	if err != nil {
		t.Skipf("本地未配置可用 FF14 客户端，跳过真实副本数据测试: %v", err)
	}
	schemasFS := os.DirFS(filepath.Join("..", "..", "schemas"))
	store, err := LoadGameDataStoreWithSchemas(resolved, schemasFS)
	if err != nil {
		t.Fatalf("加载游戏数据失败: %v", err)
	}
	defer store.Close()

	if len(store.Duties) < 400 {
		t.Fatalf("期望解析至少 400 个副本，实际 %d", len(store.Duties))
	}
	if len(store.DutyTypeList) < 5 {
		t.Fatalf("期望解析多个副本类型，实际 %d", len(store.DutyTypeList))
	}
	svc := NewService(store)
	d4 := svc.GetDutyDetail(4)
	if d4 == nil || d4.NameCn == "" || d4.TimeLimitMin <= 0 || !d4.HasDutySupport {
		t.Fatalf("真实客户端副本 #4 解析异常: %+v", d4)
	}

	// 验证自由编组公共区不会将最大小队槽位数与单队人数相乘放大
	freeZoneExpectations := map[int]int{
		283:  144, // 禁地优雷卡 常风之地
		735:  72,  // 南方博兹雅战线
		958:  24,  // 金碟巨豆中心
		1018: 72,  // 蜃景幻界新月岛 南征之章
	}
	for id, wantTotal := range freeZoneExpectations {
		if d := svc.GetDutyDetail(id); d != nil {
			if d.TotalPlayers != wantTotal || d.MembersPerParty != 8 || !d.FreePartyZone {
				t.Errorf("真实副本 #%d(%s) 人数解析异常: total=%d per=%d free=%v (want total=%d per=8 free=true)",
					id, d.NameCn, d.TotalPlayers, d.MembersPerParty, d.FreePartyZone, wantTotal)
			}
		}
	}
	for _, d := range store.Duties {
		if d.TotalPlayers > 144 {
			t.Errorf("真实副本 #%d(%s) 人数规模异常偏大: total=%d party=%d per=%d free=%v",
				d.ID, d.NameCn, d.TotalPlayers, d.PartyCount, d.MembersPerParty, d.FreePartyZone)
		}
	}
}
