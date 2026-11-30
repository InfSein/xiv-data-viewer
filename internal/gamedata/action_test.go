package gamedata

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

func TestEvalActionDescription(t *testing.T) {
	rawApex := "向目标所在方向发出直线范围物理攻击　威力：<If(Equal(PlayerParameter(68),23))><If(GreaterThanOrEqualTo(PlayerParameter(72),94))>140～700<Else/>100～500</If><Else/>100～500</If>\n<If(Equal(PlayerParameter(68),23))><If(GreaterThanOrEqualTo(PlayerParameter(72),86))>追加效果：爆破箭预备\n<Else/></If><Else/></If>发动条件：灵魂之声大于等于20点"
	gotBRD100 := EvalActionDescription(rawApex, 23, 100)
	wantBRD100 := "向目标所在方向发出直线范围物理攻击　威力：140～700\n追加效果：爆破箭预备\n发动条件：灵魂之声大于等于20点"
	if gotBRD100 != wantBRD100 {
		t.Fatalf("BRD 100 级求值异常:\ngot:  %q\nwant: %q", gotBRD100, wantBRD100)
	}

	gotBRD80 := EvalActionDescription(rawApex, 23, 80)
	wantBRD80 := "向目标所在方向发出直线范围物理攻击　威力：100～500\n发动条件：灵魂之声大于等于20点"
	if gotBRD80 != wantBRD80 {
		t.Fatalf("BRD 80 级求值异常:\ngot:  %q\nwant: %q", gotBRD80, wantBRD80)
	}

	rawGather := "碎晶<If(GreaterThanOrEqualTo(PlayerParameter(68),16))><If(GreaterThanOrEqualTo(PlayerParameter(69),50))>、水晶、晶簇<Else/></If><Else/></If>的获得数增加<If(GreaterThanOrEqualTo(PlayerParameter(69),71))>3<Else/>2</If>"
	if got := EvalActionDescription(rawGather, 16, 100); got != "碎晶、水晶、晶簇的获得数增加3" {
		t.Fatalf("采集技能 PlayerParameter(69) 求值异常: %q", got)
	}
}

func TestActionParserAndSearch(t *testing.T) {
	idx := buildActionData(actionLoaderInput{
		appLang: i18n.LangZH,
		classJobs: makeSchemaSheet(map[int]map[string]any{
			5:  {"Name": "弓箭手", "Abbreviation": "ARC", "ClassJobParent": 5, "Role": 3, "JobType": 0, "UIPriority": 32, "JobIndex": 0, "BattleClassIndex": 4, "DohDolJobIndex": -1, "ClassJobCategory": 30},
			23: {"Name": "吟游诗人", "Abbreviation": "BRD", "ClassJobParent": 5, "Role": 3, "JobType": 4, "UIPriority": 31, "JobIndex": 5, "BattleClassIndex": -1, "DohDolJobIndex": -1, "ClassJobCategory": 30, "PvPActionSortRow": 8, "PvPBaseParamValue": 5, "ReplaceActionPvP": 27},
			26: {"Name": "秘术师", "Abbreviation": "ACN", "ClassJobParent": 26, "Role": 3, "JobType": 0, "UIPriority": 44, "JobIndex": 0, "BattleClassIndex": 7, "DohDolJobIndex": -1, "ClassJobCategory": 31},
			28: {"Name": "学者", "Abbreviation": "SCH", "ClassJobParent": 26, "Role": 4, "JobType": 6, "UIPriority": 13, "JobIndex": 9, "BattleClassIndex": -1, "DohDolJobIndex": -1, "ClassJobCategory": 31},
			8:  {"Name": "刻木匠", "Abbreviation": "CRP", "ClassJobParent": 8, "Role": 0, "JobType": 0, "UIPriority": 101, "JobIndex": 0, "BattleClassIndex": -1, "DohDolJobIndex": 0, "ClassJobCategory": 33},
		}),
		classJobsEn: makeSchemaSheet(map[int]map[string]any{
			23: {"Name": "bard"},
			28: {"Name": "scholar"},
			8:  {"Name": "carpenter"},
		}),
		classJobCategories: makeSchemaSheet(map[int]map[string]any{
			24:  {"Name": "吟游诗人", "BRD": true},
			50:  {"Name": "弓箭手 吟游诗人", "ARC": true, "BRD": true},
			68:  {"Name": "秘术师 召唤师 学者", "ACN": true, "SCH": true},
			69:  {"Name": "秘术师 召唤师", "ACN": true, "SCH": false},
			115: {"Name": "弓箭手 吟游诗人 机工士 舞者", "ARC": true, "BRD": true},
			123: {"Name": "吟游诗人 机工士 舞者", "BRD": true},
			85:  {"Name": "战斗精英 魔法导师 特职专用", "BRD": true, "SCH": true},
		}),
		actionCategories: makeSchemaSheet(map[int]map[string]any{
			2:  {"Name": "魔法"},
			3:  {"Name": "战技"},
			4:  {"Name": "能力"},
			7:  {"Name": "制作能力"},
			15: {"Name": "极限技"},
		}),
		actionsPrimary: makeSchemaSheet(map[int]map[string]any{
			97:    {"Name": "强力射击", "Icon": 351, "ClassJob": 5, "ClassJobCategory": 50, "ClassJobLevel": 1, "ActionCategory": 3, "Cast100ms": 0, "Recast100ms": 25, "Range": -1, "EffectRange": 0, "CastType": 1, "IsPlayerAction": true},
			16496: {"Name": "绝峰箭", "Icon": 2617, "ClassJob": 23, "ClassJobCategory": 24, "ClassJobLevel": 80, "ActionCategory": 3, "Cast100ms": 0, "Recast100ms": 25, "Range": 25, "EffectRange": 25, "CastType": 4, "XAxisModifier": 4, "IsPlayerAction": true},
			25784: {"Name": "爆破箭", "Icon": 2620, "ClassJob": 23, "ClassJobCategory": 24, "ClassJobLevel": 86, "ActionCategory": 3, "Cast100ms": 0, "Recast100ms": 25, "Range": 25, "EffectRange": 25, "CastType": 4, "XAxisModifier": 4, "IsPlayerAction": false},
			7557:  {"Name": "速行", "Icon": 830, "ClassJob": -1, "ClassJobCategory": 115, "ClassJobLevel": 20, "ActionCategory": 4, "Cast100ms": 0, "Recast100ms": 50, "Range": 0, "EffectRange": 30, "CastType": 2, "IsPlayerAction": true, "IsRoleAction": true},
			29391: {"Name": "强劲射击", "Icon": 2601, "ClassJob": 23, "ClassJobCategory": 24, "ActionCategory": 3, "Cast100ms": 15, "Recast100ms": 25, "Range": 25, "CastType": 1, "IsPlayerAction": true, "IsPvP": true},
			29401: {"Name": "英雄的幻想曲", "Icon": 2619, "ClassJob": 23, "ClassJobCategory": 24, "ActionCategory": 15, "Recast100ms": 100, "Range": 0, "CastType": 1, "IsPlayerAction": true, "IsPvP": true},
			41467: {"Name": "英雄的返场余音", "Icon": 2625, "ClassJob": 23, "ClassJobCategory": 24, "ActionCategory": 4, "Recast100ms": 10, "Range": 25, "EffectRange": 5, "CastType": 2, "IsPlayerAction": false, "IsPvP": true},
			29055: {"Name": "军用圣灵药", "Icon": 29055, "ClassJob": 0, "ClassJobCategory": 85, "ActionCategory": 4, "Cast100ms": 45, "Recast100ms": 50, "IsPlayerAction": true, "IsPvP": true},
			43249: {"Name": "速度之星", "Icon": 43249, "ClassJob": -1, "ClassJobCategory": 123, "ActionCategory": 4, "Recast100ms": 450, "EffectRange": 15, "CastType": 2, "IsPvP": true, "IsRoleAction": true},
			// 秘术师技能：仅「复生」对学者可用，宝石兽召唤不可用
			173:   {"Name": "复生", "Icon": 511, "ClassJob": 26, "ClassJobCategory": 68, "ClassJobLevel": 12, "ActionCategory": 2, "Cast100ms": 80, "Recast100ms": 25, "PrimaryCostType": 3, "PrimaryCostValue": 24, "Range": 30, "IsPlayerAction": true},
			25798: {"Name": "宝石兽召唤", "Icon": 516, "ClassJob": 26, "ClassJobCategory": 69, "ClassJobLevel": 2, "ActionCategory": 2, "IsPlayerAction": true},
			// 刻木匠的 Action 表能力技
			19297: {"Name": "崇敬", "Icon": 1995, "ClassJob": 8, "ClassJobLevel": 15, "ActionCategory": 7, "PrimaryCostType": 8, "PrimaryCostValue": 18, "IsPlayerAction": true},
		}),
		actionsEn: makeSchemaSheet(map[int]map[string]any{
			16496: {"Name": "Apex Arrow"},
			25784: {"Name": "Blast Arrow"},
		}),
		actionTransients: makeSchemaSheet(map[int]map[string]any{
			16496: {"Description": "威力：<If(Equal(PlayerParameter(68),23))>700<Else/>500</If>"},
		}),
		actionIndirections: makeSchemaSheet(map[int]map[string]any{
			75: {"Name": 25784, "PreviousComboAction": 16496, "ClassJob": 23},
		}),
		pvpActionSort: makeSchemaSubSheet(map[int][]map[string]any{
			8: {
				{"ActionType": 1, "Action": 29391, "Unknown1": 1},
				{"ActionType": 1, "Action": 29401, "Unknown1": 1},
				{"ActionType": 1, "Action": 41467, "Unknown1": 0},
				{"ActionType": 1, "Action": 29055, "Unknown1": 1},
			},
		}),
		replaceActions: makeSchemaSubSheet(map[int][]map[string]any{
			27: {
				{"Action": 29401, "ReplaceActions[0]": 41467},
			},
		}),
		pvpBaseParamValues: makeSchemaSheet(map[int]map[string]any{
			5: {"Unknown2": 96},
		}),
		craftActionsPrimary: makeSchemaSheet(map[int]map[string]any{
			100001: {"Name": "制作", "Description": "推动作业进展", "Icon": 1501, "ClassJob": 8, "ClassJobLevel": 1, "Cost": 0},
		}),
		traitsPrimary: makeSchemaSheet(map[int]map[string]any{
			17:  {"Name": "强力射击效果提高", "Level": 2, "ClassJob": 5, "ClassJobCategory": 50, "Icon": 5321},
			446: {"Name": "绝峰箭效果提高", "Level": 86, "ClassJob": 23, "ClassJobCategory": 24, "Icon": 5318},
		}),
		traitTransients: makeSchemaSheet(map[int]map[string]any{
			446: {"Description": "绝峰箭变为爆破箭"},
		}),
	})

	// 1. 应排除基职(ARC/ACN)，保留 BRD/SCH/CRP 三个主职业
	if len(idx.jobs) != 3 {
		t.Fatalf("期望 3 个可玩主职业，实际 %d: %+v", len(idx.jobs), idx.jobs)
	}
	brd := idx.rosterByID[23]
	if brd == nil {
		t.Fatal("缺少吟游诗人技能组")
	}
	if brd.Job.PvPHastePercent != 4 || !brd.Job.HasPvP {
		t.Fatalf("吟游诗人 PvP 加速或标志异常: %+v", brd.Job)
	}
	if len(brd.PvEBaseActions) != 1 || brd.PvEBaseActions[0] != 97 {
		t.Fatalf("弓箭手基职技能异常: %+v", brd.PvEBaseActions)
	}
	if len(brd.PvEJobActions) != 2 || brd.PvEJobActions[0] != 16496 || brd.PvEJobActions[1] != 25784 {
		t.Fatalf("吟游诗人特职+衍生技能异常: %+v", brd.PvEJobActions)
	}
	if len(brd.PvERoleActions) != 1 || brd.PvERoleActions[0] != 7557 {
		t.Fatalf("吟游诗人 PvE 职能技能异常: %+v", brd.PvERoleActions)
	}
	if len(brd.PvETraits) != 2 {
		t.Fatalf("吟游诗人职业特性数量异常: %d", len(brd.PvETraits))
	}
	if len(brd.PvPGeneralActions) != 1 || len(brd.PvPLimitBreakActions) != 2 || len(brd.PvPCommonActions) != 1 || len(brd.PvPRoleActions) != 1 {
		t.Fatalf("吟游诗人 PvP 四分组异常: gen=%v lb=%v com=%v role=%v",
			brd.PvPGeneralActions, brd.PvPLimitBreakActions, brd.PvPCommonActions, brd.PvPRoleActions)
	}

	// 2. 校验远程默认射程(-1 -> 25m)、动态描述求值与衍生关联
	heavy := idx.actionByID[97]
	if heavy.EffectiveRange != 25 {
		t.Fatalf("强力射击默认射程应为 25m，实际 %d", heavy.EffectiveRange)
	}
	apex := idx.actionByID[16496]
	if apex.Description != "威力：700" {
		t.Fatalf("绝峰箭条件描述求值异常: %q", apex.Description)
	}
	if len(apex.DerivedActions) != 1 || apex.DerivedActions[0].ID != 25784 || apex.DerivedActions[0].Name != "爆破箭" {
		t.Fatalf("绝峰箭正向衍生关联异常: %+v", apex.DerivedActions)
	}
	if brd.Job.NameEn != "Bard" {
		t.Fatalf("吟游诗人英文职业名应首字母大写为 Bard，实际 %q", brd.Job.NameEn)
	}
	blast := idx.actionByID[25784]
	if !blast.IsDerived || blast.PreviousActionID != 16496 || blast.PreviousActionName != "绝峰箭" {
		t.Fatalf("爆破箭衍生关联异常: %+v", blast)
	}

	// 3. 校验学者仅继承秘术师的「复生」，不继承「宝石兽召唤」
	sch := idx.rosterByID[28]
	if sch == nil || len(sch.PvEBaseActions) != 1 || sch.PvEBaseActions[0] != 173 {
		t.Fatalf("学者基职过滤异常: %+v", sch)
	}
	if idx.actionByID[173].CostLabel != "2400 MP" {
		t.Fatalf("复生 MP 消耗格式化异常: %q", idx.actionByID[173].CostLabel)
	}

	// 4. 校验刻木匠合并 CraftAction + Action
	crp := idx.rosterByID[8]
	if crp == nil || len(crp.PvEJobActions) != 2 {
		t.Fatalf("刻木匠技能合并异常: %+v", crp)
	}

	// 5. 校验服务查询与全局搜索
	svc := NewService(&Store{
		JobSkillGroups: idx.jobs,
		JobRosterByID:  idx.rosterByID,
		Actions:        idx.actions,
		ActionByID:     idx.actionByID,
	})
	res := svc.SearchActions(ActionSearchQuery{Q: "Apex"})
	if res.Total != 1 || res.Items[0].ID != 16496 {
		t.Fatalf("SearchActions 英文匹配异常: %+v", res)
	}
	gres := svc.SearchGlobal("爆破箭", 20)
	if gres.TotalMatched != 1 || gres.Hits[0].Kind != GlobalHitAction || gres.Hits[0].ID != 25784 {
		t.Fatalf("SearchGlobal 技能匹配异常: %+v", gres)
	}
}

func TestActionRealClientBardVerification(t *testing.T) {
	cfg := config.LoadAppConfigFromEnv(filepath.Join("..", "..", ".env"))
	cnPath := cfg.CNPath
	if cnPath == "" {
		t.Skip("未配置 FFXIV_CN_PATH，跳过真实客户端技能验证")
	}
	gameDir := filepath.Join(cnPath, "game")
	if _, err := os.Stat(gameDir); err != nil {
		t.Skip("本地客户端目录不存在，跳过")
	}
	r := sqpack.NewGameReader(gameDir)
	defer r.Close()
	schemas := os.DirFS(filepath.Join("..", "..", "schemas"))
	lang := sqpack.LangChineseSimplified

	load := func(name string, fields []string) *sqpack.SchemaSheet {
		s, err := sqpack.LoadSheetWithSchema(r, schemas, name, lang, fields)
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", name, err)
		}
		return s
	}
	loadSub := func(name string) *sqpack.SchemaSubrowSheet {
		s, err := sqpack.LoadSubrowSheetWithSchema(r, schemas, name, lang)
		if err != nil {
			t.Fatalf("读取子行表 %s 失败: %v", name, err)
		}
		return s
	}

	idx := buildActionData(actionLoaderInput{
		appLang:             i18n.LangZH,
		classJobs:           load("ClassJob", classJobSkillNeededFields),
		classJobCategories:  load("ClassJobCategory", nil),
		actionsPrimary:      load("Action", actionNeededFields),
		actionTransients:    load("ActionTransient", []string{"Description"}),
		actionCategories:    load("ActionCategory", []string{"Name"}),
		actionIndirections:  load("ActionIndirection", []string{"Name", "PreviousComboAction", "ClassJob"}),
		classJobActionUI:    loadSub("ClassJobActionUI"),
		replaceActions:      loadSub("ReplaceAction"),
		pvpActionSort:       loadSub("PvPActionSort"),
		pvpBaseParamValues:  load("PvPBaseParamValue", []string{"Unknown2"}),
		traitsPrimary:       load("Trait", traitNeededFields),
		traitTransients:     load("TraitTransient", []string{"Description"}),
		craftActionsPrimary: load("CraftAction", craftActionNeededFields),
		aozActions:          load("AozAction", aozActionNeededFields),
		aozTransients:       load("AozActionTransient", aozActionTransientNeededFields),
	})

	brd := idx.rosterByID[23]
	if brd == nil {
		t.Fatal("真实客户端未解析到吟游诗人")
	}
	if len(brd.PvEBaseActions) != 10 {
		t.Fatalf("吟游诗人职业技能(弓箭手)期望 10 个，实际 %d", len(brd.PvEBaseActions))
	}
	if len(brd.PvEJobActions) != 24 {
		t.Fatalf("吟游诗人特职技能期望 24 个（含爆破箭），实际 %d", len(brd.PvEJobActions))
	}
	if len(brd.PvPGeneralActions) != 8 || len(brd.PvPLimitBreakActions) != 2 || len(brd.PvPCommonActions) != 5 || len(brd.PvPRoleActions) != 3 {
		t.Fatalf("吟游诗人 PvP 技能分组期望 8/2/5/3，实际 %d/%d/%d/%d",
			len(brd.PvPGeneralActions), len(brd.PvPLimitBreakActions), len(brd.PvPCommonActions), len(brd.PvPRoleActions))
	}
	for _, id := range brd.PvPRoleActions {
		if idx.actionByID[id].IsDerived {
			t.Fatalf("PvP 职能技能 #%d (%s) 不应被标记为衍生技能", id, idx.actionByID[id].NameCn)
		}
	}
	if brd.Job.PvPHastePercent != 4 {
		t.Fatalf("吟游诗人 PvP 加速期望 4%%，实际 %d%%", brd.Job.PvPHastePercent)
	}
}
