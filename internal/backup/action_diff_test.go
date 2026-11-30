package backup

import (
	"testing"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/snapshot"
)

func TestActionVersionDiffAndLatestAdditions(t *testing.T) {
	oldStore := &gamedata.Store{
		AppLang: i18n.LangZH,
		HasCN:   true,
		Actions: []gamedata.JobActionEntry{
			{
				ID:              16496,
				NameCn:          "绝峰箭",
				NameEn:          "Apex Arrow",
				IconID:          2617,
				ClassJobName:    "吟游诗人",
				CategoryName:    "战技",
				Level:           80,
				CastTime100ms:   0,
				RecastTime100ms: 25,
				EffectiveRange:  25,
				EffectRange:     25,
				CastType:        4,
				XAxisModifier:   4,
				Description:     "向目标所在方向发出直线范围物理攻击 威力：100～500",
			},
			{
				ID:              99999,
				NameCn:          "旧技能",
				IconID:          100,
				ClassJobName:    "吟游诗人",
				CategoryName:    "能力",
				Level:           50,
				RecastTime100ms: 600,
			},
		},
	}

	newStore := &gamedata.Store{
		AppLang:   i18n.LangZH,
		HasCN:     true,
		CNVersion: "2026.11.01.0000.0000",
		Actions: []gamedata.JobActionEntry{
			{
				ID:              16496,
				NameCn:          "绝峰箭",
				NameEn:          "Apex Arrow",
				IconID:          2617,
				ClassJobName:    "吟游诗人",
				CategoryName:    "战技",
				Level:           80,
				CastTime100ms:   0,
				RecastTime100ms: 25,
				EffectiveRange:  25,
				EffectRange:     25,
				CastType:        4,
				XAxisModifier:   4,
				Description:     "向目标所在方向发出直线范围物理攻击 威力：140～700",
			},
			{
				ID:              36977,
				NameCn:          "光明神的返场余音",
				NameEn:          "Radiant Encore",
				IconID:          2625,
				ClassJobName:    "吟游诗人",
				CategoryName:    "战技",
				Level:           100,
				RecastTime100ms: 25,
				EffectiveRange:  25,
				EffectRange:     5,
				CastType:        2,
				Description:     "对目标及其周围敌人发动物理攻击",
			},
		},
	}

	svc := NewService(newStore, t.TempDir())
	svc.RegisterMemorySnapshot(MemorySnapshot{
		Region:  snapshot.RegionCN,
		Patch:   "7.55",
		Version: "2026.10.01.0000.0000",
		Store:   oldStore,
	})

	resp, err := svc.CompareVersions(VersionDiffQuery{
		Region:     snapshot.RegionCN,
		From:       "7.55",
		To:         LiveVersionID,
		EntityType: "action",
		Filter:     "all",
		Page:       1,
		PageSize:   50,
	})
	if err != nil {
		t.Fatalf("CompareVersions(action) 失败: %v", err)
	}
	if resp.Summary.AddedActions != 1 || resp.Summary.ModifiedActions != 1 || resp.Summary.RemovedActions != 1 {
		t.Fatalf("技能变更汇总异常: %+v", resp.Summary)
	}
	if len(resp.Items) != 3 {
		t.Fatalf("期望 3 条技能差异，实际 %d", len(resp.Items))
	}

	add, err := svc.ComputeLatestAdditions(snapshot.RegionCN)
	if err != nil {
		t.Fatalf("ComputeLatestAdditions 失败: %v", err)
	}
	if add == nil || !add.Actions[36977] || add.Actions[16496] {
		t.Fatalf("最新版本新增技能识别异常: %+v", add)
	}
}
