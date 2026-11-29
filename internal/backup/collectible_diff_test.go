package backup

import (
	"testing"

	"github.com/InfSein/xiv-data-viewer/internal/gamedata"
	"github.com/InfSein/xiv-data-viewer/internal/i18n"
	"github.com/InfSein/xiv-data-viewer/internal/snapshot"
)

func TestCompareVersionsCollectiblesAndLatestAdditions(t *testing.T) {
	oldStore := &gamedata.Store{
		HasCN:          true,
		CNVersion:      "2026.10.01.0000.0000",
		PrimaryVersion: "2026.10.01.0000.0000",
		AppLang:        i18n.LangZH,
		Mounts: []gamedata.MountEntry{
			{
				ID:         1,
				NameCn:     "专属陆行鸟",
				IconID:     4001,
				Seats:      1,
				IsAirborne: false,
				ItemID:     10001,
				ItemName:   "陆行鸟哨",
			},
			{
				ID:     9,
				NameCn: "旧版测试坐骑",
				IconID: 4009,
				Seats:  1,
			},
		},
		Companions: []gamedata.CompanionEntry{
			{
				ID:           1,
				NameCn:       "雏陆行鸟",
				IconID:       4401,
				RaceName:     "动物",
				BehaviorName: "跟从",
				Cost:         10,
				HP:           360,
				Attack:       30,
				Defense:      25,
				Speed:        3,
			},
			{
				ID:       9,
				NameCn:   "旧版测试宠物",
				IconID:   4409,
				RaceName: "玩偶",
			},
		},
		TripleTriadCards: []gamedata.TripleTriadCardEntry{
			{
				ID:              1,
				NameCn:          "渡渡鸟",
				IconID:          82101,
				CardNumberLabel: "No.001",
				Rarity:          1,
				Top:             4,
				Right:           2,
				Bottom:          3,
				Left:            4,
				SaleValue:       100,
			},
			{
				ID:              9,
				NameCn:          "旧版测试幻卡",
				IconID:          82102,
				CardNumberLabel: "No.009",
				Rarity:          2,
			},
		},
	}

	newStore := &gamedata.Store{
		HasCN:          true,
		CNVersion:      "2026.11.01.0000.0000",
		PrimaryVersion: "2026.11.01.0000.0000",
		AppLang:        i18n.LangZH,
		Mounts: []gamedata.MountEntry{
			{
				ID:         1,
				NameCn:     "专属陆行鸟",
				IconID:     4001,
				Seats:      2,
				IsAirborne: true,
				ItemID:     10001,
				ItemName:   "陆行鸟哨",
			},
			{
				ID:         2,
				NameCn:     "雷迦利亚G型",
				IconID:     4102,
				Seats:      4,
				IsAirborne: true,
			},
		},
		Companions: []gamedata.CompanionEntry{
			{
				ID:           1,
				NameCn:       "雏陆行鸟",
				IconID:       4401,
				RaceName:     "动物",
				BehaviorName: "自主",
				Cost:         10,
				HP:           400,
				Attack:       35,
				Defense:      25,
				Speed:        3,
			},
			{
				ID:       2,
				NameCn:   "魔导复仇者",
				IconID:   4502,
				RaceName: "机件",
				Cost:     25,
				HP:       520,
			},
		},
		TripleTriadCards: []gamedata.TripleTriadCardEntry{
			{
				ID:              1,
				NameCn:          "渡渡鸟",
				IconID:          82101,
				CardNumberLabel: "No.001",
				Rarity:          2,
				Top:             5,
				Right:           2,
				Bottom:          3,
				Left:            4,
				SaleValue:       300,
			},
			{
				ID:              2,
				NameCn:          "巴哈姆特",
				IconID:          82105,
				CardNumberLabel: "EX.12",
				Rarity:          5,
				CardTypeName:    "蛮神",
				Top:             9,
				Right:           5,
				Bottom:          6,
				Left:            10,
				SaleValue:       1500,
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

	// 1. 坐骑 Diff
	mRes, err := svc.CompareVersions(VersionDiffQuery{
		Region:     snapshot.RegionCN,
		From:       "7.57",
		To:         LiveVersionID,
		EntityType: "mount",
		Page:       1,
		PageSize:   30,
	})
	if err != nil {
		t.Fatalf("坐骑版本对比失败: %v", err)
	}
	if mRes.Summary.AddedMounts != 1 || mRes.Summary.ModifiedMounts != 1 || mRes.Summary.RemovedMounts != 1 || mRes.TotalFiltered != 3 {
		t.Fatalf("坐骑变更统计异常: summary=%+v total=%d", mRes.Summary, mRes.TotalFiltered)
	}

	// 2. 宠物 Diff
	cRes, err := svc.CompareVersions(VersionDiffQuery{
		Region:     snapshot.RegionCN,
		From:       "7.57",
		To:         LiveVersionID,
		EntityType: "companion",
		Page:       1,
		PageSize:   30,
	})
	if err != nil {
		t.Fatalf("宠物版本对比失败: %v", err)
	}
	if cRes.Summary.AddedCompanions != 1 || cRes.Summary.ModifiedCompanions != 1 || cRes.Summary.RemovedCompanions != 1 || cRes.TotalFiltered != 3 {
		t.Fatalf("宠物变更统计异常: summary=%+v total=%d", cRes.Summary, cRes.TotalFiltered)
	}

	// 3. 幻卡 Diff
	ttRes, err := svc.CompareVersions(VersionDiffQuery{
		Region:     snapshot.RegionCN,
		From:       "7.57",
		To:         LiveVersionID,
		EntityType: "tripletriad",
		Page:       1,
		PageSize:   30,
	})
	if err != nil {
		t.Fatalf("幻卡版本对比失败: %v", err)
	}
	if ttRes.Summary.AddedTripleTriadCards != 1 || ttRes.Summary.ModifiedTripleTriadCards != 1 || ttRes.Summary.RemovedTripleTriadCards != 1 || ttRes.TotalFiltered != 3 {
		t.Fatalf("幻卡变更统计异常: summary=%+v total=%d", ttRes.Summary, ttRes.TotalFiltered)
	}

	// 4. 最新版本新增集合
	add, err := svc.ComputeLatestAdditions(snapshot.RegionCN)
	if err != nil || add == nil {
		t.Fatalf("ComputeLatestAdditions 失败: add=%+v err=%v", add, err)
	}
	if !add.Mounts[2] || add.Mounts[1] {
		t.Fatalf("坐骑新增集合异常: %+v", add.Mounts)
	}
	if !add.Companions[2] || add.Companions[1] {
		t.Fatalf("宠物新增集合异常: %+v", add.Companions)
	}
	if !add.TripleTriadCards[2] || add.TripleTriadCards[1] {
		t.Fatalf("幻卡新增集合异常: %+v", add.TripleTriadCards)
	}
}
