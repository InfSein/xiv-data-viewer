package gamedata

import (
	"context"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

func TestMatchGlossaryTermsAndAdvancedQueries(t *testing.T) {
	foodRow := make(sqpack.Row, 95)
	foodRow[30] = 101

	itemActionRow := make(sqpack.Row, 10)
	itemActionRow[4] = 844
	itemActionRow[5] = 48
	itemActionRow[6] = 501
	itemActionRow[7] = 1800

	itemFoodRow := make(sqpack.Row, 20)
	itemFoodRow[0] = 3
	itemFoodRow[1] = 27 // 暴击
	itemFoodRow[2] = true
	itemFoodRow[3] = 8
	itemFoodRow[4] = 105
	itemFoodRow[5] = 10
	itemFoodRow[6] = 132

	st := &Store{
		HasCN:     true,
		HasGlobal: true,
		BaseParams: map[int]baseParamDict{
			27: {name: "暴击"},
		},
		ItemsPrimary: map[int]sqpack.Row{
			44100: foodRow,
		},
		ItemActions: map[int]sqpack.Row{
			101: itemActionRow,
		},
		ItemFoods: map[int]sqpack.Row{
			501: itemFoodRow,
		},
		ItemSummaries: []ItemSummary{
			{
				ID:           44100,
				NameCn:       "莫古力炖菜",
				NameZh:       "莫古力炖菜",
				NameJa:       "モーグリシチュー",
				NameEn:       "Moogle Stew",
				ItemLevel:    710,
				CategoryID:   46,
				CategoryName: "餐食",
				CanBeHQ:      true,
				IsTradable:   true,
			},
			{
				ID:           1001,
				NameCn:       "低级汤",
				NameZh:       "低级汤",
				NameJa:       "スープ",
				NameEn:       "Soup",
				ItemLevel:    500,
				CategoryID:   46,
				CategoryName: "餐食",
			},
		},
		Duties: []DutyEntry{
			{
				ID:     900,
				NameCn: "永恒女王回忆战",
				NameZh: "永恒女王回忆战",
				NameJa: "極エターナルクイーン討滅戦",
				NameEn: "The Minstrel's Ballad: Sphene's Burden",
			},
		},
		Actions: []JobActionEntry{
			{
				ID:           29515,
				NameCn:       "缩地",
				NameZh:       "缩地",
				NameJa:       "縮地",
				NameEn:       "Shukuchi",
				ClassJobID:   30,
				ClassJobName: "忍者",
				IsPvP:        true,
				Description:  "附加受伤加重效果，目标受到伤害增加10%。",
			},
			{
				ID:           123,
				NameCn:       "普通斩",
				NameZh:       "普通斩",
				NameJa:       "斬撃",
				NameEn:       "Slash",
				ClassJobID:   19,
				ClassJobName: "骑士",
				IsPvP:        false,
				Description:  "发动物理攻击。",
			},
		},
	}
	svc := NewService(st)

	// 注入全量文本索引以验证跨表 Status 术语匹配
	jaIdx := NewTextSearchIndexFromRecords("ja", []TextIndexSheetInput{
		{Name: "Status", IsLocalized: true, ColNames: []string{"Name"}},
	}, []TextIndexRowInput{
		{SheetIdx: 0, RowID: 1200, SubRowID: -1, ColIdx: 0, Text: "被ダメージ上昇"},
	}, nil, nil)
	chsIdx := NewTextSearchIndexFromRecords("chs", []TextIndexSheetInput{
		{Name: "Status", IsLocalized: true, ColNames: []string{"Name"}},
	}, []TextIndexRowInput{
		{SheetIdx: 0, RowID: 1200, SubRowID: -1, ColIdx: 0, Text: "受伤加重"},
	}, nil, nil)
	svc.SetTextSearchIndex("ja", jaIdx)
	svc.SetTextSearchIndex("chs", chsIdx)

	// 1. 验证带 BBCode/Markdown 的日→中术语匹配
	src := "[b]極エターナルクイーン討滅戦[/b]の攻略では、**モーグリシチュー**を食べて`被ダメージ上昇`に注意してください。"
	gl := svc.MatchGlossaryTerms(context.Background(), src, "ja", "zh", 50)
	if !gl.UsedFullIndex {
		t.Fatalf("期望使用全量文本索引进行术语匹配")
	}
	foundMap := make(map[string]string)
	for _, term := range gl.Terms {
		foundMap[term.Source] = term.Target
	}
	if foundMap["極エターナルクイーン討滅戦"] != "永恒女王回忆战" {
		t.Fatalf("未正确匹配副本术语: %v", foundMap)
	}
	if foundMap["モーグリシチュー"] != "莫古力炖菜" {
		t.Fatalf("未正确匹配物品术语: %v", foundMap)
	}
	if foundMap["被ダメージ上昇"] != "受伤加重" {
		t.Fatalf("未正确匹配全量文本索引 Status 术语: %v", foundMap)
	}

	// 2. 验证 690+ 暴击食物高级筛选
	foodRes := svc.SearchItemsAdvanced(ItemAdvancedQuery{
		Filter:      "food",
		MinIlvl:     690,
		StatKeyword: "暴击",
	})
	if foodRes.Total != 1 || foodRes.Items[0].ID != 44100 || foodRes.Items[0].ConsumableEffect == nil {
		t.Fatalf("690+ 暴击食物筛选结果异常: %+v", foodRes)
	}

	// 3. 验证 PvP 受伤加重技能筛选
	actRes := svc.SearchActionsAdvanced(ActionAdvancedQuery{
		Mode:        "pvp",
		DescKeyword: "受伤加重",
	})
	if actRes.Total != 1 || actRes.Items[0].ID != 29515 {
		t.Fatalf("PvP 受伤加重技能筛选结果异常: %+v", actRes)
	}
}
