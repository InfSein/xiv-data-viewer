package config

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxMusicPlaylists 定义用户最多可创建的播放列表数量上限。
const MaxMusicPlaylists = 5

// maxPlaylistNameRunes 限制播放列表名称的最大字符数，防止异常超长输入破坏界面排版。
const maxPlaylistNameRunes = 40

// PlaylistPlayMode 定义列表播放器的循环与切歌模式。
type PlaylistPlayMode string

const (
	PlaylistModeLoop    PlaylistPlayMode = "loop"    // 列表循环
	PlaylistModeShuffle PlaylistPlayMode = "shuffle" // 随机播放
	PlaylistModeSingle  PlaylistPlayMode = "single"  // 单曲循环
)

// NormalizePlaylistPlayMode 规范化播放模式，未知值回退为列表循环。
func NormalizePlaylistPlayMode(mode PlaylistPlayMode) PlaylistPlayMode {
	switch mode {
	case PlaylistModeShuffle:
		return PlaylistModeShuffle
	case PlaylistModeSingle:
		return PlaylistModeSingle
	default:
		return PlaylistModeLoop
	}
}

// MusicPlaylist 表示用户自定义的一个音乐播放列表。
type MusicPlaylist struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Tracks    []RecordRef `json:"tracks,omitempty"`
	CreatedAt int64       `json:"createdAt,omitempty"`
}

// Clone 返回 MusicPlaylist 的深拷贝。
func (p MusicPlaylist) Clone() MusicPlaylist {
	out := p
	if len(p.Tracks) > 0 {
		out.Tracks = append([]RecordRef(nil), p.Tracks...)
	}
	return out
}

func sanitizePlaylistName(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ""
	}
	if utf8.RuneCountInString(name) > maxPlaylistNameRunes {
		runes := []rune(name)
		name = strings.TrimSpace(string(runes[:maxPlaylistNameRunes]))
	}
	return name
}

func normalizeMusicPlaylists(in []MusicPlaylist) []MusicPlaylist {
	if len(in) == 0 {
		return nil
	}
	seenID := make(map[string]bool, len(in))
	out := make([]MusicPlaylist, 0, min(len(in), MaxMusicPlaylists))
	for i, pl := range in {
		if len(out) >= MaxMusicPlaylists {
			break
		}
		id := strings.TrimSpace(pl.ID)
		if id == "" {
			id = fmt.Sprintf("pl-%d", i+1)
		}
		if seenID[id] {
			continue
		}
		name := sanitizePlaylistName(pl.Name)
		if name == "" {
			name = fmt.Sprintf("Playlist %d", len(out)+1)
		}
		seenID[id] = true

		var tracks []RecordRef
		if len(pl.Tracks) > 0 {
			seenTrack := make(map[recordPairKey]bool, len(pl.Tracks))
			tracks = make([]RecordRef, 0, len(pl.Tracks))
			for _, tr := range pl.Tracks {
				if tr.ID <= 0 || !IsMusicRecordKind(tr.Kind) {
					continue
				}
				k := recordPairKey{kind: tr.Kind, id: tr.ID}
				if seenTrack[k] {
					continue
				}
				seenTrack[k] = true
				tracks = append(tracks, tr)
			}
		}
		out = append(out, MusicPlaylist{
			ID:        id,
			Name:      name,
			Tracks:    tracks,
			CreatedAt: pl.CreatedAt,
		})
	}
	return out
}

func (r *UserRecords) findPlaylistIndex(id string) int {
	if r == nil || id == "" {
		return -1
	}
	for i := range r.Playlists {
		if r.Playlists[i].ID == id {
			return i
		}
	}
	return -1
}

func (r *UserRecords) nextPlaylistID(now time.Time) string {
	base := now.UnixMilli()
	if base <= 0 {
		base = time.Now().UnixMilli()
	}
	for suffix := 0; ; suffix++ {
		id := fmt.Sprintf("pl-%d", base+int64(suffix))
		if r.findPlaylistIndex(id) < 0 {
			return id
		}
	}
}

// FindPlaylist 按 ID 返回播放列表指针，不存在时返回 nil。
func (r *UserRecords) FindPlaylist(id string) *MusicPlaylist {
	idx := r.findPlaylistIndex(id)
	if idx < 0 {
		return nil
	}
	return &r.Playlists[idx]
}

// CreatePlaylist 新建一个播放列表，达到 MaxMusicPlaylists 上限或名称为空时返回 false。
func (r *UserRecords) CreatePlaylist(name string, now time.Time) (*MusicPlaylist, bool) {
	if r == nil || len(r.Playlists) >= MaxMusicPlaylists {
		return nil, false
	}
	clean := sanitizePlaylistName(name)
	if clean == "" {
		return nil, false
	}
	pl := MusicPlaylist{
		ID:        r.nextPlaylistID(now),
		Name:      clean,
		CreatedAt: now.UnixMilli(),
	}
	r.Playlists = append(r.Playlists, pl)
	return &r.Playlists[len(r.Playlists)-1], true
}

// RenamePlaylist 修改指定播放列表的名称。
func (r *UserRecords) RenamePlaylist(id, name string) bool {
	idx := r.findPlaylistIndex(id)
	if idx < 0 {
		return false
	}
	clean := sanitizePlaylistName(name)
	if clean == "" || r.Playlists[idx].Name == clean {
		return false
	}
	r.Playlists[idx].Name = clean
	return true
}

// DeletePlaylist 删除指定播放列表。
func (r *UserRecords) DeletePlaylist(id string) bool {
	idx := r.findPlaylistIndex(id)
	if idx < 0 {
		return false
	}
	r.Playlists = append(r.Playlists[:idx], r.Playlists[idx+1:]...)
	if r.LastVisited.PlaylistID == id {
		r.LastVisited.PlaylistID = ""
	}
	return true
}

// MovePlaylist 按偏移量（-1 上移，+1 下移）调整播放列表顺序。
func (r *UserRecords) MovePlaylist(id string, delta int) bool {
	if delta == 0 {
		return false
	}
	idx := r.findPlaylistIndex(id)
	if idx < 0 {
		return false
	}
	target := idx + delta
	if target < 0 || target >= len(r.Playlists) {
		return false
	}
	r.Playlists[idx], r.Playlists[target] = r.Playlists[target], r.Playlists[idx]
	return true
}

// ClearPlaylist 清空指定播放列表中的全部曲目。
func (r *UserRecords) ClearPlaylist(id string) bool {
	idx := r.findPlaylistIndex(id)
	if idx < 0 || len(r.Playlists[idx].Tracks) == 0 {
		return false
	}
	r.Playlists[idx].Tracks = nil
	return true
}

// HasTrackInPlaylist 返回指定播放列表是否已包含目标曲目。
func (r *UserRecords) HasTrackInPlaylist(playlistID string, kind RecordKind, trackID int) bool {
	if trackID <= 0 || !IsMusicRecordKind(kind) {
		return false
	}
	pl := r.FindPlaylist(playlistID)
	if pl == nil {
		return false
	}
	for _, tr := range pl.Tracks {
		if tr.Kind == kind && tr.ID == trackID {
			return true
		}
	}
	return false
}

// PlaylistsContainingTrack 返回包含指定曲目的播放列表数量。
func (r *UserRecords) PlaylistsContainingTrack(kind RecordKind, trackID int) int {
	if r == nil || trackID <= 0 || !IsMusicRecordKind(kind) {
		return 0
	}
	n := 0
	for i := range r.Playlists {
		for _, tr := range r.Playlists[i].Tracks {
			if tr.Kind == kind && tr.ID == trackID {
				n++
				break
			}
		}
	}
	return n
}

// AddTrackToPlaylist 将音乐曲目追加到指定播放列表末尾（自动去重）。
func (r *UserRecords) AddTrackToPlaylist(playlistID string, kind RecordKind, trackID int) bool {
	if trackID <= 0 || !IsMusicRecordKind(kind) {
		return false
	}
	idx := r.findPlaylistIndex(playlistID)
	if idx < 0 {
		return false
	}
	for _, tr := range r.Playlists[idx].Tracks {
		if tr.Kind == kind && tr.ID == trackID {
			return false
		}
	}
	r.Playlists[idx].Tracks = append(r.Playlists[idx].Tracks, RecordRef{Kind: kind, ID: trackID})
	return true
}

// RemoveTrackFromPlaylist 从指定播放列表中移除目标曲目。
func (r *UserRecords) RemoveTrackFromPlaylist(playlistID string, kind RecordKind, trackID int) bool {
	idx := r.findPlaylistIndex(playlistID)
	if idx < 0 {
		return false
	}
	tracks := r.Playlists[idx].Tracks
	for i, tr := range tracks {
		if tr.Kind == kind && tr.ID == trackID {
			r.Playlists[idx].Tracks = append(tracks[:i], tracks[i+1:]...)
			return true
		}
	}
	return false
}

// ToggleTrackInPlaylist 切换曲目在指定播放列表中的归属状态。
func (r *UserRecords) ToggleTrackInPlaylist(playlistID string, kind RecordKind, trackID int) (added bool, changed bool) {
	if trackID <= 0 || !IsMusicRecordKind(kind) || r.findPlaylistIndex(playlistID) < 0 {
		return false, false
	}
	if r.HasTrackInPlaylist(playlistID, kind, trackID) {
		return false, r.RemoveTrackFromPlaylist(playlistID, kind, trackID)
	}
	return true, r.AddTrackToPlaylist(playlistID, kind, trackID)
}

// MovePlaylistTrack 按偏移量（-1 上移，+1 下移）调整播放列表内曲目顺序。
func (r *UserRecords) MovePlaylistTrack(playlistID string, index, delta int) bool {
	if delta == 0 {
		return false
	}
	idx := r.findPlaylistIndex(playlistID)
	if idx < 0 {
		return false
	}
	tracks := r.Playlists[idx].Tracks
	if index < 0 || index >= len(tracks) {
		return false
	}
	target := index + delta
	if target < 0 || target >= len(tracks) {
		return false
	}
	tracks[index], tracks[target] = tracks[target], tracks[index]
	return true
}
