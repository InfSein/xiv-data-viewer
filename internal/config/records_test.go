package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUserRecordsRecentCapDedupeAndPersistence(t *testing.T) {
	tmp := t.TempDir()

	rec, err := LoadUserRecords(tmp)
	if err != nil {
		t.Fatalf("加载空历史记录不应报错: %v", err)
	}
	if len(rec.Recent) != 0 || len(rec.Favorites) != 0 {
		t.Fatalf("首次加载应为空: %+v", rec)
	}

	baseTime := time.Unix(1700000000, 0)
	for i := 1; i <= 550; i++ {
		kind := RecordKindItem
		switch i % 3 {
		case 1:
			kind = RecordKindQuest
		case 2:
			kind = RecordKindLeve
		}
		if ok := rec.RecordRecent(kind, i, baseTime.Add(time.Duration(i)*time.Second)); !ok {
			t.Fatalf("记录第 %d 条失败", i)
		}
	}
	if len(rec.Recent) != MaxRecentRecords {
		t.Fatalf("最近记录上限应为 %d，实际: %d", MaxRecentRecords, len(rec.Recent))
	}
	if rec.Recent[0].ID != 550 || rec.Recent[len(rec.Recent)-1].ID != 51 {
		t.Fatalf("最近记录顺序或淘汰范围异常: first=%+v last=%+v", rec.Recent[0], rec.Recent[len(rec.Recent)-1])
	}

	// 成就类型不得写入“最近”列表
	if rec.RecordRecent(RecordKindAchievement, 99, baseTime) {
		t.Fatalf("成就类型不应记录到最近浏览列表")
	}

	// 重新打开已存在的旧记录应去重并置顶
	target := rec.Recent[42]
	rec.RecordRecent(target.Kind, target.ID, baseTime.Add(1000*time.Second))
	if len(rec.Recent) != MaxRecentRecords {
		t.Fatalf("去重置顶后长度仍应为 %d，实际: %d", MaxRecentRecords, len(rec.Recent))
	}
	if rec.Recent[0].Kind != target.Kind || rec.Recent[0].ID != target.ID {
		t.Fatalf("去重置顶失败: got=%+v want=%+v", rec.Recent[0], target)
	}
	dupCount := 0
	for _, r := range rec.Recent {
		if r.Kind == target.Kind && r.ID == target.ID {
			dupCount++
		}
	}
	if dupCount != 1 {
		t.Fatalf("去重后出现重复条目 count=%d", dupCount)
	}

	// 收藏切换覆盖物品、任务、理符、成就四类
	favTargets := []HistoryRecord{
		{Kind: RecordKindItem, ID: 44099},
		{Kind: RecordKindQuest, ID: 65536},
		{Kind: RecordKindLeve, ID: 201},
		{Kind: RecordKindAchievement, ID: 1001},
	}
	for i, ft := range favTargets {
		fav, changed := rec.ToggleFavorite(ft.Kind, ft.ID, baseTime.Add(time.Duration(i)*time.Minute))
		if !fav || !changed || !rec.IsFavorite(ft.Kind, ft.ID) {
			t.Fatalf("添加收藏失败: %+v fav=%v changed=%v", ft, fav, changed)
		}
	}

	// 持久化并重新读取校验
	if err := SaveUserRecords(tmp, rec); err != nil {
		t.Fatalf("保存历史与收藏记录失败: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "history.json")); err != nil {
		t.Fatalf("持久化文件不存在: %v", err)
	}
	reloaded, err := LoadUserRecords(tmp)
	if err != nil {
		t.Fatalf("重新加载历史与收藏记录失败: %v", err)
	}
	if len(reloaded.Recent) != MaxRecentRecords || len(reloaded.Favorites) != len(favTargets) {
		t.Fatalf("持久化前后数量不一致: recent=%d fav=%d", len(reloaded.Recent), len(reloaded.Favorites))
	}

	// 取消收藏、单条移除与清空最近记录
	fav, changed := reloaded.ToggleFavorite(RecordKindAchievement, 1001, baseTime)
	if fav || !changed || reloaded.IsFavorite(RecordKindAchievement, 1001) {
		t.Fatalf("取消收藏失败")
	}
	if !reloaded.RemoveRecent(target.Kind, target.ID) || len(reloaded.Recent) != MaxRecentRecords-1 {
		t.Fatalf("移除单条最近记录失败")
	}
	if !reloaded.ClearRecent() || len(reloaded.Recent) != 0 {
		t.Fatalf("清空最近记录失败")
	}

	// 验证同 ID 的 BGM 与管弦乐琴可同时作为独立音乐记录进入最近浏览与收藏
	var musicRec UserRecords
	if !musicRec.RecordRecent(RecordKindBGM, 10, baseTime) || !musicRec.RecordRecent(RecordKindOrchestrion, 10, baseTime.Add(time.Second)) {
		t.Fatalf("音乐记录写入最近浏览失败: %+v", musicRec.Recent)
	}
	if len(musicRec.Recent) != 2 {
		t.Fatalf("相同 ID 的 BGM 与管弦乐琴不应互相去重，实际 %+v", musicRec.Recent)
	}
	if fav, chg := musicRec.ToggleFavorite(RecordKindBGM, 10, baseTime); !fav || !chg {
		t.Fatalf("收藏 BGM #10 失败")
	}
	if fav, chg := musicRec.ToggleFavorite(RecordKindOrchestrion, 10, baseTime); !fav || !chg {
		t.Fatalf("收藏管弦乐琴 #10 失败")
	}
	if !musicRec.IsFavorite(RecordKindBGM, 10) || !musicRec.IsFavorite(RecordKindOrchestrion, 10) {
		t.Fatalf("音乐双子类型收藏状态判定异常")
	}
	if !IsMusicRecordKind(MusicRecordKind("bgm")) || MusicKindOfRecord(RecordKindOrchestrion) != "orchestrion" {
		t.Fatalf("音乐类型转换辅助函数异常")
	}
}

func TestUserRecordsLastVisitedPersistenceAndNormalization(t *testing.T) {
	tmp := t.TempDir()

	iconZero := 0
	groupAll := -1
	rec := UserRecords{
		LastVisited: LastVisitedRecords{
			ItemID:          44099,
			QuestID:         65536,
			LeveID:          201,
			AchievementPage: 4,
			Music:           &RecordRef{Kind: RecordKindOrchestrion, ID: 100},
			IconID:          &iconZero, // 0 号图标为有效编号，必须保留
			IconGroupID:     &groupAll,
			Recent:          &RecordRef{Kind: RecordKindQuest, ID: 65536},
			FavTab:          "music",
			FavItemID:       14284,
			FavQuestID:      68836,
			FavLeveID:       305,
			FavAchPage:      2,
			FavMusic:        &RecordRef{Kind: RecordKindBGM, ID: 10},
		},
	}

	// 验证深拷贝互不影响
	cloned := rec.Clone()
	*cloned.LastVisited.IconID = 999
	cloned.LastVisited.Music.ID = 777
	if *rec.LastVisited.IconID != 0 || rec.LastVisited.Music.ID != 100 {
		t.Fatalf("Clone 未完成深拷贝: icon=%d music=%+v", *rec.LastVisited.IconID, rec.LastVisited.Music)
	}

	if err := SaveUserRecords(tmp, rec); err != nil {
		t.Fatalf("保存上次访问记录失败: %v", err)
	}
	reloaded, err := LoadUserRecords(tmp)
	if err != nil {
		t.Fatalf("重新加载上次访问记录失败: %v", err)
	}
	lv := reloaded.LastVisited
	if lv.ItemID != 44099 || lv.QuestID != 65536 || lv.LeveID != 201 || lv.AchievementPage != 4 {
		t.Fatalf("基础页面上次访问记录恢复异常: %+v", lv)
	}
	if lv.Music == nil || lv.Music.Kind != RecordKindOrchestrion || lv.Music.ID != 100 {
		t.Fatalf("音乐上次访问记录恢复异常: %+v", lv.Music)
	}
	if lv.IconID == nil || *lv.IconID != 0 || lv.IconGroupID == nil || *lv.IconGroupID != -1 {
		t.Fatalf("图标 #0 或全部分组恢复异常: icon=%v group=%v", lv.IconID, lv.IconGroupID)
	}
	if lv.Recent == nil || lv.Recent.Kind != RecordKindQuest || lv.Recent.ID != 65536 {
		t.Fatalf("最近页选中记录恢复异常: %+v", lv.Recent)
	}
	if lv.FavTab != "music" || lv.FavItemID != 14284 || lv.FavQuestID != 68836 || lv.FavLeveID != 305 || lv.FavAchPage != 2 || lv.FavMusic == nil || lv.FavMusic.Kind != RecordKindBGM || lv.FavMusic.ID != 10 {
		t.Fatalf("收藏页上次访问记录恢复异常: %+v", lv)
	}

	// 验证非法值会被归一化清理
	badIcon := -5
	badGroup := -9
	badRec := UserRecords{
		LastVisited: LastVisitedRecords{
			ItemID:          -1,
			AchievementPage: 1,
			Music:           &RecordRef{Kind: RecordKindItem, ID: 10},
			IconID:          &badIcon,
			IconGroupID:     &badGroup,
			Recent:          &RecordRef{Kind: RecordKindAchievement, ID: 5},
			FavTab:          "unknown",
			FavAchPage:      1,
		},
	}
	if err := SaveUserRecords(tmp, badRec); err != nil {
		t.Fatalf("保存非法字段记录失败: %v", err)
	}
	cleaned, err := LoadUserRecords(tmp)
	if err != nil {
		t.Fatalf("重新加载归一化记录失败: %v", err)
	}
	clv := cleaned.LastVisited
	if clv.ItemID != 0 || clv.AchievementPage != 0 || clv.Music != nil || clv.IconID != nil || clv.IconGroupID != nil || clv.Recent != nil || clv.FavTab != "" || clv.FavAchPage != 0 {
		t.Fatalf("非法上次访问记录未正确归一化: %+v", clv)
	}
}
