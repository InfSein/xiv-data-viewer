package gamedata

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

// BaseParamEntry 描述游戏基础属性（暴击、信念、直击等）的 ID 与名称。
type BaseParamEntry struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// GetBaseParams 返回按 ID 升序排列的全部非空基础属性字典列表。
func (s *Service) GetBaseParams() []BaseParamEntry {
	if s == nil || s.store == nil {
		return nil
	}
	out := make([]BaseParamEntry, 0, len(s.store.BaseParams))
	for pid, bp := range s.store.BaseParams {
		if name := strings.TrimSpace(bp.name); name != "" {
			out = append(out, BaseParamEntry{ID: pid, Name: name})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// GlossaryTerm 表示在原文中匹配到的一条游戏内双语术语对照记录。
type GlossaryTerm struct {
	Key         string // 去重键（source + "\x00" + target）
	Source      string // 源语言术语
	Target      string // 目标语言译文
	Category    string // 分类标识（item/action/duty/quest/achievement/title/mount/companion/tripletriad/leve/music/job/status/place/npc/core/ui）
	SheetName   string // 来源 EXD 数据表名
	RowID       int
	JumpKind    string // 可跳转实体类型（与 TextSearchHit 一致）
	JumpID      int
	Occurrences int // 原文中出现次数
	Priority    int // 来源优先级（越高越靠前）
}

// GlossaryMatchResult 汇总一次原文术语匹配的结果与索引覆盖状态。
type GlossaryMatchResult struct {
	Terms           []GlossaryTerm
	UsedFullIndex   bool // 是否同时检索了全量 EXD 文本索引
	MissingTargetDB bool // 目标语言所属客户端是否未配置（如单服模式做中↔日/英）
	ElapsedMs       float64
}

// ItemAdvancedQuery 定义面向智能助手的高级物品筛选条件（支持食品/药水/装备属性词条筛选）。
type ItemAdvancedQuery struct {
	Q           string
	Category    string // 分类名关键词或分类 ID 字符串
	CategoryID  int
	Filter      string // all|food|medicine|consumable|equipment|craftable|gatherable|gil_shop|special_shop|retainer_venture|collectable_turnin
	MinIlvl     int
	MaxIlvl     int
	MinEquipLv  int
	MaxEquipLv  int
	StatKeyword string // 装备属性或食品/药水加成属性关键词（如“暴击”、“信念”、“耐力”、“Critical Hit”）
	Tradable    *bool
	Sort        string // ilvl_desc|ilvl_asc|level_desc|id_asc|id_desc
	Limit       int
	Offset      int
}

// ItemAdvancedEntry 返回带精简属性/药效明细的物品查询结果。
type ItemAdvancedEntry struct {
	ID               int               `json:"id"`
	Name             string            `json:"name"`
	NameZh           string            `json:"name_zh,omitempty"`
	NameJa           string            `json:"name_ja,omitempty"`
	NameEn           string            `json:"name_en,omitempty"`
	ItemLevel        int               `json:"ilvl"`
	EquipLevel       int               `json:"equip_level,omitempty"`
	Category         string            `json:"category"`
	CategoryID       int               `json:"category_id"`
	CanBeHQ          bool              `json:"can_be_hq,omitempty"`
	IsTradable       bool              `json:"is_tradable,omitempty"`
	IsCraftable      bool              `json:"is_craftable,omitempty"`
	IsGatherable     bool              `json:"is_gatherable,omitempty"`
	ConsumableEffect *ConsumableEffect `json:"consumable_effect,omitempty"`
	EquipmentStats   *EquipmentStats   `json:"equipment_stats,omitempty"`
}

// ItemAdvancedResponse 高级物品检索响应。
type ItemAdvancedResponse struct {
	Total int                 `json:"total"`
	Items []ItemAdvancedEntry `json:"items"`
}

// ActionAdvancedQuery 定义面向智能助手的高级技能/特性查询条件。
type ActionAdvancedQuery struct {
	Q             string // 技能名或描述关键词
	DescKeyword   string // 强制要求技能说明包含的关键词（如“受伤加重”、“眩晕”）
	Mode          string // all|pve|pvp
	Job           string // 职业名、简称或 ID
	IncludeTraits bool
	Limit         int
	Offset        int
}

// ActionAdvancedEntry 技能或特性精简条目。
type ActionAdvancedEntry struct {
	Kind             string `json:"kind"` // action|trait
	ID               int    `json:"id"`
	Name             string `json:"name"`
	NameZh           string `json:"name_zh,omitempty"`
	NameJa           string `json:"name_ja,omitempty"`
	NameEn           string `json:"name_en,omitempty"`
	Job              string `json:"job"`
	ClassJobCategory string `json:"class_job_category,omitempty"`
	Category         string `json:"category,omitempty"`
	Level            int    `json:"level"`
	IsPvP            bool   `json:"is_pvp"`
	IsRoleAction     bool   `json:"is_role_action,omitempty"`
	CastSec          string `json:"cast_sec,omitempty"`
	RecastSec        string `json:"recast_sec,omitempty"`
	Cost             string `json:"cost,omitempty"`
	Range            int    `json:"range,omitempty"`
	EffectRange      int    `json:"effect_range,omitempty"`
	Description      string `json:"description"`
}

// ActionAdvancedResponse 高级技能检索响应。
type ActionAdvancedResponse struct {
	Total int                   `json:"total"`
	Items []ActionAdvancedEntry `json:"items"`
}

// EXDSheetQuery 定义面向智能助手的任意 EXD 原始表只读查询参数。
type EXDSheetQuery struct {
	Sheet       string   // 数据表名（忽略大小写，如 Achievement、Status、XBMContentBattle）
	Lang        string   // chs|ja|en（留空则自动跟随主语言）
	RowIDs      []int    // 可选：指定精确行号列表
	FilterField string   // 可选：按某列名筛选
	FilterValue string   // 可选：与 FilterField 配合使用（不区分大小写包含或精确数字匹配）
	Keyword     string   // 可选：全行任意列文本包含筛选
	Columns     []string // 可选：仅返回指定列名（为空时自动返回非空/前 24 列）
	Limit       int      // 默认 25，上限 80
	Offset      int
}

// EXDSheetRow 表示单行或单个子行的键值对数据。
type EXDSheetRow struct {
	RowID    int            `json:"row_id"`
	SubRowID *int           `json:"sub_row_id,omitempty"`
	Fields   map[string]any `json:"fields"`
}

// EXDSheetQueryResult 返回任意 EXD 表的 Schema 列清单与筛选后的行数据。
type EXDSheetQueryResult struct {
	Sheet      string        `json:"sheet"`
	Lang       string        `json:"lang"`
	IsSubrow   bool          `json:"is_subrow"`
	TotalRows  int           `json:"total_rows"`
	Matched    int           `json:"matched"`
	AllColumns []string      `json:"all_columns"`
	Rows       []EXDSheetRow `json:"rows"`
}

// ---------------------------------------------------------------------------
// 1. 原文术语匹配引擎（参照“文本检索”，基于 2-gram 反向预筛 + 子串覆盖消歧）
// ---------------------------------------------------------------------------

var (
	// 匹配常见 BBCode 开关标签 [b]、[/b]、[color=#fff]、[url=...] 等（保留内部正文）
	bbcodeTagRe = regexp.MustCompile(`\[/?[a-zA-Z][a-zA-Z0-9_-]*(?:=[^\]]*)?\]`)
	// 匹配 Markdown 链接目标 [text](url) -> 保留 text，剔除 url 避免误匹配域名/路径
	mdLinkRe = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	// 匹配常见 HTML 标签 <br/>、<span ...> 等
	htmlTagRe = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
)

// stripMarkupForGlossary 剥离原文中的 BBCode/Markdown/HTML 语法外壳，仅保留自然语言文本用于术语匹配。
func stripMarkupForGlossary(raw string) string {
	s := mdLinkRe.ReplaceAllString(raw, "$1")
	s = bbcodeTagRe.ReplaceAllString(s, " ")
	s = htmlTagRe.ReplaceAllString(s, " ")
	return s
}

func normalizeGlossaryLangCode(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "zh", "chs", "cn", "zh-cn", "zh-hans":
		return "chs"
	case "ja", "jp", "ja-jp":
		return "ja"
	case "en", "en-us", "en-gb":
		return "en"
	default:
		return "chs"
	}
}

func bigramKey(a, b rune) uint64 {
	return (uint64(uint32(a)) << 32) | uint64(uint32(b))
}

func isASCIIWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func isLatinOnlyFolded(s string) bool {
	hasLetter := false
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 0x80 {
			return false
		}
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') {
			hasLetter = true
		}
	}
	return hasLetter
}

// isAcceptableGlossarySource 过滤掉过短、纯数字、带换行/长句子等不适合作为术语表的文本噪声。
func isAcceptableGlossarySource(raw, folded, srcLang string) bool {
	if raw == "" || folded == "" {
		return false
	}
	if strings.ContainsAny(raw, "\r\n\t") {
		return false
	}
	rCnt := utf8.RuneCountInString(folded)
	if rCnt > 40 {
		return false
	}
	// 排除句子类长描述（含句号/问号/感叹号且较长）
	if rCnt > 14 && strings.ContainsAny(raw, "。！？.!?") {
		return false
	}
	// 排除纯数字或标点
	hasMeaningful := false
	for _, r := range folded {
		if unicode.IsLetter(r) || unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			hasMeaningful = true
			break
		}
	}
	if !hasMeaningful {
		return false
	}
	if srcLang == "en" || isLatinOnlyFolded(folded) {
		if rCnt < 3 {
			// 允许极少数全大写 2 字母游戏通用缩写（如 HP/MP/LB/TP/GP/CP）
			if rCnt == 2 && raw == strings.ToUpper(raw) && !strings.ContainsAny(raw, " -_./") {
				return true
			}
			return false
		}
		return true
	}
	// 中/日文术语至少 2 个字符，避免大量单字虚词噪声
	return rCnt >= 2
}

// findTermSpans 在折叠后的原文中查找 term 的所有合法出现区间（英文强制要求单词边界）。
func findTermSpans(haystack, term string, latinBoundary bool) [][2]int {
	var spans [][2]int
	tLen := len(term)
	if tLen == 0 || tLen > len(haystack) {
		return nil
	}
	pos := 0
	for pos <= len(haystack)-tLen {
		idx := strings.Index(haystack[pos:], term)
		if idx < 0 {
			break
		}
		start := pos + idx
		end := start + tLen
		valid := true
		if latinBoundary {
			if start > 0 && isASCIIWordByte(haystack[start-1]) {
				valid = false
			}
			if valid && end < len(haystack) && isASCIIWordByte(haystack[end]) {
				valid = false
			}
		}
		if valid {
			spans = append(spans, [2]int{start, end})
			pos = end
		} else {
			pos = start + 1
		}
	}
	return spans
}

// LookupParallelCellText 供外部包按目标语言精确点查指定 EXD 表单元格的对照译文。
func (s *Service) LookupParallelCellText(langCode, sheetName string, rowID, subRowID, colIdx int, colName string) string {
	if s == nil || s.store == nil {
		return ""
	}
	return s.lookupParallelCellText(normalizeGlossaryLangCode(langCode), sheetName, strings.ToLower(sheetName), rowID, subRowID, colIdx, colName)
}

// HasClientForLang 判断当前已挂载的客户端是否能提供指定语言（zh/ja/en）的游戏文本数据。
func (s *Service) HasClientForLang(lang string) bool {
	if s == nil || s.store == nil {
		return false
	}
	code := normalizeGlossaryLangCode(lang)
	if code == "chs" {
		if s.store.HasCN {
			return true
		}
		s.textIndexMu.RLock()
		_, ok := s.textIndices["chs"]
		s.textIndexMu.RUnlock()
		return ok
	}
	if s.store.HasGlobal {
		return true
	}
	s.textIndexMu.RLock()
	_, ok := s.textIndices[code]
	s.textIndexMu.RUnlock()
	return ok
}

type glossaryCandidate struct {
	term  GlossaryTerm
	spans [][2]int
	rLen  int
}

// MatchGlossaryTerms 根据用户输入的原文（支持中/日/英及含 Markdown/BBCode 文本）匹配游戏内术语表。
// 优先联合检索结构化核心实体与全量 EXD 文本索引，并自动完成多语言对照映射与子串覆盖去噪。
func (s *Service) MatchGlossaryTerms(ctx context.Context, rawText, srcLang, dstLang string, maxTerms int) GlossaryMatchResult {
	started := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}
	if s == nil || s.store == nil || strings.TrimSpace(rawText) == "" {
		return GlossaryMatchResult{}
	}
	if maxTerms <= 0 {
		maxTerms = 200
	}
	srcCode := normalizeGlossaryLangCode(srcLang)
	dstCode := normalizeGlossaryLangCode(dstLang)
	if srcCode == dstCode {
		return GlossaryMatchResult{}
	}

	res := GlossaryMatchResult{}
	if !s.HasClientForLang(srcCode) || !s.HasClientForLang(dstCode) {
		res.MissingTargetDB = true
	}

	cleaned := stripMarkupForGlossary(rawText)
	foldedSrc := foldString(cleaned)
	if strings.TrimSpace(foldedSrc) == "" {
		return res
	}

	// 构建原文字符 64 位位图与连续双字 bigram 集合，用于 O(1) 淘汰 99.9% 的无关术语
	var srcMask uint64
	srcRunes := []rune(foldedSrc)
	bigrams := make(map[uint64]struct{}, len(srcRunes))
	for i, r := range srcRunes {
		srcMask |= charBit(r)
		if i+1 < len(srcRunes) {
			bigrams[bigramKey(r, srcRunes[i+1])] = struct{}{}
		}
	}

	byPair := make(map[string]*glossaryCandidate, 64)

	consider := func(source, target, category, sheetName string, rowID int, jumpKind string, jumpID int, prio int) {
		source = strings.TrimSpace(source)
		target = strings.TrimSpace(target)
		if source == "" || target == "" {
			return
		}
		folded := foldString(source)
		if !isAcceptableGlossarySource(source, folded, srcCode) {
			return
		}
		// 首双字 bigram 快速剪枝
		r0, sz0 := utf8.DecodeRuneInString(folded)
		if sz0 >= len(folded) {
			return
		}
		r1, _ := utf8.DecodeRuneInString(folded[sz0:])
		if _, ok := bigrams[bigramKey(r0, r1)]; !ok {
			return
		}

		latinBoundary := srcCode == "en" || isLatinOnlyFolded(folded)
		spans := findTermSpans(foldedSrc, folded, latinBoundary)
		if len(spans) == 0 {
			return
		}

		key := source + "\x00" + target
		if exist, ok := byPair[key]; ok {
			if prio > exist.term.Priority {
				exist.term.Category = category
				exist.term.SheetName = sheetName
				exist.term.RowID = rowID
				exist.term.JumpKind = jumpKind
				exist.term.JumpID = jumpID
				exist.term.Priority = prio
			}
			return
		}
		byPair[key] = &glossaryCandidate{
			term: GlossaryTerm{
				Key:         key,
				Source:      source,
				Target:      target,
				Category:    category,
				SheetName:   sheetName,
				RowID:       rowID,
				JumpKind:    jumpKind,
				JumpID:      jumpID,
				Occurrences: len(spans),
				Priority:    prio,
			},
			spans: spans,
			rLen:  utf8.RuneCountInString(folded),
		}
	}

	pickLang := func(zh, ja, en string, code string) string {
		switch code {
		case "ja":
			return ja
		case "en":
			return en
		default:
			return zh
		}
	}

	// 1. 扫描内存结构化核心三语实体（零磁盘 I/O，立即可用，即使全量文本索引仍在构建）
	st := s.store
	for _, j := range st.JobSkillGroups {
		zh := j.NameZh
		if zh == "" {
			zh = j.NameCn
		}
		consider(pickLang(zh, j.NameJa, j.NameEn, srcCode), pickLang(zh, j.NameJa, j.NameEn, dstCode), "job", "ClassJob", j.ID, "", 0, 95)
	}
	for _, a := range st.Actions {
		zh := a.NameZh
		if zh == "" {
			zh = a.NameCn
		}
		consider(pickLang(zh, a.NameJa, a.NameEn, srcCode), pickLang(zh, a.NameJa, a.NameEn, dstCode), "action", "Action", a.ID, "action", a.ID, 92)
	}
	for _, d := range st.Duties {
		zh := d.NameZh
		if zh == "" {
			zh = d.NameCn
		}
		consider(pickLang(zh, d.NameJa, d.NameEn, srcCode), pickLang(zh, d.NameJa, d.NameEn, dstCode), "duty", "ContentFinderCondition", d.ID, "duty", d.ID, 90)
	}
	for _, it := range st.ItemSummaries {
		zh := it.NameZh
		if zh == "" {
			zh = it.NameCn
		}
		consider(pickLang(zh, it.NameJa, it.NameEn, srcCode), pickLang(zh, it.NameJa, it.NameEn, dstCode), "item", "Item", it.ID, "item", it.ID, 85)
	}
	for _, q := range st.Quests {
		zh := q.NameZh
		if zh == "" {
			zh = q.NameCn
		}
		consider(pickLang(zh, q.NameJa, q.NameEn, srcCode), pickLang(zh, q.NameJa, q.NameEn, dstCode), "quest", "Quest", q.ID, "quest", q.ID, 80)
	}
	for _, ach := range st.Achievements {
		zh := ach.NameZh
		if zh == "" {
			zh = ach.NameCn
		}
		consider(pickLang(zh, ach.NameJa, ach.NameEn, srcCode), pickLang(zh, ach.NameJa, ach.NameEn, dstCode), "achievement", "Achievement", ach.ID, "achievement", ach.ID, 78)
		if ach.TitleID > 0 {
			tZh := ach.TitleMasculineCn
			consider(pickLang(tZh, ach.TitleNameJa, ach.TitleNameEn, srcCode), pickLang(tZh, ach.TitleNameJa, ach.TitleNameEn, dstCode), "title", "Title", ach.TitleID, "achievement", ach.ID, 76)
		}
	}
	for _, m := range st.Mounts {
		zh := m.NameZh
		if zh == "" {
			zh = m.NameCn
		}
		consider(pickLang(zh, m.NameJa, m.NameEn, srcCode), pickLang(zh, m.NameJa, m.NameEn, dstCode), "mount", "Mount", m.ID, "mount", m.ID, 75)
	}
	for _, cp := range st.Companions {
		zh := cp.NameZh
		if zh == "" {
			zh = cp.NameCn
		}
		consider(pickLang(zh, cp.NameJa, cp.NameEn, srcCode), pickLang(zh, cp.NameJa, cp.NameEn, dstCode), "companion", "Companion", cp.ID, "companion", cp.ID, 75)
	}
	for _, c := range st.TripleTriadCards {
		zh := c.NameZh
		if zh == "" {
			zh = c.NameCn
		}
		consider(pickLang(zh, c.NameJa, c.NameEn, srcCode), pickLang(zh, c.NameJa, c.NameEn, dstCode), "tripletriad", "TripleTriadCard", c.ID, "tripletriad", c.ID, 74)
	}
	for _, lv := range st.Leves {
		zh := lv.NameZh
		if zh == "" {
			zh = lv.NameCn
		}
		consider(pickLang(zh, lv.NameJa, lv.NameEn, srcCode), pickLang(zh, lv.NameJa, lv.NameEn, dstCode), "leve", "Leve", lv.ID, "leve", lv.ID, 70)
	}
	for _, mu := range st.Orchestrions {
		zh := mu.NameZh
		if zh == "" {
			zh = mu.NameCn
		}
		consider(pickLang(zh, mu.NameJa, mu.NameEn, srcCode), pickLang(zh, mu.NameJa, mu.NameEn, dstCode), "music", "Orchestrion", mu.ID, "orchestrion", mu.ID, 68)
	}

	// 2. 联动全量 EXD 文本索引（涵盖 Status、PlaceName、ENpcResident、BNpcName、FATE、Emote、BaseParam、Addon 等全部核心游戏文本）
	s.textIndexMu.RLock()
	srcIdx := s.textIndices[srcCode]
	s.textIndexMu.RUnlock()

	if srcIdx != nil && len(srcIdx.records) > 0 {
		res.UsedFullIndex = true
		type idxHit struct {
			sheetIdx uint16
			colIdx   uint16
			rowID    uint32
			subRowID int16
			source   string
			folded   string
			spans    [][2]int
			prio     int
			cat      string
		}
		var rawHits []idxHit
		for i := range srcIdx.records {
			if (i&8191) == 0 && ctx.Err() != nil {
				break
			}
			// O(1) 64 位位图剪枝：若术语中包含原文完全不存在的字符位，立即跳过
			if (srcIdx.charMasks[i] & ^srcMask) != 0 {
				continue
			}
			rec := srcIdx.records[i]
			if (rec.flags&textFlagInternalKey) != 0 || (rec.flags&textFlagLocalized) == 0 {
				continue
			}
			if rec.runeCount < 2 || rec.runeCount > 40 {
				continue
			}
			sh := &srcIdx.sheets[rec.sheetIdx]
			// 仅从 Core 表与精选 UI/系统表抽取术语（跳过长对话剧情表 Story，避免整句台词污染术语表）
			if sh.scope != TextScopeCore && !isGlossaryExtraSheet(sh.lowerName) {
				continue
			}
			var foldBytes []byte
			if (rec.flags & textFlagFoldSameAsText) != 0 {
				foldBytes = srcIdx.textBlob[rec.textOff : rec.textOff+rec.textLen]
			} else {
				foldBytes = srcIdx.foldBlob[rec.foldOff : rec.foldOff+rec.foldLen]
			}
			if len(foldBytes) < 2 {
				continue
			}
			r0, sz0 := utf8.DecodeRune(foldBytes)
			if sz0 >= len(foldBytes) {
				continue
			}
			r1, _ := utf8.DecodeRune(foldBytes[sz0:])
			if _, ok := bigrams[bigramKey(r0, r1)]; !ok {
				continue
			}

			origText := strings.TrimSpace(string(srcIdx.textBlob[rec.textOff : rec.textOff+rec.textLen]))
			foldedText := string(foldBytes)
			if !isAcceptableGlossarySource(origText, foldedText, srcCode) {
				continue
			}
			latinBoundary := srcCode == "en" || isLatinOnlyFolded(foldedText)
			spans := findTermSpans(foldedSrc, foldedText, latinBoundary)
			if len(spans) == 0 {
				continue
			}
			cat, prio := glossarySheetCategoryAndPriority(sh.lowerName)
			rawHits = append(rawHits, idxHit{
				sheetIdx: rec.sheetIdx,
				colIdx:   rec.colIdx,
				rowID:    rec.rowID,
				subRowID: rec.subRowID,
				source:   origText,
				folded:   foldedText,
				spans:    spans,
				prio:     prio,
				cat:      cat,
			})
		}

		// 对命中的文本索引记录补全目标语言译文（限制单次最多查 600 条去重候选，确保毫秒级响应）
		sort.Slice(rawHits, func(i, j int) bool {
			if len(rawHits[i].folded) != len(rawHits[j].folded) {
				return len(rawHits[i].folded) > len(rawHits[j].folded)
			}
			return rawHits[i].prio > rawHits[j].prio
		})
		seenCell := make(map[string]struct{}, 128)
		lookedUp := 0
		for _, h := range rawHits {
			if ctx.Err() != nil || lookedUp >= 600 {
				break
			}
			sh := &srcIdx.sheets[h.sheetIdx]
			cellKey := fmt.Sprintf("%s\x00%d\x00%d\x00%d", sh.lowerName, h.rowID, h.subRowID, h.colIdx)
			if _, dup := seenCell[cellKey]; dup {
				continue
			}
			seenCell[cellKey] = struct{}{}
			lookedUp++

			colName := srcIdx.resolveColumnName(h.sheetIdx, h.colIdx)
			// 对于 Item/Action/Quest/Achievement 等多列大表，只取名称/标题类列，避免把描述片段混进术语表
			if !isGlossaryNameColumn(sh.lowerName, colName) {
				continue
			}
			target := strings.TrimSpace(s.lookupParallelCellText(dstCode, sh.name, sh.lowerName, int(h.rowID), int(h.subRowID), int(h.colIdx), colName))
			if target == "" || strings.ContainsAny(target, "\r\n") {
				continue
			}
			jKind, jID := s.resolveTextJumpTarget(sh.lowerName, int(h.rowID))
			consider(h.source, target, h.cat, sh.name, int(h.rowID), jKind, jID, h.prio)
		}
	}

	// 3. 排序与子串覆盖去噪：长词优先、高优先级来源优先；若短词的所有出现区间完全被更长术语覆盖，则剔除短词
	cands := make([]*glossaryCandidate, 0, len(byPair))
	for _, c := range byPair {
		cands = append(cands, c)
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].rLen != cands[j].rLen {
			return cands[i].rLen > cands[j].rLen
		}
		if cands[i].term.Priority != cands[j].term.Priority {
			return cands[i].term.Priority > cands[j].term.Priority
		}
		if cands[i].term.Occurrences != cands[j].term.Occurrences {
			return cands[i].term.Occurrences > cands[j].term.Occurrences
		}
		return cands[i].term.Source < cands[j].term.Source
	})

	// 记录已保留较长术语覆盖的字节区间（按相同源词保留多义候选，不互相覆盖）
	type keptSpan struct {
		start  int
		end    int
		source string
	}
	var keptSpans []keptSpan
	var result []GlossaryTerm
	for _, c := range cands {
		hasUncovered := false
		for _, sp := range c.spans {
			covered := false
			for _, ks := range keptSpans {
				if ks.source == c.term.Source {
					continue
				}
				if ks.start <= sp[0] && ks.end >= sp[1] {
					covered = true
					break
				}
			}
			if !covered {
				hasUncovered = true
				break
			}
		}
		if !hasUncovered {
			continue
		}
		result = append(result, c.term)
		for _, sp := range c.spans {
			keptSpans = append(keptSpans, keptSpan{start: sp[0], end: sp[1], source: c.term.Source})
		}
		if len(result) >= maxTerms {
			break
		}
	}

	res.Terms = result
	res.ElapsedMs = float64(time.Since(started).Microseconds()) / 1000.0
	return res
}

func isGlossaryExtraSheet(lowerName string) bool {
	switch lowerName {
	case "addon", "maincommand", "textcommand", "contentroulette", "contenttype",
		"contentuicategory", "map", "territorytype", "trait", "pvpaction",
		"challengelog", "gcshop", "companionskilltype", "jobhudmanual":
		return true
	}
	return strings.HasPrefix(lowerName, "xbm")
}

func isGlossaryNameColumn(sheetLower, colName string) bool {
	if colName == "" {
		return true
	}
	cl := strings.ToLower(colName)
	if strings.Contains(cl, "description") || strings.Contains(cl, "tooltip") ||
		strings.Contains(cl, "help") || strings.Contains(cl, "comment") ||
		strings.Contains(cl, "flavor") || strings.Contains(cl, "plural") {
		return false
	}
	if sheetLower == "addon" || sheetLower == "maincommand" {
		return true
	}
	if strings.Contains(cl, "name") || strings.Contains(cl, "title") ||
		strings.Contains(cl, "singular") || strings.Contains(cl, "text") ||
		strings.HasPrefix(cl, "col ") {
		return true
	}
	return false
}

func glossarySheetCategoryAndPriority(lowerName string) (string, int) {
	switch lowerName {
	case "classjob", "classjobcategory":
		return "job", 95
	case "action", "craftaction", "generalaction", "trait":
		return "action", 92
	case "status":
		return "status", 91
	case "contentfindercondition", "contentroulette", "contenttype":
		return "duty", 90
	case "placename", "town", "world":
		return "place", 88
	case "item", "eventitem", "itemuicategory", "baseparam":
		return "item", 85
	case "quest":
		return "quest", 80
	case "achievement":
		return "achievement", 78
	case "title":
		return "title", 76
	case "mount":
		return "mount", 75
	case "companion":
		return "companion", 75
	case "tripletriadcard":
		return "tripletriad", 74
	case "fate":
		return "core", 72
	case "enpcresident", "bnpcname":
		return "npc", 66
	case "emote", "weather", "grandcompany", "beasttribe", "race", "tribe", "exversion":
		return "core", 65
	case "addon", "maincommand", "textcommand":
		return "ui", 55
	default:
		return "core", 60
	}
}

// ---------------------------------------------------------------------------
// 2. 智能助手高级结构化查询（物品/食品/装备属性、技能/PvP效果）
// ---------------------------------------------------------------------------

// SearchItemsAdvanced 面向智能助手的高级物品筛选：支持食品/药水/装备的属性词条过滤并返回完整数值。
func (s *Service) SearchItemsAdvanced(q ItemAdvancedQuery) ItemAdvancedResponse {
	if s == nil || s.store == nil {
		return ItemAdvancedResponse{}
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	offset := max(0, q.Offset)

	catID := q.CategoryID
	catKW := strings.ToLower(strings.TrimSpace(q.Category))
	if catID <= 0 && catKW != "" {
		if parsed, err := strconv.Atoi(catKW); err == nil && parsed > 0 {
			catID = parsed
		}
	}

	filter := strings.ToLower(strings.TrimSpace(q.Filter))
	if filter == "" {
		filter = "all"
	}
	statKW := strings.ToLower(strings.TrimSpace(q.StatKeyword))
	nameKW := strings.ToLower(strings.TrimSpace(q.Q))
	numID := parseExactPositiveID(nameKW)

	var matched []ItemAdvancedEntry
	for _, it := range s.store.ItemSummaries {
		if q.MinIlvl > 0 && it.ItemLevel < q.MinIlvl {
			continue
		}
		if q.MaxIlvl > 0 && it.ItemLevel > q.MaxIlvl {
			continue
		}
		if q.MinEquipLv > 0 && it.EquipLevel < q.MinEquipLv {
			continue
		}
		if q.MaxEquipLv > 0 && it.EquipLevel > q.MaxEquipLv {
			continue
		}
		if q.Tradable != nil && it.IsTradable != *q.Tradable {
			continue
		}
		if catID > 0 && it.CategoryID != catID {
			continue
		}
		if catID <= 0 && catKW != "" && !strings.Contains(strings.ToLower(it.CategoryName), catKW) {
			continue
		}

		switch filter {
		case "food":
			if it.CategoryID != 46 {
				continue
			}
		case "medicine":
			if it.CategoryID != 44 {
				continue
			}
		case "consumable":
			if it.CategoryID != 44 && it.CategoryID != 46 {
				continue
			}
		case "equipment":
			if !it.HasEquipmentStats {
				continue
			}
		case "craftable":
			if !it.IsCraftable {
				continue
			}
		case "gatherable":
			if !it.IsGatherable {
				continue
			}
		case "gil_shop":
			if !it.IsGilShop {
				continue
			}
		case "special_shop":
			if !it.IsSpecialShop {
				continue
			}
		case "retainer_venture":
			if !it.IsRetainerVenture {
				continue
			}
		case "collectable_turnin":
			if !it.IsCollectableTurnIn {
				continue
			}
		}

		if nameKW != "" {
			if numID > 0 && it.ID == numID {
				// 精确 ID 命中
			} else if !strings.Contains(strings.ToLower(it.NameCn), nameKW) &&
				!strings.Contains(strings.ToLower(it.NameZh), nameKW) &&
				!strings.Contains(strings.ToLower(it.NameJa), nameKW) &&
				!strings.Contains(strings.ToLower(it.NameEn), nameKW) {
				continue
			}
		}

		row := s.store.ItemsPrimary[it.ID]
		var cons *ConsumableEffect
		var equip *EquipmentStats
		needStats := statKW != "" || filter == "food" || filter == "medicine" || filter == "consumable" || filter == "equipment"
		if needStats && len(row) > 0 {
			if it.CategoryID == 44 || it.CategoryID == 46 || filter == "food" || filter == "medicine" || filter == "consumable" {
				cons = s.extractConsumableEffect(row)
			}
			if it.HasEquipmentStats {
				equip = s.extractEquipmentStats(row)
			}
		}
		if filter == "food" && cons == nil {
			continue
		}

		if statKW != "" {
			hitStat := false
			if cons != nil {
				for _, p := range cons.Params {
					if matchesStatKeyword(p.Name, p.ParamID, statKW) {
						hitStat = true
						break
					}
				}
			}
			if !hitStat && equip != nil {
				for _, b := range equip.Bonuses {
					if matchesStatKeyword(b.Name, b.ParamID, statKW) {
						hitStat = true
						break
					}
				}
			}
			if !hitStat {
				continue
			}
		}

		matched = append(matched, ItemAdvancedEntry{
			ID:               it.ID,
			Name:             it.NameCn,
			NameZh:           it.NameZh,
			NameJa:           it.NameJa,
			NameEn:           it.NameEn,
			ItemLevel:        it.ItemLevel,
			EquipLevel:       it.EquipLevel,
			Category:         it.CategoryName,
			CategoryID:       it.CategoryID,
			CanBeHQ:          it.CanBeHQ,
			IsTradable:       it.IsTradable,
			IsCraftable:      it.IsCraftable,
			IsGatherable:     it.IsGatherable,
			ConsumableEffect: cons,
			EquipmentStats:   equip,
		})
	}

	sortMode := q.Sort
	if sortMode == "" {
		sortMode = "ilvl_desc"
	}
	sort.Slice(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		switch sortMode {
		case "ilvl_asc":
			if a.ItemLevel != b.ItemLevel {
				return a.ItemLevel < b.ItemLevel
			}
		case "level_desc":
			if a.EquipLevel != b.EquipLevel {
				return a.EquipLevel > b.EquipLevel
			}
		case "id_asc":
			return a.ID < b.ID
		case "id_desc":
			return a.ID > b.ID
		default: // ilvl_desc
			if a.ItemLevel != b.ItemLevel {
				return a.ItemLevel > b.ItemLevel
			}
		}
		return a.ID < b.ID
	})

	total := len(matched)
	if offset >= total {
		return ItemAdvancedResponse{Total: total}
	}
	end := min(total, offset+limit)
	// 为分页返回条目补齐药效/装备数值（当用户未传 filter 但恰好命中食品或装备时）
	out := matched[offset:end]
	for i := range out {
		if out[i].ConsumableEffect == nil && (out[i].CategoryID == 44 || out[i].CategoryID == 46) {
			if row, ok := s.store.ItemsPrimary[out[i].ID]; ok {
				out[i].ConsumableEffect = s.extractConsumableEffect(row)
			}
		}
	}
	return ItemAdvancedResponse{Total: total, Items: out}
}

// matchesStatKeyword 匹配属性名称及常见中/日/英别名（如“暴击”兼容 Critical Hit / クリティカル / ParamID=27）。
func matchesStatKeyword(paramName string, paramID int, kw string) bool {
	if strings.Contains(strings.ToLower(paramName), kw) {
		return true
	}
	if id, err := strconv.Atoi(kw); err == nil && id == paramID {
		return true
	}
	aliases := map[int][]string{
		1:  {"力量", "strength", "str", "str"},
		2:  {"灵巧", "dexterity", "dex"},
		3:  {"耐力", "vitality", "vit"},
		4:  {"智力", "intelligence", "int"},
		5:  {"精神", "mind", "mnd"},
		6:  {"信仰", "piety", "pie"},
		19: {"坚韧", "tenacity", "ten", "不屈"},
		22: {"直击", "direct hit", "dh", "ダイレクトヒット"},
		27: {"暴击", "爆击", "critical", "crit", "クリティカル"},
		44: {"信念", "determination", "det", "意思力"},
		45: {"技能速度", "技速", "skill speed", "sks", "スキルスピード"},
		46: {"咏唱速度", "咏速", "spell speed", "sps", "スペルスピード"},
		70: {"作业精度", "craftsmanship", "作業精度"},
		71: {"加工精度", "control", "加工精度"},
		72: {"获得力", "gathering", "獲得力"},
		73: {"鉴别力", "perception", "識質力"},
	}
	for _, al := range aliases[paramID] {
		if strings.Contains(al, kw) || strings.Contains(kw, al) {
			return true
		}
	}
	return false
}

// SearchActionsAdvanced 面向智能助手的高级技能与特性检索，支持 PvP/PvE、职业、技能说明效果关键词过滤。
func (s *Service) SearchActionsAdvanced(q ActionAdvancedQuery) ActionAdvancedResponse {
	if s == nil || s.store == nil {
		return ActionAdvancedResponse{}
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 40
	}
	if limit > 120 {
		limit = 120
	}
	offset := max(0, q.Offset)
	mode := strings.ToLower(strings.TrimSpace(q.Mode))
	if mode == "" {
		mode = "all"
	}

	// 解析可选职业筛选
	targetJobID := 0
	jobStr := strings.TrimSpace(q.Job)
	if jobStr != "" {
		if id, err := strconv.Atoi(jobStr); err == nil && id > 0 {
			targetJobID = id
		} else {
			jl := strings.ToLower(jobStr)
			for _, g := range s.store.JobSkillGroups {
				if strings.EqualFold(g.Abbreviation, jobStr) ||
					strings.Contains(strings.ToLower(g.NameCn), jl) ||
					strings.Contains(strings.ToLower(g.NameZh), jl) ||
					strings.Contains(strings.ToLower(g.NameJa), jl) ||
					strings.Contains(strings.ToLower(g.NameEn), jl) {
					targetJobID = g.ID
					break
				}
			}
		}
	}

	qLower := strings.ToLower(strings.TrimSpace(q.Q))
	descKW := strings.ToLower(strings.TrimSpace(q.DescKeyword))
	numID := parseExactPositiveID(qLower)

	var results []ActionAdvancedEntry
	for _, act := range s.store.Actions {
		if mode == "pve" && act.IsPvP {
			continue
		}
		if mode == "pvp" && !act.IsPvP {
			continue
		}
		if targetJobID > 0 {
			hitJob := act.PrimaryJobID == targetJobID || act.ClassJobID == targetJobID
			if !hitJob {
				for _, jid := range act.ApplicableJobs {
					if jid == targetJobID {
						hitJob = true
						break
					}
				}
			}
			if !hitJob {
				continue
			}
		}
		if descKW != "" {
			if !strings.Contains(strings.ToLower(act.Description), descKW) {
				continue
			}
		}
		if qLower != "" {
			if numID > 0 && act.ID == numID {
				// 精确 ID 命中
			} else if !strings.Contains(strings.ToLower(act.NameCn), qLower) &&
				!strings.Contains(strings.ToLower(act.NameZh), qLower) &&
				!strings.Contains(strings.ToLower(act.NameJa), qLower) &&
				!strings.Contains(strings.ToLower(act.NameEn), qLower) &&
				!strings.Contains(strings.ToLower(act.Description), qLower) {
				continue
			}
		}

		jobName := act.ClassJobName
		if jobName == "" {
			jobName = act.ClassJobCategory
		}
		castSec := "即时"
		if act.CastTime100ms > 0 {
			castSec = fmt.Sprintf("%.1fs", float64(act.CastTime100ms)/10.0)
		}
		recastSec := ""
		if act.RecastTime100ms > 0 {
			recastSec = fmt.Sprintf("%.1fs", float64(act.RecastTime100ms)/10.0)
		}
		results = append(results, ActionAdvancedEntry{
			Kind:             "action",
			ID:               act.ID,
			Name:             act.NameCn,
			NameZh:           act.NameZh,
			NameJa:           act.NameJa,
			NameEn:           act.NameEn,
			Job:              jobName,
			ClassJobCategory: act.ClassJobCategory,
			Category:         act.CategoryName,
			Level:            act.Level,
			IsPvP:            act.IsPvP,
			IsRoleAction:     act.IsRoleAction,
			CastSec:          castSec,
			RecastSec:        recastSec,
			Cost:             act.CostLabel,
			Range:            act.EffectiveRange,
			EffectRange:      act.EffectRange,
			Description:      act.Description,
		})
	}

	if q.IncludeTraits && mode != "pvp" {
		seenTrait := make(map[int]bool)
		for _, roster := range s.store.JobRosterByID {
			if roster == nil {
				continue
			}
			if targetJobID > 0 && roster.Job.ID != targetJobID {
				continue
			}
			for _, tr := range roster.PvETraits {
				if seenTrait[tr.ID] {
					continue
				}
				if descKW != "" && !strings.Contains(strings.ToLower(tr.Description), descKW) {
					continue
				}
				if qLower != "" &&
					!strings.Contains(strings.ToLower(tr.NameCn), qLower) &&
					!strings.Contains(strings.ToLower(tr.NameJa), qLower) &&
					!strings.Contains(strings.ToLower(tr.NameEn), qLower) &&
					!strings.Contains(strings.ToLower(tr.Description), qLower) {
					continue
				}
				seenTrait[tr.ID] = true
				results = append(results, ActionAdvancedEntry{
					Kind:        "trait",
					ID:          tr.ID,
					Name:        tr.NameCn,
					NameZh:      tr.NameZh,
					NameJa:      tr.NameJa,
					NameEn:      tr.NameEn,
					Job:         roster.Job.NameCn,
					Level:       tr.Level,
					Description: tr.Description,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Job != results[j].Job {
			return results[i].Job < results[j].Job
		}
		if results[i].Level != results[j].Level {
			return results[i].Level < results[j].Level
		}
		return results[i].ID < results[j].ID
	})

	total := len(results)
	if offset >= total {
		return ActionAdvancedResponse{Total: total}
	}
	end := min(total, offset+limit)
	return ActionAdvancedResponse{Total: total, Items: results[offset:end]}
}

// ---------------------------------------------------------------------------
// 3. 任意 EXD 原始表只读查询（赋予智能助手完整程序数据读取权限）
// ---------------------------------------------------------------------------

// ListEXDSheets 列出客户端 exd/root.exl 与内嵌 EXDSchema 中的数据表名（支持关键词模糊过滤）。
func (s *Service) ListEXDSheets(keyword string, limit int) []string {
	if s == nil || s.store == nil {
		return nil
	}
	if limit <= 0 {
		limit = 60
	}
	if limit > 200 {
		limit = 200
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))

	nameSet := make(map[string]string)
	addName := func(name string) {
		n := strings.TrimSpace(name)
		if n == "" {
			return
		}
		low := strings.ToLower(n)
		if _, exists := nameSet[low]; !exists {
			nameSet[low] = n
		}
	}

	if s.store.PrimaryReader != nil {
		if raw, err := s.store.PrimaryReader.ReadFile("exd/root.exl"); err == nil && len(raw) > 0 {
			exl := sqpack.ReadEXLFile(raw)
			for _, e := range exl.Entries {
				addName(e.Name)
			}
		}
	}
	if s.store.SchemasFS != nil {
		if entries, err := fs.ReadDir(s.store.SchemasFS, "."); err == nil {
			for _, ent := range entries {
				if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".yml") {
					addName(strings.TrimSuffix(ent.Name(), ".yml"))
				}
			}
		}
	}

	var matched []string
	for low, orig := range nameSet {
		if kw == "" || strings.Contains(low, kw) {
			matched = append(matched, orig)
		}
	}
	sort.Strings(matched)
	if len(matched) > limit {
		matched = matched[:limit]
	}
	return matched
}

// QueryEXDSheet 按 EXDSchema 对齐字段名严格只读查询任意一张 EXD 数据表（兼容普通表与子行表）。
func (s *Service) QueryEXDSheet(opts EXDSheetQuery) (*EXDSheetQueryResult, error) {
	if s == nil || s.store == nil {
		return nil, fmt.Errorf("游戏数据服务未就绪")
	}
	sheetInput := strings.TrimSpace(opts.Sheet)
	if sheetInput == "" {
		return nil, fmt.Errorf("请指定要查询的数据表名 sheet")
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 25
	}
	if limit > 80 {
		limit = 80
	}
	offset := max(0, opts.Offset)

	reqLang := strings.TrimSpace(opts.Lang)
	if reqLang == "" {
		reqLang = s.DefaultTextSearchLang()
	}
	reader, langEnum, normCode := s.textSearchReaderAndLang(normalizeGlossaryLangCode(reqLang))
	if reader == nil {
		return nil, fmt.Errorf("未挂载语言 %q 对应的本地客户端", reqLang)
	}

	// 解析标准表名（大小写不敏感查找）
	sheetName := sheetInput
	if s.store.SchemasFS != nil {
		if _, err := fs.Stat(s.store.SchemasFS, sheetName+".yml"); err != nil {
			// 在表清单里大小写无关匹配真实名称
			for _, cand := range s.ListEXDSheets(sheetInput, 200) {
				if strings.EqualFold(cand, sheetInput) {
					sheetName = cand
					break
				}
			}
		}
	}

	exhBuf, err := reader.ReadFile("exd/" + strings.ToLower(sheetName) + ".exh")
	if err != nil {
		return nil, fmt.Errorf("读取数据表 %q 表头失败: %w", sheetName, err)
	}
	exh, err := sqpack.ReadEXHHeader(exhBuf)
	if err != nil {
		return nil, fmt.Errorf("解析数据表 %q EXH 失败: %w", sheetName, err)
	}

	// 对齐 Schema 字段名
	var flatNames []string
	if s.store.SchemasFS != nil {
		if names, err := sqpack.LoadSchemaFieldNames(s.store.SchemasFS, sheetName); err == nil {
			flatNames = names
		}
	}
	colMetas, colIndex := sqpack.AlignEXHColumns(exh, flatNames)
	colNames := make([]string, len(colMetas))
	for i, cm := range colMetas {
		if cm.Name != "" {
			colNames[i] = cm.Name
		} else {
			colNames[i] = fmt.Sprintf("Col%d", cm.Index)
		}
	}

	// 解析指定列裁剪
	selectedCols := make([]int, 0, len(opts.Columns))
	if len(opts.Columns) > 0 {
		seen := make(map[int]bool)
		for _, reqCol := range opts.Columns {
			reqCol = strings.TrimSpace(reqCol)
			if reqCol == "" {
				continue
			}
			if idx, ok := colIndex[reqCol]; ok && !seen[idx] {
				selectedCols = append(selectedCols, idx)
				seen[idx] = true
				continue
			}
			for ci, cn := range colNames {
				if strings.EqualFold(cn, reqCol) && !seen[ci] {
					selectedCols = append(selectedCols, ci)
					seen[ci] = true
					break
				}
			}
		}
	}

	// 解析按列筛选目标列号
	filterColIdx := -1
	filterField := strings.TrimSpace(opts.FilterField)
	filterVal := strings.ToLower(strings.TrimSpace(opts.FilterValue))
	if filterField != "" {
		if idx, ok := colIndex[filterField]; ok {
			filterColIdx = idx
		} else {
			for ci, cn := range colNames {
				if strings.EqualFold(cn, filterField) {
					filterColIdx = ci
					break
				}
			}
		}
		if filterColIdx < 0 {
			return nil, fmt.Errorf("表 %q 中未找到字段 %q，可用字段: %s", sheetName, filterField, strings.Join(colNames[:min(len(colNames), 30)], ", "))
		}
	}

	rowIDSet := make(map[int]bool, len(opts.RowIDs))
	for _, rid := range opts.RowIDs {
		rowIDSet[rid] = true
	}
	kw := strings.ToLower(strings.TrimSpace(opts.Keyword))

	rowMatches := func(row sqpack.Row) bool {
		if filterColIdx >= 0 {
			cellStr := strings.ToLower(formatEXDCellValue(row, filterColIdx, langEnum))
			if filterVal != "" && !strings.Contains(cellStr, filterVal) {
				return false
			}
		}
		if kw != "" {
			hit := false
			for ci := range row {
				if row[ci] == nil {
					continue
				}
				if strings.Contains(strings.ToLower(formatEXDCellValue(row, ci, langEnum)), kw) {
					hit = true
					break
				}
			}
			if !hit {
				return false
			}
		}
		return true
	}

	extractFields := func(row sqpack.Row) map[string]any {
		out := make(map[string]any)
		if len(selectedCols) > 0 {
			for _, ci := range selectedCols {
				if ci >= 0 && ci < len(colNames) {
					out[colNames[ci]] = sanitizeEXDFieldVal(row, ci, langEnum)
				}
			}
			return out
		}
		// 未指定列时，自动跳过零值/空字符串并限制最多 28 列以防超长宽表爆上下文
		written := 0
		for ci := range colNames {
			v := sanitizeEXDFieldVal(row, ci, langEnum)
			if isZeroEXDVal(v) {
				continue
			}
			out[colNames[ci]] = v
			written++
			if written >= 28 {
				break
			}
		}
		return out
	}

	res := &EXDSheetQueryResult{
		Sheet:      sheetName,
		Lang:       normCode,
		IsSubrow:   exh.Variant == sqpack.ExcelVariantSubrows,
		AllColumns: colNames,
	}

	if exh.Variant == sqpack.ExcelVariantSubrows {
		subMap, err := sqpack.LoadSubrowSheet(reader, sheetName, langEnum)
		if err != nil {
			return nil, fmt.Errorf("读取子行表 %q 失败: %w", sheetName, err)
		}
		var keys []int
		for rid := range subMap {
			keys = append(keys, rid)
		}
		sort.Ints(keys)
		totalRows := 0
		var allMatched []EXDSheetRow
		for _, rid := range keys {
			subs := subMap[rid]
			totalRows += len(subs)
			if len(rowIDSet) > 0 && !rowIDSet[rid] {
				continue
			}
			for _, sr := range subs {
				if !rowMatches(sr.Data) {
					continue
				}
				sid := int(sr.SubRowID)
				allMatched = append(allMatched, EXDSheetRow{
					RowID:    rid,
					SubRowID: &sid,
					Fields:   extractFields(sr.Data),
				})
			}
		}
		res.TotalRows = totalRows
		res.Matched = len(allMatched)
		if offset < len(allMatched) {
			end := min(len(allMatched), offset+limit)
			res.Rows = allMatched[offset:end]
		}
		return res, nil
	}

	sheetMap, err := sqpack.LoadSheetRows(reader, sheetName, langEnum, nil)
	if err != nil {
		return nil, fmt.Errorf("读取数据表 %q 失败: %w", sheetName, err)
	}
	keys := make([]int, 0, len(sheetMap))
	for rid := range sheetMap {
		keys = append(keys, rid)
	}
	sort.Ints(keys)
	res.TotalRows = len(keys)

	var allMatched []EXDSheetRow
	for _, rid := range keys {
		if len(rowIDSet) > 0 && !rowIDSet[rid] {
			continue
		}
		row := sheetMap[rid]
		if !rowMatches(row) {
			continue
		}
		allMatched = append(allMatched, EXDSheetRow{
			RowID:  rid,
			Fields: extractFields(row),
		})
	}
	res.Matched = len(allMatched)
	if offset < len(allMatched) {
		end := min(len(allMatched), offset+limit)
		res.Rows = allMatched[offset:end]
	}
	return res, nil
}

func formatEXDCellValue(row sqpack.Row, colIdx int, lang sqpack.Language) string {
	if colIdx < 0 || colIdx >= len(row) || row[colIdx] == nil {
		return ""
	}
	if b, ok := row[colIdx].([]byte); ok {
		return sqpack.DecodeSeStringDisplayForLang(b, lang, nil)
	}
	return fmt.Sprint(row[colIdx])
}

func sanitizeEXDFieldVal(row sqpack.Row, colIdx int, lang sqpack.Language) any {
	if colIdx < 0 || colIdx >= len(row) || row[colIdx] == nil {
		return nil
	}
	v := row[colIdx]
	if b, ok := v.([]byte); ok {
		v = sqpack.DecodeSeStringDisplayForLang(b, lang, nil)
	}
	if s, ok := v.(string); ok {
		if utf8.RuneCountInString(s) > 400 {
			rs := []rune(s)
			return string(rs[:400]) + "..."
		}
		return s
	}
	return v
}

func isZeroEXDVal(v any) bool {
	if v == nil {
		return true
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) == ""
	case bool:
		return !x
	case int:
		return x == 0
	case int8:
		return x == 0
	case int16:
		return x == 0
	case int32:
		return x == 0
	case int64:
		return x == 0
	case uint8:
		return x == 0
	case uint16:
		return x == 0
	case uint32:
		return x == 0
	case uint64:
		return x == 0
	case float32:
		return x == 0
	case float64:
		return x == 0
	default:
		return false
	}
}
