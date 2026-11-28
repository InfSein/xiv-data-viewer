package backup

import (
	"testing"

	"github.com/InfSein/xiv-data-viewer/internal/gamedata"
	"github.com/InfSein/xiv-data-viewer/internal/i18n"
	"github.com/InfSein/xiv-data-viewer/internal/snapshot"
)

func TestCompareVersionsDutiesAndLatestAdditions(t *testing.T) {
	oldStore := &gamedata.Store{
		HasCN:          true,
		CNVersion:      "2026.10.01.0000.0000",
		PrimaryVersion: "2026.10.01.0000.0000",
		AppLang:        i18n.LangZH,
		Duties: []gamedata.DutyEntry{
			{
				ID:                    4,
				NameCn:                "天然要害沙斯塔夏溶洞",
				NameEn:                "Sastasha",
				IconID:                61801,
				ContentTypeName:       "迷宫挑战",
				ClassJobLevelRequired: 15,
				ClassJobLevelSync:     18,
				ItemLevelRequired:     0,
				TimeLimitMin:          90,
				TotalPlayers:          4,
				AllowUndersized:       true,
				HasDutySupport:        false,
			},
			{
				ID:                    99,
				NameCn:                "旧版临时活动副本",
				IconID:                61804,
				ContentTypeName:       "讨伐歼灭战",
				ClassJobLevelRequired: 50,
				TotalPlayers:          8,
			},
		},
	}

	newStore := &gamedata.Store{
		HasCN:          true,
		CNVersion:      "2026.11.01.0000.0000",
		PrimaryVersion: "2026.11.01.0000.0000",
		AppLang:        i18n.LangZH,
		Duties: []gamedata.DutyEntry{
			{
				ID:                    4,
				NameCn:                "天然要害沙斯塔夏溶洞",
				NameEn:                "Sastasha",
				IconID:                61801,
				ContentTypeName:       "迷宫挑战",
				ClassJobLevelRequired: 15,
				ClassJobLevelSync:     18,
				ItemLevelRequired:     0,
				TimeLimitMin:          90,
				TotalPlayers:          4,
				AllowUndersized:       true,
				HasDutySupport:        true, // 新增剧情辅助器支持
				EchoStart:             10,   // 新增超越之力
			},
			{
				ID:                    1006,
				NameCn:                "光暗未来绝境战",
				NameEn:                "Futures Rewritten (Ultimate)",
				IconID:                61832,
				ContentTypeName:       "绝境战",
				ClassJobLevelRequired: 100,
				ItemLevelRequired:     730,
				TimeLimitMin:          120,
				TotalPlayers:          8,
				HighEndDuty:           true,
			},
		},
	}

	svc := NewService(newStore, t.TempDir())
	svc.RegisterMemorySnapshot(MemorySnapshot{
		Region:  snapshot.RegionCN,
		Patch:   "7.57",
		Version: "2026.10.01.0000.0000",
		Store:   oldStore,
	})

	res, err := svc.CompareVersions(VersionDiffQuery{
		Region:     snapshot.RegionCN,
		From:       "7.57",
		To:         LiveVersionID,
		EntityType: "duty",
		Page:       1,
		PageSize:   30,
	})
	if err != nil {
		t.Fatalf("副本版本对比失败: %v", err)
	}
	if res.Summary.AddedDuties != 1 || res.Summary.ModifiedDuties != 1 || res.Summary.RemovedDuties != 1 {
		t.Fatalf("副本变更统计异常: added=%d modified=%d removed=%d",
			res.Summary.AddedDuties, res.Summary.ModifiedDuties, res.Summary.RemovedDuties)
	}
	if res.TotalFiltered != 3 {
		t.Fatalf("期望筛选出 3 条副本差异，实际 %d", res.TotalFiltered)
	}

	var modEntry *DiffItemEntry
	for i := range res.Items {
		if res.Items[i].ID == 4 && res.Items[i].ChangeType == "modified" {
			modEntry = &res.Items[i]
		}
	}
	if modEntry == nil || len(modEntry.Changes) < 2 {
		t.Fatalf("期望副本 #4 检测到剧情辅助器与超越之力变更，实际 %+v", modEntry)
	}

	add, err := svc.ComputeLatestAdditions(snapshot.RegionCN)
	if err != nil || add == nil {
		t.Fatalf("ComputeLatestAdditions 失败: add=%+v err=%v", add, err)
	}
	if !add.Duties[1006] || add.Duties[4] {
		t.Fatalf("最新新增副本集合异常: %+v", add.Duties)
	}
}
