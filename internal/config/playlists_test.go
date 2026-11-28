package config

import (
	"testing"
	"time"
)

func TestMusicPlaylistsCRUDCapOrderAndPersistence(t *testing.T) {
	tmp := t.TempDir()
	baseTime := time.Unix(1700000000, 0)

	var rec UserRecords
	var createdIDs []string
	for i := 1; i <= MaxMusicPlaylists; i++ {
		pl, ok := rec.CreatePlaylist("列表 "+string(rune('A'+i-1)), baseTime)
		if !ok || pl == nil {
			t.Fatalf("创建第 %d 个播放列表失败", i)
		}
		createdIDs = append(createdIDs, pl.ID)
	}
	// 超出 5 个上限时拒绝创建
	if pl, ok := rec.CreatePlaylist("第 6 个", baseTime); ok || pl != nil {
		t.Fatalf("超出 %d 个上限后不应允许继续创建: %+v", MaxMusicPlaylists, pl)
	}
	if len(rec.Playlists) != MaxMusicPlaylists {
		t.Fatalf("播放列表数量应为 %d，实际 %d", MaxMusicPlaylists, len(rec.Playlists))
	}

	// 验证播放列表排序与重命名
	if !rec.MovePlaylist(createdIDs[0], 1) {
		t.Fatalf("将第 1 个播放列表下移失败")
	}
	if rec.Playlists[0].ID != createdIDs[1] || rec.Playlists[1].ID != createdIDs[0] {
		t.Fatalf("播放列表下移后顺序异常: %+v", rec.Playlists)
	}
	if rec.MovePlaylist(createdIDs[1], -1) {
		t.Fatalf("首位播放列表不应允许继续上移")
	}
	if !rec.RenamePlaylist(createdIDs[0], "  副本战斗合集  ") {
		t.Fatalf("重命名播放列表失败")
	}
	if got := rec.FindPlaylist(createdIDs[0]).Name; got != "副本战斗合集" {
		t.Fatalf("重命名结果异常: %q", got)
	}
	if rec.RenamePlaylist(createdIDs[0], "   ") {
		t.Fatalf("空白名称不应允许重命名")
	}

	// 验证曲目添加、去重、非法类型拒绝、排序与移除
	if !rec.AddTrackToPlaylist(createdIDs[0], RecordKindBGM, 10) {
		t.Fatalf("添加 BGM #10 失败")
	}
	if rec.AddTrackToPlaylist(createdIDs[0], RecordKindBGM, 10) {
		t.Fatalf("同一播放列表不应重复添加相同曲目")
	}
	if !rec.AddTrackToPlaylist(createdIDs[0], RecordKindOrchestrion, 10) {
		t.Fatalf("同 ID 的管弦乐琴与 BGM 应可共存于播放列表")
	}
	if rec.AddTrackToPlaylist(createdIDs[0], RecordKindItem, 10) {
		t.Fatalf("非音乐类型不应允许加入播放列表")
	}
	if !rec.AddTrackToPlaylist(createdIDs[0], RecordKindBGM, 20) {
		t.Fatalf("添加 BGM #20 失败")
	}
	if got := rec.PlaylistsContainingTrack(RecordKindBGM, 10); got != 1 {
		t.Fatalf("包含 BGM #10 的列表数应为 1，实际 %d", got)
	}

	if !rec.MovePlaylistTrack(createdIDs[0], 2, -1) {
		t.Fatalf("曲目上移失败")
	}
	tracks := rec.FindPlaylist(createdIDs[0]).Tracks
	if tracks[1].Kind != RecordKindBGM || tracks[1].ID != 20 {
		t.Fatalf("曲目排序结果异常: %+v", tracks)
	}
	if added, changed := rec.ToggleTrackInPlaylist(createdIDs[0], RecordKindBGM, 20); added || !changed {
		t.Fatalf("切换移除曲目失败: added=%v changed=%v", added, changed)
	}
	if len(rec.FindPlaylist(createdIDs[0]).Tracks) != 2 {
		t.Fatalf("移除曲目后数量异常: %+v", rec.FindPlaylist(createdIDs[0]).Tracks)
	}

	// 验证深拷贝隔离
	rec.PlaylistMode = PlaylistModeShuffle
	rec.LastVisited.PlaylistID = createdIDs[0]
	cloned := rec.Clone()
	cloned.Playlists[0].Name = "修改副本"
	cloned.Playlists[1].Tracks[0].ID = 99999
	if rec.FindPlaylist(createdIDs[0]).Tracks[0].ID == 99999 {
		t.Fatalf("UserRecords.Clone 未对播放列表曲目做深拷贝")
	}

	// 持久化并重新读取校验
	if err := SaveUserRecords(tmp, rec); err != nil {
		t.Fatalf("保存播放列表记录失败: %v", err)
	}
	reloaded, err := LoadUserRecords(tmp)
	if err != nil {
		t.Fatalf("重新加载播放列表记录失败: %v", err)
	}
	if len(reloaded.Playlists) != MaxMusicPlaylists {
		t.Fatalf("重启后播放列表数量异常: %d", len(reloaded.Playlists))
	}
	if reloaded.PlaylistMode != PlaylistModeShuffle || reloaded.LastVisited.PlaylistID != createdIDs[0] {
		t.Fatalf("播放模式或上次选中列表未持久化: mode=%q last=%q", reloaded.PlaylistMode, reloaded.LastVisited.PlaylistID)
	}
	if reloaded.FindPlaylist(createdIDs[0]).Name != "副本战斗合集" || len(reloaded.FindPlaylist(createdIDs[0]).Tracks) != 2 {
		t.Fatalf("重启后播放列表明细恢复异常: %+v", reloaded.FindPlaylist(createdIDs[0]))
	}

	// 验证清空与删除
	if !reloaded.ClearPlaylist(createdIDs[0]) || len(reloaded.FindPlaylist(createdIDs[0]).Tracks) != 0 {
		t.Fatalf("清空播放列表失败")
	}
	if reloaded.ClearPlaylist(createdIDs[0]) {
		t.Fatalf("已空列表重复清空应返回 false")
	}
	if !reloaded.DeletePlaylist(createdIDs[0]) || reloaded.FindPlaylist(createdIDs[0]) != nil {
		t.Fatalf("删除播放列表失败")
	}
	if reloaded.LastVisited.PlaylistID != "" {
		t.Fatalf("删除上次选中的列表后应同步清理 LastVisited.PlaylistID")
	}
}
