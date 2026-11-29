package gamedata

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/InfSein/xiv-data-viewer/internal/config"
	"github.com/InfSein/xiv-data-viewer/internal/i18n"
	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
)

func TestCollectibleParsersAndSearch(t *testing.T) {
	itemSummaries := map[int]ItemSummary{
		10001: {ID: 10001, NameCn: "陆行鸟哨", IconID: 26001},
		10002: {ID: 10002, NameCn: "双人座驾笛", IconID: 26002},
		20001: {ID: 20001, NameCn: "发条陆行鸟", IconID: 27001},
		20002: {ID: 20002, NameCn: "迷你魔导装甲", IconID: 27002},
		30001: {ID: 30001, NameCn: "九宫幻卡：渡渡鸟", IconID: 27697},
		30002: {ID: 30002, NameCn: "九宫幻卡：巴哈姆特", IconID: 27698},
	}

	// 1. 测试坐骑解析
	mountIdx := buildMountData(mountLoaderInput{
		appLang: i18n.LangZH,
		mountsPrimary: makeSchemaSheet(map[int]map[string]any{
			1: {
				"Singular":     "专属陆行鸟",
				"Icon":         4001,
				"RideBGM":      101,
				"Order":        1,
				"ExtraSeats":   0,
				"IsAirborne":   false,
				"HideHeadgear": false,
			},
			2: {
				"Singular":    "雷迦利亚G型",
				"Icon":        4102,
				"RideBGM":     102,
				"MountAction": 10,
				"Order":       2,
				"ExtraSeats":  3,
				"IsAirborne":  true,
			},
			999: {
				"Singular": "",
				"Order":    -1,
			},
		}),
		mountsEn: makeSchemaSheet(map[int]map[string]any{
			1: {"Singular": "Company Chocobo"},
			2: {"Singular": "Regalia Type-G"},
		}),
		mountsJa: makeSchemaSheet(map[int]map[string]any{
			1: {"Singular": "マイチョコボ"},
			2: {"Singular": "レガリア TYPE-G"},
		}),
		mountTransients: makeSchemaSheet(map[int]map[string]any{
			1: {
				"Description":         "大国防联军配发的陆行鸟。",
				"DescriptionEnhanced": "经过严格训练的战友。",
				"Tooltip":             "咕艾！",
			},
			2: {
				"Description": "异界王子的黑色座驾。",
			},
		}),
		mountActions: makeSchemaSheet(map[int]map[string]any{
			10: {"Action[0]": 5001},
		}),
		actions: makeSchemaSheet(map[int]map[string]any{
			5001: {"Name": "车灯闪烁", "Icon": 2501},
		}),
		bgmByID: map[int]MusicEntry{
			101: {ID: 101, Title: "陆行鸟之歌", File: "music/ffxiv/BGM_Chocobo.scd", FileStem: "BGM_Chocobo"},
			102: {ID: 102, Title: "王都疾驰", File: "music/ffxiv/BGM_Regalia.scd", FileStem: "BGM_Regalia"},
		},
		mountToItem: map[int]int{
			1: 10001,
			2: 10002,
		},
		itemSummaryByID: itemSummaries,
	})

	if len(mountIdx.mounts) != 2 {
		t.Fatalf("期望解析 2 个坐骑，实际 %d", len(mountIdx.mounts))
	}
	m2 := mountIdx.mountByID[2]
	if m2.Seats != 4 || !m2.IsAirborne || m2.PortraitIconID != 68102 || m2.ItemID != 10002 || len(m2.Actions) != 1 || m2.RideBGM == nil {
		t.Fatalf("坐骑 #2 解析异常: %+v", m2)
	}

	// 2. 测试宠物解析
	compIdx := buildCompanionData(companionLoaderInput{
		appLang: i18n.LangZH,
		companionsPrimary: makeSchemaSheet(map[int]map[string]any{
			1: {
				"Singular":   "雏陆行鸟",
				"Icon":       4401,
				"Order":      1,
				"HP":         360,
				"Behavior":   1,
				"Cost":       10,
				"SkillCost":  20,
				"MinionRace": 1,
				"Battle":     true,
			},
			2: {
				"Singular":   "魔导复仇者",
				"Icon":       4502,
				"Order":      2,
				"HP":         520,
				"Behavior":   2,
				"Cost":       25,
				"SkillCost":  30,
				"MinionRace": 4,
				"Battle":     true,
			},
		}),
		companionsEn: makeSchemaSheet(map[int]map[string]any{
			1: {"Singular": "Wayward Hatchling"},
			2: {"Singular": "Clockwork Avenger"},
		}),
		companionsJa: makeSchemaSheet(map[int]map[string]any{
			1: {"Singular": "マメット・チョコボ"},
			2: {"Singular": "ミニアヴェンジャー"},
		}),
		companionTransients: makeSchemaSheet(map[int]map[string]any{
			1: {
				"Description":              "毛茸茸的陆行鸟幼雏。",
				"SpecialActionName":        "陆行鸟冲刺",
				"SpecialActionDescription": "提升自身移动速度。",
				"Attack":                   30,
				"Defense":                  25,
				"Speed":                    3,
				"MinionSkillType":          1,
				"HasAreaAttack":            false,
				"StrengthGate":             true,
			},
			2: {
				"Description":       "微型帝国机甲。",
				"SpecialActionName": "魔导加农炮",
				"Attack":            75,
				"Defense":           60,
				"Speed":             2,
				"MinionSkillType":   2,
				"HasAreaAttack":     true,
				"StrengthArcana":    true,
			},
		}),
		companionMoves: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "跟从"},
			2: {"Name": "自主"},
		}),
		minionRaces: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "动物"},
			4: {"Name": "机件"},
		}),
		minionSkillTypes: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "强化"},
			2: {"Name": "攻击"},
		}),
		companionToItem: map[int]int{
			1: 20001,
			2: 20002,
		},
		itemSummaryByID: itemSummaries,
	})

	if len(compIdx.companions) != 2 || len(compIdx.raceList) != 2 || len(compIdx.behaviorList) != 2 {
		t.Fatalf("宠物解析统计异常: comps=%d races=%d behs=%d", len(compIdx.companions), len(compIdx.raceList), len(compIdx.behaviorList))
	}
	c2 := compIdx.companionByID[2]
	if c2.PortraitIconID != 68502 || c2.RaceName != "机件" || !c2.HasAreaAttack || !c2.StrengthArcana || c2.ItemID != 20002 {
		t.Fatalf("宠物 #2 解析异常: %+v", c2)
	}

	// 3. 测试九宫幻卡解析
	if FormatTripleTriadValue(10) != "A" || FormatTripleTriadValue(7) != "7" || FormatTripleTriadValue(0) != "-" {
		t.Fatalf("FormatTripleTriadValue 异常")
	}

	enpcRow := make(sqpack.Row, 36)
	enpcRow[2] = 2293761 // TripleTriad #2293761
	ttIdx := buildTripleTriadData(tripleTriadLoaderInput{
		appLang: i18n.LangZH,
		cardsPrimary: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "渡渡鸟", "Description": "常见的无翼鸟类。"},
			2: {"Name": "巴哈姆特", "Description": "七大天龙之一。"},
		}),
		cardsEn: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "Dodo"},
			2: {"Name": "Bahamut"},
		}),
		cardsJa: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "ドードー"},
			2: {"Name": "バハムート"},
		}),
		cardResidents: makeSchemaSheet(map[int]map[string]any{
			1: {
				"Order":                 1,
				"Top":                   4,
				"Right":                 2,
				"Bottom":                3,
				"Left":                  4,
				"TripleTriadCardRarity": 1,
				"TripleTriadCardType":   0,
				"SaleValue":             100,
				"UIPriority":            0,
				"AcquisitionType":       1,
				"Acquisition":           4,
			},
			2: {
				"Order":                 12,
				"Top":                   9,
				"Right":                 5,
				"Bottom":                6,
				"Left":                  10,
				"TripleTriadCardRarity": 5,
				"TripleTriadCardType":   1,
				"SaleValue":             1500,
				"UIPriority":            1,
				"AcquisitionType":       3,
				"Acquisition":           2293761,
				"Quest":                 65536,
			},
		}),
		cardRarities: makeSchemaSheet(map[int]map[string]any{
			1: {"Stars": 1},
			5: {"Stars": 5},
		}),
		cardTypes: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "蛮神"},
		}),
		cardObtains: makeSchemaSheet(map[int]map[string]any{
			1: {"Text": 9501, "Icon": 61801},
			3: {"Text": 9502, "Icon": 61802},
		}),
		addons: makeSchemaSheet(map[int]map[string]any{
			9501: {"Text": "副本掉落"},
			9502: {"Text": "幻卡对局"},
		}),
		tripleTriads: makeSchemaSheet(map[int]map[string]any{
			2293761: {
				"ItemPossibleReward[0]": 30002,
				"PreviousQuest[0]":      65536,
				"Fee":                   30,
				"StartTime":             0,
				"EndTime":               24,
				"TripleTriadRule[0]":    1,
				"UsesRegionalRules":     true,
			},
		}),
		tripleTriadRules: makeSchemaSheet(map[int]map[string]any{
			1: {"Name": "全明牌"},
		}),
		enpcBases: map[int]sqpack.Row{
			1001234: enpcRow,
		},
		npcNames: map[int]RawNpcName{
			1001234: {Name: "金碟幻卡大师", Title: "幻卡对战"},
		},
		npcLocations: map[int]RawNpcLocation{
			1001234: {TerritoryID: 144, WorldX: 10.0, WorldZ: 20.0},
		},
		territoryTypes: map[int]sqpack.Row{
			144: {0, 0, 0, 10, 11, 12, 50},
		},
		maps: map[int]sqpack.Row{
			50: {0, 0, 0, 0, 0, 0, "g1e1/00", 200, 0.0, 0.0},
		},
		placeNames: map[int]string{
			10: "萨纳兰",
			12: "金碟游乐场",
		},
		questByID: map[int]QuestEntry{
			65536: {ID: 65536, NameCn: "九宫幻卡入门", IconID: QuestIconFeature},
		},
		dutyByID: map[int]DutyEntry{
			4: {ID: 4, NameCn: "天然要害沙斯塔夏溶洞", IconID: 61801},
		},
		cardToItem: map[int]int{
			1: 30001,
			2: 30002,
		},
		itemSummaryByID: itemSummaries,
	})

	if len(ttIdx.cards) != 2 || len(ttIdx.typeList) != 1 {
		t.Fatalf("幻卡解析异常: cards=%d types=%d", len(ttIdx.cards), len(ttIdx.typeList))
	}
	card2 := ttIdx.cardByID[2]
	if card2.PortraitIconID != 87002 || card2.IconID != 82105 || card2.CardNumberLabel != "Ex.12" || card2.Rarity != 5 || card2.Left != 10 {
		t.Fatalf("幻卡 #2 基础属性解析异常: %+v", card2)
	}
	if len(card2.Opponents) != 1 || card2.Opponents[0].NpcName != "金碟幻卡大师" || card2.Opponents[0].Fee != 30 {
		t.Fatalf("幻卡 #2 NPC 对手反查异常: %+v", card2.Opponents)
	}

	// 4. 组装 Service 验证搜索、分页定位、新增筛选、全局搜索与物品解锁反向联动
	rowItemMount := make(sqpack.Row, 95)
	rowItemMount[9] = "双人座驾笛"
	rowItemMount[10] = 26002
	rowItemComp := make(sqpack.Row, 95)
	rowItemComp[9] = "迷你魔导装甲"
	rowItemComp[10] = 27002
	rowItemTT := make(sqpack.Row, 95)
	rowItemTT[9] = "九宫幻卡：巴哈姆特"
	rowItemTT[10] = 27698

	svc := NewService(&Store{
		ItemsPrimary: map[int]sqpack.Row{
			10002: rowItemMount,
			20002: rowItemComp,
			30002: rowItemTT,
		},
		ItemSummaryByID:       itemSummaries,
		Mounts:                mountIdx.mounts,
		MountByID:             mountIdx.mountByID,
		MountByItemID:         mountIdx.mountByItem,
		Companions:            compIdx.companions,
		CompanionByID:         compIdx.companionByID,
		CompanionByItemID:     compIdx.companionByItem,
		CompanionRaceList:     compIdx.raceList,
		CompanionBehaviorList: compIdx.behaviorList,
		TripleTriadCards:      ttIdx.cards,
		TripleTriadCardByID:   ttIdx.cardByID,
		TripleTriadCardByItem: ttIdx.cardByItem,
		TripleTriadCardTypes:  ttIdx.typeList,
	})
	svc.SetLatestAdditions(&LatestPatchAdditions{
		PrevPatch:        "7.57",
		CurrentPatch:     "7.58",
		Mounts:           map[int]bool{2: true},
		Companions:       map[int]bool{2: true},
		TripleTriadCards: map[int]bool{2: true},
	})

	if res := svc.SearchMounts(MountSearchQuery{Filter: "multi_seat"}); res.Total != 1 || res.Items[0].ID != 2 {
		t.Fatalf("坐骑多人筛选失败: %+v", res)
	}
	if res := svc.SearchMounts(MountSearchQuery{NewOnly: true}); res.Total != 1 || res.Items[0].ID != 2 {
		t.Fatalf("坐骑新增筛选失败: %+v", res)
	}
	if pg, ok := svc.LocateMountPage(MountSearchQuery{PageSize: 1}, 2); !ok || pg.Page != 2 {
		t.Fatalf("LocateMountPage 失败: ok=%v page=%d", ok, pg.Page)
	}

	if res := svc.SearchCompanions(CompanionSearchQuery{Filter: "aoe"}); res.Total != 1 || res.Items[0].ID != 2 {
		t.Fatalf("宠物范围攻击筛选失败: %+v", res)
	}
	if res := svc.SearchCompanions(CompanionSearchQuery{RaceID: 4}); res.Total != 1 || res.Items[0].ID != 2 {
		t.Fatalf("宠物种族筛选失败: %+v", res)
	}
	if pg, ok := svc.LocateCompanionPage(CompanionSearchQuery{PageSize: 1}, 2); !ok || pg.Page != 2 {
		t.Fatalf("LocateCompanionPage 失败: ok=%v page=%d", ok, pg.Page)
	}

	if res := svc.SearchTripleTriadCards(TripleTriadCardSearchQuery{Filter: "ex", CardTypeID: -1}); res.Total != 1 || res.Items[0].ID != 2 {
		t.Fatalf("幻卡 EX 筛选失败: %+v", res)
	}
	if res := svc.SearchTripleTriadCards(TripleTriadCardSearchQuery{Q: "金碟幻卡大师", CardTypeID: -1}); res.Total != 1 || res.Items[0].ID != 2 {
		t.Fatalf("幻卡 NPC 对手检索失败: %+v", res)
	}
	if pg, ok := svc.LocateTripleTriadCardPage(TripleTriadCardSearchQuery{CardTypeID: -1, PageSize: 1}, 2); !ok || pg.Page != 2 {
		t.Fatalf("LocateTripleTriadCardPage 失败: ok=%v page=%d", ok, pg.Page)
	}

	if g := svc.SearchGlobal("Regalia", 10); g.TotalMatched != 1 || g.Hits[0].Kind != GlobalHitMount || g.Hits[0].ID != 2 {
		t.Fatalf("全局搜索坐骑失败: %+v", g)
	}
	if g := svc.SearchGlobal("魔导复仇者", 10); g.TotalMatched != 1 || g.Hits[0].Kind != GlobalHitCompanion || g.Hits[0].ID != 2 {
		t.Fatalf("全局搜索宠物失败: %+v", g)
	}
	if g := svc.SearchGlobal("Bahamut", 10); g.TotalMatched != 1 || g.Hits[0].Kind != GlobalHitTripleTriadCard || g.Hits[0].ID != 2 {
		t.Fatalf("全局搜索幻卡失败: %+v", g)
	}

	if det := svc.GetItemDetail(10002); det == nil || det.UnlocksMountID != 2 {
		t.Fatalf("物品解锁坐骑反查失败: %+v", det)
	}
	if det := svc.GetItemDetail(20002); det == nil || det.UnlocksCompanionID != 2 {
		t.Fatalf("物品解锁宠物反查失败: %+v", det)
	}
	if det := svc.GetItemDetail(30002); det == nil || det.UnlocksTripleTriadCardID != 2 {
		t.Fatalf("物品解锁幻卡反查失败: %+v", det)
	}
}

func TestRealCollectibleData(t *testing.T) {
	cfg := config.LoadAppConfigFromEnv(filepath.Join("..", "..", ".env"))
	resolved, err := config.ValidateAndResolve(cfg)
	if err != nil {
		t.Skipf("本地未配置可用 FF14 客户端，跳过真实坐骑/宠物/幻卡数据测试: %v", err)
	}
	schemasFS := os.DirFS(filepath.Join("..", "..", "schemas"))
	store, err := LoadGameDataStoreWithSchemas(resolved, schemasFS)
	if err != nil {
		t.Fatalf("加载游戏数据失败: %v", err)
	}
	defer store.Close()

	if len(store.Mounts) < 200 {
		t.Fatalf("期望解析至少 200 个坐骑，实际 %d", len(store.Mounts))
	}
	if len(store.Companions) < 300 {
		t.Fatalf("期望解析至少 300 个宠物，实际 %d", len(store.Companions))
	}
	if len(store.TripleTriadCards) < 300 {
		t.Fatalf("期望解析至少 300 张幻卡，实际 %d", len(store.TripleTriadCards))
	}
	if len(store.CompanionRaceList) < 4 || len(store.CompanionBehaviorList) < 3 || len(store.TripleTriadCardTypes) < 4 {
		t.Fatalf("分类筛选统计不足: races=%d behs=%d cardTypes=%d",
			len(store.CompanionRaceList), len(store.CompanionBehaviorList), len(store.TripleTriadCardTypes))
	}

	svc := NewService(store)
	m1 := svc.GetMountDetail(1)
	if m1 == nil || m1.NameCn == "" || m1.IconID <= 0 || m1.PortraitIconID <= 0 {
		t.Fatalf("真实客户端坐骑 #1 解析异常: %+v", m1)
	}
	c1 := svc.GetCompanionDetail(1)
	if c1 == nil || c1.NameCn == "" || c1.IconID <= 0 || c1.PortraitIconID <= 0 {
		t.Fatalf("真实客户端宠物 #1 解析异常: %+v", c1)
	}
	tt1 := svc.GetTripleTriadCardDetail(1)
	if tt1 == nil || tt1.NameCn == "" || tt1.PortraitIconID != 87001 || tt1.Rarity <= 0 {
		t.Fatalf("真实客户端幻卡 #1 解析异常: %+v", tt1)
	}
}
