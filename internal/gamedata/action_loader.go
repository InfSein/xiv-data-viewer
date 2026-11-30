package gamedata

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

var actionNeededFields = []string{
	"Name", "Icon", "UnlockLink",
	"ActionCombo", "Cast100ms", "Recast100ms",
	"ActionCategory", "ClassJobLevel", "CastType",
	"EffectRange", "XAxisModifier",
	"PrimaryCostType", "PrimaryCostValue",
	"CooldownGroup", "MaxCharges",
	"ClassJobCategory", "ClassJob", "Range",
	"IsRoleAction", "IsPvP", "IsPlayerAction",
}

var classJobSkillNeededFields = []string{
	"Name", "Abbreviation", "ClassJobParent", "Role", "JobType",
	"UIPriority", "JobIndex", "BattleClassIndex", "DohDolJobIndex",
	"IsLimitedJob", "ClassJobCategory",
	"PvPBaseParamValue", "PvPActionSortRow", "ReplaceAction", "ReplaceActionPvP",
}

var traitNeededFields = []string{
	"Name", "Quest", "Icon", "ClassJob", "ClassJobCategory", "Level",
}

var craftActionNeededFields = []string{
	"Name", "Description", "QuestRequirement", "Icon",
	"ClassJobCategory", "ClassJobLevel", "Cost", "ClassJob", "Specialist",
}

var aozActionNeededFields = []string{"Action", "Rank"}

var aozActionTransientNeededFields = []string{"Description", "Number"}

type actionLoaderInput struct {
	appLang             i18n.Lang
	classJobs           *sqpack.SchemaSheet
	classJobsCn         *sqpack.SchemaSheet
	classJobsEn         *sqpack.SchemaSheet
	classJobsJa         *sqpack.SchemaSheet
	classJobCategories  *sqpack.SchemaSheet
	actionsPrimary      *sqpack.SchemaSheet
	actionsCn           *sqpack.SchemaSheet
	actionsEn           *sqpack.SchemaSheet
	actionsJa           *sqpack.SchemaSheet
	actionTransients    *sqpack.SchemaSheet
	actionCategories    *sqpack.SchemaSheet
	actionIndirections  *sqpack.SchemaSheet
	classJobActionUI    *sqpack.SchemaSubrowSheet
	replaceActions      *sqpack.SchemaSubrowSheet
	pvpActionSort       *sqpack.SchemaSubrowSheet
	pvpBaseParamValues  *sqpack.SchemaSheet
	traitsPrimary       *sqpack.SchemaSheet
	traitsCn            *sqpack.SchemaSheet
	traitsEn            *sqpack.SchemaSheet
	traitsJa            *sqpack.SchemaSheet
	traitTransients     *sqpack.SchemaSheet
	craftActionsPrimary *sqpack.SchemaSheet
	craftActionsCn      *sqpack.SchemaSheet
	craftActionsEn      *sqpack.SchemaSheet
	craftActionsJa      *sqpack.SchemaSheet
	aozActions          *sqpack.SchemaSheet
	aozTransients       *sqpack.SchemaSheet
	questNameByID       map[int]string
}

type actionIndices struct {
	jobs       []JobSkillGroup
	rosterByID map[int]*JobSkillRoster
	actions    []JobActionEntry
	actionByID map[int]JobActionEntry
}

// actionDefaultEvalLevel 为技能说明动态条件求值使用的满级基准等级。
const actionDefaultEvalLevel = 100

// EvalActionDescription 解析并求值 ActionTransient.Description 中嵌套的 <If(...)>...<Else/>...</If> 条件标签。
// PlayerParameter(68) 映射为职业 ID，PlayerParameter(69) 与 PlayerParameter(72) 映射为角色等级。
func EvalActionDescription(raw string, jobID, level int) string {
	if raw == "" || !strings.Contains(raw, "<If(") {
		return strings.TrimSpace(raw)
	}
	if level <= 0 {
		level = actionDefaultEvalLevel
	}
	out, _ := evalIfBlock(raw, 0, jobID, level, false)
	return strings.TrimSpace(out)
}

func evalIfBlock(s string, pos int, jobID, level int, stopAtBranch bool) (string, int) {
	var b strings.Builder
	n := len(s)
	for pos < n {
		if stopAtBranch {
			if strings.HasPrefix(s[pos:], "<Else/>") || strings.HasPrefix(s[pos:], "</If>") {
				return b.String(), pos
			}
		}
		if strings.HasPrefix(s[pos:], "<If(") {
			condEnd := findMatchingCloseTag(s, pos+4)
			if condEnd < 0 {
				// 格式异常时按字面输出剩余文本，避免死循环
				b.WriteString(s[pos:])
				return b.String(), n
			}
			condExpr := s[pos+4 : condEnd]
			// 跳过 ")>"
			bodyStart := condEnd + 2
			thenStr, nextPos := evalIfBlock(s, bodyStart, jobID, level, true)
			elseStr := ""
			if strings.HasPrefix(s[nextPos:], "<Else/>") {
				elseStr, nextPos = evalIfBlock(s, nextPos+len("<Else/>"), jobID, level, true)
			}
			if strings.HasPrefix(s[nextPos:], "</If>") {
				nextPos += len("</If>")
			}
			if evalActionCondition(condExpr, jobID, level) {
				b.WriteString(thenStr)
			} else {
				b.WriteString(elseStr)
			}
			pos = nextPos
			continue
		}
		// 跳过孤立残留标签
		if strings.HasPrefix(s[pos:], "<Else/>") {
			pos += len("<Else/>")
			continue
		}
		if strings.HasPrefix(s[pos:], "</If>") {
			pos += len("</If>")
			continue
		}
		// 批量推进到下一个 '<'，提升扫描性能
		nextLT := strings.IndexByte(s[pos+1:], '<')
		if nextLT < 0 {
			b.WriteString(s[pos:])
			return b.String(), n
		}
		b.WriteString(s[pos : pos+1+nextLT])
		pos = pos + 1 + nextLT
	}
	return b.String(), pos
}

// findMatchingCloseTag 定位 "<If(" 后与之匹配的 ")>" 中 ')' 的字节偏移。
func findMatchingCloseTag(s string, start int) int {
	depth := 1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				if i+1 < len(s) && s[i+1] == '>' {
					return i
				}
				return -1
			}
		}
	}
	return -1
}

func evalActionCondition(expr string, jobID, level int) bool {
	expr = strings.TrimSpace(expr)
	lp := strings.IndexByte(expr, '(')
	if lp <= 0 || !strings.HasSuffix(expr, ")") {
		return evalActionExprVal(expr, jobID, level) != 0
	}
	op := strings.TrimSpace(expr[:lp])
	inner := expr[lp+1 : len(expr)-1]
	args := splitTopLevelComma(inner)
	if len(args) != 2 {
		return evalActionExprVal(expr, jobID, level) != 0
	}
	lhs := evalActionExprVal(args[0], jobID, level)
	rhs := evalActionExprVal(args[1], jobID, level)
	switch op {
	case "Equal":
		return lhs == rhs
	case "NotEqual":
		return lhs != rhs
	case "GreaterThanOrEqualTo":
		return lhs >= rhs
	case "GreaterThan":
		return lhs > rhs
	case "LessThanOrEqualTo":
		return lhs <= rhs
	case "LessThan":
		return lhs < rhs
	default:
		return false
	}
}

func splitTopLevelComma(s string) []string {
	var out []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(s[start:]))
	return out
}

func evalActionExprVal(expr string, jobID, level int) int {
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "PlayerParameter(") && strings.HasSuffix(expr, ")") {
		idx, err := strconv.Atoi(strings.TrimSpace(expr[len("PlayerParameter(") : len(expr)-1]))
		if err != nil {
			return 0
		}
		switch idx {
		case 68:
			return jobID
		case 69, 72:
			return level
		default:
			return 0
		}
	}
	v, err := strconv.Atoi(expr)
	if err != nil {
		return 0
	}
	return v
}

// classifyJobRoleGroup 将 ClassJob 的职能/类型字段归类为 8 个标准职业分组。
func classifyJobRoleGroup(jobType, role, dohDolIdx, cjcID int, isLimited bool) string {
	if isLimited {
		return JobRoleLimited
	}
	if dohDolIdx >= 0 {
		if cjcID == 32 {
			return JobRoleGatherer
		}
		return JobRoleCrafter
	}
	switch jobType {
	case 1:
		return JobRoleTank
	case 2, 6:
		return JobRoleHealer
	case 3:
		return JobRoleMelee
	case 4:
		return JobRoleRanged
	case 5:
		return JobRoleCaster
	}
	switch role {
	case 1:
		return JobRoleTank
	case 4:
		return JobRoleHealer
	case 2:
		return JobRoleMelee
	case 3:
		return JobRoleCaster
	}
	return JobRoleMelee
}

func jobRoleGroupOrder(group string) int {
	switch group {
	case JobRoleTank:
		return 1
	case JobRoleHealer:
		return 2
	case JobRoleMelee:
		return 3
	case JobRoleRanged:
		return 4
	case JobRoleCaster:
		return 5
	case JobRoleLimited:
		return 6
	case JobRoleCrafter:
		return 7
	case JobRoleGatherer:
		return 8
	default:
		return 99
	}
}

// formatActionCost 将 Action.PrimaryCostType/PrimaryCostValue 格式化为可读的通用资源消耗文案。
func formatActionCost(costType, costVal int, isPvP bool, appLang i18n.Lang) string {
	switch costType {
	case 3:
		if costVal > 0 {
			return fmt.Sprintf("%d MP", costVal*100)
		}
	case 4:
		if costVal > 0 {
			return i18n.Tf(appLang, "actions.cost_all_mp_min", "min", fmt.Sprintf("%d", costVal*100))
		}
		return i18n.T(appLang, "actions.cost_all_mp")
	case 7:
		if costVal > 0 {
			return fmt.Sprintf("%d GP", costVal)
		}
	case 8:
		if costVal > 0 {
			return fmt.Sprintf("%d CP", costVal)
		}
	case 51:
		if costVal > 0 {
			return fmt.Sprintf("%d MP", costVal)
		}
	case 1:
		if costVal > 0 {
			return fmt.Sprintf("%d%% HP", costVal)
		}
	case 105:
		if isPvP && costVal > 0 {
			return fmt.Sprintf("%d HP", costVal)
		}
	}
	return ""
}

// computeEffectiveRange 根据 Action.Range 与职业类型换算展示用有效距离（米）。
// 在游戏数据中 Range == -1 表示采用职业默认武器射程：远程物理职业为 25 米，近战与其他职业为 3 米。
func computeEffectiveRange(rawRange, jobID, jobType int) int {
	if rawRange >= 0 {
		return rawRange
	}
	if jobType == 4 || jobID == 5 || jobID == 23 || jobID == 31 || jobID == 38 {
		return 25
	}
	return 3
}

// titleCaseEnglishName 将 FF14 ClassJob 英文表中的全小写职业名（如 "bard"、"dark knight"）转为标准首字母大写格式。
func titleCaseEnglishName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) == 0 {
			continue
		}
		if w[0] >= 'a' && w[0] <= 'z' {
			words[i] = string(w[0]-32) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

func buildActionData(in actionLoaderInput) actionIndices {
	in.appLang = resolveAppLang(in.appLang)
	out := actionIndices{
		rosterByID: make(map[int]*JobSkillRoster),
		actionByID: make(map[int]JobActionEntry),
	}
	if in.classJobs == nil || len(in.classJobs.Rows) == 0 || in.actionsPrimary == nil || len(in.actionsPrimary.Rows) == 0 {
		return out
	}

	// 1. 解析全部 ClassJob 元数据并筛选出可玩主职业（排除冒险者 ID=0 与已被特职继承的纯基职）
	type rawJobMeta struct {
		id              int
		namePrimary     string
		nameZh          string
		nameEn          string
		nameJa          string
		abbr            string
		parentID        int
		role            int
		jobType         int
		uiPriority      int
		jobIndex        int
		battleIdx       int
		dohDolIdx       int
		isLimited       bool
		cjcID           int
		pvpSortRow      int
		pvpBaseParamID  int
		replacePvPRowID int
	}

	allJobs := make(map[int]rawJobMeta, len(in.classJobs.Rows))
	hasChildJob := make(map[int]bool)
	for id, row := range in.classJobs.Rows {
		if id <= 0 {
			continue
		}
		name := strings.TrimSpace(in.classJobs.Str(row, "Name"))
		abbr := strings.TrimSpace(in.classJobs.Str(row, "Abbreviation"))
		if name == "" || abbr == "" {
			continue
		}
		parentID := in.classJobs.Int(row, "ClassJobParent")
		if parentID > 0 && parentID != id {
			hasChildJob[parentID] = true
		}
		meta := rawJobMeta{
			id:              id,
			namePrimary:     name,
			abbr:            abbr,
			parentID:        parentID,
			role:            in.classJobs.Int(row, "Role"),
			jobType:         in.classJobs.Int(row, "JobType"),
			uiPriority:      in.classJobs.Int(row, "UIPriority"),
			jobIndex:        in.classJobs.Int(row, "JobIndex"),
			battleIdx:       in.classJobs.Int(row, "BattleClassIndex"),
			dohDolIdx:       in.classJobs.Int(row, "DohDolJobIndex"),
			isLimited:       in.classJobs.Bool(row, "IsLimitedJob"),
			cjcID:           in.classJobs.Int(row, "ClassJobCategory"),
			pvpSortRow:      in.classJobs.Int(row, "PvPActionSortRow"),
			pvpBaseParamID:  in.classJobs.Int(row, "PvPBaseParamValue"),
			replacePvPRowID: in.classJobs.Int(row, "ReplaceActionPvP"),
		}
		if in.classJobsCn != nil {
			if r, ok := in.classJobsCn.Rows[id]; ok {
				meta.nameZh = strings.TrimSpace(in.classJobsCn.Str(r, "Name"))
			}
		}
		if in.classJobsEn != nil {
			if r, ok := in.classJobsEn.Rows[id]; ok {
				meta.nameEn = titleCaseEnglishName(in.classJobsEn.Str(r, "Name"))
			}
		}
		if in.appLang == i18n.LangEN {
			meta.namePrimary = titleCaseEnglishName(meta.namePrimary)
		}
		if in.classJobsJa != nil {
			if r, ok := in.classJobsJa.Rows[id]; ok {
				meta.nameJa = strings.TrimSpace(in.classJobsJa.Str(r, "Name"))
			}
		}
		allJobs[id] = meta
	}

	// 可玩主职业列表：排除有子特职的纯基职（剑术师/格斗家/斧术师/枪术师/弓箭手/幻术师/咒术师/秘术师/双剑师），
	// 它们的技能会自动完整归集到对应特职的「职业技能」分组内展示。
	var playableJobs []rawJobMeta
	for _, meta := range allJobs {
		if hasChildJob[meta.id] && meta.jobIndex == 0 && meta.dohDolIdx < 0 {
			continue
		}
		playableJobs = append(playableJobs, meta)
	}
	sort.Slice(playableJobs, func(i, j int) bool {
		gi := jobRoleGroupOrder(classifyJobRoleGroup(playableJobs[i].jobType, playableJobs[i].role, playableJobs[i].dohDolIdx, playableJobs[i].cjcID, playableJobs[i].isLimited))
		gj := jobRoleGroupOrder(classifyJobRoleGroup(playableJobs[j].jobType, playableJobs[j].role, playableJobs[j].dohDolIdx, playableJobs[j].cjcID, playableJobs[j].isLimited))
		if gi != gj {
			return gi < gj
		}
		if playableJobs[i].uiPriority != playableJobs[j].uiPriority {
			return playableJobs[i].uiPriority < playableJobs[j].uiPriority
		}
		return playableJobs[i].id < playableJobs[j].id
	})

	// 2. 辅助查找表：ActionCategory、ClassJobCategory 适用性、ActionIndirection、ClassJobActionUI、AozAction
	actionCatName := make(map[int]string)
	if in.actionCategories != nil {
		for id, row := range in.actionCategories.Rows {
			if n := strings.TrimSpace(in.actionCategories.Str(row, "Name")); n != "" {
				actionCatName[id] = n
			}
		}
	}

	cjcAllows := func(cjcID int, abbr string) bool {
		if cjcID <= 0 || abbr == "" || in.classJobCategories == nil {
			return false
		}
		row, ok := in.classJobCategories.Rows[cjcID]
		if !ok {
			return false
		}
		return in.classJobCategories.Bool(row, abbr)
	}
	cjcName := func(cjcID int) string {
		if cjcID <= 0 || in.classJobCategories == nil {
			return ""
		}
		if row, ok := in.classJobCategories.Rows[cjcID]; ok {
			return strings.TrimSpace(in.classJobCategories.Str(row, "Name"))
		}
		return ""
	}

	// ActionIndirection：记录各职业无法直接拖到热键栏的触发/替换衍生技能（如吟游诗人「爆破箭」）
	indByJob := make(map[int][]int)
	prevActionByID := make(map[int]int)
	if in.actionIndirections != nil {
		indIDs := make([]int, 0, len(in.actionIndirections.Rows))
		for id := range in.actionIndirections.Rows {
			indIDs = append(indIDs, id)
		}
		sort.Ints(indIDs)
		for _, id := range indIDs {
			row := in.actionIndirections.Rows[id]
			jobID := in.actionIndirections.Int(row, "ClassJob")
			actID := in.actionIndirections.Int(row, "Name")
			prevID := in.actionIndirections.Int(row, "PreviousComboAction")
			if jobID > 0 && actID > 0 {
				indByJob[jobID] = append(indByJob[jobID], actID)
				if prevID > 0 && prevActionByID[actID] == 0 {
					prevActionByID[actID] = prevID
				}
			}
		}
	}

	// ClassJobActionUI：记录技能上下级替换关系（如毒咬箭 <-> 烈毒咬箭）
	upgradesFrom := make(map[int]int)
	upgradesTo := make(map[int]int)
	if in.classJobActionUI != nil {
		for _, subs := range in.classJobActionUI.Rows {
			for _, sub := range subs {
				baseID := in.classJobActionUI.Int(sub.Data, "BaseAction")
				upgID := in.classJobActionUI.Int(sub.Data, "UpgradeAction")
				if baseID > 0 && upgID > 0 && baseID != upgID {
					if upgradesFrom[upgID] == 0 {
						upgradesFrom[upgID] = baseID
					}
					if upgradesTo[baseID] == 0 {
						upgradesTo[baseID] = upgID
					}
				}
			}
		}
	}

	// 青魔法师图鉴元数据（编号、星级、风味说明）
	type aozMeta struct {
		number int
		rank   int
		lore   string
	}
	aozByAction := make(map[int]aozMeta)
	if in.aozActions != nil {
		for id, row := range in.aozActions.Rows {
			actID := in.aozActions.Int(row, "Action")
			if actID <= 0 {
				continue
			}
			m := aozMeta{rank: in.aozActions.Int(row, "Rank")}
			if in.aozTransients != nil {
				if tr, ok := in.aozTransients.Rows[id]; ok {
					m.number = in.aozTransients.Int(tr, "Number")
					m.lore = strings.TrimSpace(in.aozTransients.Str(tr, "Description"))
				}
			}
			aozByAction[actID] = m
		}
	}

	// 预先将 Action 按常见分组索引，避免对每个职业重复扫描全量 4 万行 Action 表
	pveActionsByJob := make(map[int][]int)
	var pveRoleActions []int
	var pvpRoleActions []int
	for actID, row := range in.actionsPrimary.Rows {
		if actID <= 0 {
			continue
		}
		if strings.TrimSpace(in.actionsPrimary.Str(row, "Name")) == "" {
			continue
		}
		isPlayer := in.actionsPrimary.Bool(row, "IsPlayerAction")
		isPvP := in.actionsPrimary.Bool(row, "IsPvP")
		isRole := in.actionsPrimary.Bool(row, "IsRoleAction")
		if isRole {
			if isPvP {
				pvpRoleActions = append(pvpRoleActions, actID)
			} else if isPlayer {
				pveRoleActions = append(pveRoleActions, actID)
			}
			continue
		}
		if isPlayer && !isPvP {
			jobID := in.actionsPrimary.Int(row, "ClassJob")
			if jobID > 0 {
				pveActionsByJob[jobID] = append(pveActionsByJob[jobID], actID)
			}
		}
	}

	craftActionsByJob := make(map[int][]int)
	if in.craftActionsPrimary != nil {
		for id, row := range in.craftActionsPrimary.Rows {
			if id <= 0 || strings.TrimSpace(in.craftActionsPrimary.Str(row, "Name")) == "" {
				continue
			}
			jobID := in.craftActionsPrimary.Int(row, "ClassJob")
			if jobID > 0 {
				craftActionsByJob[jobID] = append(craftActionsByJob[jobID], id)
			}
		}
	}

	traitsByJob := make(map[int][]int)
	if in.traitsPrimary != nil {
		for id, row := range in.traitsPrimary.Rows {
			if id <= 0 || strings.TrimSpace(in.traitsPrimary.Str(row, "Name")) == "" {
				continue
			}
			jobID := in.traitsPrimary.Int(row, "ClassJob")
			if jobID > 0 {
				traitsByJob[jobID] = append(traitsByJob[jobID], id)
			}
		}
	}

	// 构建单条普通 Action 记录（惰性缓存于 out.actionByID）
	ensureActionEntry := func(actID int, defaultJobID int, isDerived bool) (JobActionEntry, bool) {
		if existing, ok := out.actionByID[actID]; ok {
			if isDerived && !existing.IsPlayerAction && !existing.IsRoleAction {
				existing.IsDerived = true
			}
			if existing.PrimaryJobID <= 0 && defaultJobID > 0 {
				existing.PrimaryJobID = defaultJobID
			}
			out.actionByID[actID] = existing
			return existing, true
		}
		row, ok := in.actionsPrimary.Rows[actID]
		if !ok {
			return JobActionEntry{}, false
		}
		namePrimary := strings.TrimSpace(in.actionsPrimary.Str(row, "Name"))
		if namePrimary == "" {
			return JobActionEntry{}, false
		}
		nameZh, nameEn, nameJa := "", "", ""
		if in.actionsCn != nil {
			if r, ok := in.actionsCn.Rows[actID]; ok {
				nameZh = strings.TrimSpace(in.actionsCn.Str(r, "Name"))
			}
		}
		if in.actionsEn != nil {
			if r, ok := in.actionsEn.Rows[actID]; ok {
				nameEn = strings.TrimSpace(in.actionsEn.Str(r, "Name"))
			}
		}
		if in.actionsJa != nil {
			if r, ok := in.actionsJa.Rows[actID]; ok {
				nameJa = strings.TrimSpace(in.actionsJa.Str(r, "Name"))
			}
		}

		rawDesc := ""
		if in.actionTransients != nil {
			if tr, ok := in.actionTransients.Rows[actID]; ok {
				rawDesc = strings.TrimSpace(in.actionTransients.Str(tr, "Description"))
			}
		}

		jobID := in.actionsPrimary.Int(row, "ClassJob")
		evalJobID := defaultJobID
		if evalJobID <= 0 {
			evalJobID = jobID
		}
		jobType := 0
		jobName := ""
		if jm, ok := allJobs[jobID]; ok {
			jobType = jm.jobType
			jobName = jm.namePrimary
		} else if jm, ok := allJobs[defaultJobID]; ok {
			jobType = jm.jobType
		}

		catID := in.actionsPrimary.Int(row, "ActionCategory")
		cjcID := in.actionsPrimary.Int(row, "ClassJobCategory")
		rawRange := in.actionsPrimary.Int(row, "Range")
		costType := in.actionsPrimary.Int(row, "PrimaryCostType")
		costVal := in.actionsPrimary.Int(row, "PrimaryCostValue")
		isPvP := in.actionsPrimary.Bool(row, "IsPvP")
		isPlayer := in.actionsPrimary.Bool(row, "IsPlayerAction")
		isRoleAction := in.actionsPrimary.Bool(row, "IsRoleAction")

		unlockID := in.actionsPrimary.Int(row, "UnlockLink")
		unlockName := ""
		if unlockID > 0 && in.questNameByID != nil {
			unlockName = in.questNameByID[unlockID]
			if unlockName == "" {
				unlockID = 0
			}
		}

		aoz := aozByAction[actID]
		entry := JobActionEntry{
			ID:               actID,
			Source:           "action",
			NameCn:           namePrimary,
			NameZh:           nameZh,
			NameEn:           nameEn,
			NameJa:           nameJa,
			IconID:           in.actionsPrimary.Int(row, "Icon"),
			RawDescription:   rawDesc,
			Description:      EvalActionDescription(rawDesc, evalJobID, actionDefaultEvalLevel),
			ClassJobID:       jobID,
			ClassJobName:     jobName,
			ClassJobCategory: cjcName(cjcID),
			CategoryID:       catID,
			CategoryName:     actionCatName[catID],
			Level:            in.actionsPrimary.Int(row, "ClassJobLevel"),
			IsPvP:            isPvP,
			IsRoleAction:     isRoleAction,
			IsPlayerAction:   isPlayer,
			IsDerived:        isDerived || (!isPlayer && !isRoleAction),
			CastTime100ms:    in.actionsPrimary.Int(row, "Cast100ms"),
			RecastTime100ms:  in.actionsPrimary.Int(row, "Recast100ms"),
			MaxCharges:       in.actionsPrimary.Int(row, "MaxCharges"),
			Range:            rawRange,
			EffectiveRange:   computeEffectiveRange(rawRange, evalJobID, jobType),
			EffectRange:      in.actionsPrimary.Int(row, "EffectRange"),
			CastType:         in.actionsPrimary.Int(row, "CastType"),
			XAxisModifier:    in.actionsPrimary.Int(row, "XAxisModifier"),
			PrimaryCostType:  costType,
			PrimaryCostValue: costVal,
			CostLabel:        formatActionCost(costType, costVal, isPvP, in.appLang),
			CooldownGroup:    in.actionsPrimary.Int(row, "CooldownGroup"),
			ActionComboID:    in.actionsPrimary.Int(row, "ActionCombo"),
			PreviousActionID: prevActionByID[actID],
			UpgradesFromID:   upgradesFrom[actID],
			UpgradesToID:     upgradesTo[actID],
			UnlockQuestID:    unlockID,
			UnlockQuestName:  unlockName,
			AozNumber:        aoz.number,
			AozRank:          aoz.rank,
			AozLore:          aoz.lore,
			PrimaryJobID:     defaultJobID,
		}
		out.actionByID[actID] = entry
		return entry, true
	}

	// 构建单条制作技能 CraftAction 记录（ID 在 100000+，与 Action 天然互斥）
	ensureCraftEntry := func(craftID int, jobID int) (JobActionEntry, bool) {
		if existing, ok := out.actionByID[craftID]; ok {
			return existing, true
		}
		if in.craftActionsPrimary == nil {
			return JobActionEntry{}, false
		}
		row, ok := in.craftActionsPrimary.Rows[craftID]
		if !ok {
			return JobActionEntry{}, false
		}
		namePrimary := strings.TrimSpace(in.craftActionsPrimary.Str(row, "Name"))
		if namePrimary == "" {
			return JobActionEntry{}, false
		}
		nameZh, nameEn, nameJa := "", "", ""
		if in.craftActionsCn != nil {
			if r, ok := in.craftActionsCn.Rows[craftID]; ok {
				nameZh = strings.TrimSpace(in.craftActionsCn.Str(r, "Name"))
			}
		}
		if in.craftActionsEn != nil {
			if r, ok := in.craftActionsEn.Rows[craftID]; ok {
				nameEn = strings.TrimSpace(in.craftActionsEn.Str(r, "Name"))
			}
		}
		if in.craftActionsJa != nil {
			if r, ok := in.craftActionsJa.Rows[craftID]; ok {
				nameJa = strings.TrimSpace(in.craftActionsJa.Str(r, "Name"))
			}
		}

		rawDesc := strings.TrimSpace(in.craftActionsPrimary.Str(row, "Description"))
		cost := in.craftActionsPrimary.Int(row, "Cost")
		costLabel := ""
		if cost > 0 {
			costLabel = fmt.Sprintf("%d CP", cost)
		}
		cjcID := in.craftActionsPrimary.Int(row, "ClassJobCategory")
		unlockID := in.craftActionsPrimary.Int(row, "QuestRequirement")
		unlockName := ""
		if unlockID > 0 && in.questNameByID != nil {
			unlockName = in.questNameByID[unlockID]
			if unlockName == "" {
				unlockID = 0
			}
		}
		jobName := ""
		if jm, ok := allJobs[jobID]; ok {
			jobName = jm.namePrimary
		}

		entry := JobActionEntry{
			ID:               craftID,
			Source:           "craft",
			NameCn:           namePrimary,
			NameZh:           nameZh,
			NameEn:           nameEn,
			NameJa:           nameJa,
			IconID:           in.craftActionsPrimary.Int(row, "Icon"),
			RawDescription:   rawDesc,
			Description:      EvalActionDescription(rawDesc, jobID, actionDefaultEvalLevel),
			ClassJobID:       jobID,
			ClassJobName:     jobName,
			ClassJobCategory: cjcName(cjcID),
			CategoryID:       7,
			CategoryName:     actionCatName[7],
			Level:            in.craftActionsPrimary.Int(row, "ClassJobLevel"),
			IsPlayerAction:   true,
			IsSpecialist:     in.craftActionsPrimary.Bool(row, "Specialist"),
			PrimaryCostType:  8,
			PrimaryCostValue: cost,
			CostLabel:        costLabel,
			UnlockQuestID:    unlockID,
			UnlockQuestName:  unlockName,
			PrimaryJobID:     jobID,
		}
		out.actionByID[craftID] = entry
		return entry, true
	}

	sortActionIDsByLevel := func(ids []int, isBLU bool) {
		sort.Slice(ids, func(i, j int) bool {
			ai := out.actionByID[ids[i]]
			aj := out.actionByID[ids[j]]
			if isBLU {
				if ai.AozNumber != aj.AozNumber {
					if ai.AozNumber == 0 {
						return false
					}
					if aj.AozNumber == 0 {
						return true
					}
					return ai.AozNumber < aj.AozNumber
				}
			}
			if ai.Level != aj.Level {
				return ai.Level < aj.Level
			}
			return ai.ID < aj.ID
		})
	}

	appendApplicableJob := func(actID, jobID int) {
		entry, ok := out.actionByID[actID]
		if !ok {
			return
		}
		for _, id := range entry.ApplicableJobs {
			if id == jobID {
				return
			}
		}
		entry.ApplicableJobs = append(entry.ApplicableJobs, jobID)
		out.actionByID[actID] = entry
	}

	// 3. 为每个可玩职业构建完整的 PvE + PvP 技能组清单
	out.jobs = make([]JobSkillGroup, 0, len(playableJobs))
	for _, jm := range playableJobs {
		roleGroup := classifyJobRoleGroup(jm.jobType, jm.role, jm.dohDolIdx, jm.cjcID, jm.isLimited)
		parentID := 0
		parentName := ""
		if jm.parentID > 0 && jm.parentID != jm.id {
			parentID = jm.parentID
			if pm, ok := allJobs[parentID]; ok {
				parentName = pm.namePrimary
			}
		}

		pvpHaste := 0
		if jm.pvpBaseParamID > 0 && in.pvpBaseParamValues != nil {
			if pbRow, ok := in.pvpBaseParamValues.Rows[jm.pvpBaseParamID]; ok {
				rate := in.pvpBaseParamValues.Int(pbRow, "Unknown2")
				if rate > 0 && rate < 100 {
					pvpHaste = 100 - rate
				}
			}
		}

		roster := &JobSkillRoster{
			Job: JobSkillGroup{
				ID:              jm.id,
				NameCn:          jm.namePrimary,
				NameZh:          jm.nameZh,
				NameEn:          jm.nameEn,
				NameJa:          jm.nameJa,
				Abbreviation:    jm.abbr,
				IconID:          62100 + jm.id,
				ParentID:        parentID,
				ParentNameCn:    parentName,
				RoleGroup:       roleGroup,
				UIPriority:      jm.uiPriority,
				IsLimited:       jm.isLimited,
				HasPvP:          jm.pvpSortRow > 0,
				PvPHastePercent: pvpHaste,
			},
		}

		// 3.1 PvE 基础职业技能（若存在基职，需校验 ClassJobCategory 以正确过滤秘术师→学者仅继承「复生」）
		seenPvE := make(map[int]bool)
		if parentID > 0 {
			for _, actID := range pveActionsByJob[parentID] {
				row := in.actionsPrimary.Rows[actID]
				if cjcID := in.actionsPrimary.Int(row, "ClassJobCategory"); cjcID > 0 && !cjcAllows(cjcID, jm.abbr) {
					continue
				}
				if _, ok := ensureActionEntry(actID, jm.id, false); ok && !seenPvE[actID] {
					seenPvE[actID] = true
					roster.PvEBaseActions = append(roster.PvEBaseActions, actID)
					appendApplicableJob(actID, jm.id)
				}
			}
			for _, actID := range indByJob[parentID] {
				row, ok := in.actionsPrimary.Rows[actID]
				if !ok || in.actionsPrimary.Bool(row, "IsPvP") {
					continue
				}
				if cjcID := in.actionsPrimary.Int(row, "ClassJobCategory"); cjcID > 0 && !cjcAllows(cjcID, jm.abbr) {
					continue
				}
				if _, ok := ensureActionEntry(actID, jm.id, true); ok && !seenPvE[actID] {
					seenPvE[actID] = true
					roster.PvEBaseActions = append(roster.PvEBaseActions, actID)
					appendApplicableJob(actID, jm.id)
				}
			}
			sortActionIDsByLevel(roster.PvEBaseActions, false)
		}

		// 3.2 PvE 特职/职业技能（能工巧匠同时合并 CraftAction 与 Action）
		for _, actID := range pveActionsByJob[jm.id] {
			if _, ok := ensureActionEntry(actID, jm.id, false); ok && !seenPvE[actID] {
				seenPvE[actID] = true
				roster.PvEJobActions = append(roster.PvEJobActions, actID)
				appendApplicableJob(actID, jm.id)
			}
		}
		for _, actID := range indByJob[jm.id] {
			row, ok := in.actionsPrimary.Rows[actID]
			if !ok || in.actionsPrimary.Bool(row, "IsPvP") {
				continue
			}
			if _, ok := ensureActionEntry(actID, jm.id, true); ok && !seenPvE[actID] {
				seenPvE[actID] = true
				roster.PvEJobActions = append(roster.PvEJobActions, actID)
				appendApplicableJob(actID, jm.id)
			}
		}
		for _, craftID := range craftActionsByJob[jm.id] {
			if _, ok := ensureCraftEntry(craftID, jm.id); ok && !seenPvE[craftID] {
				seenPvE[craftID] = true
				roster.PvEJobActions = append(roster.PvEJobActions, craftID)
				appendApplicableJob(craftID, jm.id)
			}
		}
		sortActionIDsByLevel(roster.PvEJobActions, jm.abbr == "BLU")

		// 3.3 PvE 职能技能
		for _, actID := range pveRoleActions {
			row := in.actionsPrimary.Rows[actID]
			if !cjcAllows(in.actionsPrimary.Int(row, "ClassJobCategory"), jm.abbr) {
				continue
			}
			if _, ok := ensureActionEntry(actID, jm.id, false); ok {
				roster.PvERoleActions = append(roster.PvERoleActions, actID)
				appendApplicableJob(actID, jm.id)
			}
		}
		sortActionIDsByLevel(roster.PvERoleActions, false)

		// 3.4 职业特性（含基职 + 特职，按 ClassJobCategory 过滤）
		if in.traitsPrimary != nil {
			var traitIDs []int
			if parentID > 0 {
				for _, tid := range traitsByJob[parentID] {
					row := in.traitsPrimary.Rows[tid]
					if cjcID := in.traitsPrimary.Int(row, "ClassJobCategory"); cjcID > 0 && !cjcAllows(cjcID, jm.abbr) {
						continue
					}
					traitIDs = append(traitIDs, tid)
				}
			}
			traitIDs = append(traitIDs, traitsByJob[jm.id]...)
			seenTrait := make(map[int]bool, len(traitIDs))
			for _, tid := range traitIDs {
				if seenTrait[tid] {
					continue
				}
				seenTrait[tid] = true
				row := in.traitsPrimary.Rows[tid]
				tName := strings.TrimSpace(in.traitsPrimary.Str(row, "Name"))
				if tName == "" {
					continue
				}
				tZh, tEn, tJa := "", "", ""
				if in.traitsCn != nil {
					if r, ok := in.traitsCn.Rows[tid]; ok {
						tZh = strings.TrimSpace(in.traitsCn.Str(r, "Name"))
					}
				}
				if in.traitsEn != nil {
					if r, ok := in.traitsEn.Rows[tid]; ok {
						tEn = strings.TrimSpace(in.traitsEn.Str(r, "Name"))
					}
				}
				if in.traitsJa != nil {
					if r, ok := in.traitsJa.Rows[tid]; ok {
						tJa = strings.TrimSpace(in.traitsJa.Str(r, "Name"))
					}
				}
				tDesc := ""
				if in.traitTransients != nil {
					if tr, ok := in.traitTransients.Rows[tid]; ok {
						tDesc = EvalActionDescription(strings.TrimSpace(in.traitTransients.Str(tr, "Description")), jm.id, actionDefaultEvalLevel)
					}
				}
				qID := in.traitsPrimary.Int(row, "Quest")
				qName := ""
				if qID > 0 && in.questNameByID != nil {
					qName = in.questNameByID[qID]
					if qName == "" {
						qID = 0
					}
				}
				tJobID := in.traitsPrimary.Int(row, "ClassJob")
				tJobName := ""
				if tjm, ok := allJobs[tJobID]; ok {
					tJobName = tjm.namePrimary
				}
				roster.PvETraits = append(roster.PvETraits, JobTraitEntry{
					ID:               tid,
					NameCn:           tName,
					NameZh:           tZh,
					NameEn:           tEn,
					NameJa:           tJa,
					IconID:           in.traitsPrimary.Int(row, "Icon"),
					Description:      tDesc,
					Level:            in.traitsPrimary.Int(row, "Level"),
					ClassJobID:       tJobID,
					ClassJobName:     tJobName,
					ClassJobCategory: cjcName(in.traitsPrimary.Int(row, "ClassJobCategory")),
					UnlockQuestID:    qID,
					UnlockQuestName:  qName,
				})
			}
			sort.Slice(roster.PvETraits, func(i, j int) bool {
				if roster.PvETraits[i].Level != roster.PvETraits[j].Level {
					return roster.PvETraits[i].Level < roster.PvETraits[j].Level
				}
				return roster.PvETraits[i].ID < roster.PvETraits[j].ID
			})
		}

		// 3.5 PvP 技能组（一般技能 / 极限技相关 / 共通技能 / 职能技能）
		if jm.pvpSortRow > 0 && in.pvpActionSort != nil {
			// 先解析该职业的 ReplaceActionPvP，将衍生技关联回来源技能并识别极限技衍生技能
			pvpReplaceSource := make(map[int]int)
			pvpLBDerived := make(map[int]bool)
			if jm.replacePvPRowID > 0 && in.replaceActions != nil {
				for _, sub := range in.replaceActions.Rows[jm.replacePvPRowID] {
					srcID := in.replaceActions.Int(sub.Data, "Action")
					if srcID <= 0 {
						continue
					}
					srcIsLB := false
					if sRow, ok := in.actionsPrimary.Rows[srcID]; ok {
						srcIsLB = in.actionsPrimary.Int(sRow, "ActionCategory") == 15
					}
					for k := 0; k < 4; k++ {
						repID := in.replaceActions.Int(sub.Data, fmt.Sprintf("ReplaceActions[%d]", k))
						if repID > 0 && repID != srcID {
							if pvpReplaceSource[repID] == 0 {
								pvpReplaceSource[repID] = srcID
							}
							if srcIsLB {
								pvpLBDerived[repID] = true
							}
						}
					}
				}
			}

			seenPvP := make(map[int]bool)
			for _, sub := range in.pvpActionSort.Rows[jm.pvpSortRow] {
				if in.pvpActionSort.Int(sub.Data, "ActionType") != 1 {
					continue
				}
				actID := in.pvpActionSort.Int(sub.Data, "Action")
				if actID <= 0 || seenPvP[actID] {
					continue
				}
				seenPvP[actID] = true
				u1 := in.pvpActionSort.Int(sub.Data, "Unknown1")
				entry, ok := ensureActionEntry(actID, jm.id, u1 == 0)
				if !ok {
					continue
				}
				if srcID := pvpReplaceSource[actID]; srcID > 0 && entry.PreviousActionID == 0 {
					entry.PreviousActionID = srcID
					out.actionByID[actID] = entry
				}
				appendApplicableJob(actID, jm.id)
				switch {
				case entry.ClassJobID == 0:
					roster.PvPCommonActions = append(roster.PvPCommonActions, actID)
				case entry.CategoryID == 15 || pvpLBDerived[actID]:
					roster.PvPLimitBreakActions = append(roster.PvPLimitBreakActions, actID)
				default:
					roster.PvPGeneralActions = append(roster.PvPGeneralActions, actID)
				}
			}

			// PvP 职能技能（7.2+ 对战职能技能，如速度之星/勇气/锐眼追击）
			for _, actID := range pvpRoleActions {
				row := in.actionsPrimary.Rows[actID]
				if !cjcAllows(in.actionsPrimary.Int(row, "ClassJobCategory"), jm.abbr) {
					continue
				}
				if _, ok := ensureActionEntry(actID, jm.id, false); ok {
					roster.PvPRoleActions = append(roster.PvPRoleActions, actID)
					appendApplicableJob(actID, jm.id)
				}
			}
			sort.Ints(roster.PvPRoleActions)
		}

		roster.Job.PvEBaseCount = len(roster.PvEBaseActions)
		roster.Job.PvEJobCount = len(roster.PvEJobActions)
		roster.Job.PvERoleCount = len(roster.PvERoleActions)
		roster.Job.PvETraitCount = len(roster.PvETraits)
		roster.Job.PvPCount = len(roster.PvPGeneralActions) + len(roster.PvPLimitBreakActions) + len(roster.PvPCommonActions) + len(roster.PvPRoleActions)
		roster.Job.HasPvP = roster.Job.PvPCount > 0

		out.jobs = append(out.jobs, roster.Job)
		out.rosterByID[jm.id] = roster
	}

	// 4. 二次遍历补全关联技能名称（连击前置 / 衍生来源 / 正向衍生 / 上下级替换）并生成稳定有序全量技能切片
	resolveActionName := func(id int) string {
		if id <= 0 {
			return ""
		}
		if e, ok := out.actionByID[id]; ok {
			return e.NameCn
		}
		if row, ok := in.actionsPrimary.Rows[id]; ok {
			return strings.TrimSpace(in.actionsPrimary.Str(row, "Name"))
		}
		return ""
	}

	// 构建反向衍生映射：原技能 ID -> 由其触发/替换衍生出的技能列表
	derivedByPrev := make(map[int][]ActionLinkRef)
	for _, entry := range out.actionByID {
		if entry.PreviousActionID > 0 && entry.PreviousActionID != entry.ID && entry.NameCn != "" {
			derivedByPrev[entry.PreviousActionID] = append(derivedByPrev[entry.PreviousActionID], ActionLinkRef{
				ID:   entry.ID,
				Name: entry.NameCn,
			})
		}
	}
	for prevID, list := range derivedByPrev {
		sort.Slice(list, func(i, j int) bool {
			return list[i].ID < list[j].ID
		})
		derivedByPrev[prevID] = list
	}

	out.actions = make([]JobActionEntry, 0, len(out.actionByID))
	for id, entry := range out.actionByID {
		if entry.ActionComboID > 0 {
			entry.ActionComboName = resolveActionName(entry.ActionComboID)
		}
		if entry.PreviousActionID > 0 {
			entry.PreviousActionName = resolveActionName(entry.PreviousActionID)
		}
		if list := derivedByPrev[id]; len(list) > 0 {
			entry.DerivedActions = list
		}
		if entry.UpgradesFromID > 0 {
			entry.UpgradesFromName = resolveActionName(entry.UpgradesFromID)
		}
		if entry.UpgradesToID > 0 {
			entry.UpgradesToName = resolveActionName(entry.UpgradesToID)
		}
		out.actionByID[id] = entry
		out.actions = append(out.actions, entry)
	}
	sort.Slice(out.actions, func(i, j int) bool {
		return out.actions[i].ID < out.actions[j].ID
	})

	return out
}
