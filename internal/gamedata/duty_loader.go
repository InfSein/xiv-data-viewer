package gamedata

import (
	"fmt"
	"sort"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/i18n"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

var cfcNeededFields = []string{
	"Name", "NameShort", "ShortCode",
	"LevelingRoulette", "HighLevelRoulette", "MSQRoulette", "GuildHestRoulette",
	"ExpertRoulette", "TrialRoulette", "DailyFrontlineChallenge", "LevelCapRoulette",
	"MentorRoulette", "AllianceRoulette", "FeastTeamRoulette", "NormalRaidRoulette",
	"CrystallineConflictCasualRoulette", "CrystallineConflictRankedRoulette",
	"UnlockCriteria", "UnlockCriteria2", "UnlockType", "UnlockType2",
	"Image", "Icon", "TerritoryType", "Content", "ContentLinkType",
	"ItemLevelRequired", "ItemLevelSync", "SortKey", "RequiredExVersion",
	"AcceptClassJobCategory", "ContentMemberType", "QueueMaxPlayers",
	"ClassJobLevelRequired", "ClassJobLevelSync",
	"ContentType", "ContentUICategory",
	"PvP", "FixedItemLevelSync", "AllowUndersized", "AllowReplacement",
	"AllowMinimumIL", "AllowExplorerMode", "IsInDutyFinder", "HighEndDuty",
	"DutyRecorderAllowed",
}

var instanceContentNeededFields = []string{
	"NewPlayerBonusGil", "NewPlayerBonusExp", "FinalBossExp",
	"BossExp[0]", "BossExp[1]", "BossExp[2]", "BossExp[3]", "BossExp[4]",
	"InstanceClearExp", "InstanceClearGil",
	"NewPlayerBonusA", "NewPlayerBonusB",
	"FinalBossCurrencyA", "FinalBossCurrencyB", "FinalBossCurrencyC",
	"BossCurrencyA[0]", "BossCurrencyA[1]", "BossCurrencyA[2]", "BossCurrencyA[3]", "BossCurrencyA[4]",
	"BossCurrencyB[0]", "BossCurrencyB[1]", "BossCurrencyB[2]", "BossCurrencyB[3]", "BossCurrencyB[4]",
	"BossCurrencyC[0]", "BossCurrencyC[1]", "BossCurrencyC[2]", "BossCurrencyC[3]", "BossCurrencyC[4]",
	"ReqInstance", "InstanceContentBuff", "TimeLimitmin",
	"BGM", "WinBGM", "ContentFinderCondition", "SortKey",
	"WeekRestriction", "AllowPhoenixDown",
}

type dutyLoaderInput struct {
	appLang              i18n.Lang
	primaryReader        sqpack.FileReader
	schemasFS            interface{} // 保留扩展，当前仅用已加载表
	cfcPrimary           *sqpack.SchemaSheet
	cfcCn                *sqpack.SchemaSheet
	cfcEn                *sqpack.SchemaSheet
	cfcJa                *sqpack.SchemaSheet
	cfcTransients        *sqpack.SchemaSheet
	contentTypes         *sqpack.SchemaSheet
	contentUICategories  *sqpack.SchemaSheet
	contentMemberTypes   *sqpack.SchemaSheet
	contentRoulettes     *sqpack.SchemaSheet
	instanceContents     *sqpack.SchemaSheet
	instanceContentBuffs *sqpack.SchemaSheet
	publicContents       *sqpack.SchemaSheet
	partyContents        *sqpack.SchemaSheet
	dawnContents         *sqpack.SchemaSheet
	exVersions           *sqpack.SchemaSheet
	questsPrimary        *sqpack.SchemaSheet
	questByID            map[int]QuestEntry
	classJobCategories   map[int]string
	territoryTypes       map[int]sqpack.Row
	maps                 map[int]sqpack.Row
	placeNames           map[int]string
	tomestoneByType      map[int]int
	itemMeta             func(int) (string, int)
	bgmByID              map[int]MusicEntry
	bgmSituations        *sqpack.SchemaSheet
	orchByFile           map[string]MusicEntry
	territoryBGMCol      int
	territoryPlaceCol    int
	territoryZoneCol     int
	territoryRegionCol   int
}

type dutyIndices struct {
	duties     []DutyEntry
	dutyByID   map[int]DutyEntry
	typeList   []DutyTypeInfo
	expList    []DutyExpansionInfo
	icToCFCMap map[int]int
}

// dutyRouletteFieldMapping 将 ContentFinderCondition 的随机任务布尔列映射到 ContentRoulette 行号。
var dutyRouletteFieldMapping = []struct {
	field      string
	rouletteID int
}{
	{"LevelingRoulette", 1},
	{"HighLevelRoulette", 2},
	{"MSQRoulette", 3},
	{"GuildHestRoulette", 4},
	{"ExpertRoulette", 5},
	{"TrialRoulette", 6},
	{"DailyFrontlineChallenge", 7},
	{"LevelCapRoulette", 8},
	{"MentorRoulette", 9},
	{"AllianceRoulette", 15},
	{"FeastTeamRoulette", 16},
	{"NormalRaidRoulette", 17},
	{"CrystallineConflictCasualRoulette", 40},
	{"CrystallineConflictRankedRoulette", 41},
}

func buildDutyData(in dutyLoaderInput) dutyIndices {
	in.appLang = resolveAppLang(in.appLang)
	out := dutyIndices{
		dutyByID:   make(map[int]DutyEntry),
		icToCFCMap: make(map[int]int),
	}
	if in.cfcPrimary == nil || len(in.cfcPrimary.Rows) == 0 {
		return out
	}

	// 1. 建立 InstanceContent ID -> ContentFinderCondition ID 的双向映射
	icToCFC := make(map[int]int)
	if in.instanceContents != nil {
		for icID, row := range in.instanceContents.Rows {
			if icID <= 0 {
				continue
			}
			if cfcID := in.instanceContents.Int(row, "ContentFinderCondition"); cfcID > 0 {
				icToCFC[icID] = cfcID
			}
		}
	}
	for cfcID, row := range in.cfcPrimary.Rows {
		if cfcID <= 0 {
			continue
		}
		if in.cfcPrimary.Int(row, "ContentLinkType") == 1 {
			if cid := in.cfcPrimary.Int(row, "Content"); cid > 0 {
				if _, exists := icToCFC[cid]; !exists {
					icToCFC[cid] = cfcID
				}
			}
		}
	}
	out.icToCFCMap = icToCFC

	// 2. 建立 DawnContent（剧情辅助器）支持的 CFC ID 集合
	dawnCFCSet := make(map[int]bool)
	if in.dawnContents != nil {
		for _, row := range in.dawnContents.Rows {
			if cfcID := in.dawnContents.Int(row, "Content"); cfcID > 0 {
				dawnCFCSet[cfcID] = true
			}
		}
	}

	// 3. 建立 Quest -> InstanceContent 解锁/关联反查映射
	unlockQuestsByIC := make(map[int][]int)
	relatedQuestsByIC := make(map[int][]int)
	if in.questsPrimary != nil {
		colUnlock := in.questsPrimary.Col("InstanceContentUnlock")
		var icCols [3]int
		for i := 0; i < 3; i++ {
			icCols[i] = in.questsPrimary.Col(fmt.Sprintf("InstanceContent[%d]", i))
		}
		for qID, qRow := range in.questsPrimary.Rows {
			if qID <= 0 {
				continue
			}
			if _, ok := in.questByID[qID]; !ok {
				continue
			}
			if colUnlock >= 0 {
				if icID := qRow.IntAt(colUnlock); icID > 0 {
					unlockQuestsByIC[icID] = append(unlockQuestsByIC[icID], qID)
				}
			}
			for i := 0; i < 3; i++ {
				if icCols[i] >= 0 {
					if icID := qRow.IntAt(icCols[i]); icID > 0 {
						relatedQuestsByIC[icID] = append(relatedQuestsByIC[icID], qID)
					}
				}
			}
		}
		for _, list := range unlockQuestsByIC {
			sort.Ints(list)
		}
		for _, list := range relatedQuestsByIC {
			sort.Ints(list)
		}
	}

	// 4. 辅助函数：解析任务引用、副本引用、神典石奖励与 BGM 引用
	makeQuestRef := func(qID int) (DutyLinkRef, bool) {
		if qID <= 0 {
			return DutyLinkRef{}, false
		}
		if q, ok := in.questByID[qID]; ok {
			title := CleanQuestTitle(q.NameCn)
			if title == "" {
				title = q.NameCn
			}
			return DutyLinkRef{ID: qID, Name: title, IconID: q.IconID}, true
		}
		return DutyLinkRef{}, false
	}

	readCFCNameAndIcon := func(cfcID int) (string, int) {
		if cfcID <= 0 {
			return "", 0
		}
		row, ok := in.cfcPrimary.Rows[cfcID]
		if !ok {
			return "", 0
		}
		name := strings.TrimSpace(in.cfcPrimary.Str(row, "Name"))
		iconID := in.cfcPrimary.Int(row, "Icon")
		if iconID <= 0 && in.contentTypes != nil {
			ctID := in.cfcPrimary.Int(row, "ContentType")
			if ctRow, ok := in.contentTypes.Rows[ctID]; ok {
				iconID = in.contentTypes.Int(ctRow, "Icon")
				if iconID <= 0 {
					iconID = in.contentTypes.Int(ctRow, "IconDutyFinder")
				}
			}
		}
		return name, iconID
	}

	resolveItem := func(itemID int) (string, int) {
		if in.itemMeta != nil && itemID > 0 {
			return in.itemMeta(itemID)
		}
		return "", 0
	}

	resolveBGMRef := func(bgmID int, role string) (DutyBGMRef, bool) {
		if bgmID <= 0 {
			return DutyBGMRef{}, false
		}
		if b, ok := in.bgmByID[bgmID]; ok {
			if b.IsPlaceholder {
				return DutyBGMRef{}, false
			}
			title := b.Title
			sub := ""
			if b.File != "" && in.orchByFile != nil {
				if orch, ok := in.orchByFile[strings.ToLower(b.File)]; ok && strings.TrimSpace(orch.Title) != "" {
					title = orch.Title
					if b.FileStem != "" && b.FileStem != title {
						sub = b.FileStem
					}
				}
			}
			if title == "" {
				title = b.FileStem
			}
			if title == "" {
				title = fmt.Sprintf("BGM #%d", bgmID)
			}
			return DutyBGMRef{
				BGMID:    bgmID,
				Title:    title,
				SubTitle: sub,
				File:     b.File,
				Role:     role,
			}, true
		}
		return DutyBGMRef{}, false
	}

	// 预解析 InstanceContent 奖励数组列索引
	var bossExpCols, bossCurrACols, bossCurrBCols, bossCurrCCols [5]int
	if in.instanceContents != nil {
		for i := 0; i < 5; i++ {
			bossExpCols[i] = in.instanceContents.Col(fmt.Sprintf("BossExp[%d]", i))
			bossCurrACols[i] = in.instanceContents.Col(fmt.Sprintf("BossCurrencyA[%d]", i))
			bossCurrBCols[i] = in.instanceContents.Col(fmt.Sprintf("BossCurrencyB[%d]", i))
			bossCurrCCols[i] = in.instanceContents.Col(fmt.Sprintf("BossCurrencyC[%d]", i))
		}
	}

	// 5. 遍历 ContentFinderCondition 构建全量副本条目
	typeCount := make(map[int]int)
	typeMeta := make(map[int]DutyTypeInfo)
	expCount := make(map[int]int)
	expNameMap := make(map[int]string)

	out.duties = make([]DutyEntry, 0, len(in.cfcPrimary.Rows))
	for cfcID, row := range in.cfcPrimary.Rows {
		if cfcID <= 0 {
			continue
		}
		namePrimary := strings.TrimSpace(in.cfcPrimary.Str(row, "Name"))
		if namePrimary == "" {
			continue
		}

		nameZh := ""
		if in.cfcCn != nil {
			if r, ok := in.cfcCn.Rows[cfcID]; ok {
				nameZh = strings.TrimSpace(in.cfcCn.Str(r, "Name"))
			}
		}
		nameEn := ""
		if in.cfcEn != nil {
			if r, ok := in.cfcEn.Rows[cfcID]; ok {
				nameEn = strings.TrimSpace(in.cfcEn.Str(r, "Name"))
			}
		}
		nameJa := ""
		if in.cfcJa != nil {
			if r, ok := in.cfcJa.Rows[cfcID]; ok {
				nameJa = strings.TrimSpace(in.cfcJa.Str(r, "Name"))
			}
		}

		desc := ""
		if in.cfcTransients != nil {
			if tr, ok := in.cfcTransients.Rows[cfcID]; ok {
				desc = strings.TrimSpace(in.cfcTransients.Str(tr, "Description"))
			}
		}

		ctID := in.cfcPrimary.Int(row, "ContentType")
		ctName := ""
		ctIcon := 0
		if ctID > 0 && in.contentTypes != nil {
			if ctRow, ok := in.contentTypes.Rows[ctID]; ok {
				ctName = strings.TrimSpace(in.contentTypes.Str(ctRow, "Name"))
				ctIcon = in.contentTypes.Int(ctRow, "Icon")
				if ctIcon <= 0 {
					ctIcon = in.contentTypes.Int(ctRow, "IconDutyFinder")
				}
			}
		}
		iconID := in.cfcPrimary.Int(row, "Icon")
		if iconID <= 0 {
			iconID = ctIcon
		}
		if ctID > 0 && ctName != "" {
			typeCount[ctID]++
			if _, ok := typeMeta[ctID]; !ok {
				typeMeta[ctID] = DutyTypeInfo{ID: ctID, Name: ctName, IconID: ctIcon}
			}
		}

		uiCatID := in.cfcPrimary.Int(row, "ContentUICategory")
		uiCatName := ""
		if uiCatID > 0 && in.contentUICategories != nil {
			if cr, ok := in.contentUICategories.Rows[uiCatID]; ok {
				uiCatName = strings.TrimSpace(in.contentUICategories.Str(cr, "Name"))
			}
		}

		expID := in.cfcPrimary.Int(row, "RequiredExVersion")
		expName := ""
		if in.exVersions != nil {
			if exRow, ok := in.exVersions.Rows[expID]; ok {
				expName = strings.TrimSpace(in.exVersions.Str(exRow, "Name"))
			}
		}
		if expName == "" && expID == 0 {
			expName = i18n.T(in.appLang, "gamedata.music.exp_base")
		}
		if expName != "" {
			expCount[expID]++
			expNameMap[expID] = expName
		}

		// 编队规模与职能构成
		cmID := in.cfcPrimary.Int(row, "ContentMemberType")
		cmMaxPlayers := 0
		partyCount, membersPerParty, tanks, healers, melees, ranged := 0, 0, 0, 0, 0, 0
		sepDps, roleIndep, freePartyZone, allowAlliance, allowLimited := false, false, false, false, false
		if cmID > 0 && in.contentMemberTypes != nil {
			if cmRow, ok := in.contentMemberTypes.Rows[cmID]; ok {
				cmMaxPlayers = in.contentMemberTypes.Int(cmRow, "Unknown3")
				partyCount = in.contentMemberTypes.Int(cmRow, "PartyCount")
				membersPerParty = in.contentMemberTypes.Int(cmRow, "MembersPerParty")
				tanks = in.contentMemberTypes.Int(cmRow, "TanksPerParty")
				healers = in.contentMemberTypes.Int(cmRow, "HealersPerParty")
				melees = in.contentMemberTypes.Int(cmRow, "MeleesPerParty")
				ranged = in.contentMemberTypes.Int(cmRow, "RangedPerParty")
				sepDps = in.contentMemberTypes.Bool(cmRow, "SeparatedDpsRoles")
				roleIndep = in.contentMemberTypes.Bool(cmRow, "RoleIndependent")
				freePartyZone = in.contentMemberTypes.Bool(cmRow, "Unknown12")
				allowAlliance = in.contentMemberTypes.Bool(cmRow, "AllowAllianceRegistration")
				allowLimited = in.contentMemberTypes.Bool(cmRow, "AllowLimitedJobs")
			}
		}
		// 优先使用 ContentMemberType.Unknown3（副本区总人数上限）：
		// 常规多队副本中 Unknown3 与 PartyCount * MembersPerParty 相等；
		// 而优雷卡/博兹雅/新月岛/金碟巨豆中心/虚景跳跳乐等自由编组公共区（Unknown12=true）
		// 允许单人独立占用 1 个小队槽位，因此表中的 PartyCount 等于总人数上限（如 144/72/24），
		// 不能再与 MembersPerParty(8) 相乘。
		totalPlayers := cmMaxPlayers
		if totalPlayers <= 0 {
			if freePartyZone && partyCount > 0 {
				totalPlayers = partyCount
			} else {
				totalPlayers = partyCount * membersPerParty
			}
		}
		if totalPlayers <= 0 {
			if qMax := in.cfcPrimary.Int(row, "QueueMaxPlayers"); qMax > 0 {
				totalPlayers = qMax
			}
		}
		// 兜底识别：若 PartyCount * MembersPerParty 超过副本区总人数上限，同样视为自由编组公共区。
		if !freePartyZone && totalPlayers > 0 && partyCount > 1 && membersPerParty > 0 && partyCount*membersPerParty > totalPlayers {
			freePartyZone = true
		}

		// 区域与地图信息
		territoryID := in.cfcPrimary.Int(row, "TerritoryType")
		var placeName, regionName, zoneName string
		var mapLoc *MapLocationPoint
		if territoryID > 0 {
			if tLoc := resolveTerritoryAndMapFromTablesForLang(territoryID, in.territoryTypes, in.maps, in.placeNames, in.appLang); tLoc != nil {
				regionName = tLoc.regionName
				zoneName = tLoc.zoneName
				placeName = tLoc.zoneName
				if tRow, ok := in.territoryTypes[territoryID]; ok && in.territoryPlaceCol >= 0 {
					if pn := in.placeNames[tRow.IntAt(in.territoryPlaceCol)]; pn != "" {
						placeName = pn
					}
				}
				if tLoc.mapPath != "" {
					mapLoc = &MapLocationPoint{
						RegionName:  regionName,
						ZoneName:    zoneName,
						PlaceName:   placeName,
						TerritoryID: territoryID,
						MapID:       tLoc.mapID,
						MapPath:     tLoc.mapPath,
						SizeFactor:  tLoc.sizeFactor,
						NormX:       0.5,
						NormY:       0.5,
					}
				}
			}
		}

		// 随机任务归属
		var roulettes []string
		if in.contentRoulettes != nil {
			for _, rm := range dutyRouletteFieldMapping {
				if in.cfcPrimary.Bool(row, rm.field) {
					if rr, ok := in.contentRoulettes.Rows[rm.rouletteID]; ok {
						rName := strings.TrimSpace(in.contentRoulettes.Str(rr, "Name"))
						if rName == "" {
							rName = strings.TrimSpace(in.contentRoulettes.Str(rr, "Category"))
						}
						if rName != "" {
							roulettes = append(roulettes, rName)
						}
					}
				}
			}
		}

		// 关联 InstanceContent / PublicContent / PartyContent 详细数值
		linkType := in.cfcPrimary.Int(row, "ContentLinkType")
		contentID := in.cfcPrimary.Int(row, "Content")
		timeLimit := 0
		clearExp, bossExpTotal, finalBossExp, clearGil := 0, 0, 0, 0
		newBonusExp, newBonusGil := 0, 0
		weekRestriction := 0
		allowPhoenixDown := false
		echoStart, echoDeath := 0, 0
		var tomeRewards, bonusTomeRewards []DutyCurrencyReward
		var bgms []DutyBGMRef
		seenBGM := make(map[string]bool)
		addBGM := func(bgmID int, role string) {
			ref, ok := resolveBGMRef(bgmID, role)
			if !ok {
				return
			}
			sig := fmt.Sprintf("%d|%s", ref.BGMID, ref.Role)
			if seenBGM[sig] {
				return
			}
			seenBGM[sig] = true
			bgms = append(bgms, ref)
		}

		var unlockQuests, relatedQuests, prereqDuties []DutyLinkRef
		seenUnlockQ := make(map[int]bool)
		seenRelQ := make(map[int]bool)
		seenPrereq := make(map[int]bool)
		addUnlockQuest := func(qID int) {
			if qID <= 0 || seenUnlockQ[qID] {
				return
			}
			if ref, ok := makeQuestRef(qID); ok {
				seenUnlockQ[qID] = true
				unlockQuests = append(unlockQuests, ref)
			}
		}
		addRelQuest := func(qID int) {
			if qID <= 0 || seenUnlockQ[qID] || seenRelQ[qID] {
				return
			}
			if ref, ok := makeQuestRef(qID); ok {
				seenRelQ[qID] = true
				relatedQuests = append(relatedQuests, ref)
			}
		}
		addPrereqByIC := func(icID int) {
			targetCFC := icToCFC[icID]
			if targetCFC <= 0 || targetCFC == cfcID || seenPrereq[targetCFC] {
				return
			}
			name, ico := readCFCNameAndIcon(targetCFC)
			if name == "" {
				return
			}
			seenPrereq[targetCFC] = true
			prereqDuties = append(prereqDuties, DutyLinkRef{ID: targetCFC, Name: name, IconID: ico})
		}

		// CFC 自身 UnlockCriteria / UnlockCriteria2
		checkUnlockPair := func(uType, uCrit int) {
			switch uType {
			case 1:
				addUnlockQuest(uCrit)
			case 2:
				addPrereqByIC(uCrit)
			}
		}
		checkUnlockPair(in.cfcPrimary.Int(row, "UnlockType"), in.cfcPrimary.Int(row, "UnlockCriteria"))
		checkUnlockPair(in.cfcPrimary.Int(row, "UnlockType2"), in.cfcPrimary.Int(row, "UnlockCriteria2"))

		if linkType == 1 && contentID > 0 && in.instanceContents != nil {
			if icRow, ok := in.instanceContents.Rows[contentID]; ok {
				timeLimit = in.instanceContents.Int(icRow, "TimeLimitmin")
				clearExp = in.instanceContents.Int(icRow, "InstanceClearExp")
				finalBossExp = in.instanceContents.Int(icRow, "FinalBossExp")
				for i := 0; i < 5; i++ {
					if bossExpCols[i] >= 0 {
						bossExpTotal += icRow.IntAt(bossExpCols[i])
					}
				}
				clearGil = in.instanceContents.Int(icRow, "InstanceClearGil")
				newBonusExp = in.instanceContents.Int(icRow, "NewPlayerBonusExp")
				newBonusGil = in.instanceContents.Int(icRow, "NewPlayerBonusGil")
				weekRestriction = in.instanceContents.Int(icRow, "WeekRestriction")
				allowPhoenixDown = in.instanceContents.Bool(icRow, "AllowPhoenixDown")

				if reqIC := in.instanceContents.Int(icRow, "ReqInstance"); reqIC > 0 {
					addPrereqByIC(reqIC)
				}
				if buffID := in.instanceContents.Int(icRow, "InstanceContentBuff"); buffID > 0 && in.instanceContentBuffs != nil {
					if bRow, ok := in.instanceContentBuffs.Rows[buffID]; ok {
						echoStart = in.instanceContentBuffs.Int(bRow, "EchoStart")
						echoDeath = in.instanceContentBuffs.Int(bRow, "EchoDeath")
					}
				}

				// 汇总神典石奖励：Tomestones 1=诗学(A), 2=不限量(B), 3=周限(C)
				sumCurrency := func(finalCol string, bossCols [5]int) int {
					total := in.instanceContents.Int(icRow, finalCol)
					for i := 0; i < 5; i++ {
						if bossCols[i] >= 0 {
							total += icRow.IntAt(bossCols[i])
						}
					}
					return total
				}
				addTome := func(dst *[]DutyCurrencyReward, tomeType, amount int, isBonus bool) {
					if amount <= 0 {
						return
					}
					itemID := in.tomestoneByType[tomeType]
					name, ico := resolveItem(itemID)
					if name == "" {
						name = i18n.Tf(in.appLang, "gamedata.duty.tomestone_fallback", "type", fmt.Sprintf("%d", tomeType))
					}
					if ico <= 0 {
						ico = 65023
					}
					*dst = append(*dst, DutyCurrencyReward{
						ItemID:   itemID,
						ItemName: name,
						IconID:   ico,
						Amount:   amount,
						IsBonus:  isBonus,
					})
				}
				addTome(&tomeRewards, 1, sumCurrency("FinalBossCurrencyA", bossCurrACols), false)
				addTome(&tomeRewards, 2, sumCurrency("FinalBossCurrencyB", bossCurrBCols), false)
				addTome(&tomeRewards, 3, sumCurrency("FinalBossCurrencyC", bossCurrCCols), false)
				addTome(&bonusTomeRewards, 1, in.instanceContents.Int(icRow, "NewPlayerBonusA"), true)
				addTome(&bonusTomeRewards, 2, in.instanceContents.Int(icRow, "NewPlayerBonusB"), true)

				if bid := in.instanceContents.Int(icRow, "BGM"); bid > 0 {
					addBGM(bid, i18n.T(in.appLang, "gamedata.music.role_duty"))
				}
				if wbid := in.instanceContents.Int(icRow, "WinBGM"); wbid > 0 {
					addBGM(wbid, i18n.T(in.appLang, "gamedata.music.role_duty_win"))
				}
			}
			for _, qID := range unlockQuestsByIC[contentID] {
				addUnlockQuest(qID)
			}
			for _, qID := range relatedQuestsByIC[contentID] {
				addRelQuest(qID)
			}
		} else if linkType == 2 && contentID > 0 && in.partyContents != nil {
			if pcRow, ok := in.partyContents.Rows[contentID]; ok {
				timeLimit = in.partyContents.Int(pcRow, "TimeLimit")
			}
		} else if linkType == 3 && contentID > 0 && in.publicContents != nil {
			if pcRow, ok := in.publicContents.Rows[contentID]; ok {
				timeLimit = in.publicContents.Int(pcRow, "TimeLimit")
			}
		}

		// 若 InstanceContent 未直接配置背景音乐，回退检查 TerritoryType.BGM
		if len(bgms) == 0 && territoryID > 0 && in.territoryBGMCol >= 0 {
			if tRow, ok := in.territoryTypes[territoryID]; ok {
				if bgmOrSit := tRow.IntAt(in.territoryBGMCol); bgmOrSit > 0 {
					if in.bgmSituations != nil {
						if sitRow, ok := in.bgmSituations.Rows[bgmOrSit]; ok {
							for _, col := range []struct {
								name string
								key  string
							}{
								{"DaytimeID", "gamedata.music.role_day"},
								{"NightID", "gamedata.music.role_night"},
								{"BattleID", "gamedata.music.role_battle"},
							} {
								if bid := in.bgmSituations.Int(sitRow, col.name); bid > 0 {
									addBGM(bid, i18n.T(in.appLang, col.key))
								}
							}
						} else {
							addBGM(bgmOrSit, i18n.T(in.appLang, "gamedata.music.role_zone"))
						}
					} else {
						addBGM(bgmOrSit, i18n.T(in.appLang, "gamedata.music.role_zone"))
					}
				}
			}
		}

		entry := DutyEntry{
			ID:                     cfcID,
			ShortCode:              strings.TrimSpace(in.cfcPrimary.Str(row, "ShortCode")),
			NameCn:                 namePrimary,
			NameZh:                 nameZh,
			NameEn:                 nameEn,
			NameJa:                 nameJa,
			NameShort:              strings.TrimSpace(in.cfcPrimary.Str(row, "NameShort")),
			Description:            desc,
			IconID:                 iconID,
			ImageID:                in.cfcPrimary.Int(row, "Image"),
			ContentTypeID:          ctID,
			ContentTypeName:        ctName,
			ContentTypeIconID:      ctIcon,
			UICategoryID:           uiCatID,
			UICategoryName:         uiCatName,
			ContentLinkType:        linkType,
			ContentID:              contentID,
			ExpansionID:            expID,
			ExpansionName:          expName,
			SortKey:                in.cfcPrimary.Int(row, "SortKey"),
			TerritoryID:            territoryID,
			PlaceName:              placeName,
			RegionName:             regionName,
			ZoneName:               zoneName,
			MapLocation:            mapLoc,
			ClassJobLevelRequired:  in.cfcPrimary.Int(row, "ClassJobLevelRequired"),
			ClassJobLevelSync:      in.cfcPrimary.Int(row, "ClassJobLevelSync"),
			ItemLevelRequired:      in.cfcPrimary.Int(row, "ItemLevelRequired"),
			ItemLevelSync:          in.cfcPrimary.Int(row, "ItemLevelSync"),
			FixedItemLevelSync:     in.cfcPrimary.Bool(row, "FixedItemLevelSync"),
			AcceptClassJobCategory: in.classJobCategories[in.cfcPrimary.Int(row, "AcceptClassJobCategory")],
			PartyCount:             partyCount,
			MembersPerParty:        membersPerParty,
			TotalPlayers:           totalPlayers,
			FreePartyZone:          freePartyZone,
			TanksPerParty:          tanks,
			HealersPerParty:        healers,
			MeleesPerParty:         melees,
			RangedPerParty:         ranged,
			SeparatedDpsRoles:      sepDps,
			RoleIndependent:        roleIndep,
			AllowAllianceReg:       allowAlliance,
			AllowLimitedJobs:       allowLimited,
			TimeLimitMin:           timeLimit,
			IsInDutyFinder:         in.cfcPrimary.Bool(row, "IsInDutyFinder"),
			HighEndDuty:            in.cfcPrimary.Bool(row, "HighEndDuty"),
			IsPvP:                  in.cfcPrimary.Bool(row, "PvP"),
			AllowUndersized:        in.cfcPrimary.Bool(row, "AllowUndersized"),
			AllowMinimumIL:         in.cfcPrimary.Bool(row, "AllowMinimumIL"),
			AllowExplorerMode:      in.cfcPrimary.Bool(row, "AllowExplorerMode"),
			AllowReplacement:       in.cfcPrimary.Bool(row, "AllowReplacement"),
			AllowPhoenixDown:       allowPhoenixDown,
			DutyRecorderAllowed:    in.cfcPrimary.Bool(row, "DutyRecorderAllowed"),
			HasDutySupport:         dawnCFCSet[cfcID],
			WeekRestriction:        weekRestriction,
			EchoStart:              echoStart,
			EchoDeath:              echoDeath,
			Roulettes:              roulettes,
			ClearExp:               clearExp,
			BossExpTotal:           bossExpTotal,
			FinalBossExp:           finalBossExp,
			ClearGil:               clearGil,
			NewPlayerBonusExp:      newBonusExp,
			NewPlayerBonusGil:      newBonusGil,
			TomestoneRewards:       tomeRewards,
			BonusTomestoneRewards:  bonusTomeRewards,
			UnlockQuests:           unlockQuests,
			RelatedQuests:          relatedQuests,
			PrerequisiteDuties:     prereqDuties,
			BGMs:                   bgms,
		}
		out.duties = append(out.duties, entry)
		out.dutyByID[cfcID] = entry
	}

	// 按资料片 -> 需求等级 -> 需求装等 -> SortKey -> ID 升序排列（无等级需求的内部/特殊条目后置）
	sort.Slice(out.duties, func(i, j int) bool {
		a, b := out.duties[i], out.duties[j]
		aHasLv := a.ClassJobLevelRequired > 0
		bHasLv := b.ClassJobLevelRequired > 0
		if aHasLv != bHasLv {
			return aHasLv
		}
		if a.ExpansionID != b.ExpansionID {
			return a.ExpansionID < b.ExpansionID
		}
		if a.ClassJobLevelRequired != b.ClassJobLevelRequired {
			return a.ClassJobLevelRequired < b.ClassJobLevelRequired
		}
		if a.ItemLevelRequired != b.ItemLevelRequired {
			return a.ItemLevelRequired < b.ItemLevelRequired
		}
		if a.SortKey != b.SortKey {
			return a.SortKey < b.SortKey
		}
		return a.ID < b.ID
	})

	for ctID, cnt := range typeCount {
		info := typeMeta[ctID]
		info.Count = cnt
		out.typeList = append(out.typeList, info)
	}
	sort.Slice(out.typeList, func(i, j int) bool {
		if out.typeList[i].Count != out.typeList[j].Count {
			return out.typeList[i].Count > out.typeList[j].Count
		}
		return out.typeList[i].ID < out.typeList[j].ID
	})

	for expID, cnt := range expCount {
		out.expList = append(out.expList, DutyExpansionInfo{
			ID:    expID,
			Name:  expNameMap[expID],
			Count: cnt,
		})
	}
	sort.Slice(out.expList, func(i, j int) bool { return out.expList[i].ID < out.expList[j].ID })

	return out
}
