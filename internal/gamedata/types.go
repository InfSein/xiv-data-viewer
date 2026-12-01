package gamedata

import "github.com/InfSein/xiv-explorer/internal/sqpack"

// ItemCategoryInfo 表示道具 UI 分类统计信息。
type ItemCategoryInfo struct {
	ID     int
	Name   string
	IconID int
	Count  int
}

// CraftTypeInfo 表示能工巧匠制作职业统计信息。
type CraftTypeInfo struct {
	ID          int
	Name        string
	JobName     string
	IconID      int
	RecipeCount int
}

// AchievementCategoryInfo 表示成就二级分类统计信息。
type AchievementCategoryInfo struct {
	ID       int
	KindID   int
	KindName string
	Name     string
	Count    int
}

// AchievementKindInfo 表示成就大类统计信息。
type AchievementKindInfo struct {
	ID         int
	Name       string
	Count      int
	Categories []AchievementCategoryInfo
}

// SystemStats 汇总当前加载的客户端数据规模指标。
type SystemStats struct {
	TotalItems             int
	CraftableItems         int
	GatherableItems        int
	PurchasableItems       int
	GilShopItems           int
	SpecialShopItems       int
	RetainerVentureItems   int
	CollectableTurnInItems int
	TotalRecipes           int
	TotalGatheringPoints   int
	TotalFishingSpots      int
	TotalShops             int
	TotalRetainerTasks     int
	TotalAchievements      int
	TotalTitles            int
	TotalQuests            int
	TotalLeves             int
	TotalDuties            int
	TotalMounts            int
	TotalCompanions        int
	TotalTripleTriadCards  int
	TotalActions           int
	TotalJobGroups         int
	TotalCollectables      int
	TotalBGMs              int
	TotalOrchestrions      int
	TotalMusic             int
	TotalIcons             int
	TotalIconGroups        int
	LoadTimeMs             int64
}

// SystemStatus 描述当前已挂载客户端版本、路径与各类汇总统计。
type SystemStatus struct {
	HasCN                 bool
	HasGlobal             bool
	CNVersion             string
	GlobalVersion         string
	PrimaryVersion        string
	CNPath                string
	GlobalPath            string
	Stats                 SystemStats
	Categories            []ItemCategoryInfo
	CraftTypes            []CraftTypeInfo
	AchievementKinds      []AchievementKindInfo
	AchievementCategories []AchievementCategoryInfo
	QuestSections         []QuestSectionInfo
	LeveAssignmentTypes   []LeveAssignmentTypeInfo
	DutyTypes             []DutyTypeInfo
	DutyExpansions        []DutyExpansionInfo
	CompanionRaces        []CompanionRaceInfo
	CompanionBehaviors    []CompanionBehaviorInfo
	TripleTriadCardTypes  []TripleTriadCardTypeInfo
	MusicCategories       []MusicCategoryInfo
	MusicExpansions       []MusicExpansionInfo
	IconGroups            []IconGroupInfo
	AvailableIconVariants []string
}

// MapLocationPoint 描述一个可直接用于地图弹窗展示的地点与坐标信息。
type MapLocationPoint struct {
	RegionName  string
	ZoneName    string
	PlaceName   string
	TerritoryID int
	MapID       int
	MapPath     string
	SizeFactor  int
	CoordX      float64
	CoordY      float64
	NormX       float64
	NormY       float64
}

// QuestSectionInfo 表示任务日志大类统计信息。
type QuestSectionInfo struct {
	ID    int
	Name  string
	Count int
}

// QuestRewardItem 表示任务的道具/货币/神典石奖励项。
type QuestRewardItem struct {
	ItemID           int
	ItemName         string
	IconID           int
	Count            int
	IsHQ             bool
	GroupLabel       string
	ClassJobCategory string
}

// QuestUnlockReward 表示任务解锁的职业、情感动作、技能或副本等内容。
type QuestUnlockReward struct {
	Kind   string // job|emote|action|general|instance|other
	Label  string
	IconID int
}

// QuestEntry 表示单条任务的完整解析数据。
type QuestEntry struct {
	ID                    int
	InternalID            string
	NameCn                string
	NameZh                string
	NameEn                string
	NameJa                string
	IconID                int // 任务类型图标 ID（061431 普通 / 061432 主线 / 061433 可重复 / 061439 功能解锁）
	BannerIconID          int // 任务详情横幅插图 ID（Quest.Icon，0 表示无）
	SpecialIconID         int // 任务专属徽章贴图 ID（Quest.IconSpecial，0 表示无）
	EventIconID           int
	HasLevelSync          bool // 任务名含等级调整标识（\ue0be）
	IsJobFixed            bool // 任务名含固定职业标识（\ue0bf）
	SectionID             int
	SectionName           string
	CategoryID            int
	CategoryName          string
	GenreID               int
	GenreName             string
	ExpansionID           int
	ExpansionName         string
	PlaceName             string
	SortKey               int
	Level                 int
	LevelOffset           int
	LevelMax              int
	ClassJobCategoryName  string
	ClassJobCategory2Name string
	Level2                int
	ClassJobRequiredName  string
	IssuerNpcID           int
	IssuerName            string
	IssuerLocation        *MapLocationPoint
	TargetNpcID           int
	TargetName            string
	TargetLocation        *MapLocationPoint
	PreviousQuestIDs      []int
	PreviousQuestNames    []string
	PreviousQuestJoin     int
	QuestLockIDs          []int
	QuestLockNames        []string
	InstanceContentNames  []string
	GrandCompanyName      string
	BeastTribeName        string
	BeastReputationRank   string
	BeastReputationValue  int
	MountRequiredName     string
	IsHouseRequired       bool
	IsRepeatable          bool
	RepeatIntervalLabel   string
	CanCancel             bool
	BellStart             int
	BellEnd               int
	IsMSQ                 bool
	IsFeature             bool
	GilReward             int
	ExpFactor             int
	ExpReward             int
	CurrencyRewardItemID  int
	CurrencyRewardName    string
	CurrencyRewardIconID  int
	CurrencyRewardCount   int
	TomestoneItemID       int
	TomestoneName         string
	TomestoneIconID       int
	TomestoneCount        int
	ReputationReward      int
	RewardItems           []QuestRewardItem
	Unlocks               []QuestUnlockReward
	Cutscenes             []QuestCutsceneRef
}

// QuestCutsceneRef 保存任务在表解析阶段即可确定的关联过场动画索引。
type QuestCutsceneRef struct {
	CutsceneID int
	Path       string
	Source     string // "script" | "journal" | "script+journal"
}

// QuestCutsceneBGM 表示单个过场动画关联的一首游戏 BGM 及其跳转信息。
type QuestCutsceneBGM struct {
	BGMID      int
	Title      string // 优先匹配同路径乐谱译名，否则为 BGM 文件名干
	SubTitle   string // 若有乐谱译名则附带文件干（如 BGM_EX3_Event_16）
	File       string
	FileExists bool
	FadeMs     int
	Source     string // "cutb" | "lua"
}

// QuestCutsceneEntry 表示按需解析后的单段任务过场动画及其使用的 BGM 列表。
type QuestCutsceneEntry struct {
	CutsceneID  int
	Path        string
	Source      string
	MissingCutb bool
	BGMs        []QuestCutsceneBGM
}

// QuestDialogueLine 表示按剧情顺序整理的单段任务对话、选项或系统提示。
type QuestDialogueLine struct {
	Key     string
	Kind    string // "dialogue" | "question" | "answer" | "system" | "battle"
	Speaker string
	Text    string
}

// QuestTextData 表示按需从 SqPack 解析的任务概要、目的步骤与对话文本。
type QuestTextData struct {
	QuestID    int
	Journals   []string
	Objectives []string
	Dialogues  []QuestDialogueLine
}

// LatestPatchAdditions 保存相较于上一版本快照新增的各模块条目 ID 集合，用于展示最新版本标记与快捷筛选。
type LatestPatchAdditions struct {
	PrevPatch        string // 上一版本快照版本号（如 "7.57"）
	CurrentPatch     string // 当前客户端识别到的版本号（如 "7.58"；目录未更新时为空）
	Items            map[int]bool
	Quests           map[int]bool
	Leves            map[int]bool
	Duties           map[int]bool
	Mounts           map[int]bool
	Companions       map[int]bool
	TripleTriadCards map[int]bool
	Actions          map[int]bool
	Achievements     map[int]bool
	BGMs             map[int]bool
	Orchestrions     map[int]bool
	Icons            map[int]bool
	HasIconBaseline  bool
}

// QuestSearchQuery 任务检索与筛选参数。
type QuestSearchQuery struct {
	Q           string
	SectionID   int
	ExpansionID int
	Filter      string // all|msq|feature|repeatable|with_item|with_cutscene
	MinLevel    int
	MaxLevel    int
	NewOnly     bool
	Page        int
	PageSize    int
}

// QuestSearchResponse 任务分页检索结果。
type QuestSearchResponse struct {
	Items      []QuestEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// LeveAssignmentTypeInfo 表示理符分类（佣兵/采集/制作/军队）统计信息。
type LeveAssignmentTypeInfo struct {
	ID     int
	Name   string
	IconID int
	Kind   string // craft|gathering|battle|company
	Count  int
}

// LeveTurnInItem 表示制作/捕鱼理符需要交纳的道具项。
type LeveTurnInItem struct {
	ItemID   int
	ItemName string
	IconID   int
	Count    int
}

// LeveCombatTarget 表示战斗/军队理符中的目标怪物信息。
type LeveCombatTarget struct {
	BNpcName string
	Level    int
	Count    int
}

// LeveObjectiveItem 表示采集/战斗理符的任务专用道具目标。
type LeveObjectiveItem struct {
	ItemName string
	Count    int
	DropRate int
}

// LeveRewardEntry 表示理符随机奖励组中的单条奖励道具。
type LeveRewardEntry struct {
	ItemID   int
	ItemName string
	IconID   int
	Count    int
	IsHQ     bool
}

// LeveRewardGroup 表示理符的单个概率奖励池。
type LeveRewardGroup struct {
	ProbabilityPercent int
	Items              []LeveRewardEntry
}

// LeveEntry 表示单条理符任务的完整解析数据。
type LeveEntry struct {
	ID                      int
	NameCn                  string
	NameZh                  string
	NameEn                  string
	NameJa                  string
	DescriptionCn           string
	IconCityState           int
	IconIssuer              int
	LeveKind                string // craft|gathering|battle|company
	LeveKindLabel           string
	AssignmentTypeID        int
	AssignmentTypeName      string
	AssignmentTypeIconID    int
	GenreName               string
	TownName                string
	ClientName              string
	ClassJobCategoryName    string
	ClassJobLevel           int
	PlaceNameStart          string
	PlaceNameIssued         string
	PlaceNameStartZone      string
	LevemeteLocation        *MapLocationPoint
	StartLocation           *MapLocationPoint
	TimeLimit               int
	AllowanceCost           int
	CanCancel               bool
	LockedLeve              bool
	ExpReward               int
	ExpFactor               float64
	GilReward               int
	CraftRepeats            int
	TurnInItems             []LeveTurnInItem
	RuleName                string
	GatheringItemNumber     int
	GatheringUseSecondary   bool
	FishingSpotName         string
	SpearfishingPlaceName   string
	GatheringTargetLocation *MapLocationPoint
	Objectives              []string
	CombatTargets           []LeveCombatTarget
	RequiredObjectiveItems  []LeveObjectiveItem
	RewardGroups            []LeveRewardGroup
}

// LeveSearchQuery 理符检索与筛选参数。
type LeveSearchQuery struct {
	Q                string
	Kind             string // all|craft|gathering|battle|company
	AssignmentTypeID int
	MinLevel         int
	MaxLevel         int
	NewOnly          bool
	Page             int
	PageSize         int
}

// LeveSearchResponse 理符分页检索结果。
type LeveSearchResponse struct {
	Items      []LeveEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// CollectableTier 表示单个收藏价值档位及对应奖励。
type CollectableTier struct {
	Label             string // 低档|中档|高档
	MinCollectability int
	RewardItemID      int
	RewardItemName    string
	RewardItemIconID  int
	RewardAmount      int
	ExpRatio          int
	ExpReward         int
	SecondaryItemID   int
	SecondaryItemName string
	SecondaryIconID   int
	SecondaryAmount   int
	GilReward         int
	Satisfaction      int
	Points            int
}

// CollectableTurnInSource 表示物品作为收藏品上交时的交易条目（收藏品商店 / 老主顾 / 重建供货）。
type CollectableTurnInSource struct {
	SourceKind        string // shop|satisfaction|hwd
	SourceLabel       string
	ShopID            int
	ShopName          string
	GroupName         string
	LevelMin          int
	LevelMax          int
	Stars             int
	RequiredQuestID   int
	RequiredQuestName string
	RewardMode        string // scrip|item|supply
	IsBonus           bool
	Tiers             []CollectableTier
	NPCs              []ShopVendorNpc
}

// CollectableRewardSource 表示某道具通过收藏品交易获得的反向来源。
type CollectableRewardSource struct {
	ShopName          string
	TurnInItemID      int
	TurnInItemName    string
	TurnInItemIconID  int
	GroupName         string
	LevelMin          int
	LevelMax          int
	MinCollectability int
	RewardLow         int
	RewardMid         int
	RewardHigh        int
	NPCs              []ShopVendorNpc
}

// ItemQuestSource 表示道具与任务的奖励关联摘要。
type ItemQuestSource struct {
	QuestID    int
	NameCn     string
	GenreName  string
	Level      int
	Count      int
	GroupLabel string
}

// ItemLeveSource 表示道具与理符的关联摘要（交纳委托或奖励掉落）。
type ItemLeveSource struct {
	LeveID             int
	NameCn             string
	AssignmentTypeName string
	Level              int
	Count              int
	ProbabilityPercent int
	IsTurnIn           bool
}

// AchievementEntry 表示单条成就及关联称号/奖励道具解析结果。
type AchievementEntry struct {
	ID               int
	NameCn           string
	NameZh           string
	NameEn           string
	NameJa           string
	DescriptionCn    string
	DescriptionEn    string
	DescriptionJa    string
	Points           int
	IconID           int
	KindID           int
	KindName         string
	CategoryID       int
	CategoryName     string
	TitleID          int
	TitleMasculineCn string
	TitleFeminineCn  string
	TitleNameEn      string
	TitleNameJa      string
	TitleIsPrefix    bool
	RewardItemID     int
	RewardItemNameCn string
	RewardItemIconID int
}

// AchievementSearchQuery 成就与称号检索条件。
type AchievementSearchQuery struct {
	Q          string
	KindID     int
	CategoryID int
	Filter     string // "all" | "with_title" | "with_item"
	NewOnly    bool
	Page       int
	PageSize   int
}

// AchievementSearchResponse 成就检索分页结果。
type AchievementSearchResponse struct {
	Items      []AchievementEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// ItemSummary 道具列表摘要信息。
type ItemSummary struct {
	ID                  int
	NameCn              string
	NameZh              string
	NameEn              string
	NameJa              string
	IconID              int
	ItemLevel           int
	EquipLevel          int
	Rarity              int
	CategoryID          int
	CategoryName        string
	CategoryIconID      int
	PriceMid            int
	CanBeHQ             bool
	IsTradable          bool
	IsMarketable        bool
	IsCraftable         bool
	IsGatherable        bool
	IsPurchasable       bool
	IsGilShop           bool
	IsSpecialShop       bool
	IsRetainerVenture   bool
	IsCollectableTurnIn bool
	IsCollectableReward bool
	HasEquipmentStats   bool
	UsedInRecipesCount  int
}

// ItemSearchQuery 道具多条件筛选与分页参数。
type ItemSearchQuery struct {
	Q            string
	CategoryID   int
	Filter       string // all|craftable|gatherable|purchasable|gil_shop|special_shop|retainer_venture|collectable_turnin|equipment|consumable
	CraftTypeID  *int
	MinIlvl      int
	MaxIlvl      int
	TradableOnly bool
	NewOnly      bool
	Sort         string // id_asc|id_desc|ilvl_desc|ilvl_asc|level_desc
	Page         int
	PageSize     int
}

// ItemSearchResponse 道具检索分页结果。
type ItemSearchResponse struct {
	Items      []ItemSummary
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// EquipmentStatBonus 单条装备副属性加成。
type EquipmentStatBonus struct {
	ParamID int
	Name    string
	ValueNQ int
	ValueHQ int
}

// EquipmentStats 武器/防具/饰品基础性能与副属性。
type EquipmentStats struct {
	WeaponKind                 string // physical|magical|shield|none
	DamagePhys                 int
	DamagePhysHQ               int
	DamageMag                  int
	DamageMagHQ                int
	AutoAttack                 float64
	AutoAttackHQ               float64
	DelaySec                   float64
	BlockRate                  int
	BlockRateHQ                int
	Block                      int
	BlockHQ                    int
	DefensePhys                int
	DefensePhysHQ              int
	DefenseMag                 int
	DefenseMagHQ               int
	MateriaSlotCount           int
	IsAdvancedMeldingPermitted bool
	Bonuses                    []EquipmentStatBonus
}

// EquipmentAttributes 装备附加特性（魔晶石精制、投影、分解、染色、部队徽记、投影台、收藏柜）。
type EquipmentAttributes struct {
	CanExtractMateria        bool
	IsProjectable            bool
	CanDesynth               bool
	DesynthClassJobName      string
	DyeCount                 int
	IsCrestWorthy            bool
	CanStoreInGlamourDresser bool
	CanStoreInArmoire        bool
}

// ConsumableParamBonus 食品或爆发药单条属性加成。
type ConsumableParamBonus struct {
	ParamID    int
	Name       string
	IsRelative bool
	ValueNQ    int
	MaxNQ      int
	ValueHQ    int
	MaxHQ      int
}

// ConsumableEffect 食品与药水使用效果明细。
type ConsumableEffect struct {
	TypeName        string
	DurationSec     int
	CooldownSec     int
	CooldownHQSec   int
	ExpBonusPercent int
	Params          []ConsumableParamBonus
}

// RecipeIngredient 配方原料或水晶项。
type RecipeIngredient struct {
	ItemID       int
	NameCn       string
	NameEn       string
	IconID       int
	Amount       int
	ItemLevel    int
	IsCraftable  bool
	IsGatherable bool
}

// RecipeDetail 单条能工巧匠配方完整参数。
type RecipeDetail struct {
	ID                       int
	CraftTypeID              int
	CraftTypeName            string
	CraftJobName             string
	CraftJobIconID           int
	ResultItemID             int
	ResultAmount             int
	RecipeLevel              int
	Stars                    int
	Difficulty               int
	Quality                  int
	Durability               int
	SuggestedCraftsmanship   int
	RequiredCraftsmanship    int
	RequiredControl          int
	MaterialQualityFactor    int
	SecretRecipeBookName     string
	IsSpecializationRequired bool
	IsExpert                 bool
	CanQuickSynth            bool
	CanHQ                    bool
	Ingredients              []RecipeIngredient
	Crystals                 []RecipeIngredient
}

// RecipeCrystalNode 配方树中的水晶媒介条目。
type RecipeCrystalNode struct {
	ItemID int
	NameCn string
	IconID int
	Amount int
}

// RecipeTreeNode 递归子配方工序树节点。
type RecipeTreeNode struct {
	ItemID         int
	NameCn         string
	IconID         int
	AmountPerCraft int
	YieldPerCraft  int
	CraftJobName   string
	CraftJobIconID int
	RecipeLevel    int
	Stars          int
	IsGatherable   bool
	Children       []RecipeTreeNode
	Crystals       []RecipeCrystalNode
}

// UsedInRecipeItem 作为原料参与制作的下游配方项。
type UsedInRecipeItem struct {
	RecipeID        int
	ResultItemID    int
	ResultNameCn    string
	ResultIconID    int
	ResultItemLevel int
	AmountRequired  int
	CraftJobName    string
	CraftJobIconID  int
	RecipeLevel     int
	Stars           int
}

// GatheringTimeWindow 限时采集点的艾欧泽亚出现窗口。
type GatheringTimeWindow struct {
	StartET          string
	EndET            string
	StartMinuteOfDay int
	DurationMinutes  int
}

// GatheringNodeInfo 采矿工与园艺工采集点明细。
type GatheringNodeInfo struct {
	PointID             int
	BaseID              int
	GatheringTypeID     int
	GatheringTypeName   string
	DisciplineName      string
	DisciplineIconID    int
	GatheringTypeIconID int
	NodeLevel           int
	ItemLevel           int
	Stars               int
	IsHidden            bool
	RegionName          string
	ZoneName            string
	PlaceName           string
	TerritoryID         int
	MapID               int
	MapPath             string
	SizeFactor          int
	CoordX              float64
	CoordY              float64
	NormX               float64
	NormY               float64
	Radius              int
	FolkloreBookName    string
	IsTimed             bool
	IsEphemeral         bool
	TimeWindows         []GatheringTimeWindow
}

// FishingSpotInfo 捕鱼人垂钓钓场明细。
type FishingSpotInfo struct {
	SpotID           int
	Level            int
	CategoryName     string
	RegionName       string
	ZoneName         string
	PlaceName        string
	TerritoryID      int
	MapID            int
	MapPath          string
	SizeFactor       int
	CoordX           float64
	CoordY           float64
	NormX            float64
	NormY            float64
	Radius           int
	FishGuideText    string
	FolkloreBookName string
}

// SpearfishingInfo 捕鱼人刺鱼渔场明细。
type SpearfishingInfo struct {
	NotebookID  int
	Level       int
	ItemLevel   int
	RegionName  string
	ZoneName    string
	PlaceName   string
	TerritoryID int
	MapID       int
	MapPath     string
	SizeFactor  int
	CoordX      float64
	CoordY      float64
	NormX       float64
	NormY       float64
	Radius      int
	Description string
}

// GatheringMethodDetail 采集与捕鱼途径汇总。
type GatheringMethodDetail struct {
	Nodes        []GatheringNodeInfo
	FishingSpots []FishingSpotInfo
	Spearfishing []SpearfishingInfo
}

// ShopCostItem 商店兑换消耗货币或道具。
type ShopCostItem struct {
	ItemID         int
	NameCn         string
	IconID         int
	Amount         int
	Collectability int
}

// ShopVendorNpc 售卖 NPC 及其地图坐标。
type ShopVendorNpc struct {
	NpcID       int
	NpcName     string
	NpcTitle    string
	RegionName  string
	ZoneName    string
	PlaceName   string
	TerritoryID int
	MapID       int
	MapPath     string
	SizeFactor  int
	CoordX      float64
	CoordY      float64
	NormX       float64
	NormY       float64
}

// ShopPurchaseSource NPC 商店购买或特殊兑换途径。
type ShopPurchaseSource struct {
	ShopID        int
	ShopType      string // gil|special|gc|fcc
	ShopTypeLabel string
	ShopName      string
	ReceiveAmount int
	ReceiveHQ     bool
	Costs         []ShopCostItem
	NPCs          []ShopVendorNpc
}

// RetainerVentureTier 雇员探险筹集委托单档位门槛与产出数量。
type RetainerVentureTier struct {
	StatType     string // ilvl|gathering|perception
	RequiredStat int
	Quantity     int
}

// RetainerVentureSource 雇员探险筹集委托详情。
type RetainerVentureSource struct {
	TaskID               int
	TaskName             string
	VentureType          string // hunt|mining|botany|fishing
	VentureTypeLabel     string
	ClassJobCategoryID   int
	ClassJobCategoryName string
	RetainerLevel        int
	VentureCost          int
	DurationMinutes      int
	Experience           int
	RequiresLogUnlock    bool
	Tiers                []RetainerVentureTier
}

// ItemDetail 单个道具的完整解析详情。
type ItemDetail struct {
	ItemSummary
	DescriptionCn                string
	DescriptionEn                string
	DescriptionJa                string
	StackSize                    int
	IsUnique                     bool
	IsIndisposable               bool
	IsCollectable                bool
	DyeCount                     int
	CanDesynth                   bool
	CanAetherialReduce           bool
	IsGlamourous                 bool
	PriceLow                     int
	IsSellable                   bool
	IsEquipment                  bool
	ClassJobCategoryName         string
	EquipSlotName                string
	RepairClassJobName           string
	RepairItemName               string
	EquipmentStats               *EquipmentStats
	EquipmentAttributes          *EquipmentAttributes
	ConsumableEffect             *ConsumableEffect
	Recipes                      []RecipeDetail
	RecipeTrees                  []RecipeTreeNode
	UsedInRecipes                []UsedInRecipeItem
	Gathering                    GatheringMethodDetail
	Shops                        []ShopPurchaseSource
	RetainerVentures             []RetainerVentureSource
	CollectableTurnIns           []CollectableTurnInSource
	CollectableRewards           []CollectableRewardSource
	RewardedFromQuests           []ItemQuestSource
	TurnInForLeves               []ItemLeveSource
	RewardedFromLeves            []ItemLeveSource
	RewardedFromAchievements     []AchievementEntry
	UnlocksMountID               int
	UnlocksMountName             string
	UnlocksMountIconID           int
	UnlocksCompanionID           int
	UnlocksCompanionName         string
	UnlocksCompanionIconID       int
	UnlocksTripleTriadCardID     int
	UnlocksTripleTriadCardName   string
	UnlocksTripleTriadCardIconID int
	UnlocksOrchestrionID         int
	UnlocksOrchestrionName       string
	ModelSpec                    *ModelPreviewSpec
}

// GlobalSearchHitKind 标识全局搜索精准命中的所属模块。
type GlobalSearchHitKind string

const (
	GlobalHitItem            GlobalSearchHitKind = "item"
	GlobalHitQuest           GlobalSearchHitKind = "quest"
	GlobalHitLeve            GlobalSearchHitKind = "leve"
	GlobalHitAchievement     GlobalSearchHitKind = "achievement"
	GlobalHitDuty            GlobalSearchHitKind = "duty"
	GlobalHitMount           GlobalSearchHitKind = "mount"
	GlobalHitCompanion       GlobalSearchHitKind = "companion"
	GlobalHitTripleTriadCard GlobalSearchHitKind = "tripletriad"
	GlobalHitAction          GlobalSearchHitKind = "action"
	GlobalHitMusic           GlobalSearchHitKind = "music"
)

// GlobalSearchHit 表示一条全局名称精准匹配结果。
type GlobalSearchHit struct {
	Kind         GlobalSearchHitKind
	ID           int
	MusicKind    string
	Title        string
	MatchedAlias string
	Category     string
	ItemLevel    int
	Level        int
	Points       int
	IconID       int
	RewardItemID int
	matchRank    int
	sortLevel    int
}

// GlobalSearchResult 汇总各模块的精准匹配命中结果。
type GlobalSearchResult struct {
	Query        string
	Hits         []GlobalSearchHit
	TotalMatched int
}

// MusicKind 区分「音乐」页面中的原生游戏 BGM 表条目与管弦乐琴乐谱条目。
const (
	MusicKindBGM         = "bgm"
	MusicKindOrchestrion = "orchestrion"
)

// MusicCategoryInfo 表示管弦乐琴分类统计信息。
type MusicCategoryInfo struct {
	ID     int
	Name   string
	IconID int
	Order  int
	Count  int
}

// MusicExpansionInfo 表示音乐条目按资料片（ffxiv / ex1..exN）归集的统计信息。
type MusicExpansionInfo struct {
	ID    int
	Name  string
	Count int
}

// MusicUsage 描述单首 BGM 在游戏内被区域、副本、坐骑或事件引用的场景来源。
type MusicUsage struct {
	Kind     string // territory|duty|mount|fate|gfate|wedding|leve|switch
	Role     string // 白天|夜晚|战斗|破晓|黄昏|通关 等
	Label    string
	SubLabel string
	IconID   int
	RefID    int
}

// MusicEntry 表示单条游戏 BGM 或管弦乐琴音乐的完整解析记录。
type MusicEntry struct {
	Key                     string // "<kind>:<id>"
	Kind                    string // bgm|orchestrion
	ID                      int
	Title                   string // 显示主名：管弦乐琴为曲名，BGM 为婚礼曲名或文件名干
	NameCn                  string
	NameZh                  string
	NameEn                  string
	NameJa                  string
	Description             string
	DescriptionEn           string
	DescriptionJa           string
	File                    string // 虚拟路径，如 music/ffxiv/BGM_System_Title.scd
	FileStem                string // 无路径与扩展名，如 BGM_System_Title
	ExpansionID             int
	ExpansionName           string
	CategoryID              int
	CategoryName            string
	CategoryIconID          int
	Order                   int
	ItemID                  int
	ItemName                string
	ItemIconID              int
	Priority                int
	SpecialMode             int
	DisableRestartResetTime float64
	DisableRestartTimeOut   bool
	DisableRestart          bool
	PassEnd                 bool
	FileExists              bool
	IsPlaceholder           bool
	FileSize                uint32
	ContentMD5              string
	UsageSummary            string
	Usages                  []MusicUsage
}

// MusicQuestRef 描述单个任务对音乐条目的引用关联与触发出处。
type MusicQuestRef struct {
	QuestID       int
	NameCn        string
	NameZh        string
	NameEn        string
	NameJa        string
	Level         int
	TypeIconID    int
	SectionName   string
	GenreName     string
	ExpansionName string
	IsMSQ         bool
	IsFeature     bool
	IsRepeatable  bool
	CutsceneNames []string
	ViaScript     bool
	orderIndex    int
}

// BGMDigest 保存单个 BGM 资源文件的只读体积与 MD5 指纹，用于版本快照对比。
type BGMDigest struct {
	ID         int
	File       string
	FileExists bool
	FileSize   uint32
	ContentMD5 string
}

// MusicAudioDetail 保存按需从 SqPack 解压解析后的单首音频流与容器参数。
type MusicAudioDetail struct {
	File            string
	FileSize        int
	SCDVersion      uint32
	Format          sqpack.ScdAudioFormat
	FormatName      string
	Playable        bool
	Channels        int
	SampleRate      int
	DurationSec     float64
	OggVersion      uint8
	HasLoop         bool
	LoopStartSample int64
	LoopEndSample   int64
	VorbisTitle     string
	OggData         []byte
	RawSCD          []byte
}

// MusicSearchQuery 定义「音乐」列表检索与筛选参数。
type MusicSearchQuery struct {
	Q             string
	Kind          string // all|bgm|orchestrion
	ExpansionID   int    // -1 表示全部资料片
	CategoryID    int    // 0 表示全部分类
	WithUsageOnly bool
	NewOnly       bool
	Page          int
	PageSize      int
}

// MusicSearchResponse 表示「音乐」分页检索结果。
type MusicSearchResponse struct {
	Items      []MusicEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// IconReaderSource 标识图标资源所属的客户端读取源。
type IconReaderSource uint8

const (
	IconSourceNone IconReaderSource = iota
	IconSourcePrimary
	IconSourceCN
	IconSourceGlobal
)

// IconVariantInfo 描述单个图标在某一子目录变体（默认 / hq / chs / en / ja / de / fr 等）下的可用文件。
type IconVariantInfo struct {
	Variant   string
	HasStd    bool
	HasHR1    bool
	StdSource IconReaderSource
	HR1Source IconReaderSource
}

// IconEntry 表示单个在客户端内实际存在有效资源的图标条目。
type IconEntry struct {
	ID             int
	GroupID        int
	Code           string // 6 位补零编号，如 "037618"
	DefaultVariant string // 缩略图优先展示的变体目录
	DefaultHR1     bool   // 仅存在高清 _hr1 时为 true
	HasHQ          bool
	HasHR1         bool
	HasLocalized   bool
	Variants       []IconVariantInfo
}

// IconGroupInfo 表示每 1000 个图标编号划分的非空分组摘要（如 037000）。
type IconGroupInfo struct {
	GroupID        int
	Code           string
	RangeLabel     string
	Count          int
	HQCount        int
	HR1Count       int
	LocalizedCount int
}

// IconUsageRef 描述引用某图标 ID 的游戏数据条目（物品、任务、成就、理符）。
type IconUsageRef struct {
	Kind string // item|quest|achievement|leve
	ID   int
	Name string
}

// IconSearchQuery 定义「图标」工作台的检索与筛选条件。
type IconSearchQuery struct {
	Q             string
	GroupID       int    // < 0 表示跨全部分组检索，>= 0 表示限定分组
	VariantFilter string // all|hr1|hq|localized
	NewOnly       bool
}

// IconSearchResponse 表示「图标」工作台的筛选结果。
type IconSearchResponse struct {
	Items []IconEntry
	Total int
}

// DutyTypeInfo 表示副本内容分类（ContentType）统计信息。
type DutyTypeInfo struct {
	ID     int
	Name   string
	IconID int
	Count  int
}

// DutyExpansionInfo 表示副本按资料片（ExVersion）归集的统计信息。
type DutyExpansionInfo struct {
	ID    int
	Name  string
	Count int
}

// DutyCurrencyReward 表示副本通关或初见奖励的神典石等货币项。
type DutyCurrencyReward struct {
	ItemID   int
	ItemName string
	IconID   int
	Amount   int
	IsBonus  bool
}

// DutyBGMRef 表示副本关联的背景音乐或通关音乐引用。
type DutyBGMRef struct {
	BGMID    int
	Title    string
	SubTitle string
	File     string
	Role     string
}

// DutyLinkRef 表示关联任务或前置副本的可跳转引用。
type DutyLinkRef struct {
	ID     int
	Name   string
	IconID int
}

// DutyEntry 表示单个副本（ContentFinderCondition）的完整解析数据。
type DutyEntry struct {
	ID                     int
	ShortCode              string
	NameCn                 string
	NameZh                 string
	NameEn                 string
	NameJa                 string
	NameShort              string
	Description            string
	IconID                 int
	ImageID                int
	ContentTypeID          int
	ContentTypeName        string
	ContentTypeIconID      int
	UICategoryID           int
	UICategoryName         string
	ContentLinkType        int
	ContentID              int
	ExpansionID            int
	ExpansionName          string
	SortKey                int
	TerritoryID            int
	PlaceName              string
	RegionName             string
	ZoneName               string
	MapLocation            *MapLocationPoint
	ClassJobLevelRequired  int
	ClassJobLevelSync      int
	ItemLevelRequired      int
	ItemLevelSync          int
	FixedItemLevelSync     bool
	AcceptClassJobCategory string
	PartyCount             int
	MembersPerParty        int
	TotalPlayers           int
	FreePartyZone          bool // 是否为自由编组公共副本区（如优雷卡、博兹雅、新月岛、金碟巨豆中心等，单人可占独立小队槽位）
	TanksPerParty          int
	HealersPerParty        int
	MeleesPerParty         int
	RangedPerParty         int
	SeparatedDpsRoles      bool
	RoleIndependent        bool
	AllowAllianceReg       bool
	AllowLimitedJobs       bool
	TimeLimitMin           int
	IsInDutyFinder         bool
	HighEndDuty            bool
	IsPvP                  bool
	AllowUndersized        bool
	AllowMinimumIL         bool
	AllowExplorerMode      bool
	AllowReplacement       bool
	AllowPhoenixDown       bool
	DutyRecorderAllowed    bool
	HasDutySupport         bool
	WeekRestriction        int
	EchoStart              int
	EchoDeath              int
	Roulettes              []string
	ClearExp               int
	BossExpTotal           int
	FinalBossExp           int
	ClearGil               int
	NewPlayerBonusExp      int
	NewPlayerBonusGil      int
	TomestoneRewards       []DutyCurrencyReward
	BonusTomestoneRewards  []DutyCurrencyReward
	UnlockQuests           []DutyLinkRef
	RelatedQuests          []DutyLinkRef
	PrerequisiteDuties     []DutyLinkRef
	BGMs                   []DutyBGMRef
}

// DutySearchQuery 副本检索与筛选参数。
type DutySearchQuery struct {
	Q             string
	Filter        string // all|dungeon|trial|raid|highend|duty_support|pvp
	ContentTypeID int    // <= 0 表示全部分类
	ExpansionID   int    // < 0 表示全部资料片
	MinLevel      int
	MaxLevel      int
	NewOnly       bool
	Page          int
	PageSize      int
}

// DutySearchResponse 副本分页检索结果。
type DutySearchResponse struct {
	Items      []DutyEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// MountActionInfo 表示坐骑可使用的专属技能动作。
type MountActionInfo struct {
	ID     int
	Name   string
	IconID int
}

// MountEntry 表示单个坐骑（Mount）的完整解析数据。
type MountEntry struct {
	ID                  int
	NameCn              string
	NameZh              string
	NameEn              string
	NameJa              string
	Description         string
	DescriptionEnhanced string
	Tooltip             string
	IconID              int
	PortraitIconID      int
	Order               int
	UIPriority          int
	Seats               int
	ExtraSeats          int
	IsAirborne          bool
	IsEmote             bool
	IsImmobile          bool
	HideHeadgear        bool
	RideBGMID           int
	RideBGM             *DutyBGMRef
	Actions             []MountActionInfo
	ItemID              int
	ItemName            string
	ItemIconID          int
	ModelCharaID        int
	EquipHead           int
	EquipBody           int
	EquipLeg            int
	EquipFoot           int
}

// MountSearchQuery 坐骑检索与筛选参数。
type MountSearchQuery struct {
	Q        string
	Filter   string // all|multi_seat|airborne|with_action|with_bgm|with_item
	NewOnly  bool
	Page     int
	PageSize int
}

// MountSearchResponse 坐骑分页检索结果。
type MountSearchResponse struct {
	Items      []MountEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// CompanionRaceInfo 表示宠物种族（动物/魔物/玩偶/机件）统计信息。
type CompanionRaceInfo struct {
	ID    int
	Name  string
	Count int
}

// CompanionBehaviorInfo 表示宠物行为模式（跟从/自主/静止）统计信息。
type CompanionBehaviorInfo struct {
	ID    int
	Name  string
	Count int
}

// CompanionEntry 表示单个宠物（Companion）的完整解析数据。
type CompanionEntry struct {
	ID                       int
	NameCn                   string
	NameZh                   string
	NameEn                   string
	NameJa                   string
	Description              string
	DescriptionEnhanced      string
	Tooltip                  string
	IconID                   int
	PortraitIconID           int
	Order                    int
	BehaviorID               int
	BehaviorName             string
	RaceID                   int
	RaceName                 string
	Cost                     int
	HP                       int
	Attack                   int
	Defense                  int
	Speed                    int
	SkillCost                int
	SkillAngle               int
	SkillTypeID              int
	SkillTypeName            string
	SpecialActionName        string
	SpecialActionDescription string
	HasAreaAttack            bool
	StrengthGate             bool
	StrengthEye              bool
	StrengthShield           bool
	StrengthArcana           bool
	Battle                   bool
	ItemID                   int
	ItemName                 string
	ItemIconID               int
	ModelCharaID             int
	Scale                    float32
}

// CompanionSearchQuery 宠物检索与筛选参数。
type CompanionSearchQuery struct {
	Q          string
	RaceID     int
	BehaviorID int
	Filter     string // all|aoe|gate|eye|shield|arcana
	NewOnly    bool
	Page       int
	PageSize   int
}

// CompanionSearchResponse 宠物分页检索结果。
type CompanionSearchResponse struct {
	Items      []CompanionEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// TripleTriadCardTypeInfo 表示九宫幻卡类型（蛮神/拂晓/兽人/帝国）统计信息。
type TripleTriadCardTypeInfo struct {
	ID    int
	Name  string
	Count int
}

// TripleTriadOpponent 表示可通过九宫幻卡对局掉落某幻卡的 NPC 对手信息。
type TripleTriadOpponent struct {
	NpcID             int
	NpcName           string
	NpcTitle          string
	Fee               int
	StartTime         int
	EndTime           int
	Rules             []string
	UsesRegionalRules bool
	Location          *MapLocationPoint
	PreviousQuestID   int
	PreviousQuestName string
}

// TripleTriadCardEntry 表示单张九宫幻卡（TripleTriadCard）的完整解析数据。
type TripleTriadCardEntry struct {
	ID                    int
	NameCn                string
	NameZh                string
	NameEn                string
	NameJa                string
	Description           string
	IconID                int
	PortraitIconID        int
	Order                 int
	SortKey               int
	UIPriority            int
	CardNumberLabel       string
	Top                   int
	Right                 int
	Bottom                int
	Left                  int
	Rarity                int
	CardTypeID            int
	CardTypeName          string
	SaleValue             int
	ItemID                int
	ItemName              string
	ItemIconID            int
	AcquisitionTypeID     int
	AcquisitionLabel      string
	AcquisitionIconID     int
	AcquisitionTargetKind string // duty|fate|npc|item|achievement|""
	AcquisitionTargetID   int
	AcquisitionTargetName string
	AcquisitionLocation   *MapLocationPoint
	UnlockQuestID         int
	UnlockQuestName       string
	UnlockQuestIconID     int
	Opponents             []TripleTriadOpponent
}

// TripleTriadCardSearchQuery 九宫幻卡检索与筛选参数。
type TripleTriadCardSearchQuery struct {
	Q          string
	Rarity     int    // 0 表示全部星级，1..5 指定星级
	CardTypeID int    // -1 表示全部类型，0 表示无类型，>0 指定类型
	Filter     string // all|ex|with_opponent|with_duty|sellable
	NewOnly    bool
	Page       int
	PageSize   int
}

// TripleTriadCardSearchResponse 九宫幻卡分页检索结果。
type TripleTriadCardSearchResponse struct {
	Items      []TripleTriadCardEntry
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// JobRoleGroup 表示职业的职能大类分组标识。
const (
	JobRoleTank     = "tank"
	JobRoleHealer   = "healer"
	JobRoleMelee    = "melee"
	JobRoleRanged   = "ranged"
	JobRoleCaster   = "caster"
	JobRoleLimited  = "limited"
	JobRoleCrafter  = "crafter"
	JobRoleGatherer = "gatherer"
)

// JobSkillGroup 表示「技能」页面中单个可玩职业/特职的元数据与统计摘要。
type JobSkillGroup struct {
	ID              int
	NameCn          string
	NameZh          string
	NameEn          string
	NameJa          string
	Abbreviation    string
	IconID          int
	ParentID        int
	ParentNameCn    string
	RoleGroup       string // tank|healer|melee|ranged|caster|limited|crafter|gatherer
	UIPriority      int
	IsLimited       bool
	HasPvP          bool
	PvPHastePercent int // 对战区域内 PvP 专用战技和魔法加速百分比（如 4 表示 4%）
	PvEBaseCount    int
	PvEJobCount     int
	PvERoleCount    int
	PvETraitCount   int
	PvPCount        int
}

// ActionLinkRef 表示与当前技能关联的可跳转技能引用（如衍生出的后续技能）。
type ActionLinkRef struct {
	ID   int
	Name string
}

// JobActionEntry 表示单个玩家可用技能（涵盖战斗 PvE/PvP 技能、职能技能、采集技能与制作技能）的完整解析数据。
type JobActionEntry struct {
	ID                 int
	Source             string // "action" | "craft"
	NameCn             string
	NameZh             string
	NameEn             string
	NameJa             string
	IconID             int
	Description        string // 按默认归属职业与满级 100 求值后的技能说明
	RawDescription     string // 原始技能说明（供查看职能技能时按当前职业动态求值）
	ClassJobID         int    // 归属职业/基职 ID；职能技能为 -1；PvP 共通技能为 0
	ClassJobName       string
	ClassJobCategory   string
	CategoryID         int
	CategoryName       string
	Level              int
	IsPvP              bool
	IsRoleAction       bool
	IsPlayerAction     bool
	IsDerived          bool // 是否为不可直接拖至热键栏的替换/触发衍生技
	IsSpecialist       bool // 能工巧匠专家技能
	CastTime100ms      int  // 咏唱时间（0.1 秒为单位，0 表示即时）
	RecastTime100ms    int  // 复唱时间 / CD（0.1 秒为单位）
	MaxCharges         int  // 最大积蓄次数（>1 时展示）
	Range              int  // 原始距离字段（-1 表示按职业默认射程）
	EffectiveRange     int  // 换算后的有效距离（米，0 表示自身/无距离）
	EffectRange        int  // 作用范围半径或长度（米）
	CastType           int  // 1单体 2圆形 3扇形 4直线 5自身圆形 7地面区域 8/15突进 10环形 11十字
	XAxisModifier      int  // 直线/矩形范围宽度（米）
	PrimaryCostType    int
	PrimaryCostValue   int
	CostLabel          string // 格式化后的 MP / CP / GP / HP% 消耗文案
	CooldownGroup      int
	ActionComboID      int
	ActionComboName    string
	PreviousActionID   int
	PreviousActionName string
	DerivedActions     []ActionLinkRef // 由本技能触发/替换衍生出的技能列表
	UpgradesFromID     int
	UpgradesFromName   string
	UpgradesToID       int
	UpgradesToName     string
	UnlockQuestID      int
	UnlockQuestName    string
	AozNumber          int    // 青魔法师图鉴编号
	AozRank            int    // 青魔法师星级（1..5）
	AozLore            string // 青魔法师图鉴风味说明
	PrimaryJobID       int    // 用于全局搜索跳转的默认打开职业 ID
	ApplicableJobs     []int  // 展示该技能的所有职业 ID 列表
}

// JobTraitEntry 表示单个职业特性（Trait）的解析数据。
type JobTraitEntry struct {
	ID               int
	NameCn           string
	NameZh           string
	NameEn           string
	NameJa           string
	IconID           int
	Description      string
	Level            int
	ClassJobID       int
	ClassJobName     string
	ClassJobCategory string
	UnlockQuestID    int
	UnlockQuestName  string
}

// JobSkillRoster 保存单个可玩职业完整的 PvE 与 PvP 技能分组清单。
type JobSkillRoster struct {
	Job                  JobSkillGroup
	PvEBaseActions       []int           // 职业技能（基职技能，如弓箭手）
	PvEJobActions        []int           // 特职技能（如吟游诗人；无基职的职业全部在此）
	PvERoleActions       []int           // PvE 职能技能
	PvETraits            []JobTraitEntry // 职业特性
	PvPGeneralActions    []int           // PvP 一般技能
	PvPLimitBreakActions []int           // PvP 极限技及相关衍生技能
	PvPCommonActions     []int           // PvP 共通技能（军用圣灵药/自愈/净化/防御/冲刺）
	PvPRoleActions       []int           // PvP 职能技能
}

// ActionSearchQuery 跨职业技能检索条件。
type ActionSearchQuery struct {
	Q       string
	JobID   int    // <= 0 表示全部职业
	Mode    string // all|pve|pvp
	NewOnly bool
}

// ActionSearchResponse 跨职业技能检索结果。
type ActionSearchResponse struct {
	Items []JobActionEntry
	Total int
}
