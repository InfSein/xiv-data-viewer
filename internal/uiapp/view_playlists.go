package uiapp

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

const (
	playlistListMinWidth float32 = 264
	playlistListMaxWidth float32 = 420
)

// ---------------------------------------------------------------------------
// 播放列表管理与队列播放控制逻辑
// ---------------------------------------------------------------------------

func (a *App) selectedPlaylist() *config.MusicPlaylist {
	return a.records.FindPlaylist(a.selectedPlaylistID)
}

func (a *App) activePlayingPlaylist() *config.MusicPlaylist {
	return a.records.FindPlaylist(a.playlistPlayID)
}

func (a *App) isPlaylistSessionActive(snap musicPlayerSnapshot) bool {
	if a.playlistPlayID == "" || a.activePlayingPlaylist() == nil {
		return false
	}
	return snap.Active() || a.playlistLoadingKey != ""
}

func (a *App) ensurePlaylistSelection() {
	if len(a.records.Playlists) == 0 {
		a.selectedPlaylistID = ""
		return
	}
	if a.selectedPlaylistID != "" && a.records.FindPlaylist(a.selectedPlaylistID) != nil {
		return
	}
	if a.records.LastVisited.PlaylistID != "" && a.records.FindPlaylist(a.records.LastVisited.PlaylistID) != nil {
		a.selectedPlaylistID = a.records.LastVisited.PlaylistID
		return
	}
	a.selectedPlaylistID = a.records.Playlists[0].ID
}

func (a *App) selectPlaylist(id string) {
	if id == "" || a.records.FindPlaylist(id) == nil {
		return
	}
	if a.selectedPlaylistID != id {
		a.selectedPlaylistID = id
		a.playlistTrackScroll.Y = 0
		a.playlistConfirmAction = ""
		a.playlistConfirmID = ""
		a.playlistNotice = ""
		a.playlistNoticeIsErr = false
	}
	if a.records.LastVisited.PlaylistID != id {
		a.records.LastVisited.PlaylistID = id
		a.saveRecordsAsync()
	}
}

func (a *App) inspectPlaylistFromMiniPlayer(playlistID string) {
	if playlistID != "" && a.records.FindPlaylist(playlistID) != nil {
		a.selectPlaylist(playlistID)
	} else {
		a.ensurePlaylistSelection()
	}
	a.navigateTab(tabPlaylists)
}

func (a *App) defaultNewPlaylistName() string {
	used := make(map[string]bool, len(a.records.Playlists))
	for _, pl := range a.records.Playlists {
		used[pl.Name] = true
	}
	for i := 1; i <= config.MaxMusicPlaylists+10; i++ {
		cand := a.tf("playlists.default_name", "n", strconv.Itoa(i))
		if !used[cand] {
			return cand
		}
	}
	return a.tf("playlists.default_name", "n", strconv.Itoa(len(a.records.Playlists)+1))
}

func (a *App) createPlaylist(rawName string) *config.MusicPlaylist {
	if len(a.records.Playlists) >= config.MaxMusicPlaylists {
		return nil
	}
	name := strings.TrimSpace(rawName)
	if name == "" {
		name = a.defaultNewPlaylistName()
	}
	pl, ok := a.records.CreatePlaylist(name, time.Now())
	if !ok || pl == nil {
		return nil
	}
	id := pl.ID
	a.selectedPlaylistID = id
	a.records.LastVisited.PlaylistID = id
	a.playlistTrackScroll.Y = 0
	a.playlistConfirmAction = ""
	a.playlistConfirmID = ""
	a.playlistRenameID = ""
	a.playlistRenameDraft = ""
	a.saveRecordsAsync()
	return a.records.FindPlaylist(id)
}

func (a *App) renamePlaylist(id, rawName string) bool {
	if !a.records.RenamePlaylist(id, rawName) {
		return false
	}
	a.playlistRenameID = ""
	a.playlistRenameDraft = ""
	a.saveRecordsAsync()
	return true
}

func (a *App) movePlaylist(id string, delta int) bool {
	if !a.records.MovePlaylist(id, delta) {
		return false
	}
	a.saveRecordsAsync()
	return true
}

func (a *App) clearPlaylist(id string) bool {
	if !a.records.ClearPlaylist(id) {
		return false
	}
	a.playlistConfirmAction = ""
	a.playlistConfirmID = ""
	a.playlistNotice = ""
	a.playlistNoticeIsErr = false
	if a.playlistPlayID == id {
		a.stopMusicPlayback()
	}
	a.saveRecordsAsync()
	return true
}

func (a *App) deletePlaylist(id string) bool {
	idx := -1
	for i := range a.records.Playlists {
		if a.records.Playlists[i].ID == id {
			idx = i
			break
		}
	}
	if !a.records.DeletePlaylist(id) {
		return false
	}
	a.playlistConfirmAction = ""
	a.playlistConfirmID = ""
	if a.playlistRenameID == id {
		a.playlistRenameID = ""
		a.playlistRenameDraft = ""
	}
	if a.playlistPlayID == id {
		a.stopMusicPlayback()
	}
	if a.selectedPlaylistID == id {
		if len(a.records.Playlists) == 0 {
			a.selectedPlaylistID = ""
		} else if idx >= len(a.records.Playlists) {
			a.selectedPlaylistID = a.records.Playlists[len(a.records.Playlists)-1].ID
		} else {
			a.selectedPlaylistID = a.records.Playlists[idx].ID
		}
		a.records.LastVisited.PlaylistID = a.selectedPlaylistID
	}
	a.saveRecordsAsync()
	return true
}

func (a *App) toggleTrackInPlaylist(playlistID string, kind config.RecordKind, trackID int) (added bool, changed bool) {
	added, changed = a.records.ToggleTrackInPlaylist(playlistID, kind, trackID)
	if !changed {
		return added, false
	}
	a.syncActivePlaylistAfterTrackEdit(playlistID)
	a.saveRecordsAsync()
	return added, true
}

func (a *App) removeTrackFromPlaylist(playlistID string, kind config.RecordKind, trackID int) bool {
	if !a.records.RemoveTrackFromPlaylist(playlistID, kind, trackID) {
		return false
	}
	a.syncActivePlaylistAfterTrackEdit(playlistID)
	a.saveRecordsAsync()
	return true
}

func (a *App) movePlaylistTrack(playlistID string, index, delta int) bool {
	if !a.records.MovePlaylistTrack(playlistID, index, delta) {
		return false
	}
	if a.playlistPlayID == playlistID {
		target := index + delta
		switch a.playlistPlayIdx {
		case index:
			a.playlistPlayIdx = target
		case target:
			a.playlistPlayIdx = index
		}
		for i, v := range a.playlistShuffleOrder {
			if v == index {
				a.playlistShuffleOrder[i] = target
			} else if v == target {
				a.playlistShuffleOrder[i] = index
			}
		}
	}
	a.saveRecordsAsync()
	return true
}

// syncActivePlaylistAfterTrackEdit 在正在播放的列表增删曲目后同步当前播放索引与随机队列。
func (a *App) syncActivePlaylistAfterTrackEdit(playlistID string) {
	if a.playlistPlayID != playlistID {
		return
	}
	pl := a.records.FindPlaylist(playlistID)
	if pl == nil || len(pl.Tracks) == 0 {
		a.stopMusicPlayback()
		return
	}
	curKey := a.playlistLoadingKey
	if curKey == "" && a.musicPlayer != nil {
		curKey = a.musicPlayer.Snapshot().TrackKey
	}
	foundIdx := -1
	for i, tr := range pl.Tracks {
		if musicRefKey(tr) == curKey {
			foundIdx = i
			break
		}
	}
	if foundIdx >= 0 {
		a.playlistPlayIdx = foundIdx
	} else if a.playlistPlayIdx >= len(pl.Tracks) {
		a.playlistPlayIdx = len(pl.Tracks) - 1
	}
	if a.playlistMode == config.PlaylistModeShuffle {
		a.rebuildPlaylistShuffleOrder(len(pl.Tracks), a.playlistPlayIdx)
	}
}

func musicRefKey(ref config.RecordRef) string {
	return config.MusicKindOfRecord(ref.Kind) + ":" + strconv.Itoa(ref.ID)
}

func (a *App) clearActivePlaylistSession(restoreLoop bool) {
	a.playlistLoadSeq++
	a.playlistPlayID = ""
	a.playlistPlayIdx = -1
	a.playlistShuffleOrder = nil
	a.playlistShufflePos = 0
	a.playlistLoadingKey = ""
	a.playlistLoadingTitle = ""
	if restoreLoop && a.musicPlayer != nil {
		a.musicPlayer.SetLoop(a.standaloneMusicLoop)
	}
}

func (a *App) setPlaylistMode(mode config.PlaylistPlayMode) {
	norm := config.NormalizePlaylistPlayMode(mode)
	changed := a.playlistMode != norm || a.records.PlaylistMode != norm
	a.playlistMode = norm
	a.records.PlaylistMode = norm
	if changed {
		a.saveRecordsAsync()
	}
	if a.playlistPlayID != "" {
		if a.musicPlayer != nil {
			a.musicPlayer.SetLoop(norm == config.PlaylistModeSingle)
		}
		if norm == config.PlaylistModeShuffle {
			if pl := a.activePlayingPlaylist(); pl != nil && len(pl.Tracks) > 0 {
				a.rebuildPlaylistShuffleOrder(len(pl.Tracks), a.playlistPlayIdx)
			}
		}
	}
}

func (a *App) cyclePlaylistMode() {
	switch a.playlistMode {
	case config.PlaylistModeLoop:
		a.setPlaylistMode(config.PlaylistModeShuffle)
	case config.PlaylistModeShuffle:
		a.setPlaylistMode(config.PlaylistModeSingle)
	default:
		a.setPlaylistMode(config.PlaylistModeLoop)
	}
}

func (a *App) playlistModeLabel(mode config.PlaylistPlayMode) string {
	switch config.NormalizePlaylistPlayMode(mode) {
	case config.PlaylistModeShuffle:
		return a.t("playlists.mode_shuffle")
	case config.PlaylistModeSingle:
		return a.t("playlists.mode_single")
	default:
		return a.t("playlists.mode_loop")
	}
}

func playlistModeIcon(mode config.PlaylistPlayMode) *ui.SVG {
	switch config.NormalizePlaylistPlayMode(mode) {
	case config.PlaylistModeShuffle:
		return icoShuffle
	case config.PlaylistModeSingle:
		return icoRepeatOne
	default:
		return icoRepeat
	}
}

// rebuildPlaylistShuffleOrder 构建覆盖全部曲目的随机排列；若指定 anchorIdx，则将其置首以避免紧接着重复。
func (a *App) rebuildPlaylistShuffleOrder(count, anchorIdx int) {
	if count <= 0 {
		a.playlistShuffleOrder = nil
		a.playlistShufflePos = 0
		return
	}
	order := make([]int, 0, count)
	if anchorIdx >= 0 && anchorIdx < count {
		order = append(order, anchorIdx)
		rest := make([]int, 0, count-1)
		for i := range count {
			if i != anchorIdx {
				rest = append(rest, i)
			}
		}
		rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
		order = append(order, rest...)
	} else {
		for i := range count {
			order = append(order, i)
		}
		rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}
	a.playlistShuffleOrder = order
	a.playlistShufflePos = 0
}

// playPlaylistAll 从指定播放列表开始播放全部歌曲（随机模式下随机选首曲）。
func (a *App) playPlaylistAll(playlistID string) {
	pl := a.records.FindPlaylist(playlistID)
	if pl == nil || len(pl.Tracks) == 0 {
		return
	}
	a.playlistNotice = ""
	a.playlistNoticeIsErr = false
	a.playlistPlayID = pl.ID
	if a.musicPlayer != nil {
		a.musicPlayer.SetLoop(a.playlistMode == config.PlaylistModeSingle)
	}
	startIdx := 0
	if a.playlistMode == config.PlaylistModeShuffle {
		a.rebuildPlaylistShuffleOrder(len(pl.Tracks), -1)
		startIdx = a.playlistShuffleOrder[0]
	}
	a.loadAndPlayPlaylistTrack(pl.ID, startIdx, 1, 0)
}

// playPlaylistTrackAt 播放指定播放列表中第 idx 首曲目。
func (a *App) playPlaylistTrackAt(playlistID string, idx int) {
	pl := a.records.FindPlaylist(playlistID)
	if pl == nil || idx < 0 || idx >= len(pl.Tracks) {
		return
	}
	a.playlistNotice = ""
	a.playlistNoticeIsErr = false

	// 若点中正在播放或已暂停的同一首，直接切换播放/暂停
	if a.musicPlayer != nil && a.playlistPlayID == pl.ID && a.playlistPlayIdx == idx && a.playlistLoadingKey == "" {
		snap := a.musicPlayer.Snapshot()
		if snap.TrackKey == musicRefKey(pl.Tracks[idx]) && snap.HasTrack {
			a.musicPlayer.TogglePlayPause(a.win)
			return
		}
	}

	a.playlistPlayID = pl.ID
	if a.musicPlayer != nil {
		a.musicPlayer.SetLoop(a.playlistMode == config.PlaylistModeSingle)
	}
	if a.playlistMode == config.PlaylistModeShuffle {
		a.rebuildPlaylistShuffleOrder(len(pl.Tracks), idx)
	}
	a.loadAndPlayPlaylistTrack(pl.ID, idx, 1, 0)
}

// playPlaylistStep 按当前播放模式前进 (+1) 或后退 (-1) 切歌。
func (a *App) playPlaylistStep(delta int) {
	if delta == 0 {
		return
	}
	pl := a.activePlayingPlaylist()
	if pl == nil {
		pl = a.selectedPlaylist()
	}
	if pl == nil || len(pl.Tracks) == 0 {
		return
	}
	a.playlistNotice = ""
	a.playlistNoticeIsErr = false
	a.playlistPlayID = pl.ID
	if a.musicPlayer != nil {
		a.musicPlayer.SetLoop(a.playlistMode == config.PlaylistModeSingle)
	}

	n := len(pl.Tracks)
	var nextIdx int
	if a.playlistMode == config.PlaylistModeShuffle {
		if len(a.playlistShuffleOrder) != n {
			a.rebuildPlaylistShuffleOrder(n, a.playlistPlayIdx)
		}
		if delta > 0 {
			if a.playlistShufflePos+1 < len(a.playlistShuffleOrder) {
				a.playlistShufflePos++
				nextIdx = a.playlistShuffleOrder[a.playlistShufflePos]
			} else {
				// 一轮随机播放结束后重新洗牌，并在多首曲目时避免新轮首曲与刚播完的曲目重复
				prevIdx := a.playlistPlayIdx
				a.rebuildPlaylistShuffleOrder(n, -1)
				if n > 1 && a.playlistShuffleOrder[0] == prevIdx {
					a.playlistShuffleOrder[0], a.playlistShuffleOrder[1] = a.playlistShuffleOrder[1], a.playlistShuffleOrder[0]
				}
				nextIdx = a.playlistShuffleOrder[0]
			}
		} else {
			a.playlistShufflePos = (a.playlistShufflePos - 1 + len(a.playlistShuffleOrder)) % len(a.playlistShuffleOrder)
			nextIdx = a.playlistShuffleOrder[a.playlistShufflePos]
		}
	} else {
		cur := a.playlistPlayIdx
		if cur < 0 || cur >= n {
			if delta > 0 {
				nextIdx = 0
			} else {
				nextIdx = n - 1
			}
		} else {
			nextIdx = (cur + delta + n) % n
		}
	}
	stepDir := 1
	if delta < 0 {
		stepDir = -1
	}
	a.loadAndPlayPlaylistTrack(pl.ID, nextIdx, stepDir, 0)
}

func (a *App) playPlaylistNext() {
	a.playPlaylistStep(1)
}

func (a *App) playPlaylistPrev() {
	a.playPlaylistStep(-1)
}

// handlePlaylistTrackEnded 响应非循环曲目自然播放结束，自动按列表循环/随机模式切下一首。
func (a *App) handlePlaylistTrackEnded(endedTrackKey string) {
	if a.playlistPlayID == "" || a.playlistMode == config.PlaylistModeSingle {
		return
	}
	pl := a.activePlayingPlaylist()
	if pl == nil || len(pl.Tracks) == 0 {
		a.clearActivePlaylistSession(true)
		return
	}
	// 仅在结束曲目仍与当前队列位置一致时自动推进
	if a.playlistPlayIdx >= 0 && a.playlistPlayIdx < len(pl.Tracks) {
		if musicRefKey(pl.Tracks[a.playlistPlayIdx]) != endedTrackKey {
			return
		}
	}
	a.playPlaylistNext()
}

func (a *App) resolvePlaylistTrackEntry(ref config.RecordRef) *gamedata.MusicEntry {
	if a.service == nil || ref.ID <= 0 || !config.IsMusicRecordKind(ref.Kind) {
		return nil
	}
	return a.service.GetMusicDetail(config.MusicKindOfRecord(ref.Kind), ref.ID)
}

func (a *App) loadAndPlayPlaylistTrack(playlistID string, idx, stepDir, skipped int) {
	pl := a.records.FindPlaylist(playlistID)
	if pl == nil || len(pl.Tracks) == 0 {
		a.clearActivePlaylistSession(true)
		return
	}
	n := len(pl.Tracks)
	idx = ((idx % n) + n) % n

	ref := pl.Tracks[idx]
	entry := a.resolvePlaylistTrackEntry(ref)
	trackKey := musicRefKey(ref)
	trackTitle := a.tf("playlists.track_missing", "id", strconv.Itoa(ref.ID))
	if entry != nil {
		trackTitle = nonEmptyMusicText(entry.Title, entry.FileStem, fmt.Sprintf("#%d", entry.ID))
	}

	skipOrStop := func(errTitle string) {
		if skipped+1 < n {
			a.playlistNotice = a.tf("playlists.err_track_unplayable", "title", errTitle)
			a.playlistNoticeIsErr = false
			a.playlistPlayIdx = idx
			if a.playlistMode == config.PlaylistModeShuffle && len(a.playlistShuffleOrder) == n {
				a.playlistShufflePos = (a.playlistShufflePos + stepDir + n) % n
				a.loadAndPlayPlaylistTrack(playlistID, a.playlistShuffleOrder[a.playlistShufflePos], stepDir, skipped+1)
				return
			}
			a.loadAndPlayPlaylistTrack(playlistID, idx+stepDir, stepDir, skipped+1)
			return
		}
		a.clearActivePlaylistSession(true)
		if a.musicPlayer != nil {
			a.musicPlayer.Stop(a.win)
		}
		a.playlistNotice = a.t("playlists.err_no_playable")
		a.playlistNoticeIsErr = true
	}

	if entry == nil || entry.IsPlaceholder || !entry.FileExists || a.service == nil || a.musicPlayer == nil {
		skipOrStop(trackTitle)
		return
	}

	a.playlistLoadSeq++
	seq := a.playlistLoadSeq
	a.playlistPlayID = playlistID
	a.playlistPlayIdx = idx
	a.playlistLoadingKey = trackKey
	a.playlistLoadingTitle = trackTitle
	a.playlistSeekPos = 0

	// 同步随机队列游标，确保手动点击任意行后上/下一首连续准确
	if a.playlistMode == config.PlaylistModeShuffle {
		for p, v := range a.playlistShuffleOrder {
			if v == idx {
				a.playlistShufflePos = p
				break
			}
		}
	}

	if a.playlistPlayTestHook != nil {
		a.playlistLoadingKey = ""
		a.playlistLoadingTitle = ""
		a.musicPlayer.SetLoop(a.playlistMode == config.PlaylistModeSingle)
		if a.playlistPlayTestHook(trackKey) {
			a.playlistSeekPos = 0
			return
		}
		skipOrStop(trackTitle)
		return
	}

	// 若主音乐页或收藏/最近详情页已解码同一曲目，直接复用避免重复读盘
	if cached := a.findCachedMusicAudioDetail(trackKey); cached != nil && cached.Playable {
		a.finishPlaylistTrackLoad(seq, playlistID, idx, stepDir, skipped, trackKey, trackTitle, cached, nil)
		return
	}

	svc := a.service
	kind := entry.Kind
	id := entry.ID

	if a.win == nil {
		detail, err := svc.LoadMusicAudio(kind, id)
		a.finishPlaylistTrackLoad(seq, playlistID, idx, stepDir, skipped, trackKey, trackTitle, detail, err)
		return
	}

	go func() {
		detail, err := svc.LoadMusicAudio(kind, id)
		a.dispatchUI(func() {
			a.finishPlaylistTrackLoad(seq, playlistID, idx, stepDir, skipped, trackKey, trackTitle, detail, err)
		})
	}()
}

func (a *App) findCachedMusicAudioDetail(trackKey string) *gamedata.MusicAudioDetail {
	for _, slot := range []*musicAudioSlot{&a.musicAudioSlot, &a.recentMusicAudioSlot, &a.favMusicAudioSlot} {
		if slot != nil && slot.key == trackKey && slot.detail != nil {
			return slot.detail
		}
	}
	return nil
}

func (a *App) finishPlaylistTrackLoad(
	seq uint64,
	playlistID string,
	idx, stepDir, skipped int,
	trackKey, trackTitle string,
	detail *gamedata.MusicAudioDetail,
	loadErr error,
) {
	if a.playlistLoadSeq != seq || a.playlistPlayID != playlistID {
		return
	}
	a.playlistLoadingKey = ""
	a.playlistLoadingTitle = ""

	pl := a.records.FindPlaylist(playlistID)
	if pl == nil || len(pl.Tracks) == 0 {
		a.clearActivePlaylistSession(true)
		return
	}
	n := len(pl.Tracks)

	if loadErr != nil || detail == nil || !detail.Playable {
		if skipped+1 < n {
			a.playlistNotice = a.tf("playlists.err_track_unplayable", "title", trackTitle)
			a.playlistNoticeIsErr = false
			if a.playlistMode == config.PlaylistModeShuffle && len(a.playlistShuffleOrder) == n {
				a.playlistShufflePos = (a.playlistShufflePos + stepDir + n) % n
				a.loadAndPlayPlaylistTrack(playlistID, a.playlistShuffleOrder[a.playlistShufflePos], stepDir, skipped+1)
				return
			}
			a.loadAndPlayPlaylistTrack(playlistID, idx+stepDir, stepDir, skipped+1)
			return
		}
		a.clearActivePlaylistSession(true)
		if a.musicPlayer != nil {
			a.musicPlayer.Stop(a.win)
		}
		a.playlistNotice = a.t("playlists.err_no_playable")
		a.playlistNoticeIsErr = true
		return
	}

	a.musicPlayer.SetLoop(a.playlistMode == config.PlaylistModeSingle)
	if err := a.musicPlayer.PlayDetail(trackKey, detail, a.win); err != nil {
		a.playlistNotice = a.formatAudioPlayError(err)
		a.playlistNoticeIsErr = true
		return
	}
	a.playlistSeekPos = 0
}

// ---------------------------------------------------------------------------
// 音乐详情页顶栏「加入播放列表」按钮与浮层（复用于音乐/最近/收藏页）
// ---------------------------------------------------------------------------

func (a *App) renderMusicAddToPlaylistButton(c *ui.Context, keyPrefix string, m *gamedata.MusicEntry) {
	if m == nil {
		return
	}
	t := themeOf(c)
	recKind := config.MusicRecordKind(m.Kind)
	inCount := a.records.PlaylistsContainingTrack(recKind, m.ID)
	disabled := m.IsPlaceholder || !m.FileExists

	popKey := keyPrefix + ":" + m.Key
	popOpen := a.musicAddPlaylistPopOpen && a.musicAddPlaylistPopKey == popKey

	lbl := a.t("music.add_to_playlist")
	if inCount > 0 {
		lbl = a.tf("music.in_playlists", "count", strconv.Itoa(inCount))
	}

	btn := ui.ButtonBase(c.Key(keyPrefix + "-add-playlist-btn")).Label(lbl).
		Height(28).PaddingX(10).Radius(t.radius.md).Gap(5).
		Justify(ui.Center).AlignItems(ui.Center).
		FontSize(t.text.xs).FontWeight(500).
		Disabled(disabled).DimDisabled(false).
		Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))

	hover := btn.Hovered() && !disabled
	pressed := hover && btn.Pressed()
	fg := t.foreground
	icoCol := t.muted

	if inCount > 0 && !disabled {
		bg := t.accentSoft
		fg = t.infoText
		icoCol = t.primary
		if pressed {
			bg = bg.Mix(t.primary, 0.14)
		} else if hover {
			bg = bg.Mix(t.primary, 0.08)
		}
		btn.Background(bg).Border(hairline, t.accentBorder)
	} else {
		bg := t.background
		if disabled {
			fg = t.idle
			icoCol = t.idle
		} else if pressed {
			bg = t.hover.Mix(t.foreground, 0.05)
			icoCol = t.primary
		} else if hover || popOpen {
			bg = t.hover
			icoCol = t.primary
		}
		btn.Background(bg).Border(strokeWidth, t.input)
	}

	if disabled {
		kitTooltip(c, btn, a.t("music.add_playlist_disabled"))
	}
	btn.Children(func() {
		ui.Icon(c, icoPlaylistAdd).Size(iconSm, iconSm).Shrink(0).TextColor(icoCol)
		ui.Text(c, lbl).FontSize(t.text.xs).FontWeight(500).TextColor(fg).SingleLine()
	})

	if btn.Clicked() && !disabled {
		if popOpen {
			a.musicAddPlaylistPopOpen = false
			a.musicAddPlaylistPopKey = ""
		} else {
			a.musicAddPlaylistPopOpen = true
			a.musicAddPlaylistPopKey = popKey
			a.musicAddPlaylistDraft = ""
		}
		popOpen = a.musicAddPlaylistPopOpen && a.musicAddPlaylistPopKey == popKey
	}

	if disabled {
		return
	}

	ui.PopoverBase(c.Key(keyPrefix+"-add-playlist-popover"), btn, &popOpen, func(panel ui.Element) {
		applyOverlaySurface(c, panel.AttachTo(btn, ui.AnchorBottomEnd, ui.AnchorTopEnd).
			Margin(4, 0, 0, 0).Width(268).Padding(10).Radius(t.radius.xl), shadowOverlay)

		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, 2).Children(func() {
				ui.Text(c, a.t("music.playlist_popover_title")).FontSize(t.text.xs).FontWeight(600).TextColor(t.foreground).SingleLine()
				numText(c, a.tf("music.playlist_popover_limit",
					"count", strconv.Itoa(len(a.records.Playlists)),
					"max", strconv.Itoa(config.MaxMusicPlaylists),
				)).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			})

			if len(a.records.Playlists) == 0 {
				ui.Box(c).FillWidth().Padding(8, 6).Radius(t.radius.md).Background(t.card).Children(func() {
					ui.Text(c, a.t("music.playlist_popover_empty")).FontSize(t.text.xs).TextColor(t.muted).LineHeight(lineProse)
				})
			} else {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					for _, pl := range a.records.Playlists {
						inPl := a.records.HasTrackInPlaylist(pl.ID, recKind, m.ID)
						row := ui.ButtonBase(c.Key(keyPrefix+"-pl-opt-"+pl.ID)).Label(pl.Name).
							FillWidth().Height(30).Padding(0, 8).Radius(t.radius.md).
							Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).
							Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))
						if inPl {
							row.Background(t.accentSoft)
						} else if row.Hovered() {
							row.Background(t.tint(1.25))
						}
						row.Children(func() {
							ui.Row(c).Gap(7).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
								box := ui.Box(c).Size(15, 15).Radius(t.radius.sm).Shrink(0).Center()
								if inPl {
									box.Background(t.primary)
									box.Children(func() {
										ui.Icon(c, icoCheck).Size(10, 10).TextColor(t.primaryText)
									})
								} else {
									box.Border(strokeWidth, t.input).Background(t.background)
								}
								fw := 400
								if inPl {
									fw = 500
								}
								ui.Text(c, pl.Name).FontSize(t.text.xs).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
							})
							cntLbl := a.t("playlists.track_count_empty")
							if len(pl.Tracks) > 0 {
								cntLbl = a.tf("playlists.track_count", "count", formatInt(len(pl.Tracks)))
							}
							numText(c, cntLbl).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
						})
						if row.Clicked() {
							a.toggleTrackInPlaylist(pl.ID, recKind, m.ID)
						}
					}
				})
			}

			kitSeparator(c, false)

			if len(a.records.Playlists) < config.MaxMusicPlaylists {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Grow(1).Shrink(1).Children(func() {
						inp := kitInput(c, keyPrefix+"-pl-quick-name", &a.musicAddPlaylistDraft, kitInputOpts{
							placeholder: a.t("music.playlist_quick_placeholder"),
							label:       a.t("music.playlist_quick_placeholder"),
							size:        btnSizeXs,
							clearable:   true,
						})
						if inp.Submitted() {
							if pl := a.createPlaylist(a.musicAddPlaylistDraft); pl != nil {
								a.toggleTrackInPlaylist(pl.ID, recKind, m.ID)
								a.musicAddPlaylistDraft = ""
							}
						}
					})
					if kitButton(c, keyPrefix+"-pl-quick-add", a.t("music.playlist_quick_create"), btnOpts{
						variant: btnDefault,
						size:    btnSizeXs,
					}) {
						if pl := a.createPlaylist(a.musicAddPlaylistDraft); pl != nil {
							a.toggleTrackInPlaylist(pl.ID, recKind, m.ID)
							a.musicAddPlaylistDraft = ""
						}
					}
				})
			} else {
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, a.tf("music.playlist_limit_reached", "max", strconv.Itoa(config.MaxMusicPlaylists))).
						FontSize(t.text.micro).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
					if kitButton(c, keyPrefix+"-pl-manage", a.t("music.playlist_manage_link"), btnOpts{
						variant: btnGhost,
						size:    btnSizeXs,
					}) {
						popOpen = false
						a.musicAddPlaylistPopOpen = false
						a.musicAddPlaylistPopKey = ""
						a.navigateTab(tabPlaylists)
					}
				})
			}
		})
	})

	if !popOpen && a.musicAddPlaylistPopOpen && a.musicAddPlaylistPopKey == popKey {
		a.musicAddPlaylistPopOpen = false
		a.musicAddPlaylistPopKey = ""
	}
}

// ---------------------------------------------------------------------------
// 「工具 / 列表播放」双栏工作台视图
// ---------------------------------------------------------------------------

func (a *App) renderPlaylistsView(c *ui.Context) {
	a.ensurePlaylistSelection()
	kitResizer(c, "playlists-split", &a.playlistListW, playlistListMinWidth, playlistListMaxWidth, 8, a.t("shell.resize_playlist_list"),
		func() { a.renderPlaylistListPane(c) },
		func() { a.renderPlaylistDetailPane(c) },
	)
}

func (a *App) renderPlaylistListPane(c *ui.Context) {
	t := themeOf(c)
	count := len(a.records.Playlists)
	atLimit := count >= config.MaxMusicPlaylists

	var snap musicPlayerSnapshot
	if a.musicPlayer != nil {
		snap = a.musicPlayer.Snapshot()
	}

	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		// 顶部标题与新建按钮
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
					ui.Text(c, a.t("playlists.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					numText(c, a.tf("playlists.count_limit",
						"count", strconv.Itoa(count),
						"max", strconv.Itoa(config.MaxMusicPlaylists),
					)).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})

				if kitButton(c, "pl-new-btn", a.t("playlists.new_btn"), btnOpts{
					variant:  btnDefault,
					size:     btnSizeSm,
					icon:     icoPlus,
					disabled: atLimit,
				}) {
					a.playlistCreateOpen = !a.playlistCreateOpen
					if a.playlistCreateOpen {
						a.playlistCreateDraft = ""
					}
				}
			})

			if a.playlistCreateOpen && !atLimit {
				kitBlock(c, ui.Column(c).FillWidth().Padding(8, 10).Gap(8), toneCard).Children(func() {
					inp := kitInput(c, "pl-create-input", &a.playlistCreateDraft, kitInputOpts{
						placeholder: a.t("playlists.new_placeholder"),
						label:       a.t("playlists.new_title"),
						size:        btnSizeSm,
						clearable:   true,
					})
					if inp.Submitted() {
						if a.createPlaylist(a.playlistCreateDraft) != nil {
							a.playlistCreateOpen = false
							a.playlistCreateDraft = ""
						}
					}
					ui.Row(c).FillWidth().Justify(ui.End).Gap(6).Children(func() {
						if kitButton(c, "pl-create-cancel", a.t("common.cancel"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
							a.playlistCreateOpen = false
							a.playlistCreateDraft = ""
						}
						if kitButton(c, "pl-create-submit", a.t("playlists.create_confirm"), btnOpts{variant: btnDefault, size: btnSizeXs}) {
							if a.createPlaylist(a.playlistCreateDraft) != nil {
								a.playlistCreateOpen = false
								a.playlistCreateDraft = ""
							}
						}
					})
				})
			}
		})

		if count == 0 {
			kitEmpty(c, icoPlaylist, a.t("playlists.empty_list_title"), a.t("playlists.empty_list_desc"), func() {
				if kitButton(c, "pl-empty-create", a.t("playlists.new_title"), btnOpts{variant: btnDefault, size: btnSizeSm, icon: icoPlus}) {
					a.playlistCreateOpen = true
					a.playlistCreateDraft = ""
				}
			})
			return
		}

		// 播放列表条目（支持点击选中、上下排序、重命名、删除）
		ui.Scroll(c.Key("pl-list-scroll")).TrackScroll(&a.playlistListScroll).Grow(1).Shrink(1).Children(func() {
			ui.Column(c).FillWidth().Padding(6, 8).Gap(4).Children(func() {
				playlists := append([]config.MusicPlaylist(nil), a.records.Playlists...)
				for i, pl := range playlists {
					a.renderPlaylistSidebarRow(c, pl, i, len(playlists), snap)
				}
			})
		})

		if atLimit {
			ui.Row(c).FillWidth().Padding(8, 12).BorderWidth(hairline, 0, 0, 0).BorderColor(t.border).Children(func() {
				ui.Text(c, a.tf("playlists.limit_tip", "max", strconv.Itoa(config.MaxMusicPlaylists))).
					FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			})
		}
	})
}

func (a *App) renderPlaylistSidebarRow(c *ui.Context, pl config.MusicPlaylist, idx, total int, snap musicPlayerSnapshot) {
	t := themeOf(c)
	isSel := pl.ID == a.selectedPlaylistID
	isPlayingPl := a.playlistPlayID == pl.ID && (snap.Playing || a.playlistLoadingKey != "")

	rowWrap := ui.Row(c.Key("pl-row-wrap-"+pl.ID)).FillWidth().Padding(6, 8).Gap(6).Radius(t.radius.lg).
		AlignItems(ui.Center).Transition(colorTransition(motionFast))
	switch {
	case isSel && rowWrap.Hovered():
		rowWrap.Background(t.tint(2.25))
	case isSel:
		rowWrap.Background(t.tint(1.75))
	case rowWrap.Hovered():
		rowWrap.Background(t.tint(1))
	}

	rowWrap.Children(func() {
		// 左侧主点击区（图标 + 列表名 + 曲目数）
		selBtn := ui.ButtonBase(c.Key("pl-row-" + pl.ID)).Label(pl.Name).
			Grow(1).Shrink(1).MinWidth(0).Gap(9).AlignItems(ui.Center).Cursor(ui.CursorPointer)
		selBtn.Children(func() {
			icoCol := t.muted
			bg := t.card
			if isSel || isPlayingPl {
				icoCol = t.primary
				bg = t.accentSoft
			}
			ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(bg).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				if isPlayingPl {
					renderAudioPlaybackIndicatorKeyed(c, "pl-row-ind-"+pl.ID, true)
				} else {
					ui.Icon(c, icoPlaylist).Size(15, 15).TextColor(icoCol)
				}
			})

			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
					fw := 500
					if isSel {
						fw = 600
					}
					ui.Text(c, pl.Name).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
					if isPlayingPl {
						drawPill(c, a.t("playlists.now_playing_tag"), pillAccent)
					}
				})
				cntText := a.t("playlists.track_count_empty")
				if len(pl.Tracks) > 0 {
					cntText = a.tf("playlists.track_count", "count", formatInt(len(pl.Tracks)))
				}
				numText(c, cntText).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			})
		})
		if selBtn.Clicked() {
			a.selectPlaylist(pl.ID)
		}

		// 右侧排序与快捷操作按钮（上移 / 下移）
		ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
			if kitIconButton(c, "pl-up-"+pl.ID, icoArrowUp, a.tf("playlists.move_up_a11y", "name", pl.Name), btnOpts{
				variant:  btnGhost,
				size:     btnSizeXs,
				disabled: idx <= 0,
			}) {
				a.movePlaylist(pl.ID, -1)
			}
			if kitIconButton(c, "pl-down-"+pl.ID, icoArrowDown, a.tf("playlists.move_down_a11y", "name", pl.Name), btnOpts{
				variant:  btnGhost,
				size:     btnSizeXs,
				disabled: idx >= total-1,
			}) {
				a.movePlaylist(pl.ID, 1)
			}
		})
	})
}

func (a *App) renderPlaylistDetailPane(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Grow(1).Shrink(1).FillHeight().Children(func() {
		pl := a.selectedPlaylist()
		if pl == nil {
			kitEmpty(c, icoPlaylist, a.t("playlists.empty_select_title"), a.t("playlists.empty_select_desc"), func() {
				if len(a.records.Playlists) < config.MaxMusicPlaylists {
					if kitButton(c, "pl-detail-empty-new", a.t("playlists.new_title"), btnOpts{variant: btnDefault, size: btnSizeSm, icon: icoPlus}) {
						a.playlistCreateOpen = true
						a.playlistCreateDraft = ""
					}
				}
			})
			return
		}

		plSnapshot := pl.Clone()
		var snap musicPlayerSnapshot
		if a.musicPlayer != nil {
			snap = a.musicPlayer.Snapshot()
		}

		// 1. 顶部管理操作栏（名称 + 曲目数 + 播放全部 / 重命名 / 清空 / 删除）
		ui.Row(c).FillWidth().Padding(10, 16).Gap(10).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, plSnapshot.Name).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine().Shrink(1)
				cntLbl := a.t("playlists.track_count_empty")
				if len(plSnapshot.Tracks) > 0 {
					cntLbl = a.tf("playlists.track_count", "count", formatInt(len(plSnapshot.Tracks)))
				}
				numText(c, cntLbl).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Shrink(0)
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				if kitButton(c, "pl-play-all-btn", a.t("playlists.play_all"), btnOpts{
					variant:  btnDefault,
					size:     btnSizeSm,
					icon:     icoPlay,
					disabled: len(plSnapshot.Tracks) == 0,
				}) {
					a.playPlaylistAll(plSnapshot.ID)
				}
				if kitButton(c, "pl-rename-btn", a.t("playlists.rename_btn"), btnOpts{
					variant: btnOutline,
					size:    btnSizeSm,
					icon:    icoEdit,
				}) {
					if a.playlistRenameID == plSnapshot.ID {
						a.playlistRenameID = ""
						a.playlistRenameDraft = ""
					} else {
						a.playlistRenameID = plSnapshot.ID
						a.playlistRenameDraft = plSnapshot.Name
						a.playlistConfirmAction = ""
						a.playlistConfirmID = ""
					}
				}
				if kitButton(c, "pl-clear-btn", a.t("playlists.clear_btn"), btnOpts{
					variant:  btnOutline,
					size:     btnSizeSm,
					disabled: len(plSnapshot.Tracks) == 0,
				}) {
					a.playlistRenameID = ""
					a.playlistConfirmAction = "clear"
					a.playlistConfirmID = plSnapshot.ID
				}
				if kitButton(c, "pl-delete-btn", a.t("playlists.delete_btn"), btnOpts{
					variant: btnDanger,
					size:    btnSizeSm,
					icon:    icoTrash,
				}) {
					a.playlistRenameID = ""
					a.playlistConfirmAction = "delete"
					a.playlistConfirmID = plSnapshot.ID
				}
			})
		})

		// 2. 内联重命名条 / 清空确认条 / 删除确认条
		if a.playlistRenameID == plSnapshot.ID {
			ui.Row(c).FillWidth().Padding(10, 16).Gap(8).Background(t.card).
				BorderWidth(0, 0, hairline, 0).BorderColor(t.border).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Grow(1).Shrink(1).MaxWidth(360).Children(func() {
					inp := kitInput(c, "pl-rename-input", &a.playlistRenameDraft, kitInputOpts{
						placeholder: a.t("playlists.new_placeholder"),
						label:       a.t("playlists.rename_btn"),
						size:        btnSizeSm,
						clearable:   true,
					})
					if inp.Submitted() {
						a.renamePlaylist(plSnapshot.ID, a.playlistRenameDraft)
					}
				})
				if kitButton(c, "pl-rename-save", a.t("playlists.save_btn"), btnOpts{
					variant:  btnDefault,
					size:     btnSizeSm,
					disabled: strings.TrimSpace(a.playlistRenameDraft) == "",
				}) {
					a.renamePlaylist(plSnapshot.ID, a.playlistRenameDraft)
				}
				if kitButton(c, "pl-rename-cancel", a.t("common.cancel"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
					a.playlistRenameID = ""
					a.playlistRenameDraft = ""
				}
			})
		} else if a.playlistConfirmID == plSnapshot.ID && a.playlistConfirmAction != "" {
			tone := toneWarning
			msg := a.tf("playlists.confirm_clear", "name", plSnapshot.Name, "count", formatInt(len(plSnapshot.Tracks)))
			confirmBtn := a.t("playlists.confirm_clear_btn")
			if a.playlistConfirmAction == "delete" {
				tone = toneDanger
				msg = a.tf("playlists.confirm_delete", "name", plSnapshot.Name)
				confirmBtn = a.t("playlists.confirm_delete_btn")
			}
			ui.Box(c).FillWidth().Padding(10, 16).BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
				kitBlock(c, ui.Row(c).FillWidth().Padding(10, 12).Gap(10).Justify(ui.SpaceBetween).AlignItems(ui.Center), tone).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).Children(func() {
						ui.Icon(c, icoAlertCircle).Size(iconSm, iconSm).Shrink(0)
						ui.Text(c, msg).FontSize(t.text.xs).Grow(1).Shrink(1)
					})
					ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
						if kitButton(c, "pl-confirm-cancel", a.t("common.cancel"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
							a.playlistConfirmAction = ""
							a.playlistConfirmID = ""
						}
						if kitButton(c, "pl-confirm-ok", confirmBtn, btnOpts{variant: btnDanger, size: btnSizeXs}) {
							if a.playlistConfirmAction == "delete" {
								a.deletePlaylist(plSnapshot.ID)
							} else {
								a.clearPlaylist(plSnapshot.ID)
							}
						}
					})
				})
			})
		}

		// 3. 列表播放控制坞（当前曲目、模式切换、上/下一首、播放/暂停/停止、进度与音量）
		a.renderPlaylistControlDock(c, plSnapshot, snap)

		// 4. 曲目列表区域
		if len(plSnapshot.Tracks) == 0 {
			kitEmpty(c, icoMusic, a.t("playlists.empty_tracks_title"), a.t("playlists.empty_tracks_desc"), func() {
				if kitButton(c, "pl-go-music", a.t("playlists.browse_music"), btnOpts{variant: btnOutline, size: btnSizeSm, icon: icoMusic}) {
					a.navigateTab(tabMusic)
				}
			})
			return
		}

		ui.Scroll(c.Key("pl-tracks-scroll")).TrackScroll(&a.playlistTrackScroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(8, 12, 16, 12).Gap(3).Children(func() {
				for idx, ref := range plSnapshot.Tracks {
					a.renderPlaylistTrackRow(c, plSnapshot, idx, ref, snap)
				}
			})
		})
	})
}

func (a *App) renderPlaylistControlDock(c *ui.Context, pl config.MusicPlaylist, snap musicPlayerSnapshot) {
	t := themeOf(c)
	isActivePl := a.playlistPlayID == pl.ID && (snap.Active() || a.playlistLoadingKey != "")
	hasTracks := len(pl.Tracks) > 0

	ui.Column(c).FillWidth().Padding(12, 16).Gap(10).Background(t.card).
		BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
		// 第一行：当前播放曲目状态 + 播放模式切换（列表循环 / 随机播放 / 单曲循环）
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(180).Children(func() {
				switch {
				case isActivePl && a.playlistLoadingKey != "":
					ui.Spinner(c).FontSize(spinnerSizeMd).TextColor(t.primary)
					ui.Text(c, a.tf("playlists.dock_loading", "title", a.playlistLoadingTitle)).
						FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				case isActivePl:
					_, _, title, ok := a.resolvePlayingMusicTrack(snap.TrackKey)
					if !ok {
						title = snap.TrackKey
					}
					renderAudioPlaybackIndicatorKeyed(c, "pl-dock-ind-"+pl.ID, snap.Playing)
					ui.Text(c, title).FontSize(t.text.sm).FontWeight(600).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
					if a.playlistPlayIdx >= 0 && len(pl.Tracks) > 0 {
						numText(c, a.tf("shell.player_playlist_progress",
							"cur", strconv.Itoa(a.playlistPlayIdx+1),
							"total", strconv.Itoa(len(pl.Tracks)),
						)).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Shrink(0)
					}
				case a.playlistPlayID != "" && a.playlistPlayID != pl.ID && snap.Active():
					otherName := ""
					if other := a.activePlayingPlaylist(); other != nil {
						otherName = other.Name
					}
					ui.Icon(c, icoMusic).Size(iconSm, iconSm).Shrink(0).TextColor(t.muted)
					ui.Text(c, a.tf("playlists.dock_other_playing", "name", otherName)).
						FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				default:
					ui.Icon(c, icoPlaylist).Size(iconSm, iconSm).Shrink(0).TextColor(t.muted)
					ui.Text(c, a.t("playlists.dock_idle")).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				}
			})

			// 三种播放模式切换
			modeIdx := 0
			switch a.playlistMode {
			case config.PlaylistModeShuffle:
				modeIdx = 1
			case config.PlaylistModeSingle:
				modeIdx = 2
			}
			modeLabels := []string{
				a.t("playlists.mode_loop"),
				a.t("playlists.mode_shuffle"),
				a.t("playlists.mode_single"),
			}
			if next, changed := kitSegmentedTabs(c, "pl-play-mode", modeIdx, modeLabels); changed {
				switch next {
				case 1:
					a.setPlaylistMode(config.PlaylistModeShuffle)
				case 2:
					a.setPlaylistMode(config.PlaylistModeSingle)
				default:
					a.setPlaylistMode(config.PlaylistModeLoop)
				}
			}
		})

		// 第二行：传输按钮 + 进度滑块 + 音量滑块
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				if renderMiniTransportButton(c, "pl-prev-btn", icoSkipBack, a.t("shell.player_prev"), false) && hasTracks {
					if a.playlistPlayID != pl.ID {
						a.playlistPlayID = pl.ID
						a.playlistPlayIdx = 0
					}
					a.playPlaylistPrev()
				}

				toggleIco := icoPlay
				toggleTip := a.t("music.btn_play")
				if isActivePl && snap.Playing {
					toggleIco = icoPause
					toggleTip = a.t("shell.player_pause")
				} else if isActivePl && snap.Paused {
					toggleTip = a.t("shell.player_resume")
				}
				if renderMiniTransportButton(c, "pl-toggle-btn", toggleIco, toggleTip, isActivePl && snap.Playing) && hasTracks {
					if isActivePl && a.musicPlayer != nil && snap.HasTrack {
						a.musicPlayer.TogglePlayPause(a.win)
					} else {
						a.playPlaylistAll(pl.ID)
					}
				}

				if renderMiniTransportButton(c, "pl-next-btn", icoSkipForward, a.t("shell.player_next"), false) && hasTracks {
					if a.playlistPlayID != pl.ID {
						a.playlistPlayID = pl.ID
						a.playlistPlayIdx = -1
					}
					a.playPlaylistNext()
				}

				if renderMiniTransportButton(c, "pl-stop-btn", icoStop, a.t("shell.player_stop"), false) && isActivePl {
					a.stopMusicPlayback()
				}
			})

			// 进度条
			hasDur := isActivePl && snap.HasTrack && snap.Duration > 0
			maxSec := 1.0
			if hasDur {
				maxSec = snap.Duration.Seconds()
				a.playlistSeekPos = snap.Position.Seconds()
				if a.playlistSeekPos < 0 {
					a.playlistSeekPos = 0
				}
				if a.playlistSeekPos > maxSec {
					a.playlistSeekPos = maxSec
				}
			} else {
				a.playlistSeekPos = 0
			}
			curLabel := formatAudioSec(a.playlistSeekPos)
			durLabel := "--:--"
			if hasDur {
				durLabel = formatAudioSec(maxSec)
			}

			numText(c, curLabel).FontSize(t.text.xs).TextColor(t.subdued).Width(38).Shrink(0)

			seekSlider := ui.SliderBase(c.Key("pl-seek-slider"), &a.playlistSeekPos, 0, maxSec).
				Label(a.t("shell.player_seek_label")).Grow(1).Shrink(1).Height(22).Padding(0, 6).Disabled(!hasDur)
			if hasDur {
				seekSlider.Cursor(ui.CursorPointer)
			}
			seekSlider.Draw(func(p *ui.Painter, r ui.Rect) {
				trackW := r.W - 12
				if trackW < 1 {
					return
				}
				ratio := float32(0)
				if hasDur && maxSec > 0 {
					ratio = min(max(float32(a.playlistSeekPos/maxSec), 0), 1)
				}
				trackY := r.Y + (r.H-4)/2
				p.Fill(ui.Rect{X: r.X + 6, Y: trackY, W: trackW, H: 4}, t.border, 2)
				if ratio > 0 {
					p.Fill(ui.Rect{X: r.X + 6, Y: trackY, W: trackW * ratio, H: 4}, t.primary, 2)
				}
				if hasDur {
					thumbX := r.X + 6 + trackW*ratio - 5
					p.Fill(ui.Rect{X: thumbX, Y: r.Y + (r.H-10)/2, W: 10, H: 10}, t.primary, 5)
				}
			})
			if seekSlider.Changed() && hasDur && a.musicPlayer != nil {
				a.musicPlayer.Seek(time.Duration(a.playlistSeekPos * float64(time.Second)))
			}

			numText(c, durLabel).FontSize(t.text.xs).TextColor(t.muted).Width(38).TextAlign(ui.End).Shrink(0)

			// 静音 + 音量滑块
			volIco := icoVolume
			volTip := a.t("music.mute")
			if snap.Muted || a.musicVolume <= 0 {
				volIco = icoVolumeMute
				volTip = a.t("music.unmute")
			}
			if kitIconButton(c, "pl-mute-btn", volIco, volTip, btnOpts{variant: btnGhost, size: btnSizeXs}) {
				if a.musicPlayer != nil {
					a.musicPlayer.ToggleMute()
				}
			}
			volSlider := ui.SliderBase(c.Key("pl-vol-slider"), &a.musicVolume, 0, 100).
				Width(76).Height(22).Padding(0, 6).Cursor(ui.CursorPointer)
			volSlider.Draw(func(p *ui.Painter, r ui.Rect) {
				trackW := r.W - 12
				if trackW < 1 {
					return
				}
				effPct := a.musicVolume
				if snap.Muted {
					effPct = 0
				}
				ratio := min(max(float32(effPct/100.0), 0), 1)
				trackY := r.Y + (r.H-4)/2
				p.Fill(ui.Rect{X: r.X + 6, Y: trackY, W: trackW, H: 4}, t.border, 2)
				if ratio > 0 {
					p.Fill(ui.Rect{X: r.X + 6, Y: trackY, W: trackW * ratio, H: 4}, t.primary, 2)
				}
				thumbX := r.X + 6 + trackW*ratio - 5
				p.Fill(ui.Rect{X: thumbX, Y: r.Y + (r.H-10)/2, W: 10, H: 10}, t.primary, 5)
			})
			if volSlider.Changed() && a.musicPlayer != nil {
				a.musicPlayer.SetVolume(a.musicVolume / 100.0)
			}
		})

		if a.playlistNotice != "" {
			tone := toneInfo
			if a.playlistNoticeIsErr {
				tone = toneWarning
			}
			kitAlert(c, tone, a.playlistNotice)
		}
	})
}

func (a *App) renderPlaylistTrackRow(c *ui.Context, pl config.MusicPlaylist, idx int, ref config.RecordRef, snap musicPlayerSnapshot) {
	t := themeOf(c)
	entry := a.resolvePlaylistTrackEntry(ref)
	trackKey := musicRefKey(ref)
	isCurrent := a.playlistPlayID == pl.ID && a.playlistPlayIdx == idx && (snap.TrackKey == trackKey && snap.Active() || a.playlistLoadingKey == trackKey)
	isPlaying := isCurrent && snap.Playing
	isLoading := isCurrent && a.playlistLoadingKey == trackKey

	title := a.tf("playlists.track_missing", "id", strconv.Itoa(ref.ID))
	sub := ""
	kindLbl := a.t("music.kind_bgm")
	kindCol := t.muted
	if ref.Kind == config.RecordKindOrchestrion {
		kindLbl = a.t("music.kind_orch")
		kindCol = t.infoText
	}
	if entry != nil {
		title = nonEmptyMusicText(entry.Title, entry.FileStem, fmt.Sprintf("#%d", entry.ID))
		sub = a.formatMusicRowSubtitle(*entry)
	}

	rowKey := fmt.Sprintf("pl-tr-%s-%d-%s", pl.ID, idx, trackKey)
	row := ui.Row(c.Key(rowKey)).FillWidth().Padding(6, 10).Gap(8).Radius(t.radius.lg).
		AlignItems(ui.Center).Transition(colorTransition(motionFast))
	switch {
	case isCurrent && row.Hovered():
		row.Background(t.accentSoft.Mix(t.primary, 0.08))
	case isCurrent:
		row.Background(t.accentSoft)
	case row.Hovered():
		row.Background(t.tint(1))
	}

	row.Children(func() {
		// 左侧点击播放区域
		playArea := ui.ButtonBase(c.Key(rowKey + "-play")).Label(a.tf("playlists.play_track_a11y", "name", title)).
			Grow(1).Shrink(1).MinWidth(0).Gap(10).AlignItems(ui.Center).Cursor(ui.CursorPointer)
		playArea.Children(func() {
			// 序号或动态声波指示
			ui.Box(c).Width(24).Center().Shrink(0).Children(func() {
				switch {
				case isLoading:
					ui.Spinner(c).FontSize(spinnerSizeSm).TextColor(t.primary)
				case isPlaying:
					renderAudioPlaybackIndicatorKeyed(c, rowKey+"-ind", true)
				case isCurrent:
					ui.Icon(c, icoPause).Size(12, 12).TextColor(t.primary)
				default:
					numText(c, strconv.Itoa(idx+1)).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				}
			})

			// 图标
			if entry != nil && entry.ItemIconID > 0 {
				a.drawGameIcon(c, entry.ItemIconID, false, 30, t.radius.md)
			} else {
				icoCol := t.muted
				bg := t.card
				if isCurrent {
					icoCol = t.primary
					bg = t.background
				}
				ui.Box(c).Size(30, 30).Radius(t.radius.md).Background(bg).Border(hairline, t.border).Center().Shrink(0).Children(func() {
					ui.Icon(c, icoMusic).Size(14, 14).TextColor(icoCol)
				})
			}

			// 标题与副标题
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					fw := 500
					fg := t.foreground
					if isCurrent {
						fw = 600
						fg = t.primary
					}
					ui.Text(c, title).FontSize(t.text.sm).FontWeight(fw).TextColor(fg).SingleLine().Grow(1).Shrink(1)
					ui.Text(c, kindLbl).FontSize(t.text.micro).TextColor(kindCol).SingleLine().Shrink(0)
				})
				if sub != "" {
					ui.Text(c, sub).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				}
			})
		})
		if playArea.Clicked() {
			a.playPlaylistTrackAt(pl.ID, idx)
		}

		// 右侧曲目排序、跳转与移除按钮
		ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
			if kitIconButton(c, rowKey+"-up", icoArrowUp, a.tf("playlists.move_up_a11y", "name", title), btnOpts{
				variant:  btnGhost,
				size:     btnSizeXs,
				disabled: idx <= 0,
			}) {
				a.movePlaylistTrack(pl.ID, idx, -1)
			}
			if kitIconButton(c, rowKey+"-down", icoArrowDown, a.tf("playlists.move_down_a11y", "name", title), btnOpts{
				variant:  btnGhost,
				size:     btnSizeXs,
				disabled: idx >= len(pl.Tracks)-1,
			}) {
				a.movePlaylistTrack(pl.ID, idx, 1)
			}
			if entry != nil {
				if kitIconButton(c, rowKey+"-open", icoExternalLink, a.tf("playlists.open_track_a11y", "name", title), btnOpts{
					variant: btnGhost,
					size:    btnSizeXs,
				}) {
					a.inspectMusicFromOtherTab(entry.Kind, entry.ID)
				}
			}
			if kitIconButton(c, rowKey+"-rm", icoClose, a.tf("playlists.remove_track_a11y", "name", title), btnOpts{
				variant: btnGhost,
				size:    btnSizeXs,
			}) {
				a.removeTrackFromPlaylist(pl.ID, ref.Kind, ref.ID)
			}
		})
	})
	if entry != nil {
		a.attachMusicContextMenu(c, row, *entry)
	}
}
