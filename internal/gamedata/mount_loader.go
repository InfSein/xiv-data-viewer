package gamedata

import (
	"fmt"
	"sort"
	"strings"

	"github.com/InfSein/xiv-data-viewer/internal/i18n"
	"github.com/InfSein/xiv-data-viewer/internal/sqpack"
)

var mountNeededFields = []string{
	"Singular", "Icon", "RideBGM", "MountAction",
	"Order", "UIPriority", "ExtraSeats",
	"IsAirborne", "IsEmote", "IsImmobile", "HideHeadgear",
	"ModelChara", "EquipHead", "EquipBody", "EquipLeg", "EquipFoot",
}

type mountLoaderInput struct {
	appLang         i18n.Lang
	mountsPrimary   *sqpack.SchemaSheet
	mountsCn        *sqpack.SchemaSheet
	mountsEn        *sqpack.SchemaSheet
	mountsJa        *sqpack.SchemaSheet
	mountTransients *sqpack.SchemaSheet
	mountActions    *sqpack.SchemaSheet
	actions         *sqpack.SchemaSheet
	bgmByID         map[int]MusicEntry
	orchByFile      map[string]MusicEntry
	mountToItem     map[int]int
	itemSummaryByID map[int]ItemSummary
}

type mountIndices struct {
	mounts      []MountEntry
	mountByID   map[int]MountEntry
	mountByItem map[int]int
}

func buildMountData(in mountLoaderInput) mountIndices {
	in.appLang = resolveAppLang(in.appLang)
	out := mountIndices{
		mountByID:   make(map[int]MountEntry),
		mountByItem: make(map[int]int),
	}
	if in.mountsPrimary == nil || len(in.mountsPrimary.Rows) == 0 {
		return out
	}

	resolveBGM := func(bgmID int) *DutyBGMRef {
		if bgmID <= 0 || in.bgmByID == nil {
			return nil
		}
		b, ok := in.bgmByID[bgmID]
		if !ok || b.IsPlaceholder {
			return nil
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
		return &DutyBGMRef{
			BGMID:    bgmID,
			Title:    title,
			SubTitle: sub,
			File:     b.File,
			Role:     i18n.T(in.appLang, "gamedata.music.role_mount"),
		}
	}

	var mountActionCols [6]int
	if in.mountActions != nil {
		for i := 0; i < 6; i++ {
			mountActionCols[i] = in.mountActions.Col(fmt.Sprintf("Action[%d]", i))
		}
	}

	out.mounts = make([]MountEntry, 0, len(in.mountsPrimary.Rows))
	for mountID, row := range in.mountsPrimary.Rows {
		if mountID <= 0 {
			continue
		}
		namePrimary := strings.TrimSpace(in.mountsPrimary.Str(row, "Singular"))
		if namePrimary == "" {
			continue
		}
		iconID := in.mountsPrimary.Int(row, "Icon")
		order := in.mountsPrimary.Int(row, "Order")
		// 跳过既无图标又未列入坐骑图鉴的内部占位条目
		if iconID <= 0 && order < 0 {
			continue
		}

		nameZh, nameEn, nameJa := "", "", ""
		if in.mountsCn != nil {
			if r, ok := in.mountsCn.Rows[mountID]; ok {
				nameZh = strings.TrimSpace(in.mountsCn.Str(r, "Singular"))
			}
		}
		if in.mountsEn != nil {
			if r, ok := in.mountsEn.Rows[mountID]; ok {
				nameEn = strings.TrimSpace(in.mountsEn.Str(r, "Singular"))
			}
		}
		if in.mountsJa != nil {
			if r, ok := in.mountsJa.Rows[mountID]; ok {
				nameJa = strings.TrimSpace(in.mountsJa.Str(r, "Singular"))
			}
		}

		desc, descEnh, tooltip := "", "", ""
		if in.mountTransients != nil {
			if tr, ok := in.mountTransients.Rows[mountID]; ok {
				desc = strings.TrimSpace(in.mountTransients.Str(tr, "Description"))
				descEnh = strings.TrimSpace(in.mountTransients.Str(tr, "DescriptionEnhanced"))
				tooltip = strings.TrimSpace(in.mountTransients.Str(tr, "Tooltip"))
			}
		}

		portraitID := 0
		if iconID >= 4000 {
			portraitID = iconID + 64000
		}

		extraSeats := in.mountsPrimary.Int(row, "ExtraSeats")
		if extraSeats < 0 {
			extraSeats = 0
		}
		seats := 1 + extraSeats

		rideBGMID := in.mountsPrimary.Int(row, "RideBGM")
		rideBGM := resolveBGM(rideBGMID)

		var mountActs []MountActionInfo
		if maID := in.mountsPrimary.Int(row, "MountAction"); maID > 0 && in.mountActions != nil && in.actions != nil {
			if maRow, ok := in.mountActions.Rows[maID]; ok {
				seenAct := make(map[int]bool, 6)
				for i := 0; i < 6; i++ {
					if mountActionCols[i] < 0 {
						continue
					}
					actID := maRow.IntAt(mountActionCols[i])
					if actID <= 0 || seenAct[actID] {
						continue
					}
					seenAct[actID] = true
					if aRow, ok2 := in.actions.Rows[actID]; ok2 {
						aName := strings.TrimSpace(in.actions.Str(aRow, "Name"))
						if aName != "" {
							mountActs = append(mountActs, MountActionInfo{
								ID:     actID,
								Name:   aName,
								IconID: in.actions.Int(aRow, "Icon"),
							})
						}
					}
				}
			}
		}

		itemID := 0
		itemName := ""
		itemIconID := 0
		if in.mountToItem != nil {
			if iid := in.mountToItem[mountID]; iid > 0 {
				itemID = iid
				if s, ok := in.itemSummaryByID[iid]; ok {
					itemName = s.NameCn
					itemIconID = s.IconID
				}
				out.mountByItem[iid] = mountID
			}
		}

		entry := MountEntry{
			ID:                  mountID,
			NameCn:              namePrimary,
			NameZh:              nameZh,
			NameEn:              nameEn,
			NameJa:              nameJa,
			Description:         desc,
			DescriptionEnhanced: descEnh,
			Tooltip:             tooltip,
			IconID:              iconID,
			PortraitIconID:      portraitID,
			Order:               order,
			UIPriority:          in.mountsPrimary.Int(row, "UIPriority"),
			Seats:               seats,
			ExtraSeats:          extraSeats,
			IsAirborne:          in.mountsPrimary.Bool(row, "IsAirborne"),
			IsEmote:             in.mountsPrimary.Bool(row, "IsEmote"),
			IsImmobile:          in.mountsPrimary.Bool(row, "IsImmobile"),
			HideHeadgear:        in.mountsPrimary.Bool(row, "HideHeadgear"),
			RideBGMID:           rideBGMID,
			RideBGM:             rideBGM,
			Actions:             mountActs,
			ItemID:              itemID,
			ItemName:            itemName,
			ItemIconID:          itemIconID,
			ModelCharaID:        in.mountsPrimary.Int(row, "ModelChara"),
			EquipHead:           in.mountsPrimary.Int(row, "EquipHead"),
			EquipBody:           in.mountsPrimary.Int(row, "EquipBody"),
			EquipLeg:            in.mountsPrimary.Int(row, "EquipLeg"),
			EquipFoot:           in.mountsPrimary.Int(row, "EquipFoot"),
		}
		out.mounts = append(out.mounts, entry)
		out.mountByID[mountID] = entry
	}

	sort.Slice(out.mounts, func(i, j int) bool {
		a, b := out.mounts[i], out.mounts[j]
		aHasOrder := a.Order >= 0
		bHasOrder := b.Order >= 0
		if aHasOrder != bHasOrder {
			return aHasOrder
		}
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		if a.UIPriority != b.UIPriority {
			return a.UIPriority < b.UIPriority
		}
		return a.ID < b.ID
	})

	return out
}
