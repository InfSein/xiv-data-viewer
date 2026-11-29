package gamedata

import (
	"sort"
	"strings"

	"github.com/InfSein/xiv-data-viewer/internal/i18n"
	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
)

var companionNeededFields = []string{
	"Singular", "Icon", "Order", "HP", "SkillAngle",
	"Behavior", "Cost", "SkillCost", "MinionRace", "Battle",
	"Model", "Scale",
}

var companionTransientNeededFields = []string{
	"Description", "DescriptionEnhanced", "Tooltip",
	"SpecialActionName", "SpecialActionDescription",
	"Attack", "Defense", "Speed", "MinionSkillType",
	"HasAreaAttack", "StrengthGate", "StrengthEye", "StrengthShield", "StrengthArcana",
}

type companionLoaderInput struct {
	appLang             i18n.Lang
	companionsPrimary   *sqpack.SchemaSheet
	companionsCn        *sqpack.SchemaSheet
	companionsEn        *sqpack.SchemaSheet
	companionsJa        *sqpack.SchemaSheet
	companionTransients *sqpack.SchemaSheet
	companionMoves      *sqpack.SchemaSheet
	minionRaces         *sqpack.SchemaSheet
	minionSkillTypes    *sqpack.SchemaSheet
	companionToItem     map[int]int
	itemSummaryByID     map[int]ItemSummary
}

type companionIndices struct {
	companions      []CompanionEntry
	companionByID   map[int]CompanionEntry
	companionByItem map[int]int
	raceList        []CompanionRaceInfo
	behaviorList    []CompanionBehaviorInfo
}

func buildCompanionData(in companionLoaderInput) companionIndices {
	in.appLang = resolveAppLang(in.appLang)
	out := companionIndices{
		companionByID:   make(map[int]CompanionEntry),
		companionByItem: make(map[int]int),
	}
	if in.companionsPrimary == nil || len(in.companionsPrimary.Rows) == 0 {
		return out
	}

	raceCount := make(map[int]int)
	raceNames := make(map[int]string)
	behCount := make(map[int]int)
	behNames := make(map[int]string)

	out.companions = make([]CompanionEntry, 0, len(in.companionsPrimary.Rows))
	for compID, row := range in.companionsPrimary.Rows {
		if compID <= 0 {
			continue
		}
		namePrimary := strings.TrimSpace(in.companionsPrimary.Str(row, "Singular"))
		if namePrimary == "" {
			continue
		}
		iconID := in.companionsPrimary.Int(row, "Icon")
		order := in.companionsPrimary.Int(row, "Order")
		if iconID <= 0 && order <= 0 {
			continue
		}

		nameZh, nameEn, nameJa := "", "", ""
		if in.companionsCn != nil {
			if r, ok := in.companionsCn.Rows[compID]; ok {
				nameZh = strings.TrimSpace(in.companionsCn.Str(r, "Singular"))
			}
		}
		if in.companionsEn != nil {
			if r, ok := in.companionsEn.Rows[compID]; ok {
				nameEn = strings.TrimSpace(in.companionsEn.Str(r, "Singular"))
			}
		}
		if in.companionsJa != nil {
			if r, ok := in.companionsJa.Rows[compID]; ok {
				nameJa = strings.TrimSpace(in.companionsJa.Str(r, "Singular"))
			}
		}

		behID := in.companionsPrimary.Int(row, "Behavior")
		behName := ""
		if behID > 0 && in.companionMoves != nil {
			if br, ok := in.companionMoves.Rows[behID]; ok {
				behName = strings.TrimSpace(in.companionMoves.Str(br, "Name"))
			}
		}
		if behID > 0 && behName != "" {
			behCount[behID]++
			behNames[behID] = behName
		}

		raceID := in.companionsPrimary.Int(row, "MinionRace")
		raceName := ""
		if raceID > 0 && in.minionRaces != nil {
			if rr, ok := in.minionRaces.Rows[raceID]; ok {
				raceName = strings.TrimSpace(in.minionRaces.Str(rr, "Name"))
			}
		}
		if raceID > 0 && raceName != "" {
			raceCount[raceID]++
			raceNames[raceID] = raceName
		}

		var desc, descEnh, tooltip, actName, actDesc, skillTypeName string
		var atk, def, spd, skillTypeID int
		var hasAoE, strGate, strEye, strShield, strArcana bool
		if in.companionTransients != nil {
			if tr, ok := in.companionTransients.Rows[compID]; ok {
				desc = strings.TrimSpace(in.companionTransients.Str(tr, "Description"))
				descEnh = strings.TrimSpace(in.companionTransients.Str(tr, "DescriptionEnhanced"))
				tooltip = strings.TrimSpace(in.companionTransients.Str(tr, "Tooltip"))
				actName = strings.TrimSpace(in.companionTransients.Str(tr, "SpecialActionName"))
				actDesc = strings.TrimSpace(in.companionTransients.Str(tr, "SpecialActionDescription"))
				atk = in.companionTransients.Int(tr, "Attack")
				def = in.companionTransients.Int(tr, "Defense")
				spd = in.companionTransients.Int(tr, "Speed")
				skillTypeID = in.companionTransients.Int(tr, "MinionSkillType")
				hasAoE = in.companionTransients.Bool(tr, "HasAreaAttack")
				strGate = in.companionTransients.Bool(tr, "StrengthGate")
				strEye = in.companionTransients.Bool(tr, "StrengthEye")
				strShield = in.companionTransients.Bool(tr, "StrengthShield")
				strArcana = in.companionTransients.Bool(tr, "StrengthArcana")
			}
		}
		if skillTypeID > 0 && in.minionSkillTypes != nil {
			if sr, ok := in.minionSkillTypes.Rows[skillTypeID]; ok {
				skillTypeName = strings.TrimSpace(in.minionSkillTypes.Str(sr, "Name"))
			}
		}

		portraitID := 0
		if iconID >= 4000 {
			portraitID = iconID + 64000
		}

		itemID := 0
		itemName := ""
		itemIconID := 0
		if in.companionToItem != nil {
			if iid := in.companionToItem[compID]; iid > 0 {
				itemID = iid
				if s, ok := in.itemSummaryByID[iid]; ok {
					itemName = s.NameCn
					itemIconID = s.IconID
				}
				out.companionByItem[iid] = compID
			}
		}

		entry := CompanionEntry{
			ID:                       compID,
			NameCn:                   namePrimary,
			NameZh:                   nameZh,
			NameEn:                   nameEn,
			NameJa:                   nameJa,
			Description:              desc,
			DescriptionEnhanced:      descEnh,
			Tooltip:                  tooltip,
			IconID:                   iconID,
			PortraitIconID:           portraitID,
			Order:                    order,
			BehaviorID:               behID,
			BehaviorName:             behName,
			RaceID:                   raceID,
			RaceName:                 raceName,
			Cost:                     in.companionsPrimary.Int(row, "Cost"),
			HP:                       in.companionsPrimary.Int(row, "HP"),
			Attack:                   atk,
			Defense:                  def,
			Speed:                    spd,
			SkillCost:                in.companionsPrimary.Int(row, "SkillCost"),
			SkillAngle:               in.companionsPrimary.Int(row, "SkillAngle"),
			SkillTypeID:              skillTypeID,
			SkillTypeName:            skillTypeName,
			SpecialActionName:        actName,
			SpecialActionDescription: actDesc,
			HasAreaAttack:            hasAoE,
			StrengthGate:             strGate,
			StrengthEye:              strEye,
			StrengthShield:           strShield,
			StrengthArcana:           strArcana,
			Battle:                   in.companionsPrimary.Bool(row, "Battle"),
			ItemID:                   itemID,
			ItemName:                 itemName,
			ItemIconID:               itemIconID,
			ModelCharaID:             in.companionsPrimary.Int(row, "Model"),
			Scale:                    float32(in.companionsPrimary.Int(row, "Scale")) / 100.0,
		}
		out.companions = append(out.companions, entry)
		out.companionByID[compID] = entry
	}

	sort.Slice(out.companions, func(i, j int) bool {
		a, b := out.companions[i], out.companions[j]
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

	for rid, cnt := range raceCount {
		out.raceList = append(out.raceList, CompanionRaceInfo{
			ID:    rid,
			Name:  raceNames[rid],
			Count: cnt,
		})
	}
	sort.Slice(out.raceList, func(i, j int) bool { return out.raceList[i].ID < out.raceList[j].ID })

	for bid, cnt := range behCount {
		out.behaviorList = append(out.behaviorList, CompanionBehaviorInfo{
			ID:    bid,
			Name:  behNames[bid],
			Count: cnt,
		})
	}
	sort.Slice(out.behaviorList, func(i, j int) bool { return out.behaviorList[i].ID < out.behaviorList[j].ID })

	return out
}
