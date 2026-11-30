package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
)

const maxToolOutputRunes = 16000

// ToolRegistry 管理智能助手可用的全部只读游戏数据查询工具。
type ToolRegistry struct {
	svc *gamedata.Service
}

// NewToolRegistry 基于已加载的只读游戏数据服务创建工具注册表。
func NewToolRegistry(svc *gamedata.Service) *ToolRegistry {
	return &ToolRegistry{svc: svc}
}

// Definitions 返回提交给大模型的全部 OpenAI Function Calling 工具定义。
func (r *ToolRegistry) Definitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "get_data_overview",
				Description: "获取当前已加载 FF14 客户端版本、各模块数据总量及核心枚举字典（物品分类列表、BaseParam 基础属性名与 ID、职业列表、副本类型、资料片与成就分类）。在不确定分类名或职业名时可先调用此工具。",
				Parameters: map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_items",
				Description: "高级检索物品、武器装备、食品（餐食）与药水。支持按品级区间（min_ilvl/max_ilvl）、类型（food/medicine/consumable/equipment/craftable/gatherable/gil_shop/special_shop/retainer_venture/collectable_turnin）、分类、可交易性以及【属性词条 stat_keyword（同时支持食品加成与装备副属性，如“暴击”“信念”“直击”“耐力”“咏速”“加工精度”）】筛选，并直接返回食物药效/装备数值。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"q":            map[string]any{"type": "string", "description": "物品名称关键词（中/日/英）或精确 ID，可留空"},
						"filter":       map[string]any{"type": "string", "enum": []string{"all", "food", "medicine", "consumable", "equipment", "craftable", "gatherable", "gil_shop", "special_shop", "retainer_venture", "collectable_turnin"}, "description": "物品用途过滤；查食物请用 food，查爆发药请用 medicine"},
						"category":     map[string]any{"type": "string", "description": "可选：物品分类名关键词或分类 ID"},
						"min_ilvl":     map[string]any{"type": "integer", "description": "最低品级（包含）"},
						"max_ilvl":     map[string]any{"type": "integer", "description": "最高品级（包含）"},
						"min_equip_lv": map[string]any{"type": "integer", "description": "最低装备等级"},
						"max_equip_lv": map[string]any{"type": "integer", "description": "最高装备等级"},
						"stat_keyword": map[string]any{"type": "string", "description": "按属性加成筛选（食物/药水/装备均有效），如：暴击、信念、直击、咏唱速度、技能速度、耐力、坚韧、信仰、加工精度、获得力"},
						"tradable":     map[string]any{"type": "boolean", "description": "可选：仅可交易(true)或不可交易(false)"},
						"sort":         map[string]any{"type": "string", "enum": []string{"ilvl_desc", "ilvl_asc", "level_desc", "id_asc", "id_desc"}, "description": "排序方式，默认 ilvl_desc"},
						"limit":        map[string]any{"type": "integer", "description": "每页返回条数，默认 30，最大 100"},
						"offset":       map[string]any{"type": "integer", "description": "分页偏移量"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "get_item_detail",
				Description: "按物品 ID 获取完整详情：三语名称、描述、装备/食品完整数值、制作配方与原料、采集/钓鱼/刺鱼点及限时窗口、商店价格与 NPC、雇员探险、收藏品交易、任务/理符/成就奖励来源以及解锁坐骑/宠物/幻卡/乐谱。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"item_id": map[string]any{"type": "integer", "description": "物品 ID"},
					},
					"required": []string{"item_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_actions",
				Description: "检索全职业 PvE / PvP 技能与职业特性。支持按模式（pve/pvp/all）、职业（中文名/日文名/英文名/缩写如 NIN/DRK/SCH 或 ID）、名称关键词以及【技能说明效果关键词 desc_keyword（如“受伤加重”“眩晕”“净化”“护盾”“无敌”“击退”）】精准筛选，并返回完整技能说明与冷却/距离数值。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"q":              map[string]any{"type": "string", "description": "技能名或描述关键词（中/日/英）或精确 ID"},
						"desc_keyword":   map[string]any{"type": "string", "description": "强制要求技能效果说明中包含的关键词（如“受伤加重”、“防御”、“眩晕”）"},
						"mode":           map[string]any{"type": "string", "enum": []string{"all", "pve", "pvp"}, "description": "筛选 PvE 或 PvP 技能，默认 all"},
						"job":            map[string]any{"type": "string", "description": "可选：职业名称、缩写或 ID（如 忍者 / NIN / 骑士 / 学者）"},
						"include_traits": map[string]any{"type": "boolean", "description": "是否包含 PvE 职业特性，默认 false"},
						"limit":          map[string]any{"type": "integer", "description": "返回条数上限，默认 40，最大 120"},
						"offset":         map[string]any{"type": "integer", "description": "分页偏移量"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_achievements",
				Description: "检索成就与称号，支持同时匹配成就名称、成就描述、称号名称与 ID，并可按是否附带称号或奖励道具筛选。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"q":           map[string]any{"type": "string", "description": "关键词（匹配成就名、成就描述、称号或 ID）"},
						"filter":      map[string]any{"type": "string", "enum": []string{"all", "with_title", "with_item"}, "description": "奖励过滤"},
						"kind_id":     map[string]any{"type": "integer", "description": "可选：成就大类 ID"},
						"category_id": map[string]any{"type": "integer", "description": "可选：成就二级分类 ID"},
						"page":        map[string]any{"type": "integer", "description": "页码（从 1 开始）"},
						"page_size":   map[string]any{"type": "integer", "description": "每页数量，默认 30，最大 80"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_quests",
				Description: "检索任务列表或查询单个任务详情。传入 quest_id 可直接获取任务前置条件、NPC 坐标、奖励与解锁内容；设置 include_text=true 可进一步读取任务概要与剧情对话文本。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"q":            map[string]any{"type": "string", "description": "任务名、区域、NPC 关键词或 ID"},
						"quest_id":     map[string]any{"type": "integer", "description": "可选：直接查询指定任务 ID 详情"},
						"include_text": map[string]any{"type": "boolean", "description": "仅在指定 quest_id 时生效，是否读取任务概要与对话文本"},
						"filter":       map[string]any{"type": "string", "enum": []string{"all", "msq", "feature", "repeatable", "with_item", "with_cutscene"}},
						"min_level":    map[string]any{"type": "integer"},
						"max_level":    map[string]any{"type": "integer"},
						"page":         map[string]any{"type": "integer"},
						"page_size":    map[string]any{"type": "integer"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_duties",
				Description: "检索副本（迷宫/讨伐/大型任务/高难/PvP等），返回开放等级、装等要求、编队人数、限时、神典石与经验报酬、开放任务、前置副本及关联 BGM。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"q":         map[string]any{"type": "string", "description": "副本名称关键词（中/日/英）或 ID"},
						"filter":    map[string]any{"type": "string", "enum": []string{"all", "dungeon", "trial", "raid", "highend", "duty_support", "pvp"}},
						"min_level": map[string]any{"type": "integer"},
						"max_level": map[string]any{"type": "integer"},
						"page":      map[string]any{"type": "integer"},
						"page_size": map[string]any{"type": "integer"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_collectibles",
				Description: "检索坐骑（mount）、宠物（companion）、九宫幻卡（tripletriad）、理符（leve）或音乐/管弦乐琴（music）。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"kind":      map[string]any{"type": "string", "enum": []string{"mount", "companion", "tripletriad", "leve", "music"}, "description": "要查询的数据类型"},
						"q":         map[string]any{"type": "string", "description": "名称关键词（中/日/英）或 ID"},
						"filter":    map[string]any{"type": "string", "description": "可选过滤值（如 leve 的 craft/gathering/battle/company，music 的 bgm/orchestrion）"},
						"page":      map[string]any{"type": "integer"},
						"page_size": map[string]any{"type": "integer"},
					},
					"required": []string{"kind"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "search_full_text",
				Description: "在客户端全部 7,900+ 张 EXD 数据表中进行全文检索（与「文本检索」工具同源），支持用英文双引号包裹进行连贯精确匹配（如 `\"斗兽奇弈\"`）或普通模糊匹配，可按范围或指定表名过滤，返回多语言对照、表名、行号与列名。非常适合追查特殊玩法、NPC 对话、系统提示或定位未知内容所在的数据表。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"q":         map[string]any{"type": "string", "description": "检索关键词（强烈建议精确词用英文双引号包裹，例如 \"斗兽奇弈\"）"},
						"scope":     map[string]any{"type": "string", "enum": []string{"all", "core", "story", "ui", "other"}, "description": "数据表范围，默认 all"},
						"sheet":     map[string]any{"type": "string", "description": "可选：限定单张数据表名（如 Achievement、Status、XBMContent）"},
						"page":      map[string]any{"type": "integer", "description": "页码（从 1 开始）"},
						"page_size": map[string]any{"type": "integer", "description": "每页条数，默认 25，最大 50"},
					},
					"required": []string{"q"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "list_exd_sheets",
				Description: "列出本地 FF14 客户端与 EXDSchema 中所有可用的原始 EXD 数据表名（7,900+ 张），支持按关键词模糊筛选（如搜 XBM、Status、Achievement、Fate、GoldSaucer 等），用于发现任意玩法对应的底层原始数据表。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"keyword": map[string]any{"type": "string", "description": "表名包含关键词（忽略大小写）"},
						"limit":   map[string]any{"type": "integer", "description": "最大返回数量，默认 60，最大 200"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDefinition{
				Name:        "query_exd_sheet",
				Description: "严格只读查询任意一张 EXD 原始数据表（支持普通表与子行表），自动按 EXDSchema 对齐全部列名，返回表结构列名及筛选后的行数据。适合查阅跨表外键关联（如 Achievement.Data 与 XBMContent / ContentFinderCondition / Status 等底层数值关系）。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"sheet":        map[string]any{"type": "string", "description": "EXD 表名（忽略大小写，如 Achievement、Status、XBMContentBattle）"},
						"lang":         map[string]any{"type": "string", "enum": []string{"chs", "ja", "en"}, "description": "可选：读取语言，默认跟随当前应用主语言"},
						"row_ids":      map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "可选：按精确行 ID 列表读取"},
						"filter_field": map[string]any{"type": "string", "description": "可选：按指定列名筛选"},
						"filter_value": map[string]any{"type": "string", "description": "可选：与 filter_field 配合使用的筛选值（不区分大小写包含匹配）"},
						"keyword":      map[string]any{"type": "string", "description": "可选：全行任意列包含关键词筛选"},
						"columns":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "可选：仅返回指定列名以精简输出"},
						"limit":        map[string]any{"type": "integer", "description": "返回行数上限，默认 25，最大 80"},
						"offset":       map[string]any{"type": "integer", "description": "分页偏移量"},
					},
					"required": []string{"sheet"},
				},
			},
		},
	}
}

// Execute 执行单个工具调用并返回精简的 JSON 字符串与供界面展示的简短摘要。
func (r *ToolRegistry) Execute(ctx context.Context, name, rawArgs string) (resultJSON string, summary string, err error) {
	if r == nil || r.svc == nil {
		return `{"error":"游戏数据服务尚未就绪"}`, "数据未就绪", fmt.Errorf("游戏数据服务尚未就绪")
	}

	var payload any
	switch name {
	case "get_data_overview":
		payload, summary, err = r.execOverview()
	case "search_items":
		payload, summary, err = r.execSearchItems(rawArgs)
	case "get_item_detail":
		payload, summary, err = r.execGetItemDetail(rawArgs)
	case "search_actions":
		payload, summary, err = r.execSearchActions(rawArgs)
	case "search_achievements":
		payload, summary, err = r.execSearchAchievements(rawArgs)
	case "search_quests":
		payload, summary, err = r.execSearchQuests(rawArgs)
	case "search_duties":
		payload, summary, err = r.execSearchDuties(rawArgs)
	case "search_collectibles":
		payload, summary, err = r.execSearchCollectibles(rawArgs)
	case "search_full_text":
		payload, summary, err = r.execSearchFullText(ctx, rawArgs)
	case "list_exd_sheets":
		payload, summary, err = r.execListEXDSheets(rawArgs)
	case "query_exd_sheet":
		payload, summary, err = r.execQueryEXDSheet(rawArgs)
	default:
		err = fmt.Errorf("未知工具: %s", name)
	}

	if err != nil {
		errObj, _ := json.Marshal(map[string]string{"error": err.Error()})
		return string(errObj), "失败: " + err.Error(), err
	}

	b, mErr := json.Marshal(payload)
	if mErr != nil {
		return `{"error":"序列化工具输出失败"}`, "序列化失败", mErr
	}
	out := string(b)
	if utf8.RuneCountInString(out) > maxToolOutputRunes {
		rs := []rune(out)
		out = string(rs[:maxToolOutputRunes]) + `... [output truncated, please narrow query or use columns/limit]`
	}
	return out, summary, nil
}

func (r *ToolRegistry) execOverview() (any, string, error) {
	st := r.svc.GetSystemStatus()

	type idName struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	params := r.svc.GetBaseParams()

	var jobs []map[string]any
	for _, g := range r.svc.GetJobSkillGroups() {
		jobs = append(jobs, map[string]any{
			"id":      g.ID,
			"name":    g.NameCn,
			"abbr":    g.Abbreviation,
			"role":    g.RoleGroup,
			"has_pvp": g.HasPvP,
		})
	}
	var cats []idName
	for _, c := range st.Categories {
		cats = append(cats, idName{ID: c.ID, Name: c.Name})
	}
	var achKinds []idName
	for _, k := range st.AchievementKinds {
		achKinds = append(achKinds, idName{ID: k.ID, Name: k.Name})
	}

	out := map[string]any{
		"has_cn":            st.HasCN,
		"cn_version":        st.CNVersion,
		"has_global":        st.HasGlobal,
		"global_version":    st.GlobalVersion,
		"stats":             st.Stats,
		"item_categories":   cats,
		"base_params":       params,
		"jobs":              jobs,
		"achievement_kinds": achKinds,
	}
	return out, fmt.Sprintf("物品 %d · 技能 %d · 成就 %d", st.Stats.TotalItems, st.Stats.TotalActions, st.Stats.TotalAchievements), nil
}

func (r *ToolRegistry) execSearchItems(rawArgs string) (any, string, error) {
	var args struct {
		Q           string `json:"q"`
		Filter      string `json:"filter"`
		Category    string `json:"category"`
		MinIlvl     int    `json:"min_ilvl"`
		MaxIlvl     int    `json:"max_ilvl"`
		MinEquipLv  int    `json:"min_equip_lv"`
		MaxEquipLv  int    `json:"max_equip_lv"`
		StatKeyword string `json:"stat_keyword"`
		Tradable    *bool  `json:"tradable"`
		Sort        string `json:"sort"`
		Limit       int    `json:"limit"`
		Offset      int    `json:"offset"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	res := r.svc.SearchItemsAdvanced(gamedata.ItemAdvancedQuery{
		Q:           args.Q,
		Category:    args.Category,
		Filter:      args.Filter,
		MinIlvl:     args.MinIlvl,
		MaxIlvl:     args.MaxIlvl,
		MinEquipLv:  args.MinEquipLv,
		MaxEquipLv:  args.MaxEquipLv,
		StatKeyword: args.StatKeyword,
		Tradable:    args.Tradable,
		Sort:        args.Sort,
		Limit:       args.Limit,
		Offset:      args.Offset,
	})
	return res, fmt.Sprintf("命中 %d 件物品（返回 %d 条）", res.Total, len(res.Items)), nil
}

func (r *ToolRegistry) execGetItemDetail(rawArgs string) (any, string, error) {
	var args struct {
		ItemID int `json:"item_id"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	if args.ItemID <= 0 {
		return nil, "", fmt.Errorf("item_id 必须大于 0")
	}
	detail := r.svc.GetItemDetail(args.ItemID)
	if detail == nil {
		return map[string]any{"found": false, "item_id": args.ItemID}, fmt.Sprintf("未找到物品 #%d", args.ItemID), nil
	}
	// 去除 3D 模型内部元数据减少无关 token
	cp := *detail
	cp.ModelSpec = nil
	return cp, fmt.Sprintf("#%d %s", cp.ID, cp.NameCn), nil
}

func (r *ToolRegistry) execSearchActions(rawArgs string) (any, string, error) {
	var args struct {
		Q             string `json:"q"`
		DescKeyword   string `json:"desc_keyword"`
		Mode          string `json:"mode"`
		Job           string `json:"job"`
		IncludeTraits bool   `json:"include_traits"`
		Limit         int    `json:"limit"`
		Offset        int    `json:"offset"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	res := r.svc.SearchActionsAdvanced(gamedata.ActionAdvancedQuery{
		Q:             args.Q,
		DescKeyword:   args.DescKeyword,
		Mode:          args.Mode,
		Job:           args.Job,
		IncludeTraits: args.IncludeTraits,
		Limit:         args.Limit,
		Offset:        args.Offset,
	})
	return res, fmt.Sprintf("命中 %d 项技能/特性（返回 %d 条）", res.Total, len(res.Items)), nil
}

func (r *ToolRegistry) execSearchAchievements(rawArgs string) (any, string, error) {
	var args struct {
		Q          string `json:"q"`
		Filter     string `json:"filter"`
		KindID     int    `json:"kind_id"`
		CategoryID int    `json:"category_id"`
		Page       int    `json:"page"`
		PageSize   int    `json:"page_size"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	if args.Page <= 0 {
		args.Page = 1
	}
	if args.PageSize <= 0 {
		args.PageSize = 30
	}
	if args.PageSize > 80 {
		args.PageSize = 80
	}
	res := r.svc.SearchAchievements(gamedata.AchievementSearchQuery{
		Q:          args.Q,
		Filter:     args.Filter,
		KindID:     args.KindID,
		CategoryID: args.CategoryID,
		Page:       args.Page,
		PageSize:   args.PageSize,
	})
	return res, fmt.Sprintf("命中 %d 项成就（返回 %d 条）", res.Total, len(res.Items)), nil
}

func (r *ToolRegistry) execSearchQuests(rawArgs string) (any, string, error) {
	var args struct {
		Q           string `json:"q"`
		QuestID     int    `json:"quest_id"`
		IncludeText bool   `json:"include_text"`
		Filter      string `json:"filter"`
		MinLevel    int    `json:"min_level"`
		MaxLevel    int    `json:"max_level"`
		Page        int    `json:"page"`
		PageSize    int    `json:"page_size"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	if args.QuestID > 0 {
		q := r.svc.GetQuestDetail(args.QuestID)
		if q == nil {
			return map[string]any{"found": false, "quest_id": args.QuestID}, fmt.Sprintf("未找到任务 #%d", args.QuestID), nil
		}
		out := map[string]any{"quest": q}
		if args.IncludeText {
			out["text"] = r.svc.GetQuestText(args.QuestID)
		}
		return out, fmt.Sprintf("#%d %s", q.ID, q.NameCn), nil
	}
	if args.Page <= 0 {
		args.Page = 1
	}
	if args.PageSize <= 0 {
		args.PageSize = 25
	}
	if args.PageSize > 60 {
		args.PageSize = 60
	}
	res := r.svc.SearchQuests(gamedata.QuestSearchQuery{
		Q:           args.Q,
		SectionID:   -1,
		ExpansionID: -1,
		Filter:      args.Filter,
		MinLevel:    args.MinLevel,
		MaxLevel:    args.MaxLevel,
		Page:        args.Page,
		PageSize:    args.PageSize,
	})
	return res, fmt.Sprintf("命中 %d 个任务（返回 %d 条）", res.Total, len(res.Items)), nil
}

func (r *ToolRegistry) execSearchDuties(rawArgs string) (any, string, error) {
	var args struct {
		Q        string `json:"q"`
		Filter   string `json:"filter"`
		MinLevel int    `json:"min_level"`
		MaxLevel int    `json:"max_level"`
		Page     int    `json:"page"`
		PageSize int    `json:"page_size"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	if args.Page <= 0 {
		args.Page = 1
	}
	if args.PageSize <= 0 {
		args.PageSize = 25
	}
	if args.PageSize > 60 {
		args.PageSize = 60
	}
	res := r.svc.SearchDuties(gamedata.DutySearchQuery{
		Q:           args.Q,
		Filter:      args.Filter,
		ExpansionID: -1,
		MinLevel:    args.MinLevel,
		MaxLevel:    args.MaxLevel,
		Page:        args.Page,
		PageSize:    args.PageSize,
	})
	return res, fmt.Sprintf("命中 %d 个副本（返回 %d 条）", res.Total, len(res.Items)), nil
}

func (r *ToolRegistry) execSearchCollectibles(rawArgs string) (any, string, error) {
	var args struct {
		Kind     string `json:"kind"`
		Q        string `json:"q"`
		Filter   string `json:"filter"`
		Page     int    `json:"page"`
		PageSize int    `json:"page_size"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	if args.Page <= 0 {
		args.Page = 1
	}
	if args.PageSize <= 0 {
		args.PageSize = 25
	}
	if args.PageSize > 60 {
		args.PageSize = 60
	}
	switch strings.ToLower(strings.TrimSpace(args.Kind)) {
	case "mount":
		res := r.svc.SearchMounts(gamedata.MountSearchQuery{Q: args.Q, Filter: args.Filter, Page: args.Page, PageSize: args.PageSize})
		return res, fmt.Sprintf("命中 %d 个坐骑", res.Total), nil
	case "companion":
		res := r.svc.SearchCompanions(gamedata.CompanionSearchQuery{Q: args.Q, Filter: args.Filter, Page: args.Page, PageSize: args.PageSize})
		return res, fmt.Sprintf("命中 %d 个宠物", res.Total), nil
	case "tripletriad":
		res := r.svc.SearchTripleTriadCards(gamedata.TripleTriadCardSearchQuery{Q: args.Q, Filter: args.Filter, CardTypeID: -1, Page: args.Page, PageSize: args.PageSize})
		return res, fmt.Sprintf("命中 %d 张九宫幻卡", res.Total), nil
	case "leve":
		res := r.svc.SearchLeves(gamedata.LeveSearchQuery{Q: args.Q, Kind: args.Filter, Page: args.Page, PageSize: args.PageSize})
		return res, fmt.Sprintf("命中 %d 条理符", res.Total), nil
	case "music":
		res := r.svc.SearchMusic(gamedata.MusicSearchQuery{Q: args.Q, Kind: args.Filter, ExpansionID: -1, Page: args.Page, PageSize: args.PageSize})
		return res, fmt.Sprintf("命中 %d 首音乐", res.Total), nil
	default:
		return nil, "", fmt.Errorf("不支持的类型 kind=%q，请使用 mount/companion/tripletriad/leve/music", args.Kind)
	}
}

func (r *ToolRegistry) execSearchFullText(ctx context.Context, rawArgs string) (any, string, error) {
	var args struct {
		Q        string `json:"q"`
		Scope    string `json:"scope"`
		Sheet    string `json:"sheet"`
		Page     int    `json:"page"`
		PageSize int    `json:"page_size"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	if strings.TrimSpace(args.Q) == "" {
		return nil, "", fmt.Errorf("全文检索关键词 q 不能为空")
	}
	// 若全文索引尚未完成构建，先在当前请求上下文中同步构建，保证智能助手随时可用
	if !r.svc.HasAllCoreTextSearchIndices() && len(r.svc.CoreTextSearchLangs()) > 0 {
		builtMap, err := r.svc.BuildAllTextSearchIndices(ctx, nil)
		if err != nil {
			return nil, "", fmt.Errorf("构建全量文本索引失败: %w", err)
		}
		for code, idx := range builtMap {
			if idx != nil {
				r.svc.SetTextSearchIndex(code, idx)
			}
		}
	}
	if args.Page <= 0 {
		args.Page = 1
	}
	if args.PageSize <= 0 {
		args.PageSize = 25
	}
	if args.PageSize > 50 {
		args.PageSize = 50
	}
	scope := gamedata.TextSearchScope(strings.ToLower(strings.TrimSpace(args.Scope)))
	if scope == "" {
		scope = gamedata.TextScopeAll
	}
	res, err := r.svc.SearchTexts(ctx, gamedata.TextSearchQuery{
		LangCode:    r.svc.DefaultTextSearchLang(),
		Q:           args.Q,
		Scope:       scope,
		SheetFilter: args.Sheet,
		Page:        args.Page,
		PageSize:    args.PageSize,
	})
	if err != nil {
		return nil, "", err
	}
	type compactHit struct {
		Sheet        string            `json:"sheet"`
		RowID        int               `json:"row_id"`
		SubRowID     int               `json:"sub_row_id,omitempty"`
		ColName      string            `json:"col_name,omitempty"`
		Text         string            `json:"text"`
		Translations map[string]string `json:"translations,omitempty"`
		JumpKind     string            `json:"jump_kind,omitempty"`
		JumpID       int               `json:"jump_id,omitempty"`
	}
	hits := make([]compactHit, 0, len(res.Items))
	for _, h := range res.Items {
		ch := compactHit{
			Sheet:    h.SheetName,
			RowID:    h.RowID,
			ColName:  h.ColName,
			Text:     h.Text,
			JumpKind: h.JumpKind,
			JumpID:   h.JumpID,
		}
		if h.SubRowID >= 0 {
			ch.SubRowID = h.SubRowID
		}
		if len(h.Translations) > 0 {
			ch.Translations = make(map[string]string, len(h.Translations))
			for _, tr := range h.Translations {
				ch.Translations[tr.Badge] = tr.Text
			}
		}
		hits = append(hits, ch)
	}
	out := map[string]any{
		"total":      res.Total,
		"page":       res.Page,
		"total_page": res.TotalPages,
		"top_sheets": res.TopSheets[:min(len(res.TopSheets), 15)],
		"hits":       hits,
	}
	return out, fmt.Sprintf("全文命中 %d 条（返回 %d 条）", res.Total, len(hits)), nil
}

func (r *ToolRegistry) execListEXDSheets(rawArgs string) (any, string, error) {
	var args struct {
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	sheets := r.svc.ListEXDSheets(args.Keyword, args.Limit)
	return map[string]any{"count": len(sheets), "sheets": sheets}, fmt.Sprintf("找到 %d 张数据表", len(sheets)), nil
}

func (r *ToolRegistry) execQueryEXDSheet(rawArgs string) (any, string, error) {
	var args struct {
		Sheet       string   `json:"sheet"`
		Lang        string   `json:"lang"`
		RowIDs      []int    `json:"row_ids"`
		FilterField string   `json:"filter_field"`
		FilterValue string   `json:"filter_value"`
		Keyword     string   `json:"keyword"`
		Columns     []string `json:"columns"`
		Limit       int      `json:"limit"`
		Offset      int      `json:"offset"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return nil, "", fmt.Errorf("参数解析失败: %w", err)
	}
	res, err := r.svc.QueryEXDSheet(gamedata.EXDSheetQuery{
		Sheet:       args.Sheet,
		Lang:        args.Lang,
		RowIDs:      args.RowIDs,
		FilterField: args.FilterField,
		FilterValue: args.FilterValue,
		Keyword:     args.Keyword,
		Columns:     args.Columns,
		Limit:       args.Limit,
		Offset:      args.Offset,
	})
	if err != nil {
		return nil, "", err
	}
	return res, fmt.Sprintf("表 %s：命中 %d 行（返回 %d 行）", res.Sheet, res.Matched, len(res.Rows)), nil
}
