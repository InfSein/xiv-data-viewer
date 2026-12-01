package uiapp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

type recentCounts struct {
	all         int
	item        int
	quest       int
	leve        int
	duty        int
	mount       int
	companion   int
	tripletriad int
	action      int
	music       int
}

type resolvedRecentEntry struct {
	kind     config.RecordKind
	id       int
	title    string
	subtitle string
	meta     string
	iconID   int
	aliases  []string
}

func paginateListRange(total, reqPage, pageSize int) (page, totalPages, start, end int) {
	if pageSize <= 0 {
		pageSize = 30
	}
	totalPages = max(1, (total+pageSize-1)/pageSize)
	page = reqPage
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start = (page - 1) * pageSize
	end = min(total, start+pageSize)
	return
}

func matchRecordSearch(qLower string, numericID int, id int, fields ...string) bool {
	if qLower == "" {
		return true
	}
	if numericID > 0 && id == numericID {
		return true
	}
	if strings.Contains(strconv.Itoa(id), strings.TrimPrefix(qLower, "#")) && strings.HasPrefix(qLower, "#") {
		return true
	}
	for _, f := range fields {
		if f != "" && strings.Contains(strings.ToLower(f), qLower) {
			return true
		}
	}
	return false
}

func parseSearchNumericID(q string) int {
	raw := strings.TrimPrefix(strings.TrimSpace(q), "#")
	if raw == "" {
		return -1
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return -1
		}
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return -1
	}
	return v
}

func (a *App) resolveHistoryEntry(rec config.HistoryRecord) (resolvedRecentEntry, bool) {
	if a.service == nil || a.service.Store() == nil || rec.ID <= 0 {
		return resolvedRecentEntry{}, false
	}
	store := a.service.Store()
	switch rec.Kind {
	case config.RecordKindItem:
		it, ok := store.ItemSummaryByID[rec.ID]
		if !ok {
			return resolvedRecentEntry{}, false
		}
		sub := nonEmptyStr(it.CategoryName, a.t("common.other"))
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    it.NameCn,
			subtitle: sub,
			meta:     buildItemRowMeta(it),
			iconID:   it.IconID,
			aliases:  []string{it.NameZh, it.NameJa, it.NameEn, sub},
		}, true

	case config.RecordKindQuest:
		q := a.service.GetQuestDetail(rec.ID)
		if q == nil {
			return resolvedRecentEntry{}, false
		}
		title := gamedata.CleanQuestTitle(q.NameCn)
		if title == "" {
			title = q.NameCn
		}
		sub := a.formatQuestRowType(*q)
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    title,
			subtitle: sub,
			meta:     formatQuestRowMeta(*q),
			iconID:   q.IconID,
			aliases:  []string{q.NameCn, q.NameZh, q.NameJa, q.NameEn, q.GenreName, q.SectionName, q.InternalID, sub},
		}, true

	case config.RecordKindLeve:
		lv := a.service.GetLeveDetail(rec.ID)
		if lv == nil {
			return resolvedRecentEntry{}, false
		}
		iconID := lv.AssignmentTypeIconID
		if iconID <= 0 {
			iconID = lv.IconCityState
		}
		sub := nonEmptyStr(lv.AssignmentTypeName, nonEmptyStr(lv.ClassJobCategoryName, lv.LeveKindLabel))
		meta := ""
		if lv.ClassJobLevel > 0 {
			meta = fmt.Sprintf("Lv.%d", lv.ClassJobLevel)
		}
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    lv.NameCn,
			subtitle: sub,
			meta:     meta,
			iconID:   iconID,
			aliases:  []string{lv.NameZh, lv.NameJa, lv.NameEn, lv.TownName, lv.ClientName, sub},
		}, true

	case config.RecordKindDuty:
		d := a.service.GetDutyDetail(rec.ID)
		if d == nil {
			return resolvedRecentEntry{}, false
		}
		sub := a.formatDutyRowSubtitle(*d)
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    d.NameCn,
			subtitle: sub,
			meta:     formatDutyRowMeta(*d),
			iconID:   d.IconID,
			aliases:  []string{d.NameZh, d.NameJa, d.NameEn, d.NameShort, d.ShortCode, d.ContentTypeName, d.UICategoryName, d.PlaceName, d.ExpansionName, sub},
		}, true

	case config.RecordKindMount:
		m := a.service.GetMountDetail(rec.ID)
		if m == nil {
			return resolvedRecentEntry{}, false
		}
		sub := a.formatMountRowSubtitle(*m)
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    m.NameCn,
			subtitle: sub,
			meta:     a.formatMountRowMeta(*m),
			iconID:   m.IconID,
			aliases:  []string{m.NameZh, m.NameJa, m.NameEn, m.ItemName, sub},
		}, true

	case config.RecordKindCompanion:
		comp := a.service.GetCompanionDetail(rec.ID)
		if comp == nil {
			return resolvedRecentEntry{}, false
		}
		sub := a.formatCompanionRowSubtitle(*comp)
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    comp.NameCn,
			subtitle: sub,
			meta:     formatCompanionRowMeta(*comp),
			iconID:   comp.IconID,
			aliases:  []string{comp.NameZh, comp.NameJa, comp.NameEn, comp.RaceName, comp.BehaviorName, comp.ItemName, sub},
		}, true

	case config.RecordKindTripleTriadCard:
		card := a.service.GetTripleTriadCardDetail(rec.ID)
		if card == nil {
			return resolvedRecentEntry{}, false
		}
		sub := a.formatTripleTriadRowSubtitle(*card)
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    card.NameCn,
			subtitle: sub,
			meta:     formatTripleTriadSidesCompact(*card),
			iconID:   tripleTriadListIconID(*card),
			aliases:  []string{card.NameZh, card.NameJa, card.NameEn, card.CardNumberLabel, card.CardTypeName, card.ItemName, sub},
		}, true

	case config.RecordKindAction:
		act := a.service.GetActionDetail(rec.ID, 0)
		if act == nil {
			return resolvedRecentEntry{}, false
		}
		sub := a.formatActionRowSubtitle(*act)
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    act.NameCn,
			subtitle: sub,
			meta:     a.formatActionRowMeta(*act),
			iconID:   act.IconID,
			aliases:  []string{act.NameZh, act.NameJa, act.NameEn, act.ClassJobName, act.CategoryName, sub},
		}, true

	case config.RecordKindBGM, config.RecordKindOrchestrion:
		m := a.service.GetMusicDetail(config.MusicKindOfRecord(rec.Kind), rec.ID)
		if m == nil {
			return resolvedRecentEntry{}, false
		}
		title := nonEmptyMusicText(m.Title, m.FileStem, fmt.Sprintf("#%d", m.ID))
		sub := a.formatMusicRowSubtitle(*m)
		if sub == "" {
			sub = a.t("music.title")
		}
		meta := a.t("music.kind_bgm")
		if m.Kind == gamedata.MusicKindOrchestrion {
			meta = a.t("music.kind_orch")
		}
		return resolvedRecentEntry{
			kind:     rec.Kind,
			id:       rec.ID,
			title:    title,
			subtitle: sub,
			meta:     meta,
			iconID:   m.ItemIconID,
			aliases:  []string{m.Title, m.NameCn, m.NameZh, m.NameJa, m.NameEn, m.FileStem, m.File, m.ExpansionName, m.CategoryName, m.ItemName, m.UsageSummary},
		}, true
	}
	return resolvedRecentEntry{}, false
}

func (a *App) filteredRecentEntries() ([]resolvedRecentEntry, recentCounts) {
	var counts recentCounts
	resolved := make([]resolvedRecentEntry, 0, len(a.records.Recent))
	for _, rec := range a.records.Recent {
		entry, ok := a.resolveHistoryEntry(rec)
		if !ok {
			continue
		}
		counts.all++
		switch entry.kind {
		case config.RecordKindItem:
			counts.item++
		case config.RecordKindQuest:
			counts.quest++
		case config.RecordKindLeve:
			counts.leve++
		case config.RecordKindDuty:
			counts.duty++
		case config.RecordKindMount:
			counts.mount++
		case config.RecordKindCompanion:
			counts.companion++
		case config.RecordKindTripleTriadCard:
			counts.tripletriad++
		case config.RecordKindAction:
			counts.action++
		case config.RecordKindBGM, config.RecordKindOrchestrion:
			counts.music++
		}
		resolved = append(resolved, entry)
	}

	kindFilter := a.recentFilter
	if kindFilter == "" {
		kindFilter = "all"
	}
	qRaw := strings.TrimSpace(a.recentQueryQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)

	out := make([]resolvedRecentEntry, 0, len(resolved))
	for _, e := range resolved {
		if kindFilter != "all" {
			if kindFilter == "music" {
				if !config.IsMusicRecordKind(e.kind) {
					continue
				}
			} else if string(e.kind) != kindFilter {
				continue
			}
		}
		if qLower != "" {
			fields := append([]string{e.title, e.subtitle}, e.aliases...)
			if !matchRecordSearch(qLower, numID, e.id, fields...) {
				continue
			}
		}
		out = append(out, e)
	}
	return out, counts
}

func (a *App) selectRecentEntry(kind config.RecordKind, id int) {
	if a.service == nil || id <= 0 {
		return
	}
	a.recentSelectedKind = kind
	a.recentSelectedID = id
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
	a.recentAction = nil
	a.recentMusicDetail = nil

	switch kind {
	case config.RecordKindItem:
		a.recentItemDetail = a.service.GetItemDetail(id)
		a.recentItemRecipeIdx = 0
		a.recentItemScroll.Y = 0
	case config.RecordKindQuest:
		a.recentQuest = a.service.GetQuestDetail(id)
		a.recentQuestSummaryOpen = false
		a.recentQuestDialogueOpen = false
		a.recentQuestScroll.Y = 0
		isCur := func() bool { return a.recentSelectedKind == config.RecordKindQuest && a.recentSelectedID == id }
		a.loadQuestTextAsync(
			id,
			&a.recentQuestTextSeq,
			&a.recentQuestTextLoading,
			isCur,
			func(txt *gamedata.QuestTextData) { a.recentQuestText = txt },
		)
		if a.recentQuest != nil && len(a.recentQuest.Cutscenes) > 0 {
			a.loadQuestCutscenesAsync(
				id,
				&a.recentQuestCutscenesSeq,
				&a.recentQuestCutscenesLoading,
				isCur,
				func(cuts []gamedata.QuestCutsceneEntry) { a.recentQuestCutscenes = cuts },
			)
		}
	case config.RecordKindLeve:
		a.recentLeve = a.service.GetLeveDetail(id)
		a.recentLeveScroll.Y = 0
	case config.RecordKindDuty:
		a.recentDuty = a.service.GetDutyDetail(id)
		a.recentDutyScroll.Y = 0
	case config.RecordKindMount:
		a.recentMount = a.service.GetMountDetail(id)
		a.recentMountScroll.Y = 0
	case config.RecordKindCompanion:
		a.recentCompanion = a.service.GetCompanionDetail(id)
		a.recentCompanionScroll.Y = 0
	case config.RecordKindTripleTriadCard:
		a.recentTTCard = a.service.GetTripleTriadCardDetail(id)
		a.recentTTScroll.Y = 0
	case config.RecordKindAction:
		a.recentAction = a.service.GetActionDetail(id, 0)
		a.recentActionScroll.Y = 0
	case config.RecordKindBGM, config.RecordKindOrchestrion:
		a.recentMusicDetail = a.service.GetMusicDetail(config.MusicKindOfRecord(kind), id)
		a.recentMusicScroll.Y = 0
		if a.recentMusicDetail != nil {
			targetKind := kind
			targetID := id
			a.prepareMusicDetailSlot(&a.recentMusicAudioSlot, a.recentMusicDetail, func() bool {
				return a.recentSelectedKind == targetKind && a.recentSelectedID == targetID
			})
		}
	}
}

func (a *App) restoreRecentSelection() {
	if a.service == nil {
		return
	}
	rec := a.records.LastVisited.Recent
	if rec == nil || rec.ID <= 0 {
		return
	}
	filtered, _ := a.filteredRecentEntries()
	for idx, entry := range filtered {
		if entry.kind == rec.Kind && entry.id == rec.ID {
			page := idx/30 + 1
			a.recentPage = page
			a.recentPageStr = strconv.Itoa(page)
			a.recentSelectedKind = rec.Kind
			a.recentSelectedID = rec.ID
			a.scrollRecentListKey = fmt.Sprintf("%s:%d", rec.Kind, rec.ID)
			return
		}
	}
}

func (a *App) ensureRecentSelection() {
	if a.service == nil {
		return
	}
	filtered, counts := a.filteredRecentEntries()
	if counts.all == 0 {
		a.recentSelectedKind = ""
		a.recentSelectedID = 0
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
		return
	}

	// 若当前选中项依然存在且对应详情可用，保持选中
	if a.recentSelectedID > 0 && a.recentSelectedKind != "" {
		for _, rec := range a.records.Recent {
			if rec.Kind == a.recentSelectedKind && rec.ID == a.recentSelectedID {
				switch rec.Kind {
				case config.RecordKindItem:
					if a.recentItemDetail != nil {
						return
					}
				case config.RecordKindQuest:
					if a.recentQuest != nil {
						return
					}
				case config.RecordKindLeve:
					if a.recentLeve != nil {
						return
					}
				case config.RecordKindDuty:
					if a.recentDuty != nil {
						return
					}
				case config.RecordKindMount:
					if a.recentMount != nil {
						return
					}
				case config.RecordKindCompanion:
					if a.recentCompanion != nil {
						return
					}
				case config.RecordKindTripleTriadCard:
					if a.recentTTCard != nil {
						return
					}
				case config.RecordKindAction:
					if a.recentAction != nil {
						return
					}
				case config.RecordKindBGM, config.RecordKindOrchestrion:
					if a.recentMusicDetail != nil {
						return
					}
				}
				a.selectRecentEntry(rec.Kind, rec.ID)
				return
			}
		}
	}

	if len(filtered) > 0 {
		a.selectRecentEntry(filtered[0].kind, filtered[0].id)
		return
	}
	for _, rec := range a.records.Recent {
		if _, ok := a.resolveHistoryEntry(rec); ok {
			a.selectRecentEntry(rec.Kind, rec.ID)
			return
		}
	}
}

func (a *App) refreshRecentAndFavoriteDetails() {
	if a.service == nil {
		return
	}
	if a.recentSelectedID > 0 && a.recentSelectedKind != "" {
		a.selectRecentEntry(a.recentSelectedKind, a.recentSelectedID)
	}
	if a.favSelectedItemID > 0 {
		a.selectFavoriteItem(a.favSelectedItemID, false)
	}
	if a.favSelectedQuestID > 0 {
		a.selectFavoriteQuest(a.favSelectedQuestID, false)
	}
	if a.favSelectedLeveID > 0 {
		a.selectFavoriteLeve(a.favSelectedLeveID, false)
	}
	if a.favSelectedDutyID > 0 {
		a.selectFavoriteDuty(a.favSelectedDutyID, false)
	}
	if a.favSelectedMountID > 0 {
		a.selectFavoriteMount(a.favSelectedMountID, false)
	}
	if a.favSelectedCompanionID > 0 {
		a.selectFavoriteCompanion(a.favSelectedCompanionID, false)
	}
	if a.favSelectedTTCardID > 0 {
		a.selectFavoriteTripleTriad(a.favSelectedTTCardID, false)
	}
	if a.favSelectedActionID > 0 {
		a.selectFavoriteAction(a.favSelectedActionID, false)
	}
	if a.favMusicDetail != nil {
		a.selectFavoriteMusic(a.favMusicDetail.Kind, a.favMusicDetail.ID, false)
	}
}

func (a *App) hasRecentFilter() bool {
	return strings.TrimSpace(a.recentQueryQ) != "" || (a.recentFilter != "" && a.recentFilter != "all")
}

func (a *App) resetRecentFilters() {
	a.recentQueryQ = ""
	a.recentFilter = "all"
	a.recentPage = 1
	a.recentPageStr = "1"
	a.recentListScroll.Y = 0
}

func (a *App) recentKindTag(kind config.RecordKind) (string, pillKind) {
	switch kind {
	case config.RecordKindQuest:
		return a.t("recent.tag_quest"), pillWarning
	case config.RecordKindLeve:
		return a.t("recent.tag_leve"), pillPositive
	case config.RecordKindDuty:
		return a.t("recent.tag_duty"), pillWarning
	case config.RecordKindMount:
		return a.t("recent.tag_mount"), pillPositive
	case config.RecordKindCompanion:
		return a.t("recent.tag_companion"), pillAccent
	case config.RecordKindTripleTriadCard:
		return a.t("recent.tag_tripletriad"), pillWarning
	case config.RecordKindAction:
		return a.t("recent.tag_action"), pillPositive
	case config.RecordKindBGM, config.RecordKindOrchestrion:
		return a.t("recent.tag_music"), pillAccent
	default:
		return a.t("recent.tag_item"), pillNeutral
	}
}

func (a *App) renderRecentView(c *ui.Context) {
	a.ensureRecentSelection()
	kitResizer(c, "recent-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_recent_list"),
		func() { a.renderRecentListPane(c) },
		func() { a.renderRecentDetailPane(c) },
	)
}

func (a *App) renderRecentListPane(c *ui.Context) {
	t := themeOf(c)
	filtered, counts := a.filteredRecentEntries()
	page, totalPages, start, end := paginateListRange(len(filtered), a.recentPage, 30)
	if page != a.recentPage {
		a.recentPage = page
		a.recentPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
					ui.Text(c, a.t("recent.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					cntTxt := a.tf("recent.count_cap", "count", formatInt(counts.all), "max", strconv.Itoa(config.MaxRecentRecords))
					if a.hasRecentFilter() {
						cntTxt = a.tf("common.items_count", "count", formatInt(len(filtered)))
					}
					numText(c, cntTxt).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})

				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.hasRecentFilter() {
						if kitButton(c, "recent-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
							a.resetRecentFilters()
						}
					}
					if counts.all > 0 {
						if kitButton(c, "recent-clear", a.t("recent.clear_all"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.clearRecent()
						}
					}
				})
			})

			a.renderPageSearchInput(c, "recent-page-search", &a.recentQueryQ, a.t("search.recent_placeholder"), a.t("search.recent_label"), func() {
				a.recentPage = 1
				a.recentPageStr = "1"
				a.recentListScroll.Y = 0
			})

			filters := []struct {
				mode  string
				label string
				cnt   int
			}{
				{"all", a.t("recent.filter_all"), counts.all},
				{"item", a.t("recent.filter_item"), counts.item},
				{"quest", a.t("recent.filter_quest"), counts.quest},
				{"leve", a.t("recent.filter_leve"), counts.leve},
				{"duty", a.t("recent.filter_duty"), counts.duty},
				{"mount", a.t("recent.filter_mount"), counts.mount},
				{"companion", a.t("recent.filter_companion"), counts.companion},
				{"tripletriad", a.t("recent.filter_tripletriad"), counts.tripletriad},
				{"action", a.t("recent.filter_action"), counts.action},
				{"music", a.t("recent.filter_music"), counts.music},
			}
			ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
				for _, f := range filters {
					active := a.recentFilter == f.mode
					cntStr := ""
					if f.cnt > 0 {
						cntStr = formatInt(f.cnt)
					}
					if kitToggleChip(c, "rec-flt-"+f.mode, f.label, cntStr, active, nil) {
						a.recentFilter = f.mode
						a.recentPage = 1
						a.recentPageStr = "1"
						a.recentListScroll.Y = 0
					}
				}
			})
		})

		if counts.all == 0 {
			kitEmpty(c, icoClock, a.t("recent.empty_title"), a.t("recent.empty_desc"), nil)
		} else if len(pageItems) == 0 {
			kitEmpty(c, icoSearch, a.t("recent.empty_filter_title"), a.t("recent.empty_filter_desc"), func() {
				if kitButton(c, "recent-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetRecentFilters()
				}
			})
		} else {
			ui.Scroll(c.Key("recent-list-scroll")).TrackScroll(&a.recentListScroll).Grow(1).Shrink(1).Children(func() {
				ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
					for _, e := range pageItems {
						isSel := e.kind == a.recentSelectedKind && e.id == a.recentSelectedID
						fav := a.isFavorite(e.kind, e.id)
						row := ui.ButtonBase(c.Key(fmt.Sprintf("recent-row-%s-%d", e.kind, e.id))).
							FillWidth().Padding(8, 10).Gap(10).Radius(t.radius.lg).
							AlignItems(ui.Center).Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))
						switch {
						case isSel && row.Hovered():
							row.Background(t.tint(2.25))
						case isSel:
							row.Background(t.tint(1.75))
						case row.Hovered():
							row.Background(t.tint(1))
						}
						row.Children(func() {
							if config.IsMusicRecordKind(e.kind) && e.iconID <= 0 {
								icoCol := t.muted
								bg := t.tint(1)
								if isSel {
									icoCol = t.primary
									bg = t.tint(2)
								}
								ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(bg).Border(hairline, t.border).Center().Shrink(0).Children(func() {
									ui.Icon(c, icoMusic).Size(15, 15).TextColor(icoCol)
								})
							} else {
								a.drawGameIcon(c, e.iconID, false, 32, t.radius.md)
							}
							ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
								ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
									fw := 500
									if isSel {
										fw = 600
									}
									ui.Text(c, e.title).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
									ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
										if fav {
											ui.Icon(c, icoStarFill).Size(11, 11).TextColor(t.attention)
										}
										numTextf(c, "#%d", e.id).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
									})
								})
								ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
									tagLbl, tagKind := a.recentKindTag(e.kind)
									ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
										drawPill(c, tagLbl, tagKind)
										ui.Text(c, e.subtitle).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
									})
									if e.meta != "" {
										numText(c, e.meta).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
									}
								})
							})
						})
						a.attachRecordContextMenu(c, row, e.kind, e.id)
						rowKey := fmt.Sprintf("%s:%d", e.kind, e.id)
						if a.scrollRecentListKey != "" && a.scrollRecentListKey == rowKey {
							row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
							a.scrollRecentListKey = ""
						}
						if row.Clicked() {
							a.selectRecentEntry(e.kind, e.id)
							a.persistLastVisitedRecent(e.kind, e.id)
						}
					}
				})
			})
		}

		a.renderPaginationBar(
			c,
			"recent-pg",
			page,
			totalPages,
			&a.recentPageStr,
			func(next int) {
				a.recentPage = next
				a.recentPageStr = strconv.Itoa(next)
				a.recentListScroll.Y = 0
			},
		)
	})
}

func (a *App) renderRecentDetailPane(c *ui.Context) {
	switch a.recentSelectedKind {
	case config.RecordKindItem:
		a.renderItemDetailWithOpts(c, itemDetailPaneOpts{
			keyPrefix:       "recent-item",
			showOpenInMain:  true,
			detail:          a.recentItemDetail,
			activeRecipeIdx: &a.recentItemRecipeIdx,
			scroll:          &a.recentItemScroll,
			onJumpItem:      a.inspectItemFromOtherTab,
			onJumpQuest:     a.inspectQuestFromOtherTab,
			onJumpLeve:      a.inspectLeveFromOtherTab,
		})
	case config.RecordKindQuest:
		a.renderQuestDetailWithOpts(c, questDetailPaneOpts{
			keyPrefix:        "recent-quest",
			showOpenInMain:   true,
			quest:            a.recentQuest,
			questText:        a.recentQuestText,
			textLoading:      a.recentQuestTextLoading,
			cutscenes:        a.recentQuestCutscenes,
			cutscenesLoading: a.recentQuestCutscenesLoading,
			summaryOpen:      &a.recentQuestSummaryOpen,
			dialogueOpen:     &a.recentQuestDialogueOpen,
			scroll:           &a.recentQuestScroll,
			onJumpItem:       a.inspectItemFromOtherTab,
			onJumpQuest:      a.inspectQuestFromOtherTab,
			onJumpBGM:        a.inspectBGMFromOtherTab,
		})
	case config.RecordKindLeve:
		a.renderLeveDetailWithOpts(c, leveDetailPaneOpts{
			keyPrefix:      "recent-leve",
			showOpenInMain: true,
			leve:           a.recentLeve,
			scroll:         &a.recentLeveScroll,
			onJumpItem:     a.inspectItemFromOtherTab,
		})
	case config.RecordKindDuty:
		a.renderDutyDetailWithOpts(c, dutyDetailPaneOpts{
			keyPrefix:      "recent-duty",
			showOpenInMain: true,
			duty:           a.recentDuty,
			scroll:         &a.recentDutyScroll,
			onJumpItem:     a.inspectItemFromOtherTab,
			onJumpQuest:    a.inspectQuestFromOtherTab,
			onJumpDuty:     a.inspectDutyFromOtherTab,
			onJumpBGM:      a.inspectBGMFromOtherTab,
		})
	case config.RecordKindMount:
		a.renderMountDetailWithOpts(c, mountDetailPaneOpts{
			keyPrefix:      "recent-mount",
			showOpenInMain: true,
			mount:          a.recentMount,
			scroll:         &a.recentMountScroll,
			onJumpItem:     a.inspectItemFromOtherTab,
			onJumpBGM:      a.inspectBGMFromOtherTab,
		})
	case config.RecordKindCompanion:
		a.renderCompanionDetailWithOpts(c, companionDetailPaneOpts{
			keyPrefix:      "recent-companion",
			showOpenInMain: true,
			companion:      a.recentCompanion,
			scroll:         &a.recentCompanionScroll,
			onJumpItem:     a.inspectItemFromOtherTab,
		})
	case config.RecordKindTripleTriadCard:
		a.renderTripleTriadDetailWithOpts(c, tripleTriadDetailPaneOpts{
			keyPrefix:      "recent-tt",
			showOpenInMain: true,
			card:           a.recentTTCard,
			scroll:         &a.recentTTScroll,
			onJumpItem:     a.inspectItemFromOtherTab,
			onJumpQuest:    a.inspectQuestFromOtherTab,
			onJumpDuty:     a.inspectDutyFromOtherTab,
			onJumpAch:      a.inspectAchievementFromOtherTab,
		})
	case config.RecordKindAction:
		a.renderActionDetailWithOpts(c, actionDetailPaneOpts{
			keyPrefix:      "recent-action",
			showOpenInMain: true,
			action:         a.recentAction,
			scroll:         &a.recentActionScroll,
			onJumpQuest:    a.inspectQuestFromOtherTab,
			onJumpAction:   a.inspectActionFromOtherTab,
		})
	case config.RecordKindBGM, config.RecordKindOrchestrion:
		targetKind := a.recentSelectedKind
		targetID := a.recentSelectedID
		a.renderMusicDetailWithOpts(c, musicDetailPaneOpts{
			keyPrefix:      "recent-music",
			showOpenInMain: true,
			entry:          a.recentMusicDetail,
			slot:           &a.recentMusicAudioSlot,
			scroll:         &a.recentMusicScroll,
			isStillCurrent: func() bool { return a.recentSelectedKind == targetKind && a.recentSelectedID == targetID },
			onJumpQuest:    a.inspectQuestFromOtherTab,
		})
	default:
		kitPanel(c, a.panelRadius(c)).Grow(1).Shrink(1).FillHeight().Children(func() {
			kitEmpty(c, icoClock, a.t("recent.detail_empty_title"), a.t("recent.detail_empty_desc"), nil)
		})
	}
}
