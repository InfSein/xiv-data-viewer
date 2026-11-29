package gamedata

import (
	"fmt"
	"sort"
	"strings"

	"github.com/InfSein/xiv-data-viewer/internal/i18n"
	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
)

var tripleTriadCardResidentNeededFields = []string{
	"Acquisition", "Location", "Quest", "SaleValue",
	"Order", "Top", "Bottom", "Left", "Right",
	"TripleTriadCardRarity", "TripleTriadCardType",
	"SortKey", "UIPriority", "AcquisitionType",
}

var tripleTriadNeededFields = []string{
	"ItemPossibleReward[0]", "ItemPossibleReward[1]", "ItemPossibleReward[2]", "ItemPossibleReward[3]",
	"PreviousQuest[0]", "PreviousQuest[1]", "PreviousQuest[2]",
	"Fee", "StartTime", "EndTime",
	"TripleTriadRule[0]", "TripleTriadRule[1]",
	"UsesRegionalRules",
}

type tripleTriadLoaderInput struct {
	appLang          i18n.Lang
	cardsPrimary     *sqpack.SchemaSheet
	cardsCn          *sqpack.SchemaSheet
	cardsEn          *sqpack.SchemaSheet
	cardsJa          *sqpack.SchemaSheet
	cardResidents    *sqpack.SchemaSheet
	cardRarities     *sqpack.SchemaSheet
	cardTypes        *sqpack.SchemaSheet
	cardObtains      *sqpack.SchemaSheet
	addons           *sqpack.SchemaSheet
	tripleTriads     *sqpack.SchemaSheet
	tripleTriadRules *sqpack.SchemaSheet
	enpcBases        map[int]sqpack.Row
	preHandlers      map[int]sqpack.Row
	topicSelects     map[int]sqpack.Row
	npcNames         map[int]RawNpcName
	npcLocations     map[int]RawNpcLocation
	levelLocations   map[int]RawNpcLocation
	territoryTypes   map[int]sqpack.Row
	maps             map[int]sqpack.Row
	placeNames       map[int]string
	questByID        map[int]QuestEntry
	dutyByID         map[int]DutyEntry
	achievementByID  map[int]AchievementEntry
	fates            *sqpack.SchemaSheet
	cardToItem       map[int]int
	itemSummaryByID  map[int]ItemSummary
}

type tripleTriadIndices struct {
	cards      []TripleTriadCardEntry
	cardByID   map[int]TripleTriadCardEntry
	cardByItem map[int]int
	typeList   []TripleTriadCardTypeInfo
}

// FormatTripleTriadValue 将九宫幻卡四向数值（1..10）格式化为游戏内展示文本（10 显示为 A）。
func FormatTripleTriadValue(v int) string {
	if v == 10 {
		return "A"
	}
	if v <= 0 {
		return "-"
	}
	return fmt.Sprintf("%d", v)
}

func buildTripleTriadData(in tripleTriadLoaderInput) tripleTriadIndices {
	in.appLang = resolveAppLang(in.appLang)
	out := tripleTriadIndices{
		cardByID:   make(map[int]TripleTriadCardEntry),
		cardByItem: make(map[int]int),
	}
	if in.cardsPrimary == nil || len(in.cardsPrimary.Rows) == 0 {
		return out
	}

	makeLocationFromRaw := func(raw RawNpcLocation, ok bool) *MapLocationPoint {
		if !ok || raw.TerritoryID <= 0 {
			return nil
		}
		tLoc := resolveTerritoryAndMapFromTablesForLang(raw.TerritoryID, in.territoryTypes, in.maps, in.placeNames, in.appLang)
		if tLoc == nil {
			return nil
		}
		mapID := raw.MapID
		mapPath := tLoc.mapPath
		sizeFactor := tLoc.sizeFactor
		offsetX := tLoc.offsetX
		offsetY := tLoc.offsetY
		placeName := tLoc.zoneName
		if mapID > 0 {
			if mRow, mOk := in.maps[mapID]; mOk && mRow != nil {
				if mp := mRow.StringAt(6); mp != "" {
					mapPath = mp
				}
				if sf := mRow.IntAt(7); sf > 0 {
					sizeFactor = sf
				}
				offsetX = mRow.FloatAt(8)
				offsetY = mRow.FloatAt(9)
				if pn := in.placeNames[mRow.IntAt(12)]; pn != "" {
					placeName = pn
				}
			}
		} else {
			mapID = tLoc.mapID
		}
		cx, cy, nx, ny := convertWorldCoordToMap(raw.WorldX, raw.WorldZ, sizeFactor, offsetX, offsetY)
		return &MapLocationPoint{
			RegionName:  tLoc.regionName,
			ZoneName:    tLoc.zoneName,
			PlaceName:   placeName,
			TerritoryID: raw.TerritoryID,
			MapID:       mapID,
			MapPath:     mapPath,
			SizeFactor:  sizeFactor,
			CoordX:      cx,
			CoordY:      cy,
			NormX:       nx,
			NormY:       ny,
		}
	}

	makeLocationFromTerritory := func(territoryID int) *MapLocationPoint {
		if territoryID <= 0 {
			return nil
		}
		tLoc := resolveTerritoryAndMapFromTablesForLang(territoryID, in.territoryTypes, in.maps, in.placeNames, in.appLang)
		if tLoc == nil {
			return nil
		}
		return &MapLocationPoint{
			RegionName:  tLoc.regionName,
			ZoneName:    tLoc.zoneName,
			PlaceName:   tLoc.zoneName,
			TerritoryID: territoryID,
			MapID:       tLoc.mapID,
			MapPath:     tLoc.mapPath,
			SizeFactor:  tLoc.sizeFactor,
			NormX:       0.5,
			NormY:       0.5,
		}
	}

	// 1. 建立 TripleTriad 对局 ID -> NPC 列表的反向映射（追踪 ENpcBase -> PreHandler / TopicSelect -> TripleTriad）
	ttToNpcIDs := make(map[int][]int)
	if in.tripleTriads != nil && len(in.tripleTriads.Rows) > 0 && len(in.enpcBases) > 0 {
		resolveTTIDs := func(refID int) []int {
			if refID <= 0 {
				return nil
			}
			if _, ok := in.tripleTriads.Rows[refID]; ok {
				return []int{refID}
			}
			if ph, ok := in.preHandlers[refID]; ok {
				target := ph.IntAt(2)
				if _, ok2 := in.tripleTriads.Rows[target]; ok2 {
					return []int{target}
				}
			}
			if ts, ok := in.topicSelects[refID]; ok {
				var found []int
				for c := 4; c <= 13; c++ {
					sub := ts.IntAt(c)
					if sub <= 0 {
						continue
					}
					if _, ok2 := in.tripleTriads.Rows[sub]; ok2 {
						found = append(found, sub)
					} else if ph, ok3 := in.preHandlers[sub]; ok3 {
						target := ph.IntAt(2)
						if _, ok4 := in.tripleTriads.Rows[target]; ok4 {
							found = append(found, target)
						}
					}
				}
				return found
			}
			return nil
		}

		seenNpcByTT := make(map[int]map[int]bool)
		for npcID, row := range in.enpcBases {
			if npcID <= 0 {
				continue
			}
			for col := 2; col <= 33; col++ {
				refID := row.IntAt(col)
				if refID <= 0 {
					continue
				}
				for _, ttID := range resolveTTIDs(refID) {
					if seenNpcByTT[ttID] == nil {
						seenNpcByTT[ttID] = make(map[int]bool)
					}
					if !seenNpcByTT[ttID][npcID] {
						seenNpcByTT[ttID][npcID] = true
						ttToNpcIDs[ttID] = append(ttToNpcIDs[ttID], npcID)
					}
				}
			}
		}
		for _, list := range ttToNpcIDs {
			sort.Ints(list)
		}
	}

	// 2. 按奖励物品 ID 汇总所有掉落该卡的 NPC 对局对手
	opponentsByItemID := make(map[int][]TripleTriadOpponent)
	if in.tripleTriads != nil {
		var rewardCols [4]int
		for i := 0; i < 4; i++ {
			rewardCols[i] = in.tripleTriads.Col(fmt.Sprintf("ItemPossibleReward[%d]", i))
		}
		var prevQuestCols [3]int
		for i := 0; i < 3; i++ {
			prevQuestCols[i] = in.tripleTriads.Col(fmt.Sprintf("PreviousQuest[%d]", i))
		}
		var ruleCols [2]int
		for i := 0; i < 2; i++ {
			ruleCols[i] = in.tripleTriads.Col(fmt.Sprintf("TripleTriadRule[%d]", i))
		}

		for ttID, row := range in.tripleTriads.Rows {
			npcIDs := ttToNpcIDs[ttID]
			if len(npcIDs) == 0 {
				continue
			}
			var rewardItemIDs []int
			for i := 0; i < 4; i++ {
				if rewardCols[i] >= 0 {
					if iid := row.IntAt(rewardCols[i]); iid > 0 {
						rewardItemIDs = append(rewardItemIDs, iid)
					}
				}
			}
			if len(rewardItemIDs) == 0 {
				continue
			}

			var rules []string
			if in.tripleTriadRules != nil {
				for i := 0; i < 2; i++ {
					if ruleCols[i] >= 0 {
						if rid := row.IntAt(ruleCols[i]); rid > 0 {
							if rRow, ok := in.tripleTriadRules.Rows[rid]; ok {
								if rName := strings.TrimSpace(in.tripleTriadRules.Str(rRow, "Name")); rName != "" {
									rules = append(rules, rName)
								}
							}
						}
					}
				}
			}
			prevQID := 0
			prevQName := ""
			for i := 0; i < 3; i++ {
				if prevQuestCols[i] >= 0 {
					if qid := row.IntAt(prevQuestCols[i]); qid > 0 {
						prevQID = qid
						if q, ok := in.questByID[qid]; ok {
							prevQName = CleanQuestTitle(q.NameCn)
							if prevQName == "" {
								prevQName = q.NameCn
							}
						}
						break
					}
				}
			}

			fee := in.tripleTriads.Int(row, "Fee")
			startTime := in.tripleTriads.Int(row, "StartTime")
			endTime := in.tripleTriads.Int(row, "EndTime")
			usesRegional := in.tripleTriads.Bool(row, "UsesRegionalRules")

			for _, npcID := range npcIDs {
				nm := in.npcNames[npcID]
				if nm.Name == "" {
					continue
				}
				rawLoc, hasLoc := in.npcLocations[npcID]
				opp := TripleTriadOpponent{
					NpcID:             npcID,
					NpcName:           nm.Name,
					NpcTitle:          nm.Title,
					Fee:               fee,
					StartTime:         startTime,
					EndTime:           endTime,
					Rules:             rules,
					UsesRegionalRules: usesRegional,
					Location:          makeLocationFromRaw(rawLoc, hasLoc),
					PreviousQuestID:   prevQID,
					PreviousQuestName: prevQName,
				}
				for _, iid := range rewardItemIDs {
					opponentsByItemID[iid] = append(opponentsByItemID[iid], opp)
				}
			}
		}
	}

	// 3. 构建每张九宫幻卡详情
	typeCount := make(map[int]int)
	typeNames := make(map[int]string)

	out.cards = make([]TripleTriadCardEntry, 0, len(in.cardsPrimary.Rows))
	for cardID, row := range in.cardsPrimary.Rows {
		if cardID <= 0 {
			continue
		}
		namePrimary := strings.TrimSpace(in.cardsPrimary.Str(row, "Name"))
		if namePrimary == "" {
			continue
		}

		nameZh, nameEn, nameJa := "", "", ""
		if in.cardsCn != nil {
			if r, ok := in.cardsCn.Rows[cardID]; ok {
				nameZh = strings.TrimSpace(in.cardsCn.Str(r, "Name"))
			}
		}
		if in.cardsEn != nil {
			if r, ok := in.cardsEn.Rows[cardID]; ok {
				nameEn = strings.TrimSpace(in.cardsEn.Str(r, "Name"))
			}
		}
		if in.cardsJa != nil {
			if r, ok := in.cardsJa.Rows[cardID]; ok {
				nameJa = strings.TrimSpace(in.cardsJa.Str(r, "Name"))
			}
		}

		var order, sortKey, uiPrio, top, right, bottom, left, rarityID, cardTypeID, saleVal int
		var acqTypeID, acqID, locID, questID int
		if in.cardResidents != nil {
			if rr, ok := in.cardResidents.Rows[cardID]; ok {
				order = in.cardResidents.Int(rr, "Order")
				sortKey = in.cardResidents.Int(rr, "SortKey")
				uiPrio = in.cardResidents.Int(rr, "UIPriority")
				top = in.cardResidents.Int(rr, "Top")
				right = in.cardResidents.Int(rr, "Right")
				bottom = in.cardResidents.Int(rr, "Bottom")
				left = in.cardResidents.Int(rr, "Left")
				rarityID = in.cardResidents.Int(rr, "TripleTriadCardRarity")
				cardTypeID = in.cardResidents.Int(rr, "TripleTriadCardType")
				saleVal = in.cardResidents.Int(rr, "SaleValue")
				acqTypeID = in.cardResidents.Int(rr, "AcquisitionType")
				acqID = in.cardResidents.Int(rr, "Acquisition")
				locID = in.cardResidents.Int(rr, "Location")
				questID = in.cardResidents.Int(rr, "Quest")
			}
		}

		rarityStars := rarityID
		if rarityID > 0 && in.cardRarities != nil {
			if rRow, ok := in.cardRarities.Rows[rarityID]; ok {
				if st := in.cardRarities.Int(rRow, "Stars"); st > 0 {
					rarityStars = st
				}
			}
		}
		if rarityStars < 1 {
			rarityStars = 1
		}
		if rarityStars > 5 {
			rarityStars = 5
		}

		cardTypeName := ""
		if cardTypeID > 0 && in.cardTypes != nil {
			if tr, ok := in.cardTypes.Rows[cardTypeID]; ok {
				cardTypeName = strings.TrimSpace(in.cardTypes.Str(tr, "Name"))
			}
		}
		if cardTypeID > 0 && cardTypeName != "" {
			typeCount[cardTypeID]++
			typeNames[cardTypeID] = cardTypeName
		}

		iconID := 82100 + rarityStars
		portraitID := 87000 + cardID

		cardNumLabel := ""
		if order > 0 {
			if uiPrio > 0 {
				cardNumLabel = fmt.Sprintf("Ex.%d", order)
			} else {
				cardNumLabel = fmt.Sprintf("No.%d", order)
			}
		}

		// 解析获取来源提示（TripleTriadCardObtain + Acquisition + Location）
		acqLabel := ""
		acqIconID := 0
		if acqTypeID > 0 && in.cardObtains != nil {
			if orow, ok := in.cardObtains.Rows[acqTypeID]; ok {
				acqIconID = in.cardObtains.Int(orow, "Icon")
				if txtID := in.cardObtains.Int(orow, "Text"); txtID > 0 && in.addons != nil {
					if arow, ok2 := in.addons.Rows[txtID]; ok2 {
						acqLabel = strings.TrimSpace(strings.TrimRight(in.addons.Str(arow, "Text"), ":："))
					}
				}
			}
		}

		acqTargetKind := ""
		acqTargetID := 0
		acqTargetName := ""
		var acqLoc *MapLocationPoint
		switch acqTypeID {
		case 2, 3, 12:
			if acqID > 0 {
				if d, ok := in.dutyByID[acqID]; ok {
					acqTargetKind = "duty"
					acqTargetID = d.ID
					acqTargetName = d.NameCn
					acqLoc = d.MapLocation
				}
			}
		case 4, 5:
			if acqID > 0 && in.fates != nil {
				if fRow, ok := in.fates.Rows[acqID]; ok {
					acqTargetKind = "fate"
					acqTargetID = acqID
					acqTargetName = strings.TrimSpace(in.fates.Str(fRow, "Name"))
				}
			}
			if locID > 0 {
				acqLoc = makeLocationFromTerritory(locID)
			}
		case 6, 10:
			if acqID > 0 {
				if nm, ok := in.npcNames[acqID]; ok && nm.Name != "" {
					acqTargetKind = "npc"
					acqTargetID = acqID
					acqTargetName = nm.Name
				}
			}
			if locID > 0 {
				rawLoc, ok := in.levelLocations[locID]
				acqLoc = makeLocationFromRaw(rawLoc, ok)
			}
			if acqLoc == nil && acqID > 0 {
				rawLoc, ok := in.npcLocations[acqID]
				acqLoc = makeLocationFromRaw(rawLoc, ok)
			}
		case 8, 9:
			if acqID > 0 {
				if it, ok := in.itemSummaryByID[acqID]; ok {
					acqTargetKind = "item"
					acqTargetID = it.ID
					acqTargetName = it.NameCn
				}
			}
		case 11:
			if acqID > 0 {
				if ach, ok := in.achievementByID[acqID]; ok {
					acqTargetKind = "achievement"
					acqTargetID = ach.ID
					acqTargetName = ach.NameCn
				}
			}
		}

		unlockQuestID := 0
		unlockQuestName := ""
		unlockQuestIcon := 0
		if questID > 0 {
			if q, ok := in.questByID[questID]; ok {
				unlockQuestID = q.ID
				unlockQuestName = CleanQuestTitle(q.NameCn)
				if unlockQuestName == "" {
					unlockQuestName = q.NameCn
				}
				unlockQuestIcon = q.IconID
			}
		}

		itemID := 0
		itemName := ""
		itemIconID := 0
		if in.cardToItem != nil {
			if iid := in.cardToItem[cardID]; iid > 0 {
				itemID = iid
				if s, ok := in.itemSummaryByID[iid]; ok {
					itemName = s.NameCn
					itemIconID = s.IconID
				}
				out.cardByItem[iid] = cardID
			}
		}

		// 汇总对局掉落 NPC（按 NPC ID 去重排序）
		var opponents []TripleTriadOpponent
		if itemID > 0 {
			rawOpps := opponentsByItemID[itemID]
			if len(rawOpps) > 0 {
				seenNpc := make(map[int]bool, len(rawOpps))
				for _, o := range rawOpps {
					if seenNpc[o.NpcID] {
						continue
					}
					seenNpc[o.NpcID] = true
					opponents = append(opponents, o)
				}
				sort.Slice(opponents, func(i, j int) bool { return opponents[i].NpcID < opponents[j].NpcID })
			}
		}

		entry := TripleTriadCardEntry{
			ID:                    cardID,
			NameCn:                namePrimary,
			NameZh:                nameZh,
			NameEn:                nameEn,
			NameJa:                nameJa,
			Description:           strings.TrimSpace(in.cardsPrimary.Str(row, "Description")),
			IconID:                iconID,
			PortraitIconID:        portraitID,
			Order:                 order,
			SortKey:               sortKey,
			UIPriority:            uiPrio,
			CardNumberLabel:       cardNumLabel,
			Top:                   top,
			Right:                 right,
			Bottom:                bottom,
			Left:                  left,
			Rarity:                rarityStars,
			CardTypeID:            cardTypeID,
			CardTypeName:          cardTypeName,
			SaleValue:             saleVal,
			ItemID:                itemID,
			ItemName:              itemName,
			ItemIconID:            itemIconID,
			AcquisitionTypeID:     acqTypeID,
			AcquisitionLabel:      acqLabel,
			AcquisitionIconID:     acqIconID,
			AcquisitionTargetKind: acqTargetKind,
			AcquisitionTargetID:   acqTargetID,
			AcquisitionTargetName: acqTargetName,
			AcquisitionLocation:   acqLoc,
			UnlockQuestID:         unlockQuestID,
			UnlockQuestName:       unlockQuestName,
			UnlockQuestIconID:     unlockQuestIcon,
			Opponents:             opponents,
		}
		out.cards = append(out.cards, entry)
		out.cardByID[cardID] = entry
	}

	// 普通卡按编号升序排列，EX 卡接在普通卡之后按编号升序排列
	sort.Slice(out.cards, func(i, j int) bool {
		a, b := out.cards[i], out.cards[j]
		aEx := a.UIPriority > 0
		bEx := b.UIPriority > 0
		if aEx != bEx {
			return !aEx
		}
		aHasOrder := a.Order > 0
		bHasOrder := b.Order > 0
		if aHasOrder != bHasOrder {
			return aHasOrder
		}
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		return a.ID < b.ID
	})

	for tid, cnt := range typeCount {
		out.typeList = append(out.typeList, TripleTriadCardTypeInfo{
			ID:    tid,
			Name:  typeNames[tid],
			Count: cnt,
		})
	}
	sort.Slice(out.typeList, func(i, j int) bool { return out.typeList[i].ID < out.typeList[j].ID })

	return out
}
