package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// MaxRecentRecords 定义“最近”浏览记录的最大保留条数。
const MaxRecentRecords = 500

// RecordKind 标识历史记录与收藏夹支持的游戏实体类型。
type RecordKind string

const (
	RecordKindItem            RecordKind = "item"
	RecordKindQuest           RecordKind = "quest"
	RecordKindLeve            RecordKind = "leve"
	RecordKindAchievement     RecordKind = "achievement"
	RecordKindDuty            RecordKind = "duty"
	RecordKindMount           RecordKind = "mount"
	RecordKindCompanion       RecordKind = "companion"
	RecordKindTripleTriadCard RecordKind = "tripletriad"
	RecordKindAction          RecordKind = "action"
	RecordKindBGM             RecordKind = "bgm"
	RecordKindOrchestrion     RecordKind = "orchestrion"
)

// IsMusicRecordKind 返回记录类型是否属于音乐（原生 BGM 或管弦乐琴）。
func IsMusicRecordKind(kind RecordKind) bool {
	return kind == RecordKindBGM || kind == RecordKindOrchestrion
}

// MusicRecordKind 将业务层的音乐子类型字符串转换为持久化记录类型。
func MusicRecordKind(musicKind string) RecordKind {
	if musicKind == string(RecordKindOrchestrion) {
		return RecordKindOrchestrion
	}
	return RecordKindBGM
}

// MusicKindOfRecord 将音乐持久化记录类型还原为业务层音乐子类型字符串。
func MusicKindOfRecord(kind RecordKind) string {
	if kind == RecordKindOrchestrion {
		return string(RecordKindOrchestrion)
	}
	return string(RecordKindBGM)
}

// HistoryRecord 表示单条最近浏览或收藏实体索引记录。
type HistoryRecord struct {
	Kind      RecordKind `json:"kind"`
	ID        int        `json:"id"`
	Timestamp int64      `json:"timestamp"`
}

// RecordRef 标识单条持久化实体引用（类型 + ID）。
type RecordRef struct {
	Kind RecordKind `json:"kind"`
	ID   int        `json:"id"`
}

// LastVisitedRecords 记录各页面上一次访问的项目，重启后点击菜单即可恢复浏览位置。
type LastVisitedRecords struct {
	ItemID               int        `json:"itemId,omitempty"`
	QuestID              int        `json:"questId,omitempty"`
	LeveID               int        `json:"leveId,omitempty"`
	DutyID               int        `json:"dutyId,omitempty"`
	MountID              int        `json:"mountId,omitempty"`
	CompanionID          int        `json:"companionId,omitempty"`
	TripleTriadCardID    int        `json:"tripleTriadCardId,omitempty"`
	ActionJobID          int        `json:"actionJobId,omitempty"`
	ActionID             int        `json:"actionId,omitempty"`
	ActionMode           string     `json:"actionMode,omitempty"` // "pve" | "pvp"
	AchievementPage      int        `json:"achievementPage,omitempty"`
	Music                *RecordRef `json:"music,omitempty"`
	IconID               *int       `json:"iconId,omitempty"`      // 指针以区分未记录(nil)与有效图标 #0
	IconGroupID          *int       `json:"iconGroupId,omitempty"` // -1 表示全部，>=0 表示千位分组
	Recent               *RecordRef `json:"recent,omitempty"`
	FavTab               string     `json:"favTab,omitempty"` // "item"|"quest"|"leve"|"achievement"|"duty"|"mount"|"companion"|"tripletriad"|"music"
	FavItemID            int        `json:"favItemId,omitempty"`
	FavQuestID           int        `json:"favQuestId,omitempty"`
	FavLeveID            int        `json:"favLeveId,omitempty"`
	FavDutyID            int        `json:"favDutyId,omitempty"`
	FavMountID           int        `json:"favMountId,omitempty"`
	FavCompanionID       int        `json:"favCompanionId,omitempty"`
	FavTripleTriadCardID int        `json:"favTripleTriadCardId,omitempty"`
	FavActionID          int        `json:"favActionId,omitempty"`
	FavAchPage           int        `json:"favAchPage,omitempty"`
	FavMusic             *RecordRef `json:"favMusic,omitempty"`
	PlaylistID           string     `json:"playlistId,omitempty"`
}

// Clone 返回 LastVisitedRecords 的深拷贝，供异步落盘安全使用。
func (lv LastVisitedRecords) Clone() LastVisitedRecords {
	out := lv
	if lv.Music != nil {
		cp := *lv.Music
		out.Music = &cp
	}
	if lv.IconID != nil {
		v := *lv.IconID
		out.IconID = &v
	}
	if lv.IconGroupID != nil {
		v := *lv.IconGroupID
		out.IconGroupID = &v
	}
	if lv.Recent != nil {
		cp := *lv.Recent
		out.Recent = &cp
	}
	if lv.FavMusic != nil {
		cp := *lv.FavMusic
		out.FavMusic = &cp
	}
	return out
}

// UserRecords 存储持久化于应用数据目录的最近浏览、收藏列表、自定义播放列表与各页面上次访问状态。
type UserRecords struct {
	Recent       []HistoryRecord    `json:"recent,omitempty"`
	Favorites    []HistoryRecord    `json:"favorites,omitempty"`
	Playlists    []MusicPlaylist    `json:"playlists,omitempty"`
	PlaylistMode PlaylistPlayMode   `json:"playlistMode,omitempty"`
	LastVisited  LastVisitedRecords `json:"lastVisited,omitzero"`
}

// Clone 返回 UserRecords 的深拷贝，避免并发读写切片或指针。
func (r UserRecords) Clone() UserRecords {
	out := UserRecords{
		PlaylistMode: r.PlaylistMode,
		LastVisited:  r.LastVisited.Clone(),
	}
	if len(r.Recent) > 0 {
		out.Recent = append([]HistoryRecord(nil), r.Recent...)
	}
	if len(r.Favorites) > 0 {
		out.Favorites = append([]HistoryRecord(nil), r.Favorites...)
	}
	if len(r.Playlists) > 0 {
		out.Playlists = make([]MusicPlaylist, len(r.Playlists))
		for i, pl := range r.Playlists {
			out.Playlists[i] = pl.Clone()
		}
	}
	return out
}

// RecordsFilePath 返回指定应用数据目录下的历史与收藏文件路径。
func RecordsFilePath(dataDir string) string {
	return filepath.Join(dataDir, "history.json")
}

func isValidRecentKind(kind RecordKind) bool {
	return kind == RecordKindItem || kind == RecordKindQuest || kind == RecordKindLeve ||
		kind == RecordKindDuty || kind == RecordKindMount || kind == RecordKindCompanion ||
		kind == RecordKindTripleTriadCard || kind == RecordKindAction || IsMusicRecordKind(kind)
}

func isValidFavoriteKind(kind RecordKind) bool {
	return isValidRecentKind(kind) || kind == RecordKindAchievement
}

type recordPairKey struct {
	kind RecordKind
	id   int
}

func normalizeRecordSlice(in []HistoryRecord, allow func(RecordKind) bool, maxCount int) []HistoryRecord {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[recordPairKey]bool, len(in))
	out := make([]HistoryRecord, 0, min(len(in), maxCountOrLen(maxCount, len(in))))
	for _, rec := range in {
		if rec.ID <= 0 || !allow(rec.Kind) {
			continue
		}
		key := recordPairKey{kind: rec.Kind, id: rec.ID}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, rec)
		if maxCount > 0 && len(out) >= maxCount {
			break
		}
	}
	return out
}

func maxCountOrLen(maxCount, n int) int {
	if maxCount > 0 && maxCount < n {
		return maxCount
	}
	return n
}

func isValidFavTab(tab string) bool {
	switch tab {
	case "item", "quest", "leve", "achievement", "duty", "mount", "companion", "tripletriad", "action", "music":
		return true
	default:
		return false
	}
}

func normalizeLastVisited(lv *LastVisitedRecords) {
	if lv == nil {
		return
	}
	if lv.ItemID <= 0 {
		lv.ItemID = 0
	}
	if lv.QuestID <= 0 {
		lv.QuestID = 0
	}
	if lv.LeveID <= 0 {
		lv.LeveID = 0
	}
	if lv.DutyID <= 0 {
		lv.DutyID = 0
	}
	if lv.MountID <= 0 {
		lv.MountID = 0
	}
	if lv.CompanionID <= 0 {
		lv.CompanionID = 0
	}
	if lv.TripleTriadCardID <= 0 {
		lv.TripleTriadCardID = 0
	}
	if lv.ActionJobID <= 0 {
		lv.ActionJobID = 0
	}
	if lv.ActionID <= 0 {
		lv.ActionID = 0
	}
	if lv.ActionMode != "pve" && lv.ActionMode != "pvp" {
		lv.ActionMode = ""
	}
	if lv.AchievementPage <= 1 {
		lv.AchievementPage = 0
	}
	if lv.Music != nil && (lv.Music.ID <= 0 || !IsMusicRecordKind(lv.Music.Kind)) {
		lv.Music = nil
	}
	if lv.IconID != nil && *lv.IconID < 0 {
		lv.IconID = nil
	}
	if lv.IconGroupID != nil && *lv.IconGroupID < -1 {
		lv.IconGroupID = nil
	}
	if lv.Recent != nil && (lv.Recent.ID <= 0 || !isValidRecentKind(lv.Recent.Kind)) {
		lv.Recent = nil
	}
	if !isValidFavTab(lv.FavTab) {
		lv.FavTab = ""
	}
	if lv.FavItemID <= 0 {
		lv.FavItemID = 0
	}
	if lv.FavQuestID <= 0 {
		lv.FavQuestID = 0
	}
	if lv.FavLeveID <= 0 {
		lv.FavLeveID = 0
	}
	if lv.FavDutyID <= 0 {
		lv.FavDutyID = 0
	}
	if lv.FavMountID <= 0 {
		lv.FavMountID = 0
	}
	if lv.FavCompanionID <= 0 {
		lv.FavCompanionID = 0
	}
	if lv.FavTripleTriadCardID <= 0 {
		lv.FavTripleTriadCardID = 0
	}
	if lv.FavActionID <= 0 {
		lv.FavActionID = 0
	}
	if lv.FavAchPage <= 1 {
		lv.FavAchPage = 0
	}
	if lv.FavMusic != nil && (lv.FavMusic.ID <= 0 || !IsMusicRecordKind(lv.FavMusic.Kind)) {
		lv.FavMusic = nil
	}
}

func normalizeUserRecords(r *UserRecords) {
	r.Recent = normalizeRecordSlice(r.Recent, isValidRecentKind, MaxRecentRecords)
	r.Favorites = normalizeRecordSlice(r.Favorites, isValidFavoriteKind, 0)
	r.Playlists = normalizeMusicPlaylists(r.Playlists)
	if r.PlaylistMode != "" {
		r.PlaylistMode = NormalizePlaylistPlayMode(r.PlaylistMode)
	}
	normalizeLastVisited(&r.LastVisited)
	if r.LastVisited.PlaylistID != "" && r.findPlaylistIndex(r.LastVisited.PlaylistID) < 0 {
		r.LastVisited.PlaylistID = ""
	}
}

// LoadUserRecords 从应用数据目录读取最近浏览与收藏记录；文件不存在时返回空结构。
func LoadUserRecords(dataDir string) (UserRecords, error) {
	var rec UserRecords
	p := RecordsFilePath(dataDir)
	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return rec, nil
		}
		return rec, fmt.Errorf("读取历史与收藏记录失败: %w", err)
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		return UserRecords{}, fmt.Errorf("解析历史与收藏记录 JSON 失败: %w", err)
	}
	normalizeUserRecords(&rec)
	return rec, nil
}

// SaveUserRecords 将最近浏览与收藏记录以 UTF-8 JSON 格式持久化到应用数据目录。
func SaveUserRecords(dataDir string, rec UserRecords) error {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return fmt.Errorf("创建应用数据目录失败: %w", err)
	}
	normalizeUserRecords(&rec)

	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化历史与收藏记录失败: %w", err)
	}
	p := RecordsFilePath(dataDir)
	tmp, err := os.CreateTemp(dataDir, "history-*.json.tmp")
	if err == nil {
		tmpName := tmp.Name()
		_, writeErr := tmp.Write(data)
		closeErr := tmp.Close()
		if writeErr == nil && closeErr == nil {
			if renameErr := os.Rename(tmpName, p); renameErr == nil {
				return nil
			}
		}
		_ = os.Remove(tmpName)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return fmt.Errorf("写入历史与收藏记录失败: %w", err)
	}
	return nil
}

// RecordRecent 将一次打开行为记录到“最近”列表顶部并去重，最多保留 MaxRecentRecords 条。
func (r *UserRecords) RecordRecent(kind RecordKind, id int, now time.Time) bool {
	if r == nil || id <= 0 || !isValidRecentKind(kind) {
		return false
	}
	ts := now.UnixMilli()
	if len(r.Recent) > 0 && r.Recent[0].Kind == kind && r.Recent[0].ID == id {
		r.Recent[0].Timestamp = ts
		return true
	}

	next := make([]HistoryRecord, 0, min(len(r.Recent)+1, MaxRecentRecords))
	next = append(next, HistoryRecord{Kind: kind, ID: id, Timestamp: ts})
	for _, item := range r.Recent {
		if item.ID <= 0 || !isValidRecentKind(item.Kind) {
			continue
		}
		if item.Kind == kind && item.ID == id {
			continue
		}
		next = append(next, item)
		if len(next) >= MaxRecentRecords {
			break
		}
	}
	r.Recent = next
	return true
}

// RemoveRecent 从“最近”列表中移除指定条目。
func (r *UserRecords) RemoveRecent(kind RecordKind, id int) bool {
	if r == nil || len(r.Recent) == 0 {
		return false
	}
	for i, item := range r.Recent {
		if item.Kind == kind && item.ID == id {
			r.Recent = append(r.Recent[:i], r.Recent[i+1:]...)
			return true
		}
	}
	return false
}

// ClearRecent 清空全部“最近”浏览记录。
func (r *UserRecords) ClearRecent() bool {
	if r == nil || len(r.Recent) == 0 {
		return false
	}
	r.Recent = nil
	return true
}

// IsFavorite 返回指定实体是否已加入收藏名单。
func (r *UserRecords) IsFavorite(kind RecordKind, id int) bool {
	if r == nil || id <= 0 || !isValidFavoriteKind(kind) {
		return false
	}
	for _, item := range r.Favorites {
		if item.Kind == kind && item.ID == id {
			return true
		}
	}
	return false
}

// ToggleFavorite 切换指定实体的收藏状态，返回切换后的最新收藏状态。
func (r *UserRecords) ToggleFavorite(kind RecordKind, id int, now time.Time) (favorited bool, changed bool) {
	if r == nil || id <= 0 || !isValidFavoriteKind(kind) {
		return false, false
	}
	for i, item := range r.Favorites {
		if item.Kind == kind && item.ID == id {
			r.Favorites = append(r.Favorites[:i], r.Favorites[i+1:]...)
			return false, true
		}
	}
	next := make([]HistoryRecord, 0, len(r.Favorites)+1)
	next = append(next, HistoryRecord{Kind: kind, ID: id, Timestamp: now.UnixMilli()})
	next = append(next, r.Favorites...)
	r.Favorites = next
	return true, true
}
