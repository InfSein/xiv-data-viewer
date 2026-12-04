package uiapp

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/InfSein/xiv-explorer/internal/ai"
	"github.com/InfSein/xiv-explorer/internal/backup"
	"github.com/InfSein/xiv-explorer/internal/changelog"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/exporter"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/snapshot"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/InfSein/xiv-explorer/internal/updater"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type appMode uint8

const (
	modeSetup appMode = iota
	modeLoading
	modeReady
)

type setupServerMode uint8

const (
	setupModeCN setupServerMode = iota
	setupModeGlobal
	setupModeBoth
)

type loadStage uint8

const (
	loadStageSheets loadStage = iota
	loadStageIndices
)

type activeTab uint8

const (
	tabWorkbench activeTab = iota
	tabQuests
	tabLeves
	tabAchievements
	tabDuties
	tabMounts
	tabCompanions
	tabTripleTriad
	tabActions
	tabMusic
	tabIcons
	tabRecent
	tabFavorites
	tabDiff
	tabTextSearch
	tabPlaylists
	tabTranslator
	tabAssistant
	tabChangelog
	tabSettings
)

type recordKey struct {
	kind config.RecordKind
	id   int
}

// MapMarkerData 描述地图预览弹窗所需的区域、坐标与贴图路径。
type MapMarkerData struct {
	Title      string
	Subtitle   string
	RegionName string
	ZoneName   string
	PlaceName  string
	MapPath    string
	CoordX     float64
	CoordY     float64
	NormX      float64
	NormY      float64
}

type langSessionCache struct {
	service           *gamedata.Service
	backupSvc         *backup.Service
	exporterSvc       *exporter.Service
	iconExporterSvc   *exporter.IconService
	diffExporterSvc   *exporter.DiffService
	actionExporterSvc *exporter.ActionService
	status            gamedata.SystemStatus
	versionStatus     backup.VersionStatusResponse
	exportTotalShts   int
}

// App 维护 FFXIV Explorer 纯 Go 原生客户端的全部运行态与界面状态。
type App struct {
	win        *mygo.Window
	vibrancy   bool
	appVersion string
	dataDir    string
	schemasFS  fs.FS

	mode appMode
	tab  activeTab

	// 窗口外壳与面板布局状态（Godwit 风格）
	sidebarHidden        bool
	sidebarW             float32
	listW                float32
	tabHistory           []activeTab
	tabAhead             []activeTab
	focusSearch          bool
	focusPageSearch      bool
	globalSearchQ        string
	globalSearchOpen     bool
	globalSearchIdx      int
	globalSearchScrollTo bool
	globalSearchScroll   ui.ScrollState
	globalSearchRes      gamedata.GlobalSearchResult
	statusPopoverOpen    bool
	langPopoverOpen      bool
	playerPopoverOpen    bool
	playerSeekPos        float64
	lastOpenedURL        string

	// 多语言会话缓存与共享只读客户端句柄（消除切语言重加载与图标闪烁）
	langSwitching      bool
	langCache          map[i18n.Lang]*langSessionCache
	langCachePathSig   string
	sharedCNReader     *sqpack.GameReader
	sharedGlobalReader *sqpack.GameReader

	// 串行异步配置落盘队列（避免点击切语言/主题时阻塞主 UI 帧）
	saveMu      sync.Mutex
	saveNextCfg config.AppConfig
	savePending bool
	saveRunning bool
	saveDone    chan struct{}

	// 最近浏览（上限 500 条）与收藏名单及异步落盘队列
	records        config.UserRecords
	favSet         map[recordKey]bool
	saveRecMu      sync.Mutex
	saveRecNext    config.UserRecords
	saveRecPending bool
	saveRecRunning bool
	saveRecDone    chan struct{}

	// 配置与引导/设置表单草稿
	cfg              config.AppConfig
	lang             i18n.Lang
	setupMode        setupServerMode
	setupModeTouched bool
	loadReturnTab    activeTab
	draftCNPath      string
	draftGlobalPath  string
	draftError       string
	draftNotice      string
	loadError        string
	pathDiagCache    map[string]cachedPathDiag

	// 异步加载阶段与真实进度
	loadSeq          uint64
	loadStartedAt    time.Time
	loadingCNVer     string
	loadingGlobalVer string
	loadStage        loadStage
	loadSheetsDone   int
	loadSheetsTotal  int
	loadIndexStep    int
	loadIndexTotal   int
	loadingStatusTxt string

	// 核心后端服务
	service           *gamedata.Service
	backupSvc         *backup.Service
	exporterSvc       *exporter.Service
	iconExporterSvc   *exporter.IconService
	diffExporterSvc   *exporter.DiffService
	actionExporterSvc *exporter.ActionService
	bitmaps           *BitmapCache
	modelViewer       *modelViewerState

	// 系统与版本状态
	status              *gamedata.SystemStatus
	versionStatus       *backup.VersionStatusResponse
	dismissUpdateBanner bool

	// 道具工作台状态
	itemQuery          gamedata.ItemSearchQuery
	itemMinIlvlStr     string
	itemMaxIlvlStr     string
	itemPageStr        string
	itemRes            gamedata.ItemSearchResponse
	itemAdvFilter      bool // 是否展开高级筛选抽屉（分类 / 品级 / 仅可交易）
	selectedItemID     int
	selectedDetail     *gamedata.ItemDetail
	showHQ             bool
	activeRecipeIdx    int
	copiedKey          string
	copiedUntil        time.Time
	detailScroll       ui.ScrollState
	itemListScroll     ui.ScrollState
	scrollItemListToID int

	// 任务视图状态
	questQuery             gamedata.QuestSearchQuery
	questPageStr           string
	questRes               gamedata.QuestSearchResponse
	questListScroll        ui.ScrollState
	questDetailScroll      ui.ScrollState
	scrollQuestListToID    int
	selectedQuestID        int
	selectedQuest          *gamedata.QuestEntry
	selectedQuestText      *gamedata.QuestTextData
	questTextLoading       bool
	questTextSeq           uint64
	questSummaryOpen       bool
	questDialogueOpen      bool
	selectedQuestCutscenes []gamedata.QuestCutsceneEntry
	questCutscenesLoading  bool
	questCutscenesSeq      uint64

	// 理符视图状态
	leveQuery          gamedata.LeveSearchQuery
	levePageStr        string
	leveRes            gamedata.LeveSearchResponse
	leveListScroll     ui.ScrollState
	leveDetailScroll   ui.ScrollState
	scrollLeveListToID int
	selectedLeveID     int
	selectedLeve       *gamedata.LeveEntry

	// 成就与称号视图状态
	achQuery      gamedata.AchievementSearchQuery
	achPageStr    string
	achRes        gamedata.AchievementSearchResponse
	achScroll     ui.ScrollState
	scrollAchToID int

	// 副本视图状态
	dutyQuery          gamedata.DutySearchQuery
	dutyPageStr        string
	dutyRes            gamedata.DutySearchResponse
	dutyListScroll     ui.ScrollState
	dutyDetailScroll   ui.ScrollState
	scrollDutyListToID int
	selectedDutyID     int
	selectedDuty       *gamedata.DutyEntry

	// 坐骑视图状态
	mountQuery          gamedata.MountSearchQuery
	mountPageStr        string
	mountRes            gamedata.MountSearchResponse
	mountListScroll     ui.ScrollState
	mountDetailScroll   ui.ScrollState
	scrollMountListToID int
	selectedMountID     int
	selectedMount       *gamedata.MountEntry

	// 宠物视图状态
	companionQuery          gamedata.CompanionSearchQuery
	companionPageStr        string
	companionRes            gamedata.CompanionSearchResponse
	companionListScroll     ui.ScrollState
	companionDetailScroll   ui.ScrollState
	scrollCompanionListToID int
	selectedCompanionID     int
	selectedCompanion       *gamedata.CompanionEntry

	// 九宫幻卡视图状态
	ttQuery          gamedata.TripleTriadCardSearchQuery
	ttPageStr        string
	ttRes            gamedata.TripleTriadCardSearchResponse
	ttListScroll     ui.ScrollState
	ttDetailScroll   ui.ScrollState
	scrollTTListToID int
	selectedTTCardID int
	selectedTTCard   *gamedata.TripleTriadCardEntry

	// 职业技能视图状态
	actionJobsW          float32
	actionDetailW        float32
	actionJobs           []gamedata.JobSkillGroup
	actionJobsScroll     ui.ScrollState
	scrollActionJobToID  int
	selectedActionJobID  int
	actionMode           string // "pve" | "pvp"
	actionPvESubTab      string // "job" | "role" | "trait"
	actionSearchQ        string
	actionCrossJob       bool
	actionNewOnly        bool
	actionGridScroll     ui.ScrollState
	actionDetailScroll   ui.ScrollState
	scrollActionCardToID int
	selectedActionID     int
	selectedAction       *gamedata.JobActionEntry
	selectedActionTrait  *gamedata.JobTraitEntry

	// 音乐（游戏 BGM 与管弦乐琴）视图状态
	musicQuery          gamedata.MusicSearchQuery
	musicPageStr        string
	musicRes            gamedata.MusicSearchResponse
	musicListScroll     ui.ScrollState
	musicDetailScroll   ui.ScrollState
	scrollMusicListKey  string
	selectedMusicKey    string
	selectedMusicKind   string
	selectedMusicID     int
	musicDetail         *gamedata.MusicEntry
	musicAudioSlot      musicAudioSlot
	musicVolume         float64
	standaloneMusicLoop bool
	musicPlayer         *musicPlayer

	// 「列表播放」视图与队列播放状态
	playlistListW           float32
	playlistListScroll      ui.ScrollState
	playlistTrackScroll     ui.ScrollState
	selectedPlaylistID      string
	playlistCreateOpen      bool
	playlistCreateDraft     string
	playlistRenameID        string
	playlistRenameDraft     string
	playlistConfirmAction   string // "" | "clear" | "delete"
	playlistConfirmID       string
	playlistMode            config.PlaylistPlayMode
	playlistPlayID          string
	playlistPlayIdx         int
	playlistShuffleOrder    []int
	playlistShufflePos      int
	playlistLoadSeq         uint64
	playlistLoadingKey      string
	playlistLoadingTitle    string
	playlistNotice          string
	playlistNoticeIsErr     bool
	playlistSeekPos         float64
	musicAddPlaylistPopKey  string
	musicAddPlaylistPopOpen bool
	musicAddPlaylistDraft   string
	playlistPlayTestHook    func(trackKey string) bool

	// 「图标」视图与导出状态
	iconIndexLoading       bool
	iconIndexError         string
	iconIndexSeq           uint64
	pendingInspectIconID   int // < 0 表示无待跳转目标
	iconGroupListW         float32
	iconGroupFilterQ       string
	iconQuery              gamedata.IconSearchQuery
	iconRes                gamedata.IconSearchResponse
	iconGroupScroll        ui.ScrollState
	iconGridState          ui.GridState
	iconGridSelIdx         int
	iconPendingScrollToSel bool
	iconInspectorScroll    ui.ScrollState
	selectedIconID         int // < 0 表示未选中（注意 #0 为有效图标编号）
	selectedIconDetail     *gamedata.IconEntry
	iconInspectorVariant   string
	iconInspectorHR1       bool
	iconPreviewCache       map[string]*cachedIconPreview
	iconTileCache          *iconTileBitmapCache
	iconSingleExportMsg    string
	iconSingleExportIsErr  bool
	iconExportOpen         bool
	iconExportDirDraft     string
	iconExportIncludeStd   bool
	iconExportIncludeHR1   bool
	iconExportVariants     map[string]bool
	iconExportScopeGroup   bool
	iconExportProgress     *exporter.IconExportProgress
	iconExportError        string
	iconExportTaskCount    int
	iconExportTaskCountKey string
	iconLightboxOpen       bool
	iconLightboxID         int
	iconLightboxVariant    string
	iconLightboxHR1        bool
	iconLightboxTitle      string
	iconLightboxSubtitle   string
	iconLightboxBlobKey    string
	iconLightboxThumbPNG   []byte

	// 「最近」视图状态
	recentFilter                string // all|item|quest|leve|music
	recentQueryQ                string
	recentPage                  int
	recentPageStr               string
	recentListScroll            ui.ScrollState
	scrollRecentListKey         string
	recentSelectedKind          config.RecordKind
	recentSelectedID            int
	recentItemDetail            *gamedata.ItemDetail
	recentItemRecipeIdx         int
	recentItemScroll            ui.ScrollState
	recentQuest                 *gamedata.QuestEntry
	recentQuestText             *gamedata.QuestTextData
	recentQuestTextLoading      bool
	recentQuestTextSeq          uint64
	recentQuestSummaryOpen      bool
	recentQuestDialogueOpen     bool
	recentQuestCutscenes        []gamedata.QuestCutsceneEntry
	recentQuestCutscenesLoading bool
	recentQuestCutscenesSeq     uint64
	recentQuestScroll           ui.ScrollState
	recentLeve                  *gamedata.LeveEntry
	recentLeveScroll            ui.ScrollState
	recentDuty                  *gamedata.DutyEntry
	recentDutyScroll            ui.ScrollState
	recentMount                 *gamedata.MountEntry
	recentMountScroll           ui.ScrollState
	recentCompanion             *gamedata.CompanionEntry
	recentCompanionScroll       ui.ScrollState
	recentTTCard                *gamedata.TripleTriadCardEntry
	recentTTScroll              ui.ScrollState
	recentAction                *gamedata.JobActionEntry
	recentActionScroll          ui.ScrollState
	recentMusicDetail           *gamedata.MusicEntry
	recentMusicScroll           ui.ScrollState
	recentMusicAudioSlot        musicAudioSlot

	// 「收藏」视图状态
	favTab                   string // item|quest|leve|achievement|music
	favItemQ                 string
	favItemSort              string // added|id_asc|id_desc|ilvl_desc
	favItemPage              int
	favItemPageStr           string
	favItemScroll            ui.ScrollState
	scrollFavItemListToID    int
	favSelectedItemID        int
	favItemDetail            *gamedata.ItemDetail
	favItemRecipeIdx         int
	favItemDetailScroll      ui.ScrollState
	favQuestQ                string
	favQuestFilter           string // all|msq|feature|repeatable|with_item
	favQuestPage             int
	favQuestPageStr          string
	favQuestScroll           ui.ScrollState
	scrollFavQuestListToID   int
	favSelectedQuestID       int
	favQuest                 *gamedata.QuestEntry
	favQuestText             *gamedata.QuestTextData
	favQuestTextLoading      bool
	favQuestTextSeq          uint64
	favQuestSummaryOpen      bool
	favQuestDialogueOpen     bool
	favQuestCutscenes        []gamedata.QuestCutsceneEntry
	favQuestCutscenesLoading bool
	favQuestCutscenesSeq     uint64
	favQuestDetailScroll     ui.ScrollState
	favLeveQ                 string
	favLeveKind              string // all|craft|gathering|battle|company
	favLevePage              int
	favLevePageStr           string
	favLeveScroll            ui.ScrollState
	scrollFavLeveListToID    int
	favSelectedLeveID        int
	favLeve                  *gamedata.LeveEntry
	favLeveDetailScroll      ui.ScrollState
	favDutyQ                 string
	favDutyFilter            string // all|dungeon|trial|raid|highend|duty_support|pvp
	favDutyPage              int
	favDutyPageStr           string
	favDutyScroll            ui.ScrollState
	scrollFavDutyListToID    int
	favSelectedDutyID        int
	favDuty                  *gamedata.DutyEntry
	favDutyDetailScroll      ui.ScrollState
	favMountQ                string
	favMountFilter           string // all|flying|multi_seat|with_action|with_bgm
	favMountPage             int
	favMountPageStr          string
	favMountScroll           ui.ScrollState
	scrollFavMountListToID   int
	favSelectedMountID       int
	favMount                 *gamedata.MountEntry
	favMountDetailScroll     ui.ScrollState
	favCompanionQ            string
	favCompanionFilter       string // all|race_1..4|strength_gate..
	favCompanionPage         int
	favCompanionPageStr      string
	favCompanionScroll       ui.ScrollState
	scrollFavCompanionToID   int
	favSelectedCompanionID   int
	favCompanion             *gamedata.CompanionEntry
	favCompanionDetailScroll ui.ScrollState
	favTTQ                   string
	favTTFilter              string // all|star_1..5|ex|with_npc
	favTTPage                int
	favTTPageStr             string
	favTTScroll              ui.ScrollState
	scrollFavTTListToID      int
	favSelectedTTCardID      int
	favTTCard                *gamedata.TripleTriadCardEntry
	favTTDetailScroll        ui.ScrollState
	favActionQ               string
	favActionFilter          string // all|pve|pvp|role
	favActionPage            int
	favActionPageStr         string
	favActionScroll          ui.ScrollState
	favSelectedActionID      int
	favAction                *gamedata.JobActionEntry
	favActionDetailScroll    ui.ScrollState
	favAchQ                  string
	favAchFilter             string // all|with_title|with_item
	favAchPage               int
	favAchPageStr            string
	favAchScroll             ui.ScrollState
	favMusicQ                string
	favMusicKind             string // all|bgm|orchestrion
	favMusicPage             int
	favMusicPageStr          string
	favMusicScroll           ui.ScrollState
	scrollFavMusicListKey    string
	favSelectedMusicKey      string
	favMusicDetail           *gamedata.MusicEntry
	favMusicDetailScroll     ui.ScrollState
	favMusicAudioSlot        musicAudioSlot

	// 版本 Diff 与 GitHub 快照管理状态（统一按版本号下载，严格同服对比）
	diffRegion               string // "cn"|"global"
	diffFromVer              string
	diffToVer                string
	diffFilter               string
	diffEntity               string
	diffSearch               string
	diffPage                 int
	diffPageStr              string
	diffRes                  *backup.VersionDiffResponse
	diffBusy                 bool
	diffSeq                  uint64
	diffNotice               string
	diffError                string
	diffScroll               ui.ScrollState
	diffIconCache            map[string]*ui.Bitmap
	diffTextExpanded         map[string]bool
	diffTextCopiedKey        string
	diffTextCopiedEnd        time.Time
	snapMgrOpen              bool
	snapMgrFilter            string // all|downloaded|not_downloaded
	snapMgrScroll            ui.ScrollState
	snapCatalogBusy          bool
	snapCatalogTried         bool
	snapDownID               string
	snapDownName             string
	snapDownBytes            int64
	snapDownTotal            int64
	snapDownCancel           context.CancelFunc
	snapMgrNotice            string
	snapMgrError             string
	latestAdd                *gamedata.LatestPatchAdditions
	latestAddSeq             uint64
	diffExportOpen           bool
	diffExportKind           exporter.DiffExportKind
	diffExportPreferHR1      bool
	diffExportIconNaming     exporter.DiffIconNaming
	diffExportIncludeOldIcon bool
	diffExportAudioFormat    exporter.DiffAudioFormat
	diffExportDirDraft       string
	diffExportProgress       *exporter.DiffExportProgress
	diffExportError          string

	// 职业技能导出弹窗状态
	actionExportOpen     bool
	actionExportMode     exporter.ActionExportMode
	actionExportFormat   exporter.ActionExportFormat
	actionExportDirDraft string
	actionExportProgress *exporter.ActionExportProgress
	actionExportError    string

	// 全量文本检索视图状态
	textSearchQ          string
	textSearchScope      gamedata.TextSearchScope
	textSearchSheet      string
	textSearchPage       int
	textSearchPageSize   int
	textSearchPageStr    string
	textSearchRes        gamedata.TextSearchResponse
	textSearchScroll     ui.ScrollState
	textSearchIdxBusy    bool
	textSearchIdxErr     string
	textSearchIdxProg    gamedata.TextIndexProgress
	textSearchProgLatest atomic.Pointer[gamedata.TextIndexProgress]
	textSearchIdxSeq     uint64
	textSearchIdxCancel  context.CancelFunc
	textSearchRunSeq     uint64
	textSearchRunCancel  context.CancelFunc
	textSearchBusy       bool
	textSearchExpanded   map[uint32]bool
	textIndexCache       map[string]*gamedata.TextSearchIndex

	// 更新日志视图状态
	changelogFS        fs.FS
	changelogDocs      map[i18n.Lang]changelog.Document
	changelogErr       string
	changelogCatFilter string
	changelogVerFilter string
	changelogSearch    string
	changelogCollapsed map[string]bool
	changelogScroll    ui.ScrollState

	// 地图预览弹窗状态
	mapOpen   bool
	mapMarker *MapMarkerData

	// CSV 导出弹窗状态
	exportOpen      bool
	exportLangs     map[string]bool
	exportDirDraft  string
	exportProgress  *exporter.ExportProgress
	exportError     string
	exportTotalShts int

	// 应用内置更新状态（GitHub Release）
	updaterClient       *updater.Client
	startupUpdateOnce   sync.Once
	updateCancel        context.CancelFunc
	updateModalOpen     bool
	updateState         appUpdateState
	updateSilentRunning bool
	updateManualActive  bool
	updateSeq           uint64
	updateRelease       *updater.ReleaseInfo
	updateReadyVer      string
	updatePhase         updater.InstallPhase
	updateDownBytes     int64
	updateDownTotal     int64
	updateErrorMsg      string
	relaunchRequested   bool

	// AI 服务配置草稿与异步检测状态
	draftAIBaseURL     string
	draftAIAPIKey      string
	draftAIModel       string
	aiKeyVisible       bool
	aiFetchedModels    []string
	aiModelFilter      string
	aiModelPopoverOpen bool
	aiModelsBusy       bool
	aiModelsSeq        uint64
	aiModelsCancel     context.CancelFunc
	aiTestBusy         bool
	aiTestSeq          uint64
	aiTestCancel       context.CancelFunc
	aiConfigNotice     string
	aiConfigError      string
	aiClientFactory    func(ai.Config) *ai.Client

	// 「工具 / 术语翻译」状态
	transSrcLang         string
	transDstLang         string
	transSourceText      string
	transResultText      string
	transTerms           []translatorTermItem
	transTermFilter      string
	transMatchedOnce     bool
	transUsedFullIndex   bool
	transMissingTargetDB bool
	transMatchMs         float64
	transMatchBusy       bool
	transMatchSeq        uint64
	transMatchCancel     context.CancelFunc
	transBusy            bool
	transSeq             uint64
	transCancel          context.CancelFunc
	transStartedAt       time.Time
	transError           string
	transCopiedUntil     time.Time
	transGlossaryScroll  ui.ScrollState
	transResultScroll    ui.ScrollState

	// 「工具 / 智能助手」状态
	assistMessages     []assistantMessageItem
	assistDraft        string
	assistBusy         bool
	assistSeq          uint64
	assistCancel       context.CancelFunc
	assistScroll       ui.ScrollState
	assistScrollBottom bool
	assistCopiedIdx    int
	assistCopiedUntil  time.Time
}

type appUpdateState uint8

const (
	updateIdle appUpdateState = iota
	updateChecking
	updateAvailable
	updateDownloading
	updateReady
	updateUpToDate
	updateError
)

// NewApp 创建客户端应用实例并读取本地持久化配置。
func NewApp(appVersion, dataDir string, schemasFS fs.FS) *App {
	ensureDefaultFonts()
	cfg, _ := config.LoadAppConfig(dataDir)
	records, _ := config.LoadUserRecords(dataDir)
	initLang := i18n.LangZH
	if cfg.Language != "" {
		initLang = i18n.NormalizeLang(cfg.Language)
	} else {
		initLang = i18n.DetectSystemLanguage()
	}
	a := &App{
		appVersion:      appVersion,
		dataDir:         dataDir,
		schemasFS:       schemasFS,
		sidebarW:        sidebarDefWidth,
		listW:           itemListDefWidth,
		cfg:             cfg,
		records:         records,
		lang:            initLang,
		setupMode:       inferSetupMode(cfg.CNPath, cfg.GlobalPath, initLang),
		draftCNPath:     cfg.CNPath,
		draftGlobalPath: cfg.GlobalPath,
		draftAIBaseURL:  cfg.AI.BaseURL,
		draftAIAPIKey:   cfg.AI.APIKey,
		draftAIModel:    cfg.AI.Model,
		transSrcLang:    "ja",
		transDstLang:    "zh",
		assistCopiedIdx: -1,
		pathDiagCache:   make(map[string]cachedPathDiag),
		bitmaps:         NewBitmapCache(600),
		modelViewer:     newModelViewerState(cfg.CharacterPreset),
		showHQ:          true,
		itemQuery: gamedata.ItemSearchQuery{
			Filter:   "all",
			Sort:     "id_asc",
			Page:     1,
			PageSize: 30,
		},
		itemPageStr: "1",
		questQuery: gamedata.QuestSearchQuery{
			SectionID:   -1,
			ExpansionID: -1,
			Filter:      "all",
			Page:        1,
			PageSize:    30,
		},
		questPageStr: "1",
		leveQuery: gamedata.LeveSearchQuery{
			Kind:     "all",
			Page:     1,
			PageSize: 30,
		},
		levePageStr: "1",
		achQuery: gamedata.AchievementSearchQuery{
			Filter:   "all",
			Page:     1,
			PageSize: 30,
		},
		achPageStr: "1",
		dutyQuery: gamedata.DutySearchQuery{
			Filter:      "all",
			ExpansionID: -1,
			Page:        1,
			PageSize:    30,
		},
		dutyPageStr: "1",
		mountQuery: gamedata.MountSearchQuery{
			Filter:   "all",
			Page:     1,
			PageSize: 30,
		},
		mountPageStr: "1",
		companionQuery: gamedata.CompanionSearchQuery{
			Filter:   "all",
			Page:     1,
			PageSize: 30,
		},
		companionPageStr: "1",
		ttQuery: gamedata.TripleTriadCardSearchQuery{
			Filter:     "all",
			CardTypeID: -1,
			Page:       1,
			PageSize:   30,
		},
		ttPageStr: "1",
		musicQuery: gamedata.MusicSearchQuery{
			Kind:        "all",
			ExpansionID: -1,
			Page:        1,
			PageSize:    30,
		},
		musicPageStr:        "1",
		musicVolume:         75,
		standaloneMusicLoop: true,
		musicPlayer:         newMusicPlayer(),
		playlistListW:       316,
		playlistMode:        config.NormalizePlaylistPlayMode(records.PlaylistMode),
		playlistPlayIdx:     -1,
		recentFilter:        "all",
		recentPage:          1,
		recentPageStr:       "1",
		favTab:              "item",
		favItemSort:         "added",
		favItemPage:         1,
		favItemPageStr:      "1",
		favQuestFilter:      "all",
		favQuestPage:        1,
		favQuestPageStr:     "1",
		favLeveKind:         "all",
		favLevePage:         1,
		favLevePageStr:      "1",
		favDutyFilter:       "all",
		favDutyPage:         1,
		favDutyPageStr:      "1",
		favMountFilter:      "all",
		favMountPage:        1,
		favMountPageStr:     "1",
		favCompanionFilter:  "all",
		favCompanionPage:    1,
		favCompanionPageStr: "1",
		favTTFilter:         "all",
		favTTPage:           1,
		favTTPageStr:        "1",
		favAchFilter:        "all",
		favAchPage:          1,
		favAchPageStr:       "1",
		favMusicKind:        "all",
		favMusicPage:        1,
		favMusicPageStr:     "1",
		diffFilter:          "all",
		diffEntity:          "all",
		diffPage:            1,
		diffPageStr:         "1",
		diffIconCache:       make(map[string]*ui.Bitmap),
		diffTextExpanded:    make(map[string]bool),
		snapMgrFilter:       "all",
		textSearchScope:     gamedata.TextScopeAll,
		textSearchPage:      1,
		textSearchPageSize:  50,
		textSearchPageStr:   "1",
		textSearchExpanded:  make(map[uint32]bool),
		textIndexCache:      make(map[string]*gamedata.TextSearchIndex),
		changelogCatFilter:  "all",
		changelogDocs:       make(map[i18n.Lang]changelog.Document),
		changelogCollapsed:  make(map[string]bool),
		exportLangs: map[string]bool{
			"chs": true,
			"ja":  true,
			"en":  true,
			"de":  true,
			"fr":  true,
		},
		exportDirDraft:        cfg.ExportOutputDir,
		pendingInspectIconID:  -1,
		iconGroupListW:        iconGroupListDefWidth,
		iconQuery:             gamedata.IconSearchQuery{GroupID: -1, VariantFilter: "all"},
		iconGridSelIdx:        -1,
		selectedIconID:        -1,
		iconPreviewCache:      make(map[string]*cachedIconPreview),
		iconTileCache:         newIconTileBitmapCache(900),
		iconExportDirDraft:    cfg.IconExportOutputDir,
		iconExportIncludeStd:  true,
		iconExportIncludeHR1:  true,
		iconExportVariants:    make(map[string]bool),
		diffExportDirDraft:    cfg.DiffExportOutputDir,
		diffExportPreferHR1:   true,
		diffExportAudioFormat: exporter.DiffAudioOGG,
		actionExportDirDraft:  cfg.ActionExportOutputDir,
		actionExportMode:      exporter.ActionExportPvE,
		actionExportFormat:    exporter.ActionExportImage,
		langCache:             make(map[i18n.Lang]*langSessionCache),
		updaterClient: updater.NewClient(updater.Options{
			CurrentVersion: appVersion,
		}),
	}
	a.rebuildFavIndex()
	if a.musicPlayer != nil {
		a.musicPlayer.SetOnTrackEnd(func(trackKey string) {
			a.dispatchUI(func() {
				a.handlePlaylistTrackEnded(trackKey)
			})
		})
	}

	// 判断是否已有有效配置：首次启动或路径无效时停留在路径引导页
	if resolved, err := config.ValidateAndResolve(cfg); err != nil {
		a.mode = modeSetup
		if !errors.Is(err, config.ErrNoClientConfigured) {
			a.draftError = a.friendlyConfigError(err, cfg)
		}
	} else {
		a.mode = modeLoading
		a.prepareLoadingState(resolved)
	}
	return a
}

type secondaryLangLine struct {
	badge string
	text  string
}

// Language 返回当前生效的界面语言。
func (a *App) Language() i18n.Lang {
	return i18n.NormalizeLang(string(a.lang))
}

// BCP47Locale 返回供 MyGo 原生控件使用的 BCP 47 语言标识。
func (a *App) BCP47Locale() string {
	return i18n.BCP47Tag(a.Language())
}

func (a *App) t(key string) string {
	return i18n.T(a.Language(), key)
}

func (a *App) tf(key string, pairs ...any) string {
	return i18n.Tf(a.Language(), key, pairs...)
}

// secondaryDataLines 根据当前界面语言返回需要展示的副语言文本行：
// 中文 -> 日语 + 英语；日语 -> 仅英语；英语 -> 仅日语。
func (a *App) secondaryDataLines(primary, nameJa, nameEn string) []secondaryLangLine {
	var out []secondaryLangLine
	for _, sl := range i18n.SecondaryDataLangs(a.Language()) {
		switch sl {
		case i18n.LangJA:
			if nameJa != "" && nameJa != primary {
				out = append(out, secondaryLangLine{badge: "JA", text: nameJa})
			}
		case i18n.LangEN:
			if nameEn != "" && nameEn != primary {
				out = append(out, secondaryLangLine{badge: "EN", text: nameEn})
			}
		}
	}
	return out
}

func clientPathSig(cnPath, globalPath string) string {
	return strings.TrimSpace(cnPath) + "\x00" + strings.TrimSpace(globalPath)
}

func (a *App) saveConfigAsync() {
	cfgCopy := a.cfg
	if a.win == nil {
		_ = config.SaveAppConfig(a.dataDir, cfgCopy)
		return
	}
	a.saveMu.Lock()
	a.saveNextCfg = cfgCopy
	a.savePending = true
	if !a.saveRunning {
		a.saveRunning = true
		done := make(chan struct{})
		a.saveDone = done
		go func() {
			defer close(done)
			for {
				a.saveMu.Lock()
				if !a.savePending {
					a.saveRunning = false
					a.saveMu.Unlock()
					return
				}
				c := a.saveNextCfg
				a.savePending = false
				a.saveMu.Unlock()
				_ = config.SaveAppConfig(a.dataDir, c)
			}
		}()
	}
	a.saveMu.Unlock()
}

func (a *App) flushConfigSave() {
	a.saveMu.Lock()
	done := a.saveDone
	running := a.saveRunning
	a.saveMu.Unlock()
	if running && done != nil {
		<-done
	}
}

func (a *App) rebuildFavIndex() {
	m := make(map[recordKey]bool, len(a.records.Favorites))
	for _, r := range a.records.Favorites {
		m[recordKey{kind: r.Kind, id: r.ID}] = true
	}
	a.favSet = m
}

func (a *App) saveRecordsAsync() {
	recCopy := a.records.Clone()
	if a.win == nil {
		_ = config.SaveUserRecords(a.dataDir, recCopy)
		return
	}
	a.saveRecMu.Lock()
	a.saveRecNext = recCopy
	a.saveRecPending = true
	if !a.saveRecRunning {
		a.saveRecRunning = true
		done := make(chan struct{})
		a.saveRecDone = done
		go func() {
			defer close(done)
			for {
				a.saveRecMu.Lock()
				if !a.saveRecPending {
					a.saveRecRunning = false
					a.saveRecMu.Unlock()
					return
				}
				r := a.saveRecNext
				a.saveRecPending = false
				a.saveRecMu.Unlock()
				_ = config.SaveUserRecords(a.dataDir, r)
			}
		}()
	}
	a.saveRecMu.Unlock()
}

func (a *App) flushRecordsSave() {
	a.saveRecMu.Lock()
	done := a.saveRecDone
	running := a.saveRecRunning
	a.saveRecMu.Unlock()
	if running && done != nil {
		<-done
	}
}

func (a *App) isFavorite(kind config.RecordKind, id int) bool {
	if id <= 0 || a.favSet == nil {
		return false
	}
	return a.favSet[recordKey{kind: kind, id: id}]
}

func (a *App) toggleFavorite(kind config.RecordKind, id int) bool {
	fav, changed := a.records.ToggleFavorite(kind, id, time.Now())
	if !changed {
		return fav
	}
	a.rebuildFavIndex()
	a.saveRecordsAsync()
	if !fav {
		a.syncFavoritesSelectionAfterRemoval(kind, id)
	}
	return fav
}

func (a *App) recordRecent(kind config.RecordKind, id int) bool {
	if a.records.RecordRecent(kind, id, time.Now()) {
		if a.tab != tabRecent {
			a.recentSelectedKind = ""
			a.recentSelectedID = 0
			a.records.LastVisited.Recent = nil
		}
		a.saveRecordsAsync()
		return true
	}
	return false
}

func (a *App) persistLastVisitedAchPage(page int) {
	norm := 0
	if page > 1 {
		norm = page
	}
	if a.records.LastVisited.AchievementPage == norm {
		return
	}
	a.records.LastVisited.AchievementPage = norm
	a.saveRecordsAsync()
}

func (a *App) persistLastVisitedIcon(iconID, groupID int) {
	if iconID < 0 {
		return
	}
	if groupID < -1 {
		groupID = -1
	}
	sameIcon := a.records.LastVisited.IconID != nil && *a.records.LastVisited.IconID == iconID
	sameGroup := a.records.LastVisited.IconGroupID != nil && *a.records.LastVisited.IconGroupID == groupID
	if sameIcon && sameGroup {
		return
	}
	idCopy := iconID
	grpCopy := groupID
	a.records.LastVisited.IconID = &idCopy
	a.records.LastVisited.IconGroupID = &grpCopy
	a.saveRecordsAsync()
}

func (a *App) persistLastVisitedRecent(kind config.RecordKind, id int) {
	if id <= 0 {
		return
	}
	if cur := a.records.LastVisited.Recent; cur != nil && cur.Kind == kind && cur.ID == id {
		return
	}
	a.records.LastVisited.Recent = &config.RecordRef{Kind: kind, ID: id}
	a.saveRecordsAsync()
}

func (a *App) persistLastVisitedFavTab(tab string) {
	if a.records.LastVisited.FavTab == tab {
		return
	}
	a.records.LastVisited.FavTab = tab
	a.saveRecordsAsync()
}

func (a *App) persistLastVisitedFavAchPage(page int) {
	norm := 0
	if page > 1 {
		norm = page
	}
	if a.records.LastVisited.FavAchPage == norm {
		return
	}
	a.records.LastVisited.FavAchPage = norm
	a.saveRecordsAsync()
}

func (a *App) clearRecent() {
	clearedRecent := a.records.ClearRecent()
	hadLastRecent := a.records.LastVisited.Recent != nil
	if clearedRecent || hadLastRecent {
		a.recentSelectedKind = ""
		a.recentSelectedID = 0
		a.records.LastVisited.Recent = nil
		a.recentItemDetail = nil
		a.recentQuest = nil
		a.recentQuestText = nil
		a.recentQuestTextLoading = false
		a.recentQuestCutscenes = nil
		a.recentQuestCutscenesLoading = false
		a.recentLeve = nil
		a.recentDuty = nil
		a.recentMount = nil
		a.recentCompanion = nil
		a.recentTTCard = nil
		a.recentMusicDetail = nil
		a.recentMusicAudioSlot = musicAudioSlot{}
		a.recentPage = 1
		a.recentPageStr = "1"
		a.saveRecordsAsync()
	}
}

// SetLanguage 切换应用界面与数据语言：立即切换界面文案并优先从会话缓存热切，仅在首次切换到未缓存语言时后台平滑加载，不中断当前浏览。
func (a *App) SetLanguage(next i18n.Lang) {
	a.langPopoverOpen = false
	a.globalSearchOpen = false
	norm := i18n.NormalizeLang(string(next))
	changed := a.lang != norm || a.cfg.Language != string(norm)
	a.lang = norm
	a.cfg.Language = string(norm)
	if a.win != nil {
		mygo.App.SetLocale(a.BCP47Locale())
	}
	if !changed {
		return
	}
	a.saveConfigAsync()

	if a.mode == modeSetup {
		if !a.setupModeTouched && strings.TrimSpace(a.draftCNPath) == "" && strings.TrimSpace(a.draftGlobalPath) == "" {
			a.setupMode = inferSetupMode("", "", norm)
		}
		if a.draftError != "" {
			if _, err := config.ValidateAndResolve(config.AppConfig{
				CNPath:     a.draftCNPath,
				GlobalPath: a.draftGlobalPath,
			}); err != nil && !errors.Is(err, config.ErrNoClientConfigured) {
				a.draftError = a.friendlyConfigError(err, config.AppConfig{
					CNPath:     a.draftCNPath,
					GlobalPath: a.draftGlobalPath,
				})
			}
		}
		return
	}

	if a.backupSvc != nil {
		a.backupSvc.SetLang(norm)
	}
	if a.mode == modeLoading {
		// 加载过程中切换语言：更新进度文案，若已配置有效客户端则按新语言重启加载
		a.loadingStatusTxt = a.t("loading.preparing")
		if _, err := config.ValidateAndResolve(a.cfg); err == nil {
			a.startAsyncLoadWithTarget(a.cfg, a.loadReturnTab)
		}
		return
	}
	if a.mode == modeReady {
		sig := clientPathSig(a.cfg.CNPath, a.cfg.GlobalPath)
		if a.langCachePathSig == sig {
			if cached := a.langCache[norm]; cached != nil {
				a.langSwitching = false
				a.activateLangState(cached, true)
				return
			}
		}
		if resolved, err := config.ValidateAndResolve(a.cfg); err == nil {
			a.startBackgroundLangSwitch(a.cfg, resolved, norm)
			return
		}
		if a.diffRes != nil {
			a.refreshDiff()
		}
	}
}

func inferSetupMode(cnPath, globalPath string, lang i18n.Lang) setupServerMode {
	hasCN := strings.TrimSpace(cnPath) != ""
	hasGlobal := strings.TrimSpace(globalPath) != ""
	switch {
	case hasCN && hasGlobal:
		return setupModeBoth
	case hasGlobal:
		return setupModeGlobal
	case hasCN:
		return setupModeCN
	case i18n.NormalizeLang(string(lang)) != i18n.LangZH:
		return setupModeGlobal
	default:
		return setupModeCN
	}
}

func (a *App) prepareLoadingState(resolved *config.ResolvedPaths) {
	a.loadStartedAt = time.Now()
	a.loadStage = loadStageSheets
	a.loadSheetsDone = 0
	a.loadSheetsTotal = 0
	a.loadIndexStep = 0
	a.loadIndexTotal = 4
	a.loadingCNVer = ""
	a.loadingGlobalVer = ""
	if resolved != nil {
		if resolved.HasCN() {
			a.loadingCNVer = resolved.CN.Version
		}
		if resolved.HasGlobal() {
			a.loadingGlobalVer = resolved.Global.Version
		}
	}
	a.loadingStatusTxt = a.t("loading.init_readonly")
}

// ThemeSource 返回当前配置对应的 MyGo 窗口主题源。
func (a *App) ThemeSource() mygo.ThemeSource {
	switch a.cfg.Theme {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

// SetThemeMode 切换界面外观（system / light / dark），立即应用并持久化配置。
func (a *App) SetThemeMode(mode string) {
	if mode != "light" && mode != "dark" {
		mode = "system"
	}
	if a.cfg.Theme == mode {
		return
	}
	a.cfg.Theme = mode
	// 无窗口的单元测试模式下不调用 mygo.Theme.SetSource，避免无主循环时阻塞 onMain
	if a.win != nil {
		mygo.Theme.SetSource(a.ThemeSource())
	}
	a.saveConfigAsync()
}

// AttachWindow 绑定主窗口实例与窗口材质状态，触发启动静默更新并在已有有效路径配置时启动异步加载。
func (a *App) AttachWindow(win *mygo.Window, vibrancy bool) {
	a.win = win
	a.vibrancy = vibrancy
	if win != nil {
		a.StartStartupUpdateCheck()
	}
	if a.mode == modeLoading {
		a.startAsyncLoad(a.cfg)
	} else if win != nil {
		prewarmLanguageFonts()
	}
}

// Close 释放应用持有的全部本地文件句柄与后台任务。
func (a *App) Close() {
	if a.updateCancel != nil {
		a.updateCancel()
		a.updateCancel = nil
	}
	a.cancelAllAITasks()
	a.flushConfigSave()
	a.flushRecordsSave()
	if a.musicPlayer != nil {
		a.musicPlayer.Close()
	}
	if a.modelViewer != nil {
		a.modelViewer.close()
	}
	a.resetLangCacheAndReaders()
}

// navigateTab 切换左侧主菜单并维护前进/后退导航历史。
func (a *App) navigateTab(next activeTab) {
	if next == a.tab {
		return
	}
	a.tabHistory = append(a.tabHistory, a.tab)
	if len(a.tabHistory) > 32 {
		a.tabHistory = a.tabHistory[len(a.tabHistory)-32:]
	}
	a.tabAhead = nil
	a.switchTabSideEffects(next)
	a.tab = next
}

func (a *App) goBack() {
	if len(a.tabHistory) == 0 {
		return
	}
	prev := a.tabHistory[len(a.tabHistory)-1]
	a.tabHistory = a.tabHistory[:len(a.tabHistory)-1]
	a.tabAhead = append(a.tabAhead, a.tab)
	a.switchTabSideEffects(prev)
	a.tab = prev
}

func (a *App) goForward() {
	if len(a.tabAhead) == 0 {
		return
	}
	next := a.tabAhead[len(a.tabAhead)-1]
	a.tabAhead = a.tabAhead[:len(a.tabAhead)-1]
	a.tabHistory = append(a.tabHistory, a.tab)
	a.switchTabSideEffects(next)
	a.tab = next
}

func (a *App) switchTabSideEffects(next activeTab) {
	a.langPopoverOpen = false
	a.statusPopoverOpen = false
	a.globalSearchOpen = false
	a.focusPageSearch = false
	switch next {
	case tabSettings:
		a.draftCNPath = a.cfg.CNPath
		a.draftGlobalPath = a.cfg.GlobalPath
		a.draftError = ""
		a.draftNotice = ""
		a.draftAIBaseURL = a.cfg.AI.BaseURL
		a.draftAIAPIKey = a.cfg.AI.APIKey
		a.draftAIModel = a.cfg.AI.Model
		a.aiConfigError = ""
		a.aiConfigNotice = ""
		a.aiModelPopoverOpen = false
	case tabRecent:
		a.ensureRecentSelection()
	case tabFavorites:
		a.ensureFavoriteSelection()
	case tabIcons:
		if a.service != nil && !a.service.IconsReady() && !a.iconIndexLoading {
			a.startBackgroundIconIndexLoad()
		}
	case tabTextSearch:
		a.ensureTextSearchReady()
	case tabTranslator:
		if a.service != nil && !a.service.HasAllCoreTextSearchIndices() && !a.textSearchIdxBusy {
			a.ensureTextSearchReady()
		}
	case tabPlaylists:
		a.ensurePlaylistSelection()
	}
	a.musicAddPlaylistPopOpen = false
	a.musicAddPlaylistPopKey = ""
}

// panelRadius 根据当前平台返回悬浮面板圆角（Windows 8px、macOS/Linux 12px，对齐 Godwit chromeMetrics）。
func (a *App) panelRadius(c *ui.Context) float32 {
	t := themeOf(c)
	if runtime.GOOS == "windows" {
		return t.radius.lg
	}
	return t.radius.xl
}

// windowBackground 返回根窗口画布色（启用 Mica/Vibrancy 时保持通透，否则回退中性底色）。
func (a *App) windowBackground(t uiTokens) ui.Color {
	if a.vibrancy && !a.mapOpen && !a.exportOpen && !a.iconExportOpen && !a.iconLightboxOpen && !a.updateModalOpen && !a.snapMgrOpen && !a.diffExportOpen && !a.actionExportOpen {
		if t.dark {
			return ui.Transparent
		}
		return t.window.Alpha(materialTint)
	}
	return t.window
}

// View 为 MyGo 原生窗口构建每帧用户界面。
func (a *App) View(c *ui.Context) {
	t := applyAppThemeWithLang(c, a.cfg.Theme, a.Language())
	switch a.mode {
	case modeLoading:
		// 驱动加载页已用时间秒数平稳刷新
		c.After(150 * time.Millisecond)
	case modeReady:
		// 播放音乐或执行后台批量导出/快照下载时提升刷新频率，确保进度条与时间计数平滑推进
		musicPlaying := (a.musicPlayer != nil && a.musicPlayer.Snapshot().Playing) || a.playlistLoadingKey != ""
		exportRunning := (a.iconExportProgress != nil && a.iconExportProgress.IsRunning) ||
			(a.exportProgress != nil && a.exportProgress.IsRunning) ||
			(a.diffExportProgress != nil && a.diffExportProgress.IsRunning) ||
			(a.actionExportProgress != nil && a.actionExportProgress.IsRunning)
		snapActive := a.diffBusy || a.snapCatalogBusy || a.snapDownID != ""
		iconLoadingActive := a.iconIndexLoading && (a.tab == tabIcons || a.iconExportOpen)
		textLoadingActive := (a.textSearchIdxBusy || a.textSearchBusy) && a.tab == tabTextSearch
		aiActive := a.aiModelsBusy || a.aiTestBusy || a.transMatchBusy || a.transBusy || a.assistBusy
		if musicPlaying || exportRunning || textLoadingActive || snapActive || iconLoadingActive || aiActive {
			c.After(120 * time.Millisecond)
		} else {
			c.After(time.Second)
		}

		// 全局快捷键（参考 Godwit 桌面端交互）
		if c.Shortcut(ui.Cmd, ui.KeyB) {
			a.sidebarHidden = !a.sidebarHidden
		}
		if c.Shortcut(ui.Cmd, ui.KeyK) {
			a.focusSearch = true
		}
		if c.Shortcut(ui.Cmd, ui.KeyF) && a.tab != tabSettings {
			a.focusPageSearch = true
		}
		if c.Shortcut(ui.Cmd, ui.KeyBracketLeft) {
			a.goBack()
		}
		if c.Shortcut(ui.Cmd, ui.KeyBracketRight) {
			a.goForward()
		}
	}

	rootBg := a.windowBackground(t)
	root := ui.Column(c).Fill().Background(rootBg).Font(t.font).FontSize(t.text.sm).TextColor(t.foreground)
	root.Children(func() {
		switch a.mode {
		case modeSetup:
			a.renderSetupView(c)
		case modeLoading:
			a.renderLoadingView(c)
		default:
			a.renderMainShell(c)
		}
	})

	// 若静默更新已完成但当前页面无侧边栏或侧边栏已折叠，在左下角显示重启提醒卡片（位于模态弹窗之下）
	if a.updateState == updateReady && (a.mode != modeReady || a.sidebarHidden) {
		ui.Box(c).Absolute().Left(14).Bottom(14).Width(212).Children(func() {
			a.renderSidebarAppRestartCard(c)
		})
	}

	// 全局模态弹窗层（地图预览、CSV 导出、图标导出、图标大图预览、版本快照管理、版本对比导出、应用检查更新）
	a.renderMapModal(c)
	a.renderModelModal(c)
	a.renderExportModal(c)
	a.renderIconExportModal(c)
	a.renderIconLightboxModal(c)
	a.renderSnapshotManagerModal(c)
	a.renderDiffExportModal(c)
	a.renderActionExportModal(c)
	a.renderUpdateModal(c)

	// 末尾同步 Root 背景，防止 SetTheme 重置透明材质底色
	c.Root().Background(rootBg)
}

// SaveAndReloadPaths 校验并持久化国服/国际服路径配置，然后异步重载游戏数据仓库。
func (a *App) SaveAndReloadPaths(cnPath, globalPath string) bool {
	nextCfg := a.cfg
	nextCfg.CNPath = normalizeUserPathInput(cnPath)
	nextCfg.GlobalPath = normalizeUserPathInput(globalPath)
	nextCfg.Language = string(a.Language())

	resolved, err := config.ValidateAndResolve(nextCfg)
	if err != nil {
		a.draftError = a.friendlyConfigError(err, nextCfg)
		a.draftNotice = ""
		return false
	}

	// 将归一化后的根目录写回配置
	if resolved.HasCN() {
		nextCfg.CNPath = resolved.CN.RootPath
	} else {
		nextCfg.CNPath = ""
	}
	if resolved.HasGlobal() {
		nextCfg.GlobalPath = resolved.Global.RootPath
	} else {
		nextCfg.GlobalPath = ""
	}

	if err := config.SaveAppConfig(a.dataDir, nextCfg); err != nil {
		a.draftError = err.Error()
		a.draftNotice = ""
		return false
	}

	nextSig := clientPathSig(nextCfg.CNPath, nextCfg.GlobalPath)
	if nextSig != a.langCachePathSig {
		a.resetLangCacheAndReaders()
	}
	a.langSwitching = false
	a.cfg = nextCfg
	a.setupMode = inferSetupMode(nextCfg.CNPath, nextCfg.GlobalPath, a.Language())
	a.draftCNPath = nextCfg.CNPath
	a.draftGlobalPath = nextCfg.GlobalPath
	a.draftError = ""
	a.draftNotice = ""
	a.loadError = ""
	a.invalidatePathDiag()
	a.mode = modeLoading
	a.prepareLoadingState(resolved)

	a.startAsyncLoadWithTarget(nextCfg, tabWorkbench)
	return true
}

func (a *App) snapshotDir() string {
	return filepath.Join(a.dataDir, "snapshots")
}

func (a *App) iconCacheDir() string {
	if strings.TrimSpace(a.dataDir) == "" {
		return ""
	}
	return filepath.Join(a.dataDir, "cache")
}

func (a *App) isIconIndexPending() bool {
	return a.service != nil && !a.service.IconsReady()
}

// startBackgroundIconIndexLoad 在进入主界面后于后台静默扫描并构建全量图标索引，不阻塞应用启动。
func (a *App) startBackgroundIconIndexLoad() {
	svc := a.service
	if svc == nil || svc.IconsReady() || a.iconIndexLoading {
		return
	}
	a.iconIndexSeq++
	seq := a.iconIndexSeq
	a.iconIndexLoading = true
	a.iconIndexError = ""

	applyDone := func(err error) {
		if a.iconIndexSeq != seq || a.service != svc {
			return
		}
		a.iconIndexLoading = false
		if err != nil {
			a.iconIndexError = err.Error()
			return
		}
		a.iconIndexError = ""
		st := svc.GetSystemStatus()
		a.status = &st
		if cached, ok := a.langCache[a.Language()]; ok && cached != nil && cached.service == svc {
			cached.status = st
		}
		a.syncAvailableIconExportVariants()

		pendingID := a.pendingInspectIconID
		a.pendingInspectIconID = -1
		if pendingID >= 0 && a.tab == tabIcons {
			a.inspectIconFromOtherTab(pendingID)
		} else if a.selectedIconID < 0 && a.restorePersistedIconSelection() {
			// 已恢复上次访问的图标及分组
		} else {
			a.refreshIcons(a.selectedIconID < 0)
		}
		if a.backupSvc != nil {
			a.refreshLatestAdditions()
		}
	}

	if a.win == nil {
		err := svc.EnsureIconsLoaded()
		applyDone(err)
		return
	}

	go func() {
		err := svc.EnsureIconsLoaded()
		a.dispatchUI(func() {
			applyDone(err)
		})
	}()
}

// resetLangCacheAndReaders 释放已缓存的多语言数据仓库与共享只读 SqPack 句柄，并清空贴图缓存。
// 仅在客户端路径变更或应用退出时调用，常规切换语言不调用以保留图标与会话缓存。
func (a *App) resetLangCacheAndReaders() {
	a.cancelSnapshotDownload()
	a.cancelTextSearchTasks()
	clear(a.textIndexCache)
	a.textSearchRes = gamedata.TextSearchResponse{}
	a.textSearchIdxErr = ""
	if a.exporterSvc != nil {
		a.exporterSvc.Cancel()
	}
	if a.iconExporterSvc != nil {
		a.iconExporterSvc.Cancel()
	}
	if a.diffExporterSvc != nil {
		a.diffExporterSvc.Cancel()
	}
	if a.actionExporterSvc != nil {
		a.actionExporterSvc.Cancel()
	}
	closedSvc := make(map[*gamedata.Service]bool, len(a.langCache)+1)
	for _, cached := range a.langCache {
		if cached == nil {
			continue
		}
		if cached.exporterSvc != nil {
			cached.exporterSvc.Cancel()
		}
		if cached.iconExporterSvc != nil {
			cached.iconExporterSvc.Cancel()
		}
		if cached.diffExporterSvc != nil {
			cached.diffExporterSvc.Cancel()
		}
		if cached.actionExporterSvc != nil {
			cached.actionExporterSvc.Cancel()
		}
		if cached.backupSvc != nil {
			cached.backupSvc.Close()
		}
		if cached.service != nil && !closedSvc[cached.service] {
			closedSvc[cached.service] = true
			_ = cached.service.Close()
		}
	}
	if a.backupSvc != nil {
		a.backupSvc.Close()
	}
	if a.service != nil && !closedSvc[a.service] {
		_ = a.service.Close()
	}
	a.langCache = make(map[i18n.Lang]*langSessionCache)
	a.langCachePathSig = ""
	a.service = nil
	a.backupSvc = nil
	a.exporterSvc = nil
	a.iconExporterSvc = nil
	a.diffExporterSvc = nil
	a.actionExporterSvc = nil
	a.status = nil
	a.versionStatus = nil
	a.latestAdd = nil
	a.latestAddSeq++
	a.stopMusicPlayback()

	if a.sharedCNReader != nil {
		_ = a.sharedCNReader.Close()
		a.sharedCNReader = nil
	}
	if a.sharedGlobalReader != nil {
		_ = a.sharedGlobalReader.Close()
		a.sharedGlobalReader = nil
	}
	if a.bitmaps != nil {
		a.bitmaps.Clear()
	}
	if a.modelViewer != nil {
		a.modelViewer.resetReader(nil)
	}
	if a.iconTileCache != nil {
		a.iconTileCache.Clear()
	}
	clear(a.iconPreviewCache)
	clear(a.diffIconCache)
	a.iconExportTaskCountKey = ""
	a.iconIndexLoading = false
	a.iconIndexError = ""
	a.iconIndexSeq++
	a.pendingInspectIconID = -1
	a.iconLightboxOpen = false
	a.diffExportOpen = false
	a.diffExportProgress = nil
	a.diffExportError = ""
	a.actionExportOpen = false
	a.actionExportProgress = nil
	a.actionExportError = ""
}

func (a *App) buildLangSessionState(
	resolved *config.ResolvedPaths,
	loadLang i18n.Lang,
	baseStore *gamedata.Store,
	onProgress func(gamedata.LoadProgress),
) (*langSessionCache, *sqpack.GameReader, *sqpack.GameReader, error) {
	store, err := gamedata.LoadGameDataStoreWithOptions(resolved, a.schemasFS, gamedata.StoreLoadOptions{
		AppLang:       loadLang,
		BaseStore:     baseStore,
		SharedReaders: true,
		DeferIcons:    a.win != nil,
		IconCacheDir:  a.iconCacheDir(),
		OnProgress:    onProgress,
	})
	if err != nil {
		return nil, nil, nil, err
	}

	svc := gamedata.NewService(store)
	status := svc.GetSystemStatus()

	bSvc := backup.NewService(store, a.snapshotDir())
	bSvc.SetLang(loadLang)
	vStatus := bSvc.GetVersionStatus()

	sm := exporter.NewSchemaManager(a.schemasFS)
	expSvc := exporter.NewService(store.CNReader, store.GlobalReader, sm)
	iconExpSvc := exporter.NewIconService(svc)
	diffExpSvc := exporter.NewDiffService(svc, bSvc)
	actionExpSvc := exporter.NewActionService(svc)

	state := &langSessionCache{
		service:           svc,
		backupSvc:         bSvc,
		exporterSvc:       expSvc,
		iconExporterSvc:   iconExpSvc,
		diffExporterSvc:   diffExpSvc,
		actionExporterSvc: actionExpSvc,
		status:            status,
		versionStatus:     vStatus,
		exportTotalShts:   expSvc.TotalSheetCount(),
	}
	return state, store.CNReader, store.GlobalReader, nil
}

func (a *App) recordSharedReaders(cn, global *sqpack.GameReader) {
	if a.sharedCNReader == nil && cn != nil {
		a.sharedCNReader = cn
	}
	if a.sharedGlobalReader == nil && global != nil {
		a.sharedGlobalReader = global
	}
}

func (a *App) activateLangState(state *langSessionCache, preserveSelection bool) {
	if state == nil {
		return
	}
	prevItemID := a.selectedItemID
	prevDetailScroll := a.detailScroll.Y
	prevQuestID := a.selectedQuestID
	prevLeveID := a.selectedLeveID
	prevDutyID := a.selectedDutyID
	prevMountID := a.selectedMountID
	prevCompanionID := a.selectedCompanionID
	prevTTCardID := a.selectedTTCardID
	prevActionJobID := a.selectedActionJobID
	prevActionID := a.selectedActionID
	prevActionMode := a.actionMode
	prevMusicKind := a.selectedMusicKind
	prevMusicID := a.selectedMusicID
	prevIconID := a.selectedIconID

	st := state.status
	vst := state.versionStatus
	a.service = state.service
	a.backupSvc = state.backupSvc
	a.exporterSvc = state.exporterSvc
	a.iconExporterSvc = state.iconExporterSvc
	a.diffExporterSvc = state.diffExporterSvc
	if a.diffExporterSvc == nil && a.backupSvc != nil {
		a.diffExporterSvc = exporter.NewDiffService(a.service, a.backupSvc)
	}
	a.actionExporterSvc = state.actionExporterSvc
	if a.actionExporterSvc == nil && a.service != nil {
		a.actionExporterSvc = exporter.NewActionService(a.service)
	}
	a.status = &st
	a.versionStatus = &vst
	a.dismissUpdateBanner = false
	a.exportTotalShts = state.exportTotalShts
	if a.backupSvc != nil {
		a.backupSvc.SetLang(a.Language())
		// 仅在切换语言复用已缓存会话时重新扫描本地快照，避免刚建完服务立即重复读盘
		if preserveSelection {
			freshStatus := a.backupSvc.ReloadLocalSnapshots()
			a.versionStatus = &freshStatus
			vst = freshStatus
		}
	}
	a.syncAvailableExportLangs()
	a.syncAvailableIconExportVariants()
	clear(a.iconPreviewCache)
	clear(a.diffIconCache)
	a.iconExportTaskCountKey = ""

	if !preserveSelection {
		a.itemQuery.Page = 1
		a.itemPageStr = "1"
	}
	a.refreshItemList()
	a.refreshQuests()
	if preserveSelection && prevQuestID > 0 && a.service.GetQuestDetail(prevQuestID) != nil {
		a.jumpToQuestInternal(prevQuestID, false)
	} else if !preserveSelection && a.records.LastVisited.QuestID > 0 && a.service.GetQuestDetail(a.records.LastVisited.QuestID) != nil {
		a.jumpToQuestInternal(a.records.LastVisited.QuestID, false)
	} else if len(a.questRes.Items) > 0 {
		a.selectQuestInternal(a.questRes.Items[0].ID, false)
	} else {
		a.selectedQuestID = 0
		a.selectedQuest = nil
	}

	a.refreshLeves()
	if preserveSelection && prevLeveID > 0 && a.service.GetLeveDetail(prevLeveID) != nil {
		a.jumpToLeveInternal(prevLeveID, false)
	} else if !preserveSelection && a.records.LastVisited.LeveID > 0 && a.service.GetLeveDetail(a.records.LastVisited.LeveID) != nil {
		a.jumpToLeveInternal(a.records.LastVisited.LeveID, false)
	} else if len(a.leveRes.Items) > 0 {
		a.selectLeveInternal(a.leveRes.Items[0].ID, false)
	} else {
		a.selectedLeveID = 0
		a.selectedLeve = nil
	}
	if !preserveSelection && a.records.LastVisited.AchievementPage > 1 {
		a.achQuery.Page = a.records.LastVisited.AchievementPage
	}
	a.refreshAchievements()

	a.refreshDuties()
	if preserveSelection && prevDutyID > 0 && a.service.GetDutyDetail(prevDutyID) != nil {
		a.jumpToDutyInternal(prevDutyID, false)
	} else if !preserveSelection && a.records.LastVisited.DutyID > 0 && a.service.GetDutyDetail(a.records.LastVisited.DutyID) != nil {
		a.jumpToDutyInternal(a.records.LastVisited.DutyID, false)
	} else if len(a.dutyRes.Items) > 0 {
		a.selectDutyInternal(a.dutyRes.Items[0].ID, false)
	} else {
		a.selectedDutyID = 0
		a.selectedDuty = nil
	}

	a.refreshMounts()
	if preserveSelection && prevMountID > 0 && a.service.GetMountDetail(prevMountID) != nil {
		a.jumpToMountInternal(prevMountID, false)
	} else if !preserveSelection && a.records.LastVisited.MountID > 0 && a.service.GetMountDetail(a.records.LastVisited.MountID) != nil {
		a.jumpToMountInternal(a.records.LastVisited.MountID, false)
	} else if len(a.mountRes.Items) > 0 {
		a.selectMountInternal(a.mountRes.Items[0].ID, false)
	} else {
		a.selectedMountID = 0
		a.selectedMount = nil
	}

	a.refreshCompanions()
	if preserveSelection && prevCompanionID > 0 && a.service.GetCompanionDetail(prevCompanionID) != nil {
		a.jumpToCompanionInternal(prevCompanionID, false)
	} else if !preserveSelection && a.records.LastVisited.CompanionID > 0 && a.service.GetCompanionDetail(a.records.LastVisited.CompanionID) != nil {
		a.jumpToCompanionInternal(a.records.LastVisited.CompanionID, false)
	} else if len(a.companionRes.Items) > 0 {
		a.selectCompanionInternal(a.companionRes.Items[0].ID, false)
	} else {
		a.selectedCompanionID = 0
		a.selectedCompanion = nil
	}

	a.refreshTripleTriad()
	if preserveSelection && prevTTCardID > 0 && a.service.GetTripleTriadCardDetail(prevTTCardID) != nil {
		a.jumpToTripleTriadInternal(prevTTCardID, false)
	} else if !preserveSelection && a.records.LastVisited.TripleTriadCardID > 0 && a.service.GetTripleTriadCardDetail(a.records.LastVisited.TripleTriadCardID) != nil {
		a.jumpToTripleTriadInternal(a.records.LastVisited.TripleTriadCardID, false)
	} else if len(a.ttRes.Items) > 0 {
		a.selectTripleTriadInternal(a.ttRes.Items[0].ID, false)
	} else {
		a.selectedTTCardID = 0
		a.selectedTTCard = nil
	}

	a.refreshActionJobs(preserveSelection, prevActionJobID, prevActionID, prevActionMode)

	a.refreshMusicList()
	if preserveSelection && prevMusicID > 0 && a.service.GetMusicDetail(prevMusicKind, prevMusicID) != nil {
		a.jumpToMusicInternal(prevMusicKind, prevMusicID, false)
	} else if !preserveSelection && a.records.LastVisited.Music != nil && a.records.LastVisited.Music.ID > 0 &&
		a.service.GetMusicDetail(config.MusicKindOfRecord(a.records.LastVisited.Music.Kind), a.records.LastVisited.Music.ID) != nil {
		a.jumpToMusicInternal(config.MusicKindOfRecord(a.records.LastVisited.Music.Kind), a.records.LastVisited.Music.ID, false)
	} else if len(a.musicRes.Items) > 0 {
		a.selectMusicInternal(a.musicRes.Items[0].Kind, a.musicRes.Items[0].ID, false)
	} else {
		a.selectedMusicKey = ""
		a.selectedMusicKind = ""
		a.selectedMusicID = 0
		a.musicDetail = nil
	}
	if !preserveSelection && a.records.LastVisited.PlaylistID != "" {
		a.selectedPlaylistID = a.records.LastVisited.PlaylistID
	}
	a.ensurePlaylistSelection()

	a.iconIndexLoading = false
	a.iconIndexError = ""
	a.iconIndexSeq++
	if !preserveSelection {
		a.pendingInspectIconID = -1
		a.iconQuery.GroupID = -1
		a.selectedIconID = -1
		a.iconPendingScrollToSel = false
	} else {
		if a.iconQuery.GroupID >= 0 && a.service.IconsReady() && !a.hasIconGroup(a.iconQuery.GroupID) {
			a.iconQuery.GroupID = -1
		}
		a.selectedIconID = prevIconID
	}
	if a.service.IconsReady() {
		if preserveSelection || !a.restorePersistedIconSelection() {
			a.refreshIcons(!preserveSelection)
		}
	} else {
		a.iconRes = gamedata.IconSearchResponse{}
		a.iconGridSelIdx = -1
		a.selectedIconDetail = nil
		a.startBackgroundIconIndexLoad()
	}

	if preserveSelection && prevItemID > 0 && a.service.GetItemDetail(prevItemID) != nil {
		a.jumpToItemInternal(prevItemID, false)
		a.detailScroll.Y = prevDetailScroll
	} else if !preserveSelection && a.records.LastVisited.ItemID > 0 && a.service.GetItemDetail(a.records.LastVisited.ItemID) != nil {
		a.jumpToItemInternal(a.records.LastVisited.ItemID, false)
	} else if a.service.GetItemDetail(44099) != nil {
		a.selectItemInternal(44099, false)
	} else if len(a.itemRes.Items) > 0 {
		a.selectItemInternal(a.itemRes.Items[0].ID, false)
	} else {
		a.selectedItemID = 0
		a.selectedDetail = nil
	}

	if !preserveSelection {
		a.restoreRecentSelection()
		a.restoreFavoriteSelections()
	}
	a.refreshRecentAndFavoriteDetails()

	if !preserveSelection || a.diffRegion == "" ||
		(a.diffRegion == snapshot.RegionCN && !vst.HasCN) ||
		(a.diffRegion == snapshot.RegionGlobal && !vst.HasGlobal) {
		a.diffRegion = vst.DefaultRegion
	}
	a.diffFromVer, a.diffToVer = vst.DefaultPairForRegion(a.diffRegion)
	a.diffPage = 1
	a.diffPageStr = "1"
	if a.diffFromVer != "" && a.diffToVer != "" {
		a.refreshDiff()
	} else {
		a.diffError = ""
		a.diffRes = &backup.VersionDiffResponse{
			NeedsDownload: true,
			Region:        a.diffRegion,
			FromID:        a.diffFromVer,
			ToID:          a.diffToVer,
			Page:          1,
			TotalPages:    1,
		}
	}
	a.syncTextSearchOnLangChange()
	a.refreshGlobalSearch()
	a.refreshLatestAdditions()
}

func (a *App) startBackgroundLangSwitch(cfg config.AppConfig, resolved *config.ResolvedPaths, targetLang i18n.Lang) {
	a.loadSeq++
	seq := a.loadSeq
	sig := clientPathSig(cfg.CNPath, cfg.GlobalPath)
	a.langSwitching = true

	var baseStore *gamedata.Store
	if a.langCachePathSig == sig && a.service != nil {
		baseStore = a.service.Store()
	}

	apply := func(state *langSessionCache, cnR, glR *sqpack.GameReader, err error) {
		if err != nil {
			if a.loadSeq == seq {
				a.langSwitching = false
			}
			return
		}
		if a.langCachePathSig != sig {
			a.resetLangCacheAndReaders()
			a.langCachePathSig = sig
		}
		a.recordSharedReaders(cnR, glR)
		if a.langCache == nil {
			a.langCache = make(map[i18n.Lang]*langSessionCache)
		}
		a.langCache[targetLang] = state
		if a.loadSeq == seq && a.mode == modeReady && a.Language() == targetLang {
			a.langSwitching = false
			a.activateLangState(state, true)
		}
	}

	if a.win == nil {
		state, cnR, glR, err := a.buildLangSessionState(resolved, targetLang, baseStore, nil)
		apply(state, cnR, glR, err)
		return
	}

	go func() {
		state, cnR, glR, err := a.buildLangSessionState(resolved, targetLang, baseStore, nil)
		a.win.Update(func() {
			apply(state, cnR, glR, err)
		})
	}()
}

func (a *App) startAsyncLoad(cfg config.AppConfig) {
	a.startAsyncLoadWithTarget(cfg, tabWorkbench)
}

func (a *App) startAsyncLoadWithTarget(cfg config.AppConfig, returnTab activeTab) {
	a.loadReturnTab = returnTab
	resolved, err := config.ValidateAndResolve(cfg)
	if err != nil {
		a.mode = modeSetup
		a.setupMode = inferSetupMode(cfg.CNPath, cfg.GlobalPath, a.Language())
		a.draftError = a.friendlyConfigError(err, cfg)
		return
	}

	sig := clientPathSig(cfg.CNPath, cfg.GlobalPath)
	a.loadSeq++
	seq := a.loadSeq
	a.prepareLoadingState(resolved)

	applyProgress := func(stage loadStage, done, total int, msg string) {
		if a.loadSeq != seq || a.mode != modeLoading {
			return
		}
		a.loadStage = stage
		switch stage {
		case loadStageSheets:
			a.loadSheetsDone = done
			a.loadSheetsTotal = total
		case loadStageIndices:
			a.loadIndexStep = done
			if total > 0 {
				a.loadIndexTotal = total
			}
		}
		if msg != "" {
			a.loadingStatusTxt = msg
		}
	}

	dispatchProgress := func(stage loadStage, done, total int, msg string) {
		if a.win == nil {
			applyProgress(stage, done, total, msg)
			return
		}
		a.win.Update(func() {
			applyProgress(stage, done, total, msg)
		})
	}

	var baseStore *gamedata.Store
	if a.langCachePathSig == sig && a.service != nil {
		baseStore = a.service.Store()
	}

	loadLang := a.Language()
	runLoad := func() (*langSessionCache, *sqpack.GameReader, *sqpack.GameReader, error) {
		state, cnR, glR, err := a.buildLangSessionState(resolved, loadLang, baseStore, func(p gamedata.LoadProgress) {
			st := loadStageSheets
			if p.Stage == gamedata.LoadStageIndices {
				st = loadStageIndices
			}
			dispatchProgress(st, p.Done, p.Total, p.Message)
		})
		if err != nil {
			return nil, nil, nil, err
		}
		return state, cnR, glR, nil
	}

	applyResult := func(state *langSessionCache, cnR, glR *sqpack.GameReader, err error) {
		if a.loadSeq != seq {
			if state != nil && state.service != nil {
				_ = state.service.Close()
			}
			return
		}
		if err != nil {
			a.loadError = err.Error()
			a.draftError = a.tf("setup.err_load", "err", err.Error())
			a.mode = modeSetup
			return
		}
		if a.langCachePathSig != sig {
			a.resetLangCacheAndReaders()
			a.langCachePathSig = sig
		}
		a.recordSharedReaders(cnR, glR)
		if a.langCache == nil {
			a.langCache = make(map[i18n.Lang]*langSessionCache)
		}
		a.langCache[loadLang] = state
		a.activateLangState(state, false)

		a.mode = modeReady
		if a.loadReturnTab == tabSettings {
			a.tab = tabSettings
		} else {
			a.tab = tabWorkbench
		}
		// 数据加载完成后再预热多语字体，避免启动加载页期间抢占 CPU
		if a.win != nil {
			prewarmLanguageFonts()
		}
	}

	if a.win == nil {
		state, cnR, glR, err := runLoad()
		applyResult(state, cnR, glR, err)
		return
	}

	go func() {
		state, cnR, glR, err := runLoad()
		a.win.Update(func() {
			applyResult(state, cnR, glR, err)
		})
	}()
}

func (a *App) syncAvailableExportLangs() {
	if a.exporterSvc == nil {
		return
	}
	avail := a.exporterSvc.AvailableLangCodes()
	availSet := make(map[string]bool, len(avail))
	for _, code := range avail {
		availSet[code] = true
	}
	anySelected := false
	for code := range a.exportLangs {
		if !availSet[code] {
			a.exportLangs[code] = false
		} else if a.exportLangs[code] {
			anySelected = true
		}
	}
	if !anySelected {
		for _, code := range avail {
			a.exportLangs[code] = true
		}
	}
}

func (a *App) refreshItemList() {
	if a.service == nil {
		return
	}
	a.itemQuery.MinIlvl = parseOptionalPosInt(a.itemMinIlvlStr)
	a.itemQuery.MaxIlvl = parseOptionalPosInt(a.itemMaxIlvlStr)
	a.itemRes = a.service.SearchItems(a.itemQuery)
	a.itemQuery.Page = a.itemRes.Page
	a.itemPageStr = strconv.Itoa(a.itemRes.Page)
	a.itemListScroll.Y = 0
}

func (a *App) selectItem(itemID int) {
	a.selectItemInternal(itemID, true)
}

func (a *App) selectItemInternal(itemID int, record bool) {
	if a.service == nil || itemID <= 0 {
		return
	}
	detail := a.service.GetItemDetail(itemID)
	if detail == nil {
		return
	}
	a.selectedItemID = itemID
	a.selectedDetail = detail
	a.activeRecipeIdx = 0
	a.detailScroll.Y = 0

	if record {
		changed := a.records.LastVisited.ItemID != itemID
		a.records.LastVisited.ItemID = itemID
		if !a.recordRecent(config.RecordKindItem, itemID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) locateItemInList(itemID int) {
	if a.service == nil || itemID <= 0 {
		return
	}
	a.itemQuery.MinIlvl = parseOptionalPosInt(a.itemMinIlvlStr)
	a.itemQuery.MaxIlvl = parseOptionalPosInt(a.itemMaxIlvlStr)
	res, ok := a.service.LocateItemPage(a.itemQuery, itemID)
	if !ok {
		pageSize := a.itemQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		sortMode := a.itemQuery.Sort
		if sortMode == "" {
			sortMode = "id_asc"
		}
		a.itemQuery = gamedata.ItemSearchQuery{
			Filter:   "all",
			Sort:     sortMode,
			Page:     1,
			PageSize: pageSize,
		}
		a.itemMinIlvlStr = ""
		a.itemMaxIlvlStr = ""
		res, ok = a.service.LocateItemPage(a.itemQuery, itemID)
	}
	if ok {
		if a.itemQuery.Page != res.Page {
			a.itemListScroll.Y = 0
		}
		a.itemQuery.Page = res.Page
		a.itemPageStr = strconv.Itoa(res.Page)
		a.itemRes = res
		a.scrollItemListToID = itemID
	}
}

func (a *App) jumpToItem(itemID int) {
	a.jumpToItemInternal(itemID, true)
}

func (a *App) jumpToItemInternal(itemID int, record bool) {
	if a.service == nil || itemID <= 0 {
		return
	}
	a.selectItemInternal(itemID, record)
	a.locateItemInList(itemID)
}

func (a *App) inspectItemFromOtherTab(itemID int) {
	a.jumpToItem(itemID)
	a.navigateTab(tabWorkbench)
}

func (a *App) refreshQuests() {
	if a.service == nil {
		return
	}
	a.questRes = a.service.SearchQuests(a.questQuery)
	a.questQuery.Page = a.questRes.Page
	a.questPageStr = strconv.Itoa(a.questRes.Page)
	a.questListScroll.Y = 0
}

func loadQuestAsyncData[T any](
	a *App,
	questID int,
	seqPtr *uint64,
	loadingPtr *bool,
	isStillSelected func() bool,
	fetch func(*gamedata.Service, int) T,
	onLoaded func(T),
) {
	*seqPtr++
	seq := *seqPtr
	svc := a.service
	var zero T
	if svc == nil || questID <= 0 {
		*loadingPtr = false
		onLoaded(zero)
		return
	}
	if a.win == nil {
		*loadingPtr = false
		onLoaded(fetch(svc, questID))
		return
	}
	*loadingPtr = true
	go func() {
		val := fetch(svc, questID)
		a.win.Update(func() {
			if *seqPtr != seq || !isStillSelected() {
				return
			}
			*loadingPtr = false
			onLoaded(val)
		})
	}()
}

func (a *App) loadQuestTextAsync(
	questID int,
	seqPtr *uint64,
	loadingPtr *bool,
	isStillSelected func() bool,
	onLoaded func(*gamedata.QuestTextData),
) {
	loadQuestAsyncData(
		a, questID, seqPtr, loadingPtr, isStillSelected,
		func(svc *gamedata.Service, qid int) *gamedata.QuestTextData {
			return svc.GetQuestText(qid)
		},
		onLoaded,
	)
}

func (a *App) loadQuestCutscenesAsync(
	questID int,
	seqPtr *uint64,
	loadingPtr *bool,
	isStillSelected func() bool,
	onLoaded func([]gamedata.QuestCutsceneEntry),
) {
	loadQuestAsyncData(
		a, questID, seqPtr, loadingPtr, isStillSelected,
		func(svc *gamedata.Service, qid int) []gamedata.QuestCutsceneEntry {
			return svc.GetQuestCutscenes(qid)
		},
		onLoaded,
	)
}

func (a *App) selectQuest(questID int) {
	a.selectQuestInternal(questID, true)
}

func (a *App) selectQuestInternal(questID int, record bool) {
	if a.service == nil || questID <= 0 {
		return
	}
	detail := a.service.GetQuestDetail(questID)
	if detail == nil {
		return
	}
	a.selectedQuestID = questID
	a.selectedQuest = detail
	a.questDetailScroll.Y = 0
	// 切换任务时默认折叠任务概要与对话文本，避免剧透
	a.questSummaryOpen = false
	a.questDialogueOpen = false
	a.selectedQuestText = nil
	a.selectedQuestCutscenes = nil

	if record {
		changed := a.records.LastVisited.QuestID != questID
		a.records.LastVisited.QuestID = questID
		if !a.recordRecent(config.RecordKindQuest, questID) && changed {
			a.saveRecordsAsync()
		}
	}

	isCur := func() bool { return a.selectedQuestID == questID }
	a.loadQuestTextAsync(
		questID,
		&a.questTextSeq,
		&a.questTextLoading,
		isCur,
		func(txt *gamedata.QuestTextData) { a.selectedQuestText = txt },
	)
	if len(detail.Cutscenes) > 0 {
		a.loadQuestCutscenesAsync(
			questID,
			&a.questCutscenesSeq,
			&a.questCutscenesLoading,
			isCur,
			func(cuts []gamedata.QuestCutsceneEntry) { a.selectedQuestCutscenes = cuts },
		)
	} else {
		a.questCutscenesLoading = false
	}
}

func (a *App) locateQuestInList(questID int) {
	if a.service == nil || questID <= 0 {
		return
	}
	res, ok := a.service.LocateQuestPage(a.questQuery, questID)
	if !ok {
		pageSize := a.questQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		a.questQuery = gamedata.QuestSearchQuery{
			SectionID:   -1,
			ExpansionID: -1,
			Filter:      "all",
			Page:        1,
			PageSize:    pageSize,
		}
		res, ok = a.service.LocateQuestPage(a.questQuery, questID)
	}
	if ok {
		if a.questQuery.Page != res.Page {
			a.questListScroll.Y = 0
		}
		a.questQuery.Page = res.Page
		a.questPageStr = strconv.Itoa(res.Page)
		a.questRes = res
		a.scrollQuestListToID = questID
	}
}

func (a *App) jumpToQuest(questID int) {
	a.jumpToQuestInternal(questID, true)
}

func (a *App) jumpToQuestInternal(questID int, record bool) {
	if a.service == nil || questID <= 0 {
		return
	}
	a.selectQuestInternal(questID, record)
	a.locateQuestInList(questID)
}

func (a *App) inspectQuestFromOtherTab(questID int) {
	a.jumpToQuest(questID)
	a.navigateTab(tabQuests)
}

func (a *App) refreshLeves() {
	if a.service == nil {
		return
	}
	a.leveRes = a.service.SearchLeves(a.leveQuery)
	a.leveQuery.Page = a.leveRes.Page
	a.levePageStr = strconv.Itoa(a.leveRes.Page)
	a.leveListScroll.Y = 0
}

func (a *App) selectLeve(leveID int) {
	a.selectLeveInternal(leveID, true)
}

func (a *App) selectLeveInternal(leveID int, record bool) {
	if a.service == nil || leveID <= 0 {
		return
	}
	detail := a.service.GetLeveDetail(leveID)
	if detail == nil {
		return
	}
	a.selectedLeveID = leveID
	a.selectedLeve = detail
	a.leveDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.LeveID != leveID
		a.records.LastVisited.LeveID = leveID
		if !a.recordRecent(config.RecordKindLeve, leveID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) locateLeveInList(leveID int) {
	if a.service == nil || leveID <= 0 {
		return
	}
	res, ok := a.service.LocateLevePage(a.leveQuery, leveID)
	if !ok {
		pageSize := a.leveQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		a.leveQuery = gamedata.LeveSearchQuery{
			Kind:     "all",
			Page:     1,
			PageSize: pageSize,
		}
		res, ok = a.service.LocateLevePage(a.leveQuery, leveID)
	}
	if ok {
		if a.leveQuery.Page != res.Page {
			a.leveListScroll.Y = 0
		}
		a.leveQuery.Page = res.Page
		a.levePageStr = strconv.Itoa(res.Page)
		a.leveRes = res
		a.scrollLeveListToID = leveID
	}
}

func (a *App) jumpToLeve(leveID int) {
	a.jumpToLeveInternal(leveID, true)
}

func (a *App) jumpToLeveInternal(leveID int, record bool) {
	if a.service == nil || leveID <= 0 {
		return
	}
	a.selectLeveInternal(leveID, record)
	a.locateLeveInList(leveID)
}

func (a *App) inspectLeveFromOtherTab(leveID int) {
	a.jumpToLeve(leveID)
	a.navigateTab(tabLeves)
}

func (a *App) refreshDuties() {
	if a.service == nil {
		return
	}
	a.dutyRes = a.service.SearchDuties(a.dutyQuery)
	a.dutyQuery.Page = a.dutyRes.Page
	a.dutyPageStr = strconv.Itoa(a.dutyRes.Page)
	a.dutyListScroll.Y = 0
}

func (a *App) selectDuty(dutyID int) {
	a.selectDutyInternal(dutyID, true)
}

func (a *App) selectDutyInternal(dutyID int, record bool) {
	if a.service == nil || dutyID <= 0 {
		return
	}
	detail := a.service.GetDutyDetail(dutyID)
	if detail == nil {
		return
	}
	a.selectedDutyID = dutyID
	a.selectedDuty = detail
	a.dutyDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.DutyID != dutyID
		a.records.LastVisited.DutyID = dutyID
		if !a.recordRecent(config.RecordKindDuty, dutyID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) locateDutyInList(dutyID int) {
	if a.service == nil || dutyID <= 0 {
		return
	}
	res, ok := a.service.LocateDutyPage(a.dutyQuery, dutyID)
	if !ok {
		pageSize := a.dutyQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		a.dutyQuery = gamedata.DutySearchQuery{
			Filter:      "all",
			ExpansionID: -1,
			Page:        1,
			PageSize:    pageSize,
		}
		res, ok = a.service.LocateDutyPage(a.dutyQuery, dutyID)
	}
	if ok {
		if a.dutyQuery.Page != res.Page {
			a.dutyListScroll.Y = 0
		}
		a.dutyQuery.Page = res.Page
		a.dutyPageStr = strconv.Itoa(res.Page)
		a.dutyRes = res
		a.scrollDutyListToID = dutyID
	}
}

func (a *App) jumpToDuty(dutyID int) {
	a.jumpToDutyInternal(dutyID, true)
}

func (a *App) jumpToDutyInternal(dutyID int, record bool) {
	if a.service == nil || dutyID <= 0 {
		return
	}
	a.selectDutyInternal(dutyID, record)
	a.locateDutyInList(dutyID)
}

func (a *App) inspectDutyFromOtherTab(dutyID int) {
	a.jumpToDuty(dutyID)
	a.navigateTab(tabDuties)
}

func (a *App) refreshMounts() {
	if a.service == nil {
		return
	}
	a.mountRes = a.service.SearchMounts(a.mountQuery)
	a.mountQuery.Page = a.mountRes.Page
	a.mountPageStr = strconv.Itoa(a.mountRes.Page)
	a.mountListScroll.Y = 0
}

func (a *App) selectMount(mountID int) {
	a.selectMountInternal(mountID, true)
}

func (a *App) selectMountInternal(mountID int, record bool) {
	if a.service == nil || mountID <= 0 {
		return
	}
	detail := a.service.GetMountDetail(mountID)
	if detail == nil {
		return
	}
	a.selectedMountID = mountID
	a.selectedMount = detail
	a.mountDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.MountID != mountID
		a.records.LastVisited.MountID = mountID
		if !a.recordRecent(config.RecordKindMount, mountID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) locateMountInList(mountID int) {
	if a.service == nil || mountID <= 0 {
		return
	}
	res, ok := a.service.LocateMountPage(a.mountQuery, mountID)
	if !ok {
		pageSize := a.mountQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		a.mountQuery = gamedata.MountSearchQuery{
			Filter:   "all",
			Page:     1,
			PageSize: pageSize,
		}
		res, ok = a.service.LocateMountPage(a.mountQuery, mountID)
	}
	if ok {
		if a.mountQuery.Page != res.Page {
			a.mountListScroll.Y = 0
		}
		a.mountQuery.Page = res.Page
		a.mountPageStr = strconv.Itoa(res.Page)
		a.mountRes = res
		a.scrollMountListToID = mountID
	}
}

func (a *App) jumpToMount(mountID int) {
	a.jumpToMountInternal(mountID, true)
}

func (a *App) jumpToMountInternal(mountID int, record bool) {
	if a.service == nil || mountID <= 0 {
		return
	}
	a.selectMountInternal(mountID, record)
	a.locateMountInList(mountID)
}

func (a *App) inspectMountFromOtherTab(mountID int) {
	a.jumpToMount(mountID)
	a.navigateTab(tabMounts)
}

func (a *App) refreshCompanions() {
	if a.service == nil {
		return
	}
	a.companionRes = a.service.SearchCompanions(a.companionQuery)
	a.companionQuery.Page = a.companionRes.Page
	a.companionPageStr = strconv.Itoa(a.companionRes.Page)
	a.companionListScroll.Y = 0
}

func (a *App) selectCompanion(compID int) {
	a.selectCompanionInternal(compID, true)
}

func (a *App) selectCompanionInternal(compID int, record bool) {
	if a.service == nil || compID <= 0 {
		return
	}
	detail := a.service.GetCompanionDetail(compID)
	if detail == nil {
		return
	}
	a.selectedCompanionID = compID
	a.selectedCompanion = detail
	a.companionDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.CompanionID != compID
		a.records.LastVisited.CompanionID = compID
		if !a.recordRecent(config.RecordKindCompanion, compID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) locateCompanionInList(compID int) {
	if a.service == nil || compID <= 0 {
		return
	}
	res, ok := a.service.LocateCompanionPage(a.companionQuery, compID)
	if !ok {
		pageSize := a.companionQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		a.companionQuery = gamedata.CompanionSearchQuery{
			Filter:   "all",
			Page:     1,
			PageSize: pageSize,
		}
		res, ok = a.service.LocateCompanionPage(a.companionQuery, compID)
	}
	if ok {
		if a.companionQuery.Page != res.Page {
			a.companionListScroll.Y = 0
		}
		a.companionQuery.Page = res.Page
		a.companionPageStr = strconv.Itoa(res.Page)
		a.companionRes = res
		a.scrollCompanionListToID = compID
	}
}

func (a *App) jumpToCompanion(compID int) {
	a.jumpToCompanionInternal(compID, true)
}

func (a *App) jumpToCompanionInternal(compID int, record bool) {
	if a.service == nil || compID <= 0 {
		return
	}
	a.selectCompanionInternal(compID, record)
	a.locateCompanionInList(compID)
}

func (a *App) inspectCompanionFromOtherTab(compID int) {
	a.jumpToCompanion(compID)
	a.navigateTab(tabCompanions)
}

func (a *App) refreshTripleTriad() {
	if a.service == nil {
		return
	}
	a.ttRes = a.service.SearchTripleTriadCards(a.ttQuery)
	a.ttQuery.Page = a.ttRes.Page
	a.ttPageStr = strconv.Itoa(a.ttRes.Page)
	a.ttListScroll.Y = 0
}

func (a *App) selectTripleTriadCard(cardID int) {
	a.selectTripleTriadInternal(cardID, true)
}

func (a *App) selectTripleTriadInternal(cardID int, record bool) {
	if a.service == nil || cardID <= 0 {
		return
	}
	detail := a.service.GetTripleTriadCardDetail(cardID)
	if detail == nil {
		return
	}
	a.selectedTTCardID = cardID
	a.selectedTTCard = detail
	a.ttDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.TripleTriadCardID != cardID
		a.records.LastVisited.TripleTriadCardID = cardID
		if !a.recordRecent(config.RecordKindTripleTriadCard, cardID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) locateTripleTriadInList(cardID int) {
	if a.service == nil || cardID <= 0 {
		return
	}
	res, ok := a.service.LocateTripleTriadCardPage(a.ttQuery, cardID)
	if !ok {
		pageSize := a.ttQuery.PageSize
		if pageSize <= 0 {
			pageSize = 30
		}
		a.ttQuery = gamedata.TripleTriadCardSearchQuery{
			Filter:     "all",
			CardTypeID: -1,
			Page:       1,
			PageSize:   pageSize,
		}
		res, ok = a.service.LocateTripleTriadCardPage(a.ttQuery, cardID)
	}
	if ok {
		if a.ttQuery.Page != res.Page {
			a.ttListScroll.Y = 0
		}
		a.ttQuery.Page = res.Page
		a.ttPageStr = strconv.Itoa(res.Page)
		a.ttRes = res
		a.scrollTTListToID = cardID
	}
}

func (a *App) jumpToTripleTriad(cardID int) {
	a.jumpToTripleTriadInternal(cardID, true)
}

func (a *App) jumpToTripleTriadInternal(cardID int, record bool) {
	if a.service == nil || cardID <= 0 {
		return
	}
	a.selectTripleTriadInternal(cardID, record)
	a.locateTripleTriadInList(cardID)
}

func (a *App) inspectTripleTriadFromOtherTab(cardID int) {
	a.jumpToTripleTriad(cardID)
	a.navigateTab(tabTripleTriad)
}

func (a *App) selectedActionRoster() *gamedata.JobSkillRoster {
	if a.service == nil || a.selectedActionJobID <= 0 {
		return nil
	}
	return a.service.GetJobSkillRoster(a.selectedActionJobID)
}

func (a *App) refreshActionJobs(preserveSelection bool, prevJobID, prevActionID int, prevMode string) {
	if a.service == nil {
		a.actionJobs = nil
		a.selectedActionJobID = 0
		a.selectedActionID = 0
		a.selectedAction = nil
		a.selectedActionTrait = nil
		return
	}
	a.actionJobs = a.service.GetJobSkillGroups()
	if a.actionMode == "" {
		a.actionMode = "pve"
	}
	if a.actionPvESubTab == "" {
		a.actionPvESubTab = "job"
	}
	if len(a.actionJobs) == 0 {
		a.selectedActionJobID = 0
		a.selectedActionID = 0
		a.selectedAction = nil
		a.selectedActionTrait = nil
		return
	}

	targetJobID := 0
	targetActionID := 0
	targetMode := "pve"
	if preserveSelection {
		if prevJobID > 0 && a.service.GetJobSkillRoster(prevJobID) != nil {
			targetJobID = prevJobID
		}
		targetActionID = prevActionID
		if prevMode == "pvp" {
			targetMode = "pvp"
		}
	} else {
		if a.records.LastVisited.ActionJobID > 0 && a.service.GetJobSkillRoster(a.records.LastVisited.ActionJobID) != nil {
			targetJobID = a.records.LastVisited.ActionJobID
		}
		targetActionID = a.records.LastVisited.ActionID
		if a.records.LastVisited.ActionMode == "pvp" {
			targetMode = "pvp"
		}
	}
	if targetJobID <= 0 {
		targetJobID = a.actionJobs[0].ID
	}
	a.selectedActionJobID = targetJobID
	a.actionMode = targetMode
	if roster := a.service.GetJobSkillRoster(targetJobID); roster != nil && !roster.Job.HasPvP && a.actionMode == "pvp" {
		a.actionMode = "pve"
	}
	if targetActionID > 0 && a.service.GetActionDetail(targetActionID, targetJobID) != nil {
		a.selectAction(targetActionID, false)
	} else {
		a.ensureActionSelectionForCurrentView(false)
	}
}

func (a *App) selectActionJob(jobID int, record bool) {
	if a.service == nil || jobID <= 0 {
		return
	}
	roster := a.service.GetJobSkillRoster(jobID)
	if roster == nil {
		return
	}
	a.selectedActionJobID = jobID
	a.selectedActionTrait = nil
	a.actionGridScroll.Y = 0
	if a.actionMode == "pvp" && !roster.Job.HasPvP {
		a.actionMode = "pve"
	}
	if record {
		if a.records.LastVisited.ActionJobID != jobID || a.records.LastVisited.ActionMode != a.actionMode {
			a.records.LastVisited.ActionJobID = jobID
			a.records.LastVisited.ActionMode = a.actionMode
			a.saveRecordsAsync()
		}
	}
	a.ensureActionSelectionForCurrentView(false)
}

func (a *App) ensureActionSelectionForCurrentView(record bool) {
	roster := a.selectedActionRoster()
	if roster == nil {
		a.selectedActionID = 0
		a.selectedAction = nil
		a.selectedActionTrait = nil
		return
	}
	var candidateID int
	if a.actionMode == "pvp" {
		for _, list := range [][]int{roster.PvPGeneralActions, roster.PvPLimitBreakActions, roster.PvPCommonActions, roster.PvPRoleActions} {
			if len(list) > 0 {
				candidateID = list[0]
				break
			}
		}
	} else {
		switch a.actionPvESubTab {
		case "role":
			if len(roster.PvERoleActions) > 0 {
				candidateID = roster.PvERoleActions[0]
			}
		case "trait":
			if len(roster.PvETraits) > 0 {
				a.selectActionTrait(roster.PvETraits[0])
				return
			}
		default:
			if len(roster.PvEBaseActions) > 0 {
				candidateID = roster.PvEBaseActions[0]
			} else if len(roster.PvEJobActions) > 0 {
				candidateID = roster.PvEJobActions[0]
			} else if len(roster.PvERoleActions) > 0 {
				candidateID = roster.PvERoleActions[0]
			}
		}
	}
	if candidateID > 0 {
		a.selectAction(candidateID, record)
	} else {
		a.selectedActionID = 0
		a.selectedAction = nil
		a.selectedActionTrait = nil
	}
}

func (a *App) selectAction(actionID int, record bool) {
	if a.service == nil || actionID <= 0 {
		return
	}
	detail := a.service.GetActionDetail(actionID, a.selectedActionJobID)
	if detail == nil {
		return
	}
	a.selectedActionTrait = nil
	a.selectedActionID = actionID
	a.selectedAction = detail
	a.actionDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.ActionID != actionID ||
			a.records.LastVisited.ActionJobID != a.selectedActionJobID ||
			a.records.LastVisited.ActionMode != a.actionMode
		a.records.LastVisited.ActionID = actionID
		a.records.LastVisited.ActionJobID = a.selectedActionJobID
		a.records.LastVisited.ActionMode = a.actionMode
		if !a.recordRecent(config.RecordKindAction, actionID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) selectActionTrait(tr gamedata.JobTraitEntry) {
	cp := tr
	a.selectedActionTrait = &cp
	a.actionDetailScroll.Y = 0
}

func (a *App) inspectActionFromOtherTab(actionID int) {
	if a.service == nil || actionID <= 0 {
		return
	}
	detail := a.service.GetActionDetail(actionID, 0)
	if detail == nil {
		return
	}
	a.actionCrossJob = false
	a.actionSearchQ = ""
	a.actionNewOnly = false

	// 定位所属职业（若当前职业本身包含该技能则保持当前职业不跳走）
	targetJobID := a.selectedActionJobID
	containsInCurrent := false
	for _, jid := range detail.ApplicableJobs {
		if jid == targetJobID {
			containsInCurrent = true
			break
		}
	}
	if !containsInCurrent {
		if detail.PrimaryJobID > 0 && a.service.GetJobSkillRoster(detail.PrimaryJobID) != nil {
			targetJobID = detail.PrimaryJobID
		} else if len(detail.ApplicableJobs) > 0 && a.service.GetJobSkillRoster(detail.ApplicableJobs[0]) != nil {
			targetJobID = detail.ApplicableJobs[0]
		}
	}
	if targetJobID > 0 {
		a.selectedActionJobID = targetJobID
		a.scrollActionJobToID = targetJobID
	}
	if detail.IsPvP {
		a.actionMode = "pvp"
	} else {
		a.actionMode = "pve"
		if detail.IsRoleAction {
			a.actionPvESubTab = "role"
		} else {
			a.actionPvESubTab = "job"
		}
	}
	a.selectAction(actionID, true)
	a.scrollActionCardToID = actionID
	a.navigateTab(tabActions)
}

// inspectAchievementFromOtherTab 跳转至成就页并按 ID 筛选定位目标成就；若无匹配且存在奖励道具则回退跳转道具详情。
func (a *App) inspectAchievementFromOtherTab(achID, fallbackRewardItemID int) {
	if a.service == nil || achID <= 0 {
		return
	}
	query := gamedata.AchievementSearchQuery{
		Q:        strconv.Itoa(achID),
		Filter:   "all",
		Page:     1,
		PageSize: 30,
	}
	res := a.service.SearchAchievements(query)
	if res.Total > 0 {
		a.achQuery = query
		a.achRes = res
		a.achPageStr = strconv.Itoa(res.Page)
		a.achScroll.Y = 0
		a.scrollAchToID = achID
		a.navigateTab(tabAchievements)
		return
	}
	if fallbackRewardItemID > 0 {
		a.inspectItemFromOtherTab(fallbackRewardItemID)
	}
}

func (a *App) refreshAchievements() {
	if a.service == nil {
		return
	}
	a.achRes = a.service.SearchAchievements(a.achQuery)
	a.achQuery.Page = a.achRes.Page
	a.achPageStr = strconv.Itoa(a.achRes.Page)
	a.achScroll.Y = 0
}

func (a *App) refreshGlobalSearch() {
	q := strings.TrimSpace(a.globalSearchQ)
	if a.service == nil || q == "" {
		a.globalSearchRes = gamedata.GlobalSearchResult{}
		return
	}
	a.globalSearchRes = a.service.SearchGlobal(q, 50)
}

func (a *App) jumpToModuleSearch(target activeTab) {
	q := strings.TrimSpace(a.globalSearchQ)
	a.globalSearchOpen = false
	switch target {
	case tabQuests:
		a.questQuery.Q = q
		a.questQuery.Page = 1
		a.refreshQuests()
	case tabLeves:
		a.leveQuery.Q = q
		a.leveQuery.Page = 1
		a.refreshLeves()
	case tabAchievements:
		a.achQuery.Q = q
		a.achQuery.Page = 1
		a.refreshAchievements()
	case tabDuties:
		a.dutyQuery.Q = q
		a.dutyQuery.Page = 1
		a.refreshDuties()
		if a.dutyRes.Total == 0 && q != "" && a.hasDutyFilter() {
			a.dutyQuery.Filter = "all"
			a.dutyQuery.ContentTypeID = 0
			a.dutyQuery.ExpansionID = -1
			a.dutyQuery.NewOnly = false
			a.refreshDuties()
		}
	case tabMounts:
		a.mountQuery.Q = q
		a.mountQuery.Page = 1
		a.refreshMounts()
		if a.mountRes.Total == 0 && q != "" && a.hasMountFilter() {
			a.mountQuery.Filter = "all"
			a.mountQuery.NewOnly = false
			a.refreshMounts()
		}
	case tabCompanions:
		a.companionQuery.Q = q
		a.companionQuery.Page = 1
		a.refreshCompanions()
		if a.companionRes.Total == 0 && q != "" && a.hasCompanionFilter() {
			a.companionQuery.Filter = "all"
			a.companionQuery.RaceID = 0
			a.companionQuery.BehaviorID = 0
			a.companionQuery.NewOnly = false
			a.refreshCompanions()
		}
	case tabTripleTriad:
		a.ttQuery.Q = q
		a.ttQuery.Page = 1
		a.refreshTripleTriad()
		if a.ttRes.Total == 0 && q != "" && a.hasTripleTriadFilter() {
			a.ttQuery.Filter = "all"
			a.ttQuery.Rarity = 0
			a.ttQuery.CardTypeID = -1
			a.ttQuery.NewOnly = false
			a.refreshTripleTriad()
		}
	case tabActions:
		a.actionSearchQ = q
		a.actionCrossJob = q != ""
		a.actionGridScroll.Y = 0
	case tabMusic:
		a.musicQuery.Q = q
		a.musicQuery.Page = 1
		a.refreshMusicList()
		if a.musicRes.Total == 0 && q != "" && a.hasMusicFilter() {
			a.musicQuery.Kind = "all"
			a.musicQuery.ExpansionID = -1
			a.musicQuery.CategoryID = 0
			a.musicQuery.WithUsageOnly = false
			a.musicQuery.NewOnly = false
			a.refreshMusicList()
		}
	case tabIcons:
		a.iconQuery.Q = q
		if a.service != nil && a.service.IconsReady() {
			a.refreshIcons(true)
			if a.iconRes.Total == 0 && q != "" && (a.iconQuery.GroupID >= 0 || a.iconQuery.VariantFilter != "all" || a.iconQuery.NewOnly) {
				a.iconQuery.GroupID = -1
				a.iconQuery.VariantFilter = "all"
				a.iconQuery.NewOnly = false
				a.refreshIcons(true)
			}
		} else {
			a.startBackgroundIconIndexLoad()
		}
	case tabDiff:
		a.diffSearch = q
		a.diffPage = 1
		a.refreshDiff()
	case tabTextSearch:
		a.textSearchQ = q
		a.textSearchSheet = ""
		a.textSearchPage = 1
		a.textSearchPageStr = "1"
		a.ensureTextSearchReady()
		a.runTextSearch(false)
	default:
		target = tabWorkbench
		a.itemQuery.Q = q
		a.itemQuery.Page = 1
		a.refreshItemList()
	}
	a.navigateTab(target)
}

func (a *App) openGlobalSearchHit(hit gamedata.GlobalSearchHit) {
	a.globalSearchOpen = false
	switch hit.Kind {
	case gamedata.GlobalHitItem:
		a.inspectItemFromOtherTab(hit.ID)
	case gamedata.GlobalHitQuest:
		a.inspectQuestFromOtherTab(hit.ID)
	case gamedata.GlobalHitLeve:
		a.inspectLeveFromOtherTab(hit.ID)
	case gamedata.GlobalHitAchievement:
		a.inspectAchievementFromOtherTab(hit.ID, hit.RewardItemID)
	case gamedata.GlobalHitDuty:
		a.inspectDutyFromOtherTab(hit.ID)
	case gamedata.GlobalHitMount:
		a.inspectMountFromOtherTab(hit.ID)
	case gamedata.GlobalHitCompanion:
		a.inspectCompanionFromOtherTab(hit.ID)
	case gamedata.GlobalHitTripleTriadCard:
		a.inspectTripleTriadFromOtherTab(hit.ID)
	case gamedata.GlobalHitAction:
		a.inspectActionFromOtherTab(hit.ID)
	case gamedata.GlobalHitMusic:
		a.inspectMusicFromOtherTab(hit.MusicKind, hit.ID)
	}
}

// inspectIconFromOtherTab 从其他视图（如版本对比）跳转至「图标」页并定位高亮对应编号图标。
func (a *App) inspectIconFromOtherTab(iconID int) {
	if a.service == nil || iconID < 0 {
		return
	}
	if !a.service.IconsReady() {
		a.pendingInspectIconID = iconID
		a.selectedIconID = iconID
		a.startBackgroundIconIndexLoad()
		a.navigateTab(tabIcons)
		return
	}
	detail := a.service.GetIconDetail(iconID)
	if detail == nil {
		return
	}
	a.pendingInspectIconID = -1
	a.selectedIconID = iconID
	if a.iconQuery.GroupID >= 0 && a.iconQuery.GroupID != sqpack.IconGroupID(iconID) {
		a.iconQuery.GroupID = sqpack.IconGroupID(iconID)
	}
	a.refreshIcons(false)
	if a.iconGridSelIdx < 0 {
		a.iconQuery.Q = ""
		a.iconQuery.VariantFilter = "all"
		a.iconQuery.GroupID = -1
		a.iconQuery.NewOnly = false
		a.refreshIcons(false)
	}
	if a.iconGridSelIdx >= 0 {
		a.iconGridState.ScrollIntoView(a.iconGridSelIdx)
		a.iconPendingScrollToSel = true
	}
	a.persistLastVisitedIcon(a.selectedIconID, a.iconQuery.GroupID)
	a.navigateTab(tabIcons)
}

func (a *App) switchDiffRegion(region string) {
	norm := snapshot.NormalizeRegion(region)
	if a.versionStatus != nil {
		if norm == snapshot.RegionCN && !a.versionStatus.HasCN {
			return
		}
		if norm == snapshot.RegionGlobal && !a.versionStatus.HasGlobal {
			return
		}
	}
	if a.diffRegion == norm {
		return
	}
	prevFrom := a.diffFromVer
	prevTo := a.diffToVer
	a.diffRegion = norm
	if a.versionStatus != nil {
		backups := a.versionStatus.BackupsForRegion(norm)
		hasInRegion := func(id string) bool {
			for _, b := range backups {
				if b.ID == id {
					return true
				}
			}
			return false
		}
		defFrom, defTo := a.versionStatus.DefaultPairForRegion(norm)
		if hasInRegion(prevFrom) {
			a.diffFromVer = prevFrom
		} else {
			a.diffFromVer = defFrom
		}
		if hasInRegion(prevTo) {
			a.diffToVer = prevTo
		} else {
			a.diffToVer = defTo
		}
		if a.diffFromVer == a.diffToVer && defFrom != "" && defFrom != a.diffToVer {
			a.diffFromVer = defFrom
		}
	}
	a.diffPage = 1
	a.diffPageStr = "1"
	a.diffScroll.Y = 0
	a.refreshDiff()
}

func (a *App) refreshDiff() {
	if a.backupSvc == nil {
		return
	}
	if a.diffEntity == "text" && a.diffFilter == "added" {
		a.diffFilter = "all"
	}
	pageSize := 25
	if a.diffEntity == "icon" {
		pageSize = 120
	} else if a.diffEntity == "text" {
		pageSize = 30
	}
	query := backup.VersionDiffQuery{
		Region:     a.diffRegion,
		From:       a.diffFromVer,
		To:         a.diffToVer,
		Filter:     a.diffFilter,
		EntityType: a.diffEntity,
		Q:          a.diffSearch,
		Page:       a.diffPage,
		PageSize:   pageSize,
	}
	a.diffSeq++
	seq := a.diffSeq
	svc := a.backupSvc

	apply := func(res backup.VersionDiffResponse, err error) {
		if a.diffSeq != seq || a.backupSvc != svc {
			return
		}
		a.diffBusy = false
		if err != nil {
			a.diffError = a.tf("diff.err_compare", "err", err.Error())
			return
		}
		a.diffError = ""
		a.diffRes = &res
		a.diffPage = res.Page
		a.diffPageStr = strconv.Itoa(res.Page)
		a.diffScroll.Y = 0
		clear(a.diffTextExpanded)
	}

	if a.win == nil {
		res, err := svc.CompareVersions(query)
		apply(res, err)
		return
	}

	a.diffBusy = true
	a.diffError = ""
	go func() {
		res, err := svc.CompareVersions(query)
		a.dispatchUI(func() {
			apply(res, err)
		})
	}()
}

func (a *App) openSnapshotManager() {
	a.langPopoverOpen = false
	a.statusPopoverOpen = false
	a.globalSearchOpen = false
	a.snapMgrOpen = true
	a.snapMgrError = ""
	a.snapMgrNotice = ""
	if !a.snapCatalogTried && !a.snapCatalogBusy {
		a.refreshSnapshotCatalog(false)
	}
}

func (a *App) syncVersionStatus(st backup.VersionStatusResponse) {
	cp := st
	a.versionStatus = &cp
	if a.langCache != nil {
		if cached, ok := a.langCache[a.Language()]; ok && cached != nil {
			cached.versionStatus = st
		}
	}
	if a.diffRegion == "" ||
		(a.diffRegion == snapshot.RegionCN && !st.HasCN) ||
		(a.diffRegion == snapshot.RegionGlobal && !st.HasGlobal) {
		a.diffRegion = st.DefaultRegion
	}
	backups := st.BackupsForRegion(a.diffRegion)
	defFrom, defTo := st.DefaultPairForRegion(a.diffRegion)

	// 如果尚未选定对比版本且当前区服已有可用快照，自动填入推荐组合
	if a.diffToVer == "" && defTo != "" {
		a.diffToVer = defTo
	}
	if a.diffFromVer == "" && defFrom != "" {
		a.diffFromVer = defFrom
	}
	// 校验当前选中的快照是否仍存在于当前区服可用列表，若被删除则自动回退
	hasID := func(id string) bool {
		if id == "" {
			return false
		}
		for _, b := range backups {
			if b.ID == id {
				return true
			}
		}
		return false
	}
	if a.diffFromVer != "" && !hasID(a.diffFromVer) {
		a.diffFromVer = defFrom
	}
	if a.diffToVer != "" && !hasID(a.diffToVer) {
		a.diffToVer = defTo
	}
}

func (a *App) refreshSnapshotCatalog(manual bool) {
	if a.backupSvc == nil || a.snapCatalogBusy {
		return
	}
	a.snapCatalogTried = true
	a.snapCatalogBusy = true
	if manual {
		a.snapMgrError = ""
		a.snapMgrNotice = ""
	}
	svc := a.backupSvc

	apply := func(st backup.VersionStatusResponse, err error) {
		a.snapCatalogBusy = false
		if a.backupSvc != svc {
			return
		}
		a.syncVersionStatus(st)
		if err != nil {
			if manual || !st.CatalogLoaded {
				a.snapMgrError = a.tf("diff.snap_err_catalog", "err", err.Error())
			}
			return
		}
		a.snapMgrError = ""
		a.refreshLatestAdditions()
	}

	if a.win == nil {
		st, err := svc.RefreshCatalog(context.Background())
		apply(st, err)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		st, err := svc.RefreshCatalog(ctx)
		a.dispatchUI(func() {
			apply(st, err)
		})
	}()
}

func (a *App) startSnapshotDownload(patch, displayName string) {
	if a.backupSvc == nil || a.snapDownID != "" || patch == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.snapDownID = patch
	a.snapDownName = displayName
	a.snapDownBytes = 0
	a.snapDownTotal = 0
	a.snapDownCancel = cancel
	a.snapMgrError = ""
	a.snapMgrNotice = ""
	svc := a.backupSvc

	apply := func(st backup.VersionStatusResponse, err error) {
		if a.snapDownID != patch {
			return
		}
		a.snapDownID = ""
		a.snapDownName = ""
		a.snapDownBytes = 0
		a.snapDownTotal = 0
		a.snapDownCancel = nil
		if a.backupSvc != svc {
			return
		}
		a.syncVersionStatus(st)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				a.snapMgrError = a.tf("diff.snap_err_download", "err", err.Error())
			}
			return
		}
		a.snapMgrNotice = a.tf("diff.snap_notice_downloaded", "name", displayName)
		a.diffNotice = a.snapMgrNotice
		if a.diffFromVer == "" || (a.diffRes != nil && a.diffRes.NeedsDownload) {
			backups := st.BackupsForRegion(a.diffRegion)
			hasPatch := false
			for _, b := range backups {
				if b.ID == patch {
					hasPatch = true
					break
				}
			}
			defFrom, defTo := st.DefaultPairForRegion(a.diffRegion)
			if hasPatch {
				a.diffFromVer = patch
			} else {
				a.diffFromVer = defFrom
			}
			if a.diffToVer == "" {
				a.diffToVer = defTo
			}
			a.diffPage = 1
			a.refreshDiff()
		}
		a.refreshLatestAdditions()
	}

	onProgress := func(down, total int64) {
		a.dispatchUI(func() {
			if a.snapDownID == patch {
				a.snapDownBytes = down
				a.snapDownTotal = total
			}
		})
	}

	if a.win == nil {
		st, err := svc.DownloadVersion(ctx, patch, onProgress)
		apply(st, err)
		return
	}
	go func() {
		st, err := svc.DownloadVersion(ctx, patch, onProgress)
		a.dispatchUI(func() {
			apply(st, err)
		})
	}()
}

func (a *App) cancelSnapshotDownload() {
	if a.snapDownCancel != nil {
		a.snapDownCancel()
		a.snapDownCancel = nil
	}
	a.snapDownID = ""
	a.snapDownName = ""
	a.snapDownBytes = 0
	a.snapDownTotal = 0
}

func (a *App) deleteLocalSnapshot(patch, displayName string) {
	if a.backupSvc == nil || patch == "" || patch == backup.LiveVersionID {
		return
	}
	st, err := a.backupSvc.DeleteVersion(patch)
	if err != nil {
		a.snapMgrError = a.tf("diff.snap_err_delete", "err", err.Error())
		return
	}
	a.snapMgrError = ""
	a.snapMgrNotice = a.tf("diff.snap_notice_deleted", "name", displayName)
	a.syncVersionStatus(st)
	a.diffPage = 1
	a.refreshDiff()
	a.refreshLatestAdditions()
}

// refreshLatestAdditions 根据本地已下载快照自动确定上一版本并后台更新全局「最新版本新增」标记索引。
func (a *App) refreshLatestAdditions() {
	if a.service == nil || a.backupSvc == nil {
		a.latestAdd = nil
		return
	}
	store := a.service.Store()
	region := snapshot.RegionCN
	if store != nil {
		region = store.DataRegion()
	}

	a.latestAddSeq++
	seq := a.latestAddSeq
	svc := a.service
	bSvc := a.backupSvc

	apply := func(add *gamedata.LatestPatchAdditions, err error) {
		if a.latestAddSeq != seq || a.service != svc || a.backupSvc != bSvc {
			return
		}
		if err != nil {
			add = nil
		}
		a.latestAdd = add
		svc.SetLatestAdditions(add)

		// 若已无可用的上一版本快照或图标基线，清理对应页的「仅看新增」筛选以免列表意外变空
		if add == nil {
			if a.itemQuery.NewOnly {
				a.itemQuery.NewOnly = false
				a.itemQuery.Page = 1
				a.refreshItemList()
			}
			if a.questQuery.NewOnly {
				a.questQuery.NewOnly = false
				a.questQuery.Page = 1
				a.refreshQuests()
			}
			if a.leveQuery.NewOnly {
				a.leveQuery.NewOnly = false
				a.leveQuery.Page = 1
				a.refreshLeves()
			}
			if a.achQuery.NewOnly {
				a.achQuery.NewOnly = false
				a.achQuery.Page = 1
				a.refreshAchievements()
			}
			if a.dutyQuery.NewOnly {
				a.dutyQuery.NewOnly = false
				a.dutyQuery.Page = 1
				a.refreshDuties()
			}
			if a.mountQuery.NewOnly {
				a.mountQuery.NewOnly = false
				a.mountQuery.Page = 1
				a.refreshMounts()
			}
			if a.companionQuery.NewOnly {
				a.companionQuery.NewOnly = false
				a.companionQuery.Page = 1
				a.refreshCompanions()
			}
			if a.ttQuery.NewOnly {
				a.ttQuery.NewOnly = false
				a.ttQuery.Page = 1
				a.refreshTripleTriad()
			}
			if a.actionNewOnly {
				a.actionNewOnly = false
			}
			if a.musicQuery.NewOnly {
				a.musicQuery.NewOnly = false
				a.musicQuery.Page = 1
				a.refreshMusicList()
			}
			if a.iconQuery.NewOnly {
				a.iconQuery.NewOnly = false
				a.refreshIcons(true)
			}
			return
		}

		if a.itemQuery.NewOnly {
			a.refreshItemList()
		}
		if a.questQuery.NewOnly {
			a.refreshQuests()
		}
		if a.leveQuery.NewOnly {
			a.refreshLeves()
		}
		if a.achQuery.NewOnly {
			a.refreshAchievements()
		}
		if a.dutyQuery.NewOnly {
			a.refreshDuties()
		}
		if a.mountQuery.NewOnly {
			a.refreshMounts()
		}
		if a.companionQuery.NewOnly {
			a.refreshCompanions()
		}
		if a.ttQuery.NewOnly {
			a.refreshTripleTriad()
		}
		if a.musicQuery.NewOnly {
			a.refreshMusicList()
		}
		if a.iconQuery.NewOnly {
			if !add.HasIconBaseline || len(add.Icons) == 0 {
				a.iconQuery.NewOnly = false
			}
			a.refreshIcons(false)
		}
	}

	if a.win == nil {
		add, err := bSvc.ComputeLatestAdditions(region)
		apply(add, err)
		return
	}

	go func() {
		add, err := bSvc.ComputeLatestAdditions(region)
		a.dispatchUI(func() {
			apply(add, err)
		})
	}()
}

func (a *App) openMap(marker MapMarkerData) {
	a.langPopoverOpen = false
	a.playerPopoverOpen = false
	a.statusPopoverOpen = false
	a.globalSearchOpen = false
	cp := marker
	a.mapMarker = &cp
	a.mapOpen = true
}

func (a *App) openExportModal() {
	a.langPopoverOpen = false
	a.playerPopoverOpen = false
	a.statusPopoverOpen = false
	a.globalSearchOpen = false
	a.exportError = ""
	a.exportOpen = true
}

// SetUpdaterClient 允许注入自定义更新客户端（供测试替换 GitHub 端点）。
func (a *App) SetUpdaterClient(c *updater.Client) {
	a.updaterClient = c
}

// SetChangelogFS 注入包含三语更新日志的只读文件系统（通常为 main 包内嵌的 embed.FS）。
func (a *App) SetChangelogFS(fsys fs.FS) {
	a.changelogFS = fsys
	a.changelogErr = ""
	clear(a.changelogDocs)
}

func (a *App) dispatchUI(fn func()) {
	if a.win == nil {
		fn()
		return
	}
	a.win.Update(fn)
}

// StartStartupUpdateCheck 在应用启动时于后台静默检查 GitHub Release 更新；
// 若存在新版则静默下载、校验并原子替换文件，完成后仅在左下角提示用户重启；任意失败均静默回滚，不打扰用户。
func (a *App) StartStartupUpdateCheck() {
	a.startupUpdateOnce.Do(func() {
		client := a.updaterClient
		if client == nil {
			return
		}
		run := func() {
			updater.CleanupLeftovers("")
			if ok, _ := client.CanSelfUpdate(); !ok {
				return
			}

			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			res, err := client.Check(ctx)
			cancel()
			if err != nil || !res.HasUpdate || res.Release == nil {
				return
			}

			var seq uint64
			claimed := true
			if a.win != nil {
				ch := make(chan bool, 1)
				a.win.Update(func() {
					if a.updateState == updateReady || a.updateManualActive || a.updateState == updateChecking || a.updateState == updateDownloading {
						ch <- false
						return
					}
					a.updateSeq++
					seq = a.updateSeq
					a.updateSilentRunning = true
					a.updateRelease = res.Release
					a.updatePhase = updater.PhaseDownloading
					a.updateDownBytes = 0
					a.updateDownTotal = res.Release.AssetSize
					ch <- true
				})
				claimed = <-ch
			} else {
				if a.updateState == updateReady || a.updateManualActive || a.updateState == updateChecking || a.updateState == updateDownloading {
					claimed = false
				} else {
					a.updateSeq++
					seq = a.updateSeq
					a.updateSilentRunning = true
					a.updateRelease = res.Release
					a.updatePhase = updater.PhaseDownloading
					a.updateDownBytes = 0
					a.updateDownTotal = res.Release.AssetSize
				}
			}
			if !claimed {
				return
			}

			dlCtx, dlCancel := context.WithTimeout(context.Background(), 10*time.Minute)
			a.dispatchUI(func() {
				if a.updateSeq == seq {
					a.updateCancel = dlCancel
				}
			})
			defer dlCancel()

			installErr := client.DownloadAndInstall(dlCtx, *res.Release, func(p updater.Progress) {
				cp := p
				a.dispatchUI(func() {
					if a.updateSeq != seq {
						return
					}
					a.updatePhase = cp.Phase
					a.updateDownBytes = cp.Downloaded
					a.updateDownTotal = cp.Total
				})
			})

			a.dispatchUI(func() {
				if a.updateSeq != seq {
					return
				}
				a.updateSilentRunning = false
				a.updateCancel = nil
				if installErr != nil {
					// 若用户中途主动打开了检查更新窗口并正在查看进度，向用户报告失败；否则彻底静默回滚。
					if a.updateManualActive && a.updateModalOpen {
						a.updateState = updateError
						a.updateErrorMsg = installErr.Error()
					} else {
						a.updateState = updateIdle
						a.updateRelease = nil
						a.updateDownBytes = 0
						a.updateDownTotal = 0
					}
					return
				}
				a.updateState = updateReady
				a.updateReadyVer = res.Release.Version
				a.updateRelease = res.Release
				a.updateErrorMsg = ""
			})
		}

		if a.win == nil {
			run()
		} else {
			go run()
		}
	})
}

func (a *App) openManualUpdateCheck() {
	a.langPopoverOpen = false
	a.statusPopoverOpen = false
	a.globalSearchOpen = false
	a.updateModalOpen = true
	a.updateManualActive = true

	if a.updateState == updateReady {
		return
	}
	if a.updateSilentRunning {
		a.updateState = updateDownloading
		return
	}
	if a.updateState == updateChecking || a.updateState == updateDownloading {
		return
	}
	a.startManualUpdateCheck()
}

func (a *App) closeUpdateModal() {
	if a.updateState == updateDownloading {
		return
	}
	a.updateModalOpen = false
	a.updateManualActive = false
	if a.updateState == updateChecking {
		if a.updateCancel != nil {
			a.updateCancel()
			a.updateCancel = nil
		}
		a.updateSeq++
		a.updateState = updateIdle
	}
}

func (a *App) startManualUpdateCheck() {
	client := a.updaterClient
	if client == nil {
		return
	}
	if a.updateCancel != nil {
		a.updateCancel()
		a.updateCancel = nil
	}

	a.updateSeq++
	seq := a.updateSeq
	a.updateState = updateChecking
	a.updateErrorMsg = ""
	a.updateDownBytes = 0
	a.updateDownTotal = 0

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	a.updateCancel = cancel

	apply := func(res updater.CheckResult, err error) {
		cancel()
		if a.updateSeq != seq {
			return
		}
		a.updateCancel = nil
		if err != nil {
			a.updateState = updateError
			a.updateErrorMsg = err.Error()
			return
		}
		a.updateRelease = res.Release
		if res.HasUpdate && res.Release != nil {
			a.updateState = updateAvailable
		} else {
			a.updateState = updateUpToDate
		}
	}

	if a.win == nil {
		res, err := client.Check(ctx)
		apply(res, err)
		return
	}
	go func() {
		res, err := client.Check(ctx)
		a.win.Update(func() {
			apply(res, err)
		})
	}()
}

func (a *App) startManualUpdateInstall() {
	client := a.updaterClient
	rel := a.updateRelease
	if client == nil || rel == nil {
		return
	}
	if a.updateCancel != nil {
		a.updateCancel()
		a.updateCancel = nil
	}

	a.updateSeq++
	seq := a.updateSeq
	a.updateState = updateDownloading
	a.updatePhase = updater.PhaseDownloading
	a.updateDownBytes = 0
	a.updateDownTotal = rel.AssetSize
	a.updateErrorMsg = ""

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	a.updateCancel = cancel
	relCopy := *rel

	apply := func(err error) {
		cancel()
		if a.updateSeq != seq {
			return
		}
		a.updateCancel = nil
		if err != nil {
			a.updateState = updateError
			a.updateErrorMsg = err.Error()
			return
		}
		a.updateState = updateReady
		a.updateReadyVer = relCopy.Version
		a.updateErrorMsg = ""
	}

	if a.win == nil {
		err := client.DownloadAndInstall(ctx, relCopy, func(p updater.Progress) {
			if a.updateSeq != seq {
				return
			}
			a.updatePhase = p.Phase
			a.updateDownBytes = p.Downloaded
			a.updateDownTotal = p.Total
		})
		apply(err)
		return
	}
	go func() {
		err := client.DownloadAndInstall(ctx, relCopy, func(p updater.Progress) {
			cp := p
			a.win.Update(func() {
				if a.updateSeq != seq {
					return
				}
				a.updatePhase = cp.Phase
				a.updateDownBytes = cp.Downloaded
				a.updateDownTotal = cp.Total
			})
		})
		a.win.Update(func() {
			apply(err)
		})
	}()
}

func (a *App) releasePageURL() string {
	if a.updateRelease != nil && a.updateRelease.HTMLURL != "" {
		return a.updateRelease.HTMLURL
	}
	if a.updaterClient != nil {
		return a.updaterClient.ReleasesPageURL()
	}
	return "https://github.com/" + updater.DefaultRepo + "/releases"
}

func (a *App) restartForUpdate() {
	a.relaunchRequested = true
	a.Close()
	if a.win != nil {
		mygo.App.Relaunch()
	}
}

// pickDirectoryAsync 弹出原生系统文件夹选择框并将结果回填至主线程。
func (a *App) pickDirectoryAsync(title, defaultPath string, onPicked func(dir string)) {
	if a.win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       title,
			DefaultPath: defaultPath,
			Directory:   true,
		})
		if err != nil || len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
			return
		}
		picked := paths[0]
		a.win.Update(func() {
			onPicked(picked)
		})
	}()
}

const projectGitHubRepoURL = updater.DefaultWebBaseURL + "/" + updater.DefaultRepo

func (a *App) openExternalURL(c *ui.Context, rawURL string) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return
	}
	a.lastOpenedURL = u
	c.OpenURL(u)
}

func (a *App) stopMusicPlayback() {
	a.clearActivePlaylistSession(true)
	if a.musicPlayer != nil {
		a.musicPlayer.Stop(a.win)
	}
	a.playerPopoverOpen = false
	a.playerSeekPos = 0
	a.playlistSeekPos = 0
	a.musicAudioSlot.seekPos = 0
	a.recentMusicAudioSlot.seekPos = 0
	a.favMusicAudioSlot.seekPos = 0
}

func parseOptionalPosInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	v, err := strconv.Atoi(s)
	if err != nil || v <= 0 {
		return 0
	}
	return v
}
