package uiapp

import (
	"testing"
	"time"

	"github.com/InfSein/xiv-data-viewer/internal/config"
	"github.com/InfSein/xiv-data-viewer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

func buildTestPlaylistStore() *gamedata.Store {
	bgm10 := gamedata.MusicEntry{
		Key:           "bgm:10",
		Kind:          gamedata.MusicKindBGM,
		ID:            10,
		Title:         "重生之境序曲",
		File:          "music/ffxiv/BGM_System_Title.scd",
		FileStem:      "BGM_System_Title",
		ExpansionID:   0,
		ExpansionName: "重生之境",
		FileExists:    true,
	}
	bgm20 := gamedata.MusicEntry{
		Key:           "bgm:20",
		Kind:          gamedata.MusicKindBGM,
		ID:            20,
		Title:         "暗影之逆焰主题曲",
		File:          "music/ex3/BGM_EX3_Title.scd",
		FileStem:      "BGM_EX3_Title",
		ExpansionID:   3,
		ExpansionName: "暗影之逆焰",
		FileExists:    true,
	}
	orch100 := gamedata.MusicEntry{
		Key:           "orchestrion:100",
		Kind:          gamedata.MusicKindOrchestrion,
		ID:            100,
		Title:         "明日与明日",
		NameCn:        "明日与明日",
		File:          "music/ex3/BGM_ORCH_100.scd",
		FileStem:      "BGM_ORCH_100",
		ExpansionID:   3,
		ExpansionName: "暗影之逆焰",
		CategoryID:    1,
		CategoryName:  "剧情",
		FileExists:    true,
	}
	return &gamedata.Store{
		PrimaryVersion: "2026.11.01",
		Music:          []gamedata.MusicEntry{bgm10, bgm20, orch100},
		BGMs:           []gamedata.MusicEntry{bgm10, bgm20},
		Orchestrions:   []gamedata.MusicEntry{orch100},
		MusicByKey: map[string]gamedata.MusicEntry{
			bgm10.Key:   bgm10,
			bgm20.Key:   bgm20,
			orch100.Key: orch100,
		},
		BGMByID:  map[int]gamedata.MusicEntry{10: bgm10, 20: bgm20},
		OrchByID: map[int]gamedata.MusicEntry{100: orch100},
	}
}

func TestPlaylistToolSidebarAddFromMusicManageAndMiniPlayer(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	store := buildTestPlaylistStore()
	svc := gamedata.NewService(store)
	app.activateLangState(&langSessionCache{
		service: svc,
		status:  svc.GetSystemStatus(),
	}, false)
	app.mode = modeReady

	// 在无音频设备的无头测试环境中接入模拟播放回调，验证完整的队列切歌、循环与迷你播放器联动
	app.playlistPlayTestHook = func(trackKey string) bool {
		app.musicPlayer.setMockPlaybackForTest(trackKey, true)
		app.musicPlayer.setMockProgressForTest(15*time.Second, 180*time.Second)
		return true
	}

	tt := ui.NewTester(app.View, 1366, 768)

	// 1. 验证侧边栏「工具」菜单组包含「列表播放」，位于「文本检索」下方
	toolsHdr, okT := tt.Find(app.t("nav.section.tools"))
	diffNav, okD := tt.Find(app.t("nav.diff"))
	textNav, okTS := tt.Find(app.t("nav.text_search"))
	plNav, okPL := tt.Find(app.t("nav.playlists"))
	if !okT || !okD || !okTS || !okPL {
		t.Fatalf("工具菜单组缺少导航项: %v", tt.Texts())
	}
	if !(toolsHdr.Y < diffNav.Y && diffNav.Y < textNav.Y && textNav.Y < plNav.Y) {
		t.Fatalf("「列表播放」应位于工具菜单组底部: tools=%.1f diff=%.1f text=%.1f pl=%.1f",
			toolsHdr.Y, diffNav.Y, textNav.Y, plNav.Y)
	}

	// 2. 在「音乐」页面浏览曲目并通过「加入列表」浮层快速新建播放列表并添加三首曲目
	if err := tt.Click(app.t("nav.music")); err != nil {
		t.Fatalf("打开音乐页失败: %v", err)
	}
	if err := tt.Click("重生之境序曲"); err != nil {
		t.Fatalf("选择第一首 BGM 失败: %v", err)
	}
	if err := tt.Click(app.t("music.add_to_playlist")); err != nil {
		t.Fatalf("点击「加入列表」按钮失败: %v", err)
	}
	if err := tt.Click(app.t("music.playlist_quick_placeholder")); err != nil {
		t.Fatalf("聚焦快速新建输入框失败: %v", err)
	}
	tt.Type("我的常听")
	if err := tt.Click(app.t("music.playlist_quick_create")); err != nil {
		t.Fatalf("点击「新建并添加」失败: %v", err)
	}
	if len(app.records.Playlists) != 1 || app.records.Playlists[0].Name != "我的常听" || len(app.records.Playlists[0].Tracks) != 1 {
		t.Fatalf("快速新建并添加歌曲失败: %+v", app.records.Playlists)
	}
	if !tt.HasText(app.tf("music.in_playlists", "count", "1")) {
		t.Fatalf("添加后按钮应更新为「已加入 (1)」: %v", tt.Texts())
	}

	// 再将其余两首曲目加入「我的常听」
	if err := tt.Click("暗影之逆焰主题曲"); err != nil {
		t.Fatalf("选择第二首 BGM 失败: %v", err)
	}
	if err := tt.Click(app.t("music.add_to_playlist")); err != nil {
		t.Fatalf("打开第二首曲目加入列表浮层失败: %v", err)
	}
	if err := tt.Click("我的常听"); err != nil {
		t.Fatalf("勾选加入「我的常听」失败: %v", err)
	}

	if err := tt.Click("明日与明日"); err != nil {
		t.Fatalf("选择管弦乐琴曲目失败: %v", err)
	}
	if err := tt.Click(app.t("music.add_to_playlist")); err != nil {
		t.Fatalf("打开第三首曲目加入列表浮层失败: %v", err)
	}
	if err := tt.Click("我的常听"); err != nil {
		t.Fatalf("勾选第三首加入「我的常听」失败: %v", err)
	}
	if len(app.records.Playlists[0].Tracks) != 3 {
		t.Fatalf("「我的常听」应包含 3 首曲目，实际 %d", len(app.records.Playlists[0].Tracks))
	}

	// 3. 切到「列表播放」页，新建第二个播放列表，测试列表排序、重命名、曲目排序
	if err := tt.Click(app.t("nav.playlists")); err != nil {
		t.Fatalf("打开列表播放页失败: %v", err)
	}
	if app.tab != tabPlaylists {
		t.Fatalf("当前页签应为 tabPlaylists，实际 %v", app.tab)
	}
	if err := tt.Click(app.t("playlists.new_btn")); err != nil {
		t.Fatalf("点击新建播放列表按钮失败: %v", err)
	}
	if err := tt.Click(app.t("playlists.new_title")); err != nil {
		t.Fatalf("聚焦新建列表输入框失败: %v", err)
	}
	tt.Type("副本歌单")
	if err := tt.Click(app.t("playlists.create_confirm")); err != nil {
		t.Fatalf("确认创建第二个播放列表失败: %v", err)
	}
	if len(app.records.Playlists) != 2 || app.records.Playlists[1].Name != "副本歌单" {
		t.Fatalf("创建第二个播放列表异常: %+v", app.records.Playlists)
	}

	// 将「副本歌单」上移到第一位，并重命名为「高难BGM」
	if err := tt.Click(app.t("playlists.move_up") + " 副本歌单"); err != nil {
		t.Fatalf("上移播放列表失败: %v", err)
	}
	if app.records.Playlists[0].Name != "副本歌单" {
		t.Fatalf("上移后「副本歌单」应排在首位，实际 %+v", app.records.Playlists)
	}
	if err := tt.Click(app.t("playlists.rename_btn")); err != nil {
		t.Fatalf("点击重命名按钮失败: %v", err)
	}
	app.playlistRenameDraft = "高难BGM"
	tt.Frame()
	if err := tt.Click(app.t("playlists.save_btn")); err != nil {
		t.Fatalf("保存重命名失败: %v", err)
	}
	if app.records.Playlists[0].Name != "高难BGM" {
		t.Fatalf("重命名未生效: %+v", app.records.Playlists[0])
	}

	// 选中「我的常听」，测试曲目上移并点击「播放全部」
	if err := tt.Click("我的常听"); err != nil {
		t.Fatalf("选中「我的常听」失败: %v", err)
	}
	if err := tt.Click(app.t("playlists.move_up") + " 明日与明日"); err != nil {
		t.Fatalf("上移曲目失败: %v", err)
	}
	if app.records.Playlists[1].Tracks[1].ID != 100 {
		t.Fatalf("曲目上移后「明日与明日」应位于第 2 位: %+v", app.records.Playlists[1].Tracks)
	}

	// 4. 点击「播放全部」，验证列表循环自动切歌、随机播放与单曲循环
	if err := tt.Click(app.t("playlists.play_all")); err != nil {
		t.Fatalf("点击「播放全部」失败: %v", err)
	}
	if app.musicPlayer.Snapshot().TrackKey != "bgm:10" || app.musicPlayer.Snapshot().Loop {
		t.Fatalf("列表循环播放首曲异常: snap=%+v", app.musicPlayer.Snapshot())
	}

	// 模拟曲目自然结束 -> 列表循环自动切到第 2 首（orchestrion:100），再结束切第 3 首（bgm:20），再结束回到第 1 首
	app.musicPlayer.triggerMockTrackEndForTest()
	if app.musicPlayer.Snapshot().TrackKey != "orchestrion:100" || app.playlistPlayIdx != 1 {
		t.Fatalf("列表循环第 1 次自动切歌失败: key=%q idx=%d", app.musicPlayer.Snapshot().TrackKey, app.playlistPlayIdx)
	}
	app.musicPlayer.triggerMockTrackEndForTest()
	if app.musicPlayer.Snapshot().TrackKey != "bgm:20" || app.playlistPlayIdx != 2 {
		t.Fatalf("列表循环第 2 次自动切歌失败: key=%q idx=%d", app.musicPlayer.Snapshot().TrackKey, app.playlistPlayIdx)
	}
	app.musicPlayer.triggerMockTrackEndForTest()
	if app.musicPlayer.Snapshot().TrackKey != "bgm:10" || app.playlistPlayIdx != 0 {
		t.Fatalf("列表循环末曲结束应回到首曲: key=%q idx=%d", app.musicPlayer.Snapshot().TrackKey, app.playlistPlayIdx)
	}

	// 切换「单曲循环」，验证底层播放器开启 Loop
	if err := tt.Click(app.t("playlists.mode_single")); err != nil {
		t.Fatalf("切换单曲循环失败: %v", err)
	}
	if app.playlistMode != config.PlaylistModeSingle || !app.musicPlayer.Snapshot().Loop {
		t.Fatalf("单曲循环应启用音频单曲循环: mode=%q loop=%v", app.playlistMode, app.musicPlayer.Snapshot().Loop)
	}

	// 切换「随机播放」，验证底层关闭单曲 Loop 且走完一轮不重复覆盖全部 3 首
	if err := tt.Click(app.t("playlists.mode_shuffle")); err != nil {
		t.Fatalf("切换随机播放失败: %v", err)
	}
	if app.playlistMode != config.PlaylistModeShuffle || app.musicPlayer.Snapshot().Loop {
		t.Fatalf("随机播放应关闭单曲循环: mode=%q loop=%v", app.playlistMode, app.musicPlayer.Snapshot().Loop)
	}
	seenShuffle := map[string]bool{app.musicPlayer.Snapshot().TrackKey: true}
	app.musicPlayer.triggerMockTrackEndForTest()
	seenShuffle[app.musicPlayer.Snapshot().TrackKey] = true
	app.musicPlayer.triggerMockTrackEndForTest()
	seenShuffle[app.musicPlayer.Snapshot().TrackKey] = true
	if len(seenShuffle) != 3 {
		t.Fatalf("随机播放一轮应不重复地覆盖全部 3 首曲目，实际 %+v", seenShuffle)
	}

	// 5. 切回物品页，验证右上角迷你播放器深度接入列表播放（曲名、列表上下文、上一首/下一首、模式切换与「查看列表」跳转）
	app.setPlaylistMode(config.PlaylistModeLoop)
	app.playPlaylistTrackAt(app.records.Playlists[1].ID, 0) // bgm:10 ("重生之境序曲")
	if err := tt.Click(app.t("nav.items")); err != nil {
		t.Fatalf("切换到物品页失败: %v", err)
	}
	tt.Move(20, 20)
	tt.Frame()

	pillLabel := app.tf("shell.player_status_playing", "title", "重生之境序曲")
	pillRect, okPill := tt.Find(pillLabel)
	if !okPill {
		t.Fatalf("右上角迷你播放器未展示正在列表播放的曲目: %v", tt.Texts())
	}
	tt.Move(pillRect.X+pillRect.W/2, pillRect.Y+pillRect.H/2)
	if !app.playerPopoverOpen || !tt.HasText("我的常听") || !tt.HasText("1 / 3") || !tt.HasText(app.t("shell.player_jump_playlist_btn")) {
		t.Fatalf("悬停右上角播放器应显示所属播放列表、曲目序号与查看列表按钮: open=%v texts=%v", app.playerPopoverOpen, tt.Texts())
	}

	// 在右上角浮层中点击「下一首」与「模式切换」
	if err := tt.Click(app.t("shell.player_next")); err != nil {
		t.Fatalf("在右上角迷你播放器点击下一首失败: %v", err)
	}
	if app.musicPlayer.Snapshot().TrackKey != "orchestrion:100" || app.playlistPlayIdx != 1 {
		t.Fatalf("右上角点击下一首未切换到第 2 首: key=%q idx=%d", app.musicPlayer.Snapshot().TrackKey, app.playlistPlayIdx)
	}
	modeTip := app.tf("playlists.mode_switch_tip", "mode", app.t("playlists.mode_loop"))
	if err := tt.Click(modeTip); err != nil {
		t.Fatalf("在右上角迷你播放器切换播放模式失败: %v", err)
	}
	if app.playlistMode != config.PlaylistModeShuffle {
		t.Fatalf("点击模式切换后应进入随机播放，实际 %q", app.playlistMode)
	}

	// 点击右上角浮层中的「查看列表」应跳回「列表播放」并关闭浮层
	if err := tt.Click(app.t("shell.player_jump_playlist_btn")); err != nil {
		t.Fatalf("点击右上角查看列表按钮失败: %v", err)
	}
	if app.tab != tabPlaylists || app.selectedPlaylistID != app.records.Playlists[1].ID || app.playerPopoverOpen {
		t.Fatalf("点击查看列表后跳转状态异常: tab=%v sel=%q open=%v", app.tab, app.selectedPlaylistID, app.playerPopoverOpen)
	}

	// 6. 验证 1024×640 最小窗口下渲染与清空/删除确认流程及 5 个列表上限
	ttMin := ui.NewTester(app.View, 1024, 640)
	if err := ttMin.Click(app.t("playlists.clear_btn")); err != nil {
		t.Fatalf("点击清空播放列表按钮失败: %v", err)
	}
	if err := ttMin.Click(app.t("playlists.confirm_clear_btn")); err != nil {
		t.Fatalf("确认清空播放列表失败: %v", err)
	}
	if len(app.records.Playlists[1].Tracks) != 0 || app.musicPlayer.Snapshot().Active() {
		t.Fatalf("清空正在播放的列表后应清空曲目并停止播放: tracks=%d active=%v",
			len(app.records.Playlists[1].Tracks), app.musicPlayer.Snapshot().Active())
	}

	if err := ttMin.Click(app.t("playlists.delete_btn")); err != nil {
		t.Fatalf("点击删除播放列表按钮失败: %v", err)
	}
	if err := ttMin.Click(app.t("playlists.confirm_delete_btn")); err != nil {
		t.Fatalf("确认删除播放列表失败: %v", err)
	}
	if len(app.records.Playlists) != 1 || app.records.Playlists[0].Name != "高难BGM" {
		t.Fatalf("删除播放列表后剩余列表异常: %+v", app.records.Playlists)
	}

	// 填满至 5 个列表，验证超过上限无法继续创建且持久化重启可恢复
	for len(app.records.Playlists) < config.MaxMusicPlaylists {
		if app.createPlaylist("") == nil {
			t.Fatalf("补齐第 %d 个列表失败", len(app.records.Playlists)+1)
		}
	}
	if app.createPlaylist("第 6 个") != nil {
		t.Fatalf("达到 5 个上限后不应允许继续创建")
	}
	app.flushRecordsSave()

	app2 := newZHApp(t, dataDir)
	defer app2.Close()
	if len(app2.records.Playlists) != config.MaxMusicPlaylists || app2.playlistMode != config.PlaylistModeShuffle {
		t.Fatalf("重启后播放列表与播放模式恢复异常: count=%d mode=%q", len(app2.records.Playlists), app2.playlistMode)
	}
}
