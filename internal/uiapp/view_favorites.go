package uiapp

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

type favoriteTabCounts struct {
	total       int
	item        int
	quest       int
	leve        int
	achievement int
	duty        int
	mount       int
	companion   int
	tripletriad int
	action      int
	music       int
}

func (a *App) favoriteItemsAll() []gamedata.ItemSummary {
	if a.service == nil || a.service.Store() == nil {
		return nil
	}
	byID := a.service.Store().ItemSummaryByID
	var out []gamedata.ItemSummary
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindItem {
			continue
		}
		if it, ok := byID[rec.ID]; ok {
			out = append(out, it)
		}
	}
	return out
}

func (a *App) favoriteQuestsAll() []gamedata.QuestEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.QuestEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindQuest {
			continue
		}
		if q := a.service.GetQuestDetail(rec.ID); q != nil {
			out = append(out, *q)
		}
	}
	return out
}

func (a *App) favoriteLevesAll() []gamedata.LeveEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.LeveEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindLeve {
			continue
		}
		if lv := a.service.GetLeveDetail(rec.ID); lv != nil {
			out = append(out, *lv)
		}
	}
	return out
}

func (a *App) favoriteAchievementsAll() []gamedata.AchievementEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.AchievementEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindAchievement {
			continue
		}
		if ach := a.service.GetAchievementDetail(rec.ID); ach != nil {
			out = append(out, *ach)
		}
	}
	return out
}

func (a *App) favoriteDutiesAll() []gamedata.DutyEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.DutyEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindDuty {
			continue
		}
		if d := a.service.GetDutyDetail(rec.ID); d != nil {
			out = append(out, *d)
		}
	}
	return out
}

func (a *App) favoriteMountsAll() []gamedata.MountEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.MountEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindMount {
			continue
		}
		if m := a.service.GetMountDetail(rec.ID); m != nil {
			out = append(out, *m)
		}
	}
	return out
}

func (a *App) favoriteCompanionsAll() []gamedata.CompanionEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.CompanionEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindCompanion {
			continue
		}
		if comp := a.service.GetCompanionDetail(rec.ID); comp != nil {
			out = append(out, *comp)
		}
	}
	return out
}

func (a *App) favoriteTripleTriadAll() []gamedata.TripleTriadCardEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.TripleTriadCardEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindTripleTriadCard {
			continue
		}
		if card := a.service.GetTripleTriadCardDetail(rec.ID); card != nil {
			out = append(out, *card)
		}
	}
	return out
}

func (a *App) favoriteActionsAll() []gamedata.JobActionEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.JobActionEntry
	for _, rec := range a.records.Favorites {
		if rec.Kind != config.RecordKindAction {
			continue
		}
		if act := a.service.GetActionDetail(rec.ID, 0); act != nil {
			out = append(out, *act)
		}
	}
	return out
}

func (a *App) favoriteMusicAll() []gamedata.MusicEntry {
	if a.service == nil {
		return nil
	}
	var out []gamedata.MusicEntry
	for _, rec := range a.records.Favorites {
		if !config.IsMusicRecordKind(rec.Kind) {
			continue
		}
		if m := a.service.GetMusicDetail(config.MusicKindOfRecord(rec.Kind), rec.ID); m != nil {
			out = append(out, *m)
		}
	}
	return out
}

func (a *App) favoriteCounts() favoriteTabCounts {
	items := a.favoriteItemsAll()
	quests := a.favoriteQuestsAll()
	leves := a.favoriteLevesAll()
	achs := a.favoriteAchievementsAll()
	duties := a.favoriteDutiesAll()
	mounts := a.favoriteMountsAll()
	comps := a.favoriteCompanionsAll()
	cards := a.favoriteTripleTriadAll()
	actions := a.favoriteActionsAll()
	musics := a.favoriteMusicAll()
	return favoriteTabCounts{
		total:       len(items) + len(quests) + len(leves) + len(achs) + len(duties) + len(mounts) + len(comps) + len(cards) + len(actions) + len(musics),
		item:        len(items),
		quest:       len(quests),
		leve:        len(leves),
		achievement: len(achs),
		duty:        len(duties),
		mount:       len(mounts),
		companion:   len(comps),
		tripletriad: len(cards),
		action:      len(actions),
		music:       len(musics),
	}
}

func (a *App) filteredFavoriteItems() ([]gamedata.ItemSummary, int) {
	all := a.favoriteItemsAll()
	qRaw := strings.TrimSpace(a.favItemQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)

	filtered := make([]gamedata.ItemSummary, 0, len(all))
	for _, it := range all {
		if !matchRecordSearch(qLower, numID, it.ID, it.NameCn, it.NameZh, it.NameJa, it.NameEn, it.CategoryName) {
			continue
		}
		filtered = append(filtered, it)
	}

	switch a.favItemSort {
	case "id_asc":
		sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].ID < filtered[j].ID })
	case "id_desc":
		sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].ID > filtered[j].ID })
	case "ilvl_desc":
		sort.SliceStable(filtered, func(i, j int) bool {
			if filtered[i].ItemLevel != filtered[j].ItemLevel {
				return filtered[i].ItemLevel > filtered[j].ItemLevel
			}
			return filtered[i].ID < filtered[j].ID
		})
	}
	return filtered, len(all)
}

func (a *App) filteredFavoriteQuests() ([]gamedata.QuestEntry, int) {
	all := a.favoriteQuestsAll()
	qRaw := strings.TrimSpace(a.favQuestQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	filter := a.favQuestFilter
	if filter == "" {
		filter = "all"
	}

	filtered := make([]gamedata.QuestEntry, 0, len(all))
	for _, q := range all {
		switch filter {
		case "msq":
			if !q.IsMSQ {
				continue
			}
		case "feature":
			if !q.IsFeature {
				continue
			}
		case "repeatable":
			if !q.IsRepeatable {
				continue
			}
		case "with_item":
			if len(q.RewardItems) == 0 {
				continue
			}
		case "with_cutscene":
			if len(q.Cutscenes) == 0 {
				continue
			}
		}
		cleanTitle := gamedata.CleanQuestTitle(q.NameCn)
		if !matchRecordSearch(qLower, numID, q.ID, cleanTitle, q.NameCn, q.NameZh, q.NameJa, q.NameEn, q.GenreName, q.SectionName, q.InternalID) {
			continue
		}
		filtered = append(filtered, q)
	}
	return filtered, len(all)
}

func (a *App) filteredFavoriteLeves() ([]gamedata.LeveEntry, int) {
	all := a.favoriteLevesAll()
	qRaw := strings.TrimSpace(a.favLeveQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	kind := a.favLeveKind
	if kind == "" {
		kind = "all"
	}

	filtered := make([]gamedata.LeveEntry, 0, len(all))
	for _, lv := range all {
		if kind != "all" && lv.LeveKind != kind {
			continue
		}
		if !matchRecordSearch(qLower, numID, lv.ID, lv.NameCn, lv.NameZh, lv.NameJa, lv.NameEn, lv.AssignmentTypeName, lv.TownName, lv.ClientName) {
			continue
		}
		filtered = append(filtered, lv)
	}
	return filtered, len(all)
}

func (a *App) filteredFavoriteAchievements() ([]gamedata.AchievementEntry, int) {
	all := a.favoriteAchievementsAll()
	qRaw := strings.TrimSpace(a.favAchQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	filter := a.favAchFilter
	if filter == "" {
		filter = "all"
	}

	filtered := make([]gamedata.AchievementEntry, 0, len(all))
	for _, ach := range all {
		if filter == "with_title" && ach.TitleID <= 0 {
			continue
		}
		if filter == "with_item" && ach.RewardItemID <= 0 {
			continue
		}
		if !matchRecordSearch(
			qLower, numID, ach.ID,
			ach.NameCn, ach.NameZh, ach.NameJa, ach.NameEn,
			ach.DescriptionCn,
			ach.TitleMasculineCn, ach.TitleFeminineCn, ach.TitleNameJa, ach.TitleNameEn,
			ach.RewardItemNameCn,
		) {
			continue
		}
		filtered = append(filtered, ach)
	}
	return filtered, len(all)
}

func (a *App) filteredFavoriteMusic() ([]gamedata.MusicEntry, int) {
	all := a.favoriteMusicAll()
	qRaw := strings.TrimSpace(a.favMusicQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	kindFilter := a.favMusicKind
	if kindFilter == "" {
		kindFilter = "all"
	}

	filtered := make([]gamedata.MusicEntry, 0, len(all))
	for _, m := range all {
		if kindFilter != "all" && m.Kind != kindFilter {
			continue
		}
		if qLower != "" {
			fields := []string{m.Title, m.NameCn, m.NameZh, m.NameJa, m.NameEn, m.FileStem, m.File, m.ExpansionName, m.CategoryName, m.ItemName, m.UsageSummary}
			for _, u := range m.Usages {
				fields = append(fields, u.Label, u.Role)
			}
			if !matchRecordSearch(qLower, numID, m.ID, fields...) {
				continue
			}
		}
		filtered = append(filtered, m)
	}
	return filtered, len(all)
}

func (a *App) selectFavoriteMusic(kind string, id int, record bool) {
	if a.service == nil || id <= 0 {
		return
	}
	detail := a.service.GetMusicDetail(kind, id)
	if detail == nil {
		return
	}
	a.favSelectedMusicKey = detail.Key
	a.favMusicDetail = detail
	a.favMusicDetailScroll.Y = 0
	if record {
		recKind := config.MusicRecordKind(detail.Kind)
		cur := a.records.LastVisited.FavMusic
		changed := cur == nil || cur.Kind != recKind || cur.ID != detail.ID
		a.records.LastVisited.FavMusic = &config.RecordRef{Kind: recKind, ID: detail.ID}
		if !a.recordRecent(recKind, detail.ID) && changed {
			a.saveRecordsAsync()
		}
	}
	targetKey := detail.Key
	a.prepareMusicDetailSlot(&a.favMusicAudioSlot, detail, func() bool {
		return a.favSelectedMusicKey == targetKey
	})
}

func (a *App) selectFavoriteItem(itemID int, record bool) {
	if a.service == nil || itemID <= 0 {
		return
	}
	detail := a.service.GetItemDetail(itemID)
	if detail == nil {
		return
	}
	a.favSelectedItemID = itemID
	a.favItemDetail = detail
	a.favItemRecipeIdx = 0
	a.favItemDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavItemID != itemID
		a.records.LastVisited.FavItemID = itemID
		if !a.recordRecent(config.RecordKindItem, itemID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) selectFavoriteQuest(questID int, record bool) {
	if a.service == nil || questID <= 0 {
		return
	}
	detail := a.service.GetQuestDetail(questID)
	if detail == nil {
		return
	}
	a.favSelectedQuestID = questID
	a.favQuest = detail
	a.favQuestSummaryOpen = false
	a.favQuestDialogueOpen = false
	a.favQuestText = nil
	a.favQuestCutscenes = nil
	a.favQuestCutscenesLoading = false
	a.favQuestDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavQuestID != questID
		a.records.LastVisited.FavQuestID = questID
		if !a.recordRecent(config.RecordKindQuest, questID) && changed {
			a.saveRecordsAsync()
		}
	}
	isCur := func() bool { return a.favSelectedQuestID == questID }
	a.loadQuestTextAsync(
		questID,
		&a.favQuestTextSeq,
		&a.favQuestTextLoading,
		isCur,
		func(txt *gamedata.QuestTextData) { a.favQuestText = txt },
	)
	if len(detail.Cutscenes) > 0 {
		a.loadQuestCutscenesAsync(
			questID,
			&a.favQuestCutscenesSeq,
			&a.favQuestCutscenesLoading,
			isCur,
			func(cuts []gamedata.QuestCutsceneEntry) { a.favQuestCutscenes = cuts },
		)
	}
}

func (a *App) selectFavoriteLeve(leveID int, record bool) {
	if a.service == nil || leveID <= 0 {
		return
	}
	detail := a.service.GetLeveDetail(leveID)
	if detail == nil {
		return
	}
	a.favSelectedLeveID = leveID
	a.favLeve = detail
	a.favLeveDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavLeveID != leveID
		a.records.LastVisited.FavLeveID = leveID
		if !a.recordRecent(config.RecordKindLeve, leveID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) filteredFavoriteDuties() ([]gamedata.DutyEntry, int) {
	all := a.favoriteDutiesAll()
	qRaw := strings.TrimSpace(a.favDutyQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	filter := a.favDutyFilter
	if filter == "" {
		filter = "all"
	}

	filtered := make([]gamedata.DutyEntry, 0, len(all))
	for _, d := range all {
		switch filter {
		case "dungeon":
			if d.ContentTypeID != 2 {
				continue
			}
		case "trial":
			if d.ContentTypeID != 4 {
				continue
			}
		case "raid":
			if d.ContentTypeID != 5 && d.ContentTypeID != 28 && d.ContentTypeID != 37 {
				continue
			}
		case "highend":
			if !d.HighEndDuty && d.ContentTypeID != 28 && d.ContentTypeID != 37 {
				continue
			}
		case "duty_support":
			if !d.HasDutySupport {
				continue
			}
		case "pvp":
			if !d.IsPvP && d.ContentTypeID != 6 {
				continue
			}
		}
		if !matchRecordSearch(qLower, numID, d.ID, d.NameCn, d.NameZh, d.NameJa, d.NameEn, d.NameShort, d.ShortCode, d.ContentTypeName, d.UICategoryName, d.PlaceName, d.ExpansionName) {
			continue
		}
		filtered = append(filtered, d)
	}
	return filtered, len(all)
}

func (a *App) selectFavoriteDuty(dutyID int, record bool) {
	if a.service == nil || dutyID <= 0 {
		return
	}
	detail := a.service.GetDutyDetail(dutyID)
	if detail == nil {
		return
	}
	a.favSelectedDutyID = dutyID
	a.favDuty = detail
	a.favDutyDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavDutyID != dutyID
		a.records.LastVisited.FavDutyID = dutyID
		if !a.recordRecent(config.RecordKindDuty, dutyID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) filteredFavoriteMounts() ([]gamedata.MountEntry, int) {
	all := a.favoriteMountsAll()
	qRaw := strings.TrimSpace(a.favMountQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	filter := a.favMountFilter
	if filter == "" {
		filter = "all"
	}

	filtered := make([]gamedata.MountEntry, 0, len(all))
	for _, m := range all {
		switch filter {
		case "multi_seat":
			if m.ExtraSeats <= 0 {
				continue
			}
		case "airborne":
			if !m.IsAirborne {
				continue
			}
		case "with_action":
			if len(m.Actions) == 0 {
				continue
			}
		case "with_bgm":
			if m.RideBGMID <= 0 {
				continue
			}
		case "with_item":
			if m.ItemID <= 0 {
				continue
			}
		}
		bgmTitle := ""
		if m.RideBGM != nil {
			bgmTitle = m.RideBGM.Title
		}
		if !matchRecordSearch(qLower, numID, m.ID, m.NameCn, m.NameZh, m.NameJa, m.NameEn, m.ItemName, bgmTitle, m.Description, m.Tooltip) {
			continue
		}
		filtered = append(filtered, m)
	}
	return filtered, len(all)
}

func (a *App) selectFavoriteMount(mountID int, record bool) {
	if a.service == nil || mountID <= 0 {
		return
	}
	detail := a.service.GetMountDetail(mountID)
	if detail == nil {
		return
	}
	a.favSelectedMountID = mountID
	a.favMount = detail
	a.favMountDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavMountID != mountID
		a.records.LastVisited.FavMountID = mountID
		if !a.recordRecent(config.RecordKindMount, mountID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) filteredFavoriteCompanions() ([]gamedata.CompanionEntry, int) {
	all := a.favoriteCompanionsAll()
	qRaw := strings.TrimSpace(a.favCompanionQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	filter := a.favCompanionFilter
	if filter == "" {
		filter = "all"
	}

	filtered := make([]gamedata.CompanionEntry, 0, len(all))
	for _, comp := range all {
		switch filter {
		case "aoe":
			if !comp.HasAreaAttack {
				continue
			}
		case "gate":
			if !comp.StrengthGate {
				continue
			}
		case "eye":
			if !comp.StrengthEye {
				continue
			}
		case "shield":
			if !comp.StrengthShield {
				continue
			}
		case "arcana":
			if !comp.StrengthArcana {
				continue
			}
		}
		if !matchRecordSearch(qLower, numID, comp.ID, comp.NameCn, comp.NameZh, comp.NameJa, comp.NameEn, comp.RaceName, comp.BehaviorName, comp.ItemName, comp.SpecialActionName, comp.Description, comp.Tooltip) {
			continue
		}
		filtered = append(filtered, comp)
	}
	return filtered, len(all)
}

func (a *App) selectFavoriteCompanion(compID int, record bool) {
	if a.service == nil || compID <= 0 {
		return
	}
	detail := a.service.GetCompanionDetail(compID)
	if detail == nil {
		return
	}
	a.favSelectedCompanionID = compID
	a.favCompanion = detail
	a.favCompanionDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavCompanionID != compID
		a.records.LastVisited.FavCompanionID = compID
		if !a.recordRecent(config.RecordKindCompanion, compID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) filteredFavoriteTripleTriad() ([]gamedata.TripleTriadCardEntry, int) {
	all := a.favoriteTripleTriadAll()
	qRaw := strings.TrimSpace(a.favTTQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	filter := a.favTTFilter
	if filter == "" {
		filter = "all"
	}

	filtered := make([]gamedata.TripleTriadCardEntry, 0, len(all))
	for _, card := range all {
		switch filter {
		case "ex":
			if card.UIPriority <= 0 {
				continue
			}
		case "with_opponent":
			if len(card.Opponents) == 0 {
				continue
			}
		case "with_duty":
			if card.AcquisitionTargetKind != "duty" {
				continue
			}
		case "sellable":
			if card.SaleValue <= 0 {
				continue
			}
		}
		if !matchRecordSearch(qLower, numID, card.ID, card.NameCn, card.NameZh, card.NameJa, card.NameEn, card.CardNumberLabel, card.CardTypeName, card.ItemName, card.Description, card.AcquisitionLabel, card.AcquisitionTargetName) {
			continue
		}
		filtered = append(filtered, card)
	}
	return filtered, len(all)
}

func (a *App) selectFavoriteTripleTriad(cardID int, record bool) {
	if a.service == nil || cardID <= 0 {
		return
	}
	detail := a.service.GetTripleTriadCardDetail(cardID)
	if detail == nil {
		return
	}
	a.favSelectedTTCardID = cardID
	a.favTTCard = detail
	a.favTTDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavTripleTriadCardID != cardID
		a.records.LastVisited.FavTripleTriadCardID = cardID
		if !a.recordRecent(config.RecordKindTripleTriadCard, cardID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) syncFavoritesSelectionAfterRemoval(kind config.RecordKind, id int) {
	switch kind {
	case config.RecordKindItem:
		if a.favSelectedItemID == id {
			a.favSelectedItemID = 0
			a.favItemDetail = nil
		}
	case config.RecordKindQuest:
		if a.favSelectedQuestID == id {
			a.favSelectedQuestID = 0
			a.favQuest = nil
			a.favQuestText = nil
			a.favQuestTextLoading = false
			a.favQuestCutscenes = nil
			a.favQuestCutscenesLoading = false
		}
	case config.RecordKindLeve:
		if a.favSelectedLeveID == id {
			a.favSelectedLeveID = 0
			a.favLeve = nil
		}
	case config.RecordKindDuty:
		if a.favSelectedDutyID == id {
			a.favSelectedDutyID = 0
			a.favDuty = nil
		}
	case config.RecordKindMount:
		if a.favSelectedMountID == id {
			a.favSelectedMountID = 0
			a.favMount = nil
		}
	case config.RecordKindCompanion:
		if a.favSelectedCompanionID == id {
			a.favSelectedCompanionID = 0
			a.favCompanion = nil
		}
	case config.RecordKindTripleTriadCard:
		if a.favSelectedTTCardID == id {
			a.favSelectedTTCardID = 0
			a.favTTCard = nil
		}
	case config.RecordKindAction:
		if a.favSelectedActionID == id {
			a.favSelectedActionID = 0
			a.favAction = nil
		}
	case config.RecordKindBGM, config.RecordKindOrchestrion:
		key := config.MusicKindOfRecord(kind) + ":" + strconv.Itoa(id)
		if a.favSelectedMusicKey == key {
			a.favSelectedMusicKey = ""
			a.favMusicDetail = nil
			a.favMusicAudioSlot = musicAudioSlot{}
		}
	}
	a.ensureFavoriteSelection()
}

func (a *App) restoreFavoriteSelections() {
	if a.service == nil {
		return
	}
	lv := a.records.LastVisited
	if lv.FavTab != "" {
		a.favTab = lv.FavTab
	}
	if lv.FavAchPage > 1 {
		a.favAchPage = lv.FavAchPage
		a.favAchPageStr = strconv.Itoa(lv.FavAchPage)
	}
	if lv.FavItemID > 0 && a.isFavorite(config.RecordKindItem, lv.FavItemID) {
		filtered, _ := a.filteredFavoriteItems()
		for idx, it := range filtered {
			if it.ID == lv.FavItemID {
				page := idx/30 + 1
				a.favItemPage = page
				a.favItemPageStr = strconv.Itoa(page)
				a.favSelectedItemID = lv.FavItemID
				a.scrollFavItemListToID = lv.FavItemID
				break
			}
		}
	}
	if lv.FavQuestID > 0 && a.isFavorite(config.RecordKindQuest, lv.FavQuestID) {
		filtered, _ := a.filteredFavoriteQuests()
		for idx, q := range filtered {
			if q.ID == lv.FavQuestID {
				page := idx/30 + 1
				a.favQuestPage = page
				a.favQuestPageStr = strconv.Itoa(page)
				a.favSelectedQuestID = lv.FavQuestID
				a.scrollFavQuestListToID = lv.FavQuestID
				break
			}
		}
	}
	if lv.FavLeveID > 0 && a.isFavorite(config.RecordKindLeve, lv.FavLeveID) {
		filtered, _ := a.filteredFavoriteLeves()
		for idx, l := range filtered {
			if l.ID == lv.FavLeveID {
				page := idx/30 + 1
				a.favLevePage = page
				a.favLevePageStr = strconv.Itoa(page)
				a.favSelectedLeveID = lv.FavLeveID
				a.scrollFavLeveListToID = lv.FavLeveID
				break
			}
		}
	}
	if lv.FavDutyID > 0 && a.isFavorite(config.RecordKindDuty, lv.FavDutyID) {
		filtered, _ := a.filteredFavoriteDuties()
		for idx, d := range filtered {
			if d.ID == lv.FavDutyID {
				page := idx/30 + 1
				a.favDutyPage = page
				a.favDutyPageStr = strconv.Itoa(page)
				a.favSelectedDutyID = lv.FavDutyID
				a.scrollFavDutyListToID = lv.FavDutyID
				break
			}
		}
	}
	if lv.FavMountID > 0 && a.isFavorite(config.RecordKindMount, lv.FavMountID) {
		filtered, _ := a.filteredFavoriteMounts()
		for idx, m := range filtered {
			if m.ID == lv.FavMountID {
				page := idx/30 + 1
				a.favMountPage = page
				a.favMountPageStr = strconv.Itoa(page)
				a.favSelectedMountID = lv.FavMountID
				a.scrollFavMountListToID = lv.FavMountID
				break
			}
		}
	}
	if lv.FavCompanionID > 0 && a.isFavorite(config.RecordKindCompanion, lv.FavCompanionID) {
		filtered, _ := a.filteredFavoriteCompanions()
		for idx, comp := range filtered {
			if comp.ID == lv.FavCompanionID {
				page := idx/30 + 1
				a.favCompanionPage = page
				a.favCompanionPageStr = strconv.Itoa(page)
				a.favSelectedCompanionID = lv.FavCompanionID
				a.scrollFavCompanionToID = lv.FavCompanionID
				break
			}
		}
	}
	if lv.FavTripleTriadCardID > 0 && a.isFavorite(config.RecordKindTripleTriadCard, lv.FavTripleTriadCardID) {
		filtered, _ := a.filteredFavoriteTripleTriad()
		for idx, card := range filtered {
			if card.ID == lv.FavTripleTriadCardID {
				page := idx/30 + 1
				a.favTTPage = page
				a.favTTPageStr = strconv.Itoa(page)
				a.favSelectedTTCardID = lv.FavTripleTriadCardID
				a.scrollFavTTListToID = lv.FavTripleTriadCardID
				break
			}
		}
	}
	if lv.FavActionID > 0 && a.isFavorite(config.RecordKindAction, lv.FavActionID) {
		filtered, _ := a.filteredFavoriteActions()
		for idx, act := range filtered {
			if act.ID == lv.FavActionID {
				page := idx/30 + 1
				a.favActionPage = page
				a.favActionPageStr = strconv.Itoa(page)
				a.favSelectedActionID = lv.FavActionID
				break
			}
		}
	}
	if lv.FavMusic != nil && lv.FavMusic.ID > 0 && a.isFavorite(lv.FavMusic.Kind, lv.FavMusic.ID) {
		targetKind := config.MusicKindOfRecord(lv.FavMusic.Kind)
		targetKey := targetKind + ":" + strconv.Itoa(lv.FavMusic.ID)
		filtered, _ := a.filteredFavoriteMusic()
		for idx, m := range filtered {
			if m.Key == targetKey {
				page := idx/30 + 1
				a.favMusicPage = page
				a.favMusicPageStr = strconv.Itoa(page)
				a.scrollFavMusicListKey = targetKey
				a.selectFavoriteMusic(targetKind, lv.FavMusic.ID, false)
				break
			}
		}
	}
}

func (a *App) ensureFavoriteSelection() {
	if a.service == nil {
		return
	}
	switch a.favTab {
	case "quest":
		filtered, total := a.filteredFavoriteQuests()
		if total == 0 {
			a.favSelectedQuestID = 0
			a.favQuest = nil
			a.favQuestText = nil
			a.favQuestTextLoading = false
			a.favQuestCutscenes = nil
			a.favQuestCutscenesLoading = false
			return
		}
		if a.favSelectedQuestID > 0 && a.isFavorite(config.RecordKindQuest, a.favSelectedQuestID) {
			if a.favQuest == nil {
				a.selectFavoriteQuest(a.favSelectedQuestID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteQuest(filtered[0].ID, false)
			return
		}
		all := a.favoriteQuestsAll()
		if len(all) > 0 {
			a.selectFavoriteQuest(all[0].ID, false)
		}

	case "leve":
		filtered, total := a.filteredFavoriteLeves()
		if total == 0 {
			a.favSelectedLeveID = 0
			a.favLeve = nil
			return
		}
		if a.favSelectedLeveID > 0 && a.isFavorite(config.RecordKindLeve, a.favSelectedLeveID) {
			if a.favLeve == nil {
				a.selectFavoriteLeve(a.favSelectedLeveID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteLeve(filtered[0].ID, false)
			return
		}
		all := a.favoriteLevesAll()
		if len(all) > 0 {
			a.selectFavoriteLeve(all[0].ID, false)
		}

	case "achievement":
		return

	case "duty":
		filtered, total := a.filteredFavoriteDuties()
		if total == 0 {
			a.favSelectedDutyID = 0
			a.favDuty = nil
			return
		}
		if a.favSelectedDutyID > 0 && a.isFavorite(config.RecordKindDuty, a.favSelectedDutyID) {
			if a.favDuty == nil {
				a.selectFavoriteDuty(a.favSelectedDutyID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteDuty(filtered[0].ID, false)
			return
		}
		all := a.favoriteDutiesAll()
		if len(all) > 0 {
			a.selectFavoriteDuty(all[0].ID, false)
		}

	case "mount":
		filtered, total := a.filteredFavoriteMounts()
		if total == 0 {
			a.favSelectedMountID = 0
			a.favMount = nil
			return
		}
		if a.favSelectedMountID > 0 && a.isFavorite(config.RecordKindMount, a.favSelectedMountID) {
			if a.favMount == nil {
				a.selectFavoriteMount(a.favSelectedMountID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteMount(filtered[0].ID, false)
			return
		}
		all := a.favoriteMountsAll()
		if len(all) > 0 {
			a.selectFavoriteMount(all[0].ID, false)
		}

	case "companion":
		filtered, total := a.filteredFavoriteCompanions()
		if total == 0 {
			a.favSelectedCompanionID = 0
			a.favCompanion = nil
			return
		}
		if a.favSelectedCompanionID > 0 && a.isFavorite(config.RecordKindCompanion, a.favSelectedCompanionID) {
			if a.favCompanion == nil {
				a.selectFavoriteCompanion(a.favSelectedCompanionID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteCompanion(filtered[0].ID, false)
			return
		}
		all := a.favoriteCompanionsAll()
		if len(all) > 0 {
			a.selectFavoriteCompanion(all[0].ID, false)
		}

	case "tripletriad":
		filtered, total := a.filteredFavoriteTripleTriad()
		if total == 0 {
			a.favSelectedTTCardID = 0
			a.favTTCard = nil
			return
		}
		if a.favSelectedTTCardID > 0 && a.isFavorite(config.RecordKindTripleTriadCard, a.favSelectedTTCardID) {
			if a.favTTCard == nil {
				a.selectFavoriteTripleTriad(a.favSelectedTTCardID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteTripleTriad(filtered[0].ID, false)
			return
		}
		all := a.favoriteTripleTriadAll()
		if len(all) > 0 {
			a.selectFavoriteTripleTriad(all[0].ID, false)
		}

	case "action":
		filtered, total := a.filteredFavoriteActions()
		if total == 0 {
			a.favSelectedActionID = 0
			a.favAction = nil
			return
		}
		if a.favSelectedActionID > 0 && a.isFavorite(config.RecordKindAction, a.favSelectedActionID) {
			if a.favAction == nil {
				a.selectFavoriteAction(a.favSelectedActionID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteAction(filtered[0].ID, false)
			return
		}
		all := a.favoriteActionsAll()
		if len(all) > 0 {
			a.selectFavoriteAction(all[0].ID, false)
		}

	case "music":
		filtered, total := a.filteredFavoriteMusic()
		if total == 0 {
			a.favSelectedMusicKey = ""
			a.favMusicDetail = nil
			a.favMusicAudioSlot = musicAudioSlot{}
			return
		}
		if a.favMusicDetail != nil && a.isFavorite(config.MusicRecordKind(a.favMusicDetail.Kind), a.favMusicDetail.ID) {
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteMusic(filtered[0].Kind, filtered[0].ID, false)
			return
		}
		all := a.favoriteMusicAll()
		if len(all) > 0 {
			a.selectFavoriteMusic(all[0].Kind, all[0].ID, false)
		}

	default:
		filtered, total := a.filteredFavoriteItems()
		if total == 0 {
			a.favSelectedItemID = 0
			a.favItemDetail = nil
			return
		}
		if a.favSelectedItemID > 0 && a.isFavorite(config.RecordKindItem, a.favSelectedItemID) {
			if a.favItemDetail == nil {
				a.selectFavoriteItem(a.favSelectedItemID, false)
			}
			return
		}
		if len(filtered) > 0 {
			a.selectFavoriteItem(filtered[0].ID, false)
			return
		}
		all := a.favoriteItemsAll()
		if len(all) > 0 {
			a.selectFavoriteItem(all[0].ID, false)
		}
	}
}

func (a *App) renderFavoritesView(c *ui.Context) {
	if a.favTab == "" {
		a.favTab = "item"
	}
	a.ensureFavoriteSelection()

	counts := a.favoriteCounts()

	ui.Column(c).Fill().Gap(8).Children(func() {
		a.renderFavoritesTabHeader(c, counts)

		ui.Column(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().Children(func() {
			switch a.favTab {
			case "quest":
				a.renderFavoritesQuestsTab(c)
			case "leve":
				a.renderFavoritesLevesTab(c)
			case "achievement":
				a.renderFavoritesAchievementsTab(c)
			case "duty":
				a.renderFavoritesDutiesTab(c)
			case "mount":
				a.renderFavoritesMountsTab(c)
			case "companion":
				a.renderFavoritesCompanionsTab(c)
			case "tripletriad":
				a.renderFavoritesTripleTriadTab(c)
			case "action":
				a.renderFavoritesActionsTab(c)
			case "music":
				a.renderFavoritesMusicTab(c)
			default:
				a.renderFavoritesItemsTab(c)
			}
		})
	})
}

func (a *App) renderFavoritesTabHeader(c *ui.Context, counts favoriteTabCounts) {
	t := themeOf(c)
	type favTabDef struct {
		id      string
		label   string
		a11y    string
		count   int
		icoLine *ui.SVG
		icoFill *ui.SVG
	}
	tabs := []favTabDef{
		{"item", a.t("favorites.tab_item"), a.t("favorites.tab_item_a11y"), counts.item, icoPackage, icoPackageFill},
		{"quest", a.t("favorites.tab_quest"), a.t("favorites.tab_quest_a11y"), counts.quest, icoScroll, icoScrollFill},
		{"leve", a.t("favorites.tab_leve"), a.t("favorites.tab_leve_a11y"), counts.leve, icoClipboard, icoClipboardFill},
		{"achievement", a.t("favorites.tab_achievement"), a.t("favorites.tab_ach_a11y"), counts.achievement, icoTrophy, icoTrophyFill},
		{"duty", a.t("favorites.tab_duty"), a.t("favorites.tab_duty_a11y"), counts.duty, icoDungeon, icoDungeonFill},
		{"mount", a.t("favorites.tab_mount"), a.t("favorites.tab_mount_a11y"), counts.mount, icoMount, icoMountFill},
		{"companion", a.t("favorites.tab_companion"), a.t("favorites.tab_companion_a11y"), counts.companion, icoCompanion, icoCompanionFill},
		{"tripletriad", a.t("favorites.tab_tripletriad"), a.t("favorites.tab_tripletriad_a11y"), counts.tripletriad, icoTripleTriad, icoTripleTriadFill},
		{"action", a.t("favorites.tab_action"), a.t("favorites.tab_action_a11y"), counts.action, icoAction, icoActionFill},
		{"music", a.t("favorites.tab_music"), a.t("favorites.tab_music_a11y"), counts.music, icoMusic, icoMusicFill},
	}

	kitPanel(c, a.panelRadius(c)).FillWidth().Shrink(0).Padding(8, 16).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(10).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icoStarFill).Size(iconMd, iconMd).Shrink(0).TextColor(t.attention)
				ui.Text(c, a.t("favorites.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
				numText(c, a.tf("favorites.summary", "count", formatInt(counts.total))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
			})

			ui.Row(c.Key("fav-tabs-track")).Padding(3).Gap(2).Radius(t.radius.lg).Background(t.segTrack).AlignItems(ui.Center).Wrap().Children(func() {
				for _, tb := range tabs {
					active := a.favTab == tb.id
					btn := ui.ButtonBase(c.Key("fav-tab-" + tb.id)).Role(ui.RoleTab).Label(tb.a11y).Selected(active).
						Height(28).PaddingX(10).Radius(t.radius.md).Gap(6).
						Justify(ui.Center).AlignItems(ui.Center).
						Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))
					if active {
						btn.Background(t.segActive).Border(hairline, t.border)
					} else if btn.Hovered() {
						btn.Background(t.tint(0.75))
					}
					btn.Children(func() {
						ico := tb.icoLine
						icoCol := t.muted
						fg := t.muted
						fw := 500
						cntCol := t.muted
						if active {
							ico = tb.icoFill
							icoCol = t.primary
							fg = t.foreground
							fw = 600
							cntCol = t.infoText
						} else if btn.Hovered() {
							fg = t.subdued
						}
						ui.Icon(c, ico).Size(iconSm, iconSm).Shrink(0).TextColor(icoCol)
						ui.Text(c, tb.label).FontSize(t.text.xs).FontWeight(fw).TextColor(fg).SingleLine()
						numText(c, formatInt(tb.count)).FontSize(t.text.micro).FontWeight(500).TextColor(cntCol).SingleLine()
					})
					if btn.Clicked() && !active {
						a.favTab = tb.id
						a.focusPageSearch = false
						a.persistLastVisitedFavTab(tb.id)
						a.ensureFavoriteSelection()
					}
				}
			})
		})
	})
}

func (a *App) favItemSortOptions() []selectOption[string] {
	return []selectOption[string]{
		{value: "added", label: a.t("favorites.sort_added")},
		{value: "id_asc", label: a.t("items.sort_id_asc")},
		{value: "id_desc", label: a.t("items.sort_id_desc")},
		{value: "ilvl_desc", label: a.t("items.sort_ilvl_desc")},
	}
}

func (a *App) hasFavItemFilter() bool {
	return strings.TrimSpace(a.favItemQ) != "" || (a.favItemSort != "" && a.favItemSort != "added")
}

func (a *App) resetFavItemFilters() {
	a.favItemQ = ""
	a.favItemSort = "added"
	a.favItemPage = 1
	a.favItemPageStr = "1"
	a.favItemScroll.Y = 0
}

func (a *App) renderFavoritesItemsTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteItems()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favItemPage, 30)
	if page != a.favItemPage {
		a.favItemPage = page
		a.favItemPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-item-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_item_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("items.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
							if a.hasFavItemFilter() {
								if kitButton(c, "fav-item-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
									a.resetFavItemFilters()
								}
							}
							if kitSelect(c, "fav-item-sort", &a.favItemSort, a.favItemSortOptions(), 126, 176, true) {
								a.favItemPage = 1
								a.favItemPageStr = "1"
								a.favItemScroll.Y = 0
							}
						})
					})

					a.renderPageSearchInput(c, "fav-item-search", &a.favItemQ, a.t("search.item_placeholder"), a.t("search.item_label"), func() {
						a.favItemPage = 1
						a.favItemPageStr = "1"
						a.favItemScroll.Y = 0
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_item_title"), a.t("favorites.empty_item_desc"), func() {
						if kitButton(c, "fav-go-items", a.t("favorites.browse_items"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabWorkbench)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("items.empty_title"), a.t("items.empty_desc"), func() {
						if kitButton(c, "fav-item-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavItemFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-item-list-scroll")).TrackScroll(&a.favItemScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, item := range pageItems {
								isSel := item.ID == a.favSelectedItemID
								if a.renderItemListRow(c, fmt.Sprintf("fav-item-row-%d", item.ID), item, isSel, true, &a.scrollFavItemListToID) {
									a.selectFavoriteItem(item.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-item-pg",
					page,
					totalPages,
					&a.favItemPageStr,
					func(next int) {
						a.favItemPage = next
						a.favItemPageStr = strconv.Itoa(next)
						a.favItemScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderItemDetailWithOpts(c, itemDetailPaneOpts{
				keyPrefix:       "fav-item",
				showOpenInMain:  true,
				detail:          a.favItemDetail,
				activeRecipeIdx: &a.favItemRecipeIdx,
				scroll:          &a.favItemDetailScroll,
				onJumpItem:      a.inspectItemFromOtherTab,
				onJumpQuest:     a.inspectQuestFromOtherTab,
				onJumpLeve:      a.inspectLeveFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavQuestFilter() bool {
	return strings.TrimSpace(a.favQuestQ) != "" || (a.favQuestFilter != "" && a.favQuestFilter != "all")
}

func (a *App) resetFavQuestFilters() {
	a.favQuestQ = ""
	a.favQuestFilter = "all"
	a.favQuestPage = 1
	a.favQuestPageStr = "1"
	a.favQuestScroll.Y = 0
}

func (a *App) renderFavoritesQuestsTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteQuests()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favQuestPage, 30)
	if page != a.favQuestPage {
		a.favQuestPage = page
		a.favQuestPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-quest-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_quest_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("quests.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavQuestFilter() {
							if kitButton(c, "fav-quest-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavQuestFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-quest-search", &a.favQuestQ, a.t("search.quest_placeholder"), a.t("search.quest_label"), func() {
						a.favQuestPage = 1
						a.favQuestPageStr = "1"
						a.favQuestScroll.Y = 0
					})

					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, f := range a.questScopeFilters() {
							active := a.favQuestFilter == f.mode
							if kitToggleChip(c, "fav-q-scope-"+f.mode, f.label, "", active, nil) {
								a.favQuestFilter = f.mode
								a.favQuestPage = 1
								a.favQuestPageStr = "1"
								a.favQuestScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_quest_title"), a.t("favorites.empty_quest_desc"), func() {
						if kitButton(c, "fav-go-quests", a.t("favorites.browse_quests"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabQuests)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("quests.empty_title"), a.t("quests.empty_desc"), func() {
						if kitButton(c, "fav-quest-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavQuestFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-quest-list-scroll")).TrackScroll(&a.favQuestScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, q := range pageItems {
								isSel := q.ID == a.favSelectedQuestID
								if a.renderQuestListRow(c, fmt.Sprintf("fav-quest-row-%d", q.ID), q, isSel, true, &a.scrollFavQuestListToID) {
									a.selectFavoriteQuest(q.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-quest-pg",
					page,
					totalPages,
					&a.favQuestPageStr,
					func(next int) {
						a.favQuestPage = next
						a.favQuestPageStr = strconv.Itoa(next)
						a.favQuestScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderQuestDetailWithOpts(c, questDetailPaneOpts{
				keyPrefix:        "fav-quest",
				showOpenInMain:   true,
				quest:            a.favQuest,
				questText:        a.favQuestText,
				textLoading:      a.favQuestTextLoading,
				cutscenes:        a.favQuestCutscenes,
				cutscenesLoading: a.favQuestCutscenesLoading,
				summaryOpen:      &a.favQuestSummaryOpen,
				dialogueOpen:     &a.favQuestDialogueOpen,
				scroll:           &a.favQuestDetailScroll,
				onJumpItem:       a.inspectItemFromOtherTab,
				onJumpQuest:      a.inspectQuestFromOtherTab,
				onJumpBGM:        a.inspectBGMFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavLeveFilter() bool {
	return strings.TrimSpace(a.favLeveQ) != "" || (a.favLeveKind != "" && a.favLeveKind != "all")
}

func (a *App) resetFavLeveFilters() {
	a.favLeveQ = ""
	a.favLeveKind = "all"
	a.favLevePage = 1
	a.favLevePageStr = "1"
	a.favLeveScroll.Y = 0
}

func (a *App) renderFavoritesLevesTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteLeves()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favLevePage, 30)
	if page != a.favLevePage {
		a.favLevePage = page
		a.favLevePageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-leve-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_leve_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("leves.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavLeveFilter() {
							if kitButton(c, "fav-leve-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavLeveFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-leve-search", &a.favLeveQ, a.t("search.leve_placeholder"), a.t("search.leve_label"), func() {
						a.favLevePage = 1
						a.favLevePageStr = "1"
						a.favLeveScroll.Y = 0
					})

					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, f := range a.leveScopeFilters() {
							active := a.favLeveKind == f.mode
							if kitToggleChip(c, "fav-l-scope-"+f.mode, f.label, "", active, nil) {
								a.favLeveKind = f.mode
								a.favLevePage = 1
								a.favLevePageStr = "1"
								a.favLeveScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_leve_title"), a.t("favorites.empty_leve_desc"), func() {
						if kitButton(c, "fav-go-leves", a.t("favorites.browse_leves"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabLeves)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("leves.empty_title"), a.t("leves.empty_desc"), func() {
						if kitButton(c, "fav-leve-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavLeveFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-leve-list-scroll")).TrackScroll(&a.favLeveScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, lv := range pageItems {
								isSel := lv.ID == a.favSelectedLeveID
								if a.renderLeveListRow(c, fmt.Sprintf("fav-leve-row-%d", lv.ID), lv, isSel, true, &a.scrollFavLeveListToID) {
									a.selectFavoriteLeve(lv.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-leve-pg",
					page,
					totalPages,
					&a.favLevePageStr,
					func(next int) {
						a.favLevePage = next
						a.favLevePageStr = strconv.Itoa(next)
						a.favLeveScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderLeveDetailWithOpts(c, leveDetailPaneOpts{
				keyPrefix:      "fav-leve",
				showOpenInMain: true,
				leve:           a.favLeve,
				scroll:         &a.favLeveDetailScroll,
				onJumpItem:     a.inspectItemFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavDutyFilter() bool {
	return strings.TrimSpace(a.favDutyQ) != "" || (a.favDutyFilter != "" && a.favDutyFilter != "all")
}

func (a *App) resetFavDutyFilters() {
	a.favDutyQ = ""
	a.favDutyFilter = "all"
	a.favDutyPage = 1
	a.favDutyPageStr = "1"
	a.favDutyScroll.Y = 0
}

func (a *App) renderFavoritesDutiesTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteDuties()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favDutyPage, 30)
	if page != a.favDutyPage {
		a.favDutyPage = page
		a.favDutyPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-duty-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_duty_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("duties.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavDutyFilter() {
							if kitButton(c, "fav-duty-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavDutyFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-duty-search", &a.favDutyQ, a.t("search.duty_placeholder"), a.t("search.duty_label"), func() {
						a.favDutyPage = 1
						a.favDutyPageStr = "1"
						a.favDutyScroll.Y = 0
					})

					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, f := range a.dutyScopeFilters() {
							active := a.favDutyFilter == f.mode
							if kitToggleChip(c, "fav-d-scope-"+f.mode, f.label, "", active, nil) {
								a.favDutyFilter = f.mode
								a.favDutyPage = 1
								a.favDutyPageStr = "1"
								a.favDutyScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_duty_title"), a.t("favorites.empty_duty_desc"), func() {
						if kitButton(c, "fav-go-duties", a.t("favorites.browse_duties"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabDuties)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("duties.empty_title"), a.t("duties.empty_desc"), func() {
						if kitButton(c, "fav-duty-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavDutyFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-duty-list-scroll")).TrackScroll(&a.favDutyScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, d := range pageItems {
								isSel := d.ID == a.favSelectedDutyID
								if a.renderDutyListRow(c, fmt.Sprintf("fav-duty-row-%d", d.ID), d, isSel, true, &a.scrollFavDutyListToID) {
									a.selectFavoriteDuty(d.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-duty-pg",
					page,
					totalPages,
					&a.favDutyPageStr,
					func(next int) {
						a.favDutyPage = next
						a.favDutyPageStr = strconv.Itoa(next)
						a.favDutyScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderDutyDetailWithOpts(c, dutyDetailPaneOpts{
				keyPrefix:      "fav-duty",
				showOpenInMain: true,
				duty:           a.favDuty,
				scroll:         &a.favDutyDetailScroll,
				onJumpItem:     a.inspectItemFromOtherTab,
				onJumpQuest:    a.inspectQuestFromOtherTab,
				onJumpDuty:     a.inspectDutyFromOtherTab,
				onJumpBGM:      a.inspectBGMFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavAchFilter() bool {
	return strings.TrimSpace(a.favAchQ) != "" || (a.favAchFilter != "" && a.favAchFilter != "all")
}

func (a *App) resetFavAchFilters() {
	a.favAchQ = ""
	a.favAchFilter = "all"
	a.favAchPage = 1
	a.favAchPageStr = "1"
	a.favAchScroll.Y = 0
	a.persistLastVisitedFavAchPage(1)
}

func (a *App) renderFavoritesAchievementsTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteAchievements()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favAchPage, 30)
	if page != a.favAchPage {
		a.favAchPage = page
		a.favAchPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(12, 16, 10, 16).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
				ui.Row(c).Gap(10).AlignItems(ui.Baseline).Children(func() {
					ui.Text(c, a.t("achievements.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})

				if a.hasFavAchFilter() {
					if kitButton(c, "fav-ach-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
						a.resetFavAchFilters()
					}
				}
			})

			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
				ui.Box(c).Grow(1).MinWidth(220).MaxWidth(380).Children(func() {
					a.renderPageSearchInput(c, "fav-ach-search", &a.favAchQ, a.t("search.ach_placeholder"), a.t("search.ach_label"), func() {
						a.favAchPage = 1
						a.favAchPageStr = "1"
						a.favAchScroll.Y = 0
					})
				})

				curIdx := 0
				for i, m := range achFilterModes {
					if m == a.favAchFilter {
						curIdx = i
						break
					}
				}
				if nextIdx, chg := kitSegmentedTabs(c, "fav-ach-flt", curIdx, a.achFilterLabels()); chg {
					a.favAchFilter = achFilterModes[nextIdx]
					a.favAchPage = 1
					a.favAchPageStr = "1"
					a.favAchScroll.Y = 0
				}
			})
		})

		a.renderAchievementTableHeader(c)

		if totalAll == 0 {
			kitEmpty(c, icoStar, a.t("favorites.empty_ach_title"), a.t("favorites.empty_ach_desc"), func() {
				if kitButton(c, "fav-go-ach", a.t("favorites.browse_achievements"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.navigateTab(tabAchievements)
				}
			})
		} else if len(pageItems) == 0 {
			kitEmpty(c, icoTrophy, a.t("achievements.empty_title"), a.t("achievements.empty_desc"), func() {
				if kitButton(c, "fav-ach-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetFavAchFilters()
				}
			})
		} else {
			a.renderAchievementTableRows(c, "fav-ach", pageItems, &a.favAchScroll, nil)
		}

		a.renderWidePaginationBar(
			c,
			"fav-ach-pg",
			page,
			totalPages,
			&a.favAchPageStr,
			func(next int) {
				a.favAchPage = next
				a.favAchPageStr = strconv.Itoa(next)
				a.favAchScroll.Y = 0
				if !a.hasFavAchFilter() {
					a.persistLastVisitedFavAchPage(next)
				}
			},
		)
	})
}

func (a *App) hasFavMusicFilter() bool {
	return strings.TrimSpace(a.favMusicQ) != "" || (a.favMusicKind != "" && a.favMusicKind != "all")
}

func (a *App) resetFavMusicFilters() {
	a.favMusicQ = ""
	a.favMusicKind = "all"
	a.favMusicPage = 1
	a.favMusicPageStr = "1"
	a.favMusicScroll.Y = 0
}

func (a *App) renderFavoritesMusicTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteMusic()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favMusicPage, 30)
	if page != a.favMusicPage {
		a.favMusicPage = page
		a.favMusicPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-music-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_music_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("music.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavMusicFilter() {
							if kitButton(c, "fav-music-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavMusicFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-music-search", &a.favMusicQ, a.t("search.music_placeholder"), a.t("search.music_label"), func() {
						a.favMusicPage = 1
						a.favMusicPageStr = "1"
						a.favMusicScroll.Y = 0
					})

					kindIdx := 0
					switch a.favMusicKind {
					case gamedata.MusicKindBGM:
						kindIdx = 1
					case gamedata.MusicKindOrchestrion:
						kindIdx = 2
					}
					kindLabels := []string{
						a.tf("music.filter_all", "count", formatInt(totalAll)),
						a.t("music.filter_bgm"),
						a.t("music.filter_orch"),
					}
					if next, changed := kitSegmentedTabs(c, "fav-music-kind-tabs", kindIdx, kindLabels); changed {
						switch next {
						case 1:
							a.favMusicKind = gamedata.MusicKindBGM
						case 2:
							a.favMusicKind = gamedata.MusicKindOrchestrion
						default:
							a.favMusicKind = "all"
						}
						a.favMusicPage = 1
						a.favMusicPageStr = "1"
						a.favMusicScroll.Y = 0
					}
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_music_title"), a.t("favorites.empty_music_desc"), func() {
						if kitButton(c, "fav-go-music", a.t("favorites.browse_music"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabMusic)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("music.empty_title"), a.t("music.empty_desc"), func() {
						if kitButton(c, "fav-music-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavMusicFilters()
						}
					})
				} else {
					var snap musicPlayerSnapshot
					if a.musicPlayer != nil {
						snap = a.musicPlayer.Snapshot()
					}
					ui.Scroll(c.Key("fav-music-list-scroll")).TrackScroll(&a.favMusicScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, m := range pageItems {
								isSel := m.Key == a.favSelectedMusicKey
								isPlaying := snap.TrackKey == m.Key && snap.Playing
								if a.renderMusicListRow(c, "fav-music-row-"+m.Key, m, isSel, isPlaying, true, &a.scrollFavMusicListKey) {
									a.selectFavoriteMusic(m.Kind, m.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-music-pg",
					page,
					totalPages,
					&a.favMusicPageStr,
					func(next int) {
						a.favMusicPage = next
						a.favMusicPageStr = strconv.Itoa(next)
						a.favMusicScroll.Y = 0
					},
				)
			})
		},
		func() {
			targetKey := a.favSelectedMusicKey
			a.renderMusicDetailWithOpts(c, musicDetailPaneOpts{
				keyPrefix:      "fav-music",
				showOpenInMain: true,
				entry:          a.favMusicDetail,
				slot:           &a.favMusicAudioSlot,
				scroll:         &a.favMusicDetailScroll,
				isStillCurrent: func() bool { return a.favSelectedMusicKey == targetKey },
				onJumpQuest:    a.inspectQuestFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavMountFilter() bool {
	return strings.TrimSpace(a.favMountQ) != "" || (a.favMountFilter != "" && a.favMountFilter != "all")
}

func (a *App) resetFavMountFilters() {
	a.favMountQ = ""
	a.favMountFilter = "all"
	a.favMountPage = 1
	a.favMountPageStr = "1"
	a.favMountScroll.Y = 0
}

func (a *App) renderFavoritesMountsTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteMounts()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favMountPage, 30)
	if page != a.favMountPage {
		a.favMountPage = page
		a.favMountPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-mount-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_mount_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("mounts.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavMountFilter() {
							if kitButton(c, "fav-mount-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavMountFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-mount-search", &a.favMountQ, a.t("search.mount_placeholder"), a.t("search.mount_label"), func() {
						a.favMountPage = 1
						a.favMountPageStr = "1"
						a.favMountScroll.Y = 0
					})

					scopes := []struct{ id, label string }{
						{"all", a.t("mounts.scope_all")},
						{"multi_seat", a.t("mounts.scope_multi_seat")},
						{"airborne", a.t("mounts.scope_airborne")},
						{"with_action", a.t("mounts.scope_with_action")},
						{"with_bgm", a.t("mounts.scope_with_bgm")},
						{"with_item", a.t("mounts.scope_with_item")},
					}
					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, sc := range scopes {
							active := a.favMountFilter == sc.id || (a.favMountFilter == "" && sc.id == "all")
							if kitToggleChip(c, "fav-mount-flt-"+sc.id, sc.label, "", active, nil) {
								a.favMountFilter = sc.id
								a.favMountPage = 1
								a.favMountPageStr = "1"
								a.favMountScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_mount_title"), a.t("favorites.empty_mount_desc"), func() {
						if kitButton(c, "fav-go-mounts", a.t("favorites.browse_mounts"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabMounts)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("mounts.empty_title"), a.t("mounts.empty_desc"), func() {
						if kitButton(c, "fav-mount-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavMountFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-mount-list-scroll")).TrackScroll(&a.favMountScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, m := range pageItems {
								isSel := m.ID == a.favSelectedMountID
								if a.renderMountListRow(c, fmt.Sprintf("fav-mount-row-%d", m.ID), m, isSel, true, &a.scrollFavMountListToID) {
									a.selectFavoriteMount(m.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-mount-pg",
					page,
					totalPages,
					&a.favMountPageStr,
					func(next int) {
						a.favMountPage = next
						a.favMountPageStr = strconv.Itoa(next)
						a.favMountScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderMountDetailWithOpts(c, mountDetailPaneOpts{
				keyPrefix:      "fav-mount",
				showOpenInMain: true,
				mount:          a.favMount,
				scroll:         &a.favMountDetailScroll,
				onJumpItem:     a.inspectItemFromOtherTab,
				onJumpBGM:      a.inspectBGMFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavCompanionFilter() bool {
	return strings.TrimSpace(a.favCompanionQ) != "" || (a.favCompanionFilter != "" && a.favCompanionFilter != "all")
}

func (a *App) resetFavCompanionFilters() {
	a.favCompanionQ = ""
	a.favCompanionFilter = "all"
	a.favCompanionPage = 1
	a.favCompanionPageStr = "1"
	a.favCompanionScroll.Y = 0
}

func (a *App) renderFavoritesCompanionsTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteCompanions()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favCompanionPage, 30)
	if page != a.favCompanionPage {
		a.favCompanionPage = page
		a.favCompanionPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-comp-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_companion_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("companions.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavCompanionFilter() {
							if kitButton(c, "fav-comp-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavCompanionFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-comp-search", &a.favCompanionQ, a.t("search.companion_placeholder"), a.t("search.companion_label"), func() {
						a.favCompanionPage = 1
						a.favCompanionPageStr = "1"
						a.favCompanionScroll.Y = 0
					})

					scopes := []struct{ id, label string }{
						{"all", a.t("companions.scope_all")},
						{"aoe", a.t("companions.scope_aoe")},
						{"gate", a.t("companions.scope_gate")},
						{"eye", a.t("companions.scope_eye")},
						{"shield", a.t("companions.scope_shield")},
						{"arcana", a.t("companions.scope_arcana")},
					}
					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, sc := range scopes {
							active := a.favCompanionFilter == sc.id || (a.favCompanionFilter == "" && sc.id == "all")
							if kitToggleChip(c, "fav-comp-flt-"+sc.id, sc.label, "", active, nil) {
								a.favCompanionFilter = sc.id
								a.favCompanionPage = 1
								a.favCompanionPageStr = "1"
								a.favCompanionScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_companion_title"), a.t("favorites.empty_companion_desc"), func() {
						if kitButton(c, "fav-go-companions", a.t("favorites.browse_companions"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabCompanions)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("companions.empty_title"), a.t("companions.empty_desc"), func() {
						if kitButton(c, "fav-comp-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavCompanionFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-comp-list-scroll")).TrackScroll(&a.favCompanionScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, comp := range pageItems {
								isSel := comp.ID == a.favSelectedCompanionID
								if a.renderCompanionListRow(c, fmt.Sprintf("fav-comp-row-%d", comp.ID), comp, isSel, true, &a.scrollFavCompanionToID) {
									a.selectFavoriteCompanion(comp.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-comp-pg",
					page,
					totalPages,
					&a.favCompanionPageStr,
					func(next int) {
						a.favCompanionPage = next
						a.favCompanionPageStr = strconv.Itoa(next)
						a.favCompanionScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderCompanionDetailWithOpts(c, companionDetailPaneOpts{
				keyPrefix:      "fav-comp",
				showOpenInMain: true,
				companion:      a.favCompanion,
				scroll:         &a.favCompanionDetailScroll,
				onJumpItem:     a.inspectItemFromOtherTab,
			})
		},
	)
}

func (a *App) hasFavTripleTriadFilter() bool {
	return strings.TrimSpace(a.favTTQ) != "" || (a.favTTFilter != "" && a.favTTFilter != "all")
}

func (a *App) resetFavTripleTriadFilters() {
	a.favTTQ = ""
	a.favTTFilter = "all"
	a.favTTPage = 1
	a.favTTPageStr = "1"
	a.favTTScroll.Y = 0
}

func (a *App) renderFavoritesTripleTriadTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteTripleTriad()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favTTPage, 30)
	if page != a.favTTPage {
		a.favTTPage = page
		a.favTTPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-tt-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_tripletriad_list"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("tripletriad.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavTripleTriadFilter() {
							if kitButton(c, "fav-tt-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavTripleTriadFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-tt-search", &a.favTTQ, a.t("search.tripletriad_placeholder"), a.t("search.tripletriad_label"), func() {
						a.favTTPage = 1
						a.favTTPageStr = "1"
						a.favTTScroll.Y = 0
					})

					scopes := []struct{ id, label string }{
						{"all", a.t("tripletriad.scope_all")},
						{"ex", a.t("tripletriad.scope_ex")},
						{"with_opponent", a.t("tripletriad.scope_with_opponent")},
						{"with_duty", a.t("tripletriad.scope_with_duty")},
						{"sellable", a.t("tripletriad.scope_sellable")},
					}
					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, sc := range scopes {
							active := a.favTTFilter == sc.id || (a.favTTFilter == "" && sc.id == "all")
							if kitToggleChip(c, "fav-tt-flt-"+sc.id, sc.label, "", active, nil) {
								a.favTTFilter = sc.id
								a.favTTPage = 1
								a.favTTPageStr = "1"
								a.favTTScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_tripletriad_title"), a.t("favorites.empty_tripletriad_desc"), func() {
						if kitButton(c, "fav-go-tt", a.t("favorites.browse_tripletriad"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabTripleTriad)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("tripletriad.empty_title"), a.t("tripletriad.empty_desc"), func() {
						if kitButton(c, "fav-tt-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavTripleTriadFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-tt-list-scroll")).TrackScroll(&a.favTTScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, card := range pageItems {
								isSel := card.ID == a.favSelectedTTCardID
								if a.renderTripleTriadListRow(c, fmt.Sprintf("fav-tt-row-%d", card.ID), card, isSel, true, &a.scrollFavTTListToID) {
									a.selectFavoriteTripleTriad(card.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-tt-pg",
					page,
					totalPages,
					&a.favTTPageStr,
					func(next int) {
						a.favTTPage = next
						a.favTTPageStr = strconv.Itoa(next)
						a.favTTScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderTripleTriadDetailWithOpts(c, tripleTriadDetailPaneOpts{
				keyPrefix:      "fav-tt",
				showOpenInMain: true,
				card:           a.favTTCard,
				scroll:         &a.favTTDetailScroll,
				onJumpItem:     a.inspectItemFromOtherTab,
				onJumpQuest:    a.inspectQuestFromOtherTab,
				onJumpDuty:     a.inspectDutyFromOtherTab,
				onJumpAch:      a.inspectAchievementFromOtherTab,
			})
		},
	)
}

func (a *App) filteredFavoriteActions() ([]gamedata.JobActionEntry, int) {
	all := a.favoriteActionsAll()
	qRaw := strings.TrimSpace(a.favActionQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)
	flt := a.favActionFilter
	if flt == "" {
		flt = "all"
	}

	filtered := make([]gamedata.JobActionEntry, 0, len(all))
	for _, act := range all {
		switch flt {
		case "pve":
			if act.IsPvP {
				continue
			}
		case "pvp":
			if !act.IsPvP {
				continue
			}
		case "role":
			if !act.IsRoleAction {
				continue
			}
		}
		if qLower != "" && !matchRecordSearch(qLower, numID, act.ID, act.NameCn, act.NameZh, act.NameJa, act.NameEn, act.ClassJobName, act.CategoryName) {
			continue
		}
		filtered = append(filtered, act)
	}
	return filtered, len(all)
}

func (a *App) selectFavoriteAction(actionID int, record bool) {
	if a.service == nil || actionID <= 0 {
		return
	}
	detail := a.service.GetActionDetail(actionID, 0)
	if detail == nil {
		return
	}
	a.favSelectedActionID = actionID
	a.favAction = detail
	a.favActionDetailScroll.Y = 0
	if record {
		changed := a.records.LastVisited.FavActionID != actionID
		a.records.LastVisited.FavActionID = actionID
		if !a.recordRecent(config.RecordKindAction, actionID) && changed {
			a.saveRecordsAsync()
		}
	}
}

func (a *App) hasFavActionFilter() bool {
	return strings.TrimSpace(a.favActionQ) != "" || (a.favActionFilter != "" && a.favActionFilter != "all")
}

func (a *App) resetFavActionFilters() {
	a.favActionQ = ""
	a.favActionFilter = "all"
	a.favActionPage = 1
	a.favActionPageStr = "1"
	a.favActionScroll.Y = 0
}

func (a *App) renderFavoritesActionsTab(c *ui.Context) {
	t := themeOf(c)
	filtered, totalAll := a.filteredFavoriteActions()
	page, totalPages, start, end := paginateListRange(len(filtered), a.favActionPage, 30)
	if page != a.favActionPage {
		a.favActionPage = page
		a.favActionPageStr = strconv.Itoa(page)
	}
	pageItems := filtered[start:end]

	kitResizer(c, "fav-action-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_action_jobs"),
		func() {
			kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
				ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
					BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
							ui.Text(c, a.t("actions.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
							numText(c, a.tf("common.items_count", "count", formatInt(len(filtered)))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
						})
						if a.hasFavActionFilter() {
							if kitButton(c, "fav-act-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
								a.resetFavActionFilters()
							}
						}
					})

					a.renderPageSearchInput(c, "fav-act-search", &a.favActionQ, a.t("search.action_all_placeholder"), a.t("search.action_label"), func() {
						a.favActionPage = 1
						a.favActionPageStr = "1"
						a.favActionScroll.Y = 0
					})

					scopes := []struct{ id, label string }{
						{"all", a.t("common.all")},
						{"pve", a.t("actions.mode_pve")},
						{"pvp", a.t("actions.mode_pvp")},
						{"role", a.t("actions.group_role")},
					}
					ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						for _, sc := range scopes {
							active := a.favActionFilter == sc.id || (a.favActionFilter == "" && sc.id == "all")
							if kitToggleChip(c, "fav-act-flt-"+sc.id, sc.label, "", active, nil) {
								a.favActionFilter = sc.id
								a.favActionPage = 1
								a.favActionPageStr = "1"
								a.favActionScroll.Y = 0
							}
						}
					})
				})

				if totalAll == 0 {
					kitEmpty(c, icoStar, a.t("favorites.empty_action_title"), a.t("favorites.empty_action_desc"), func() {
						if kitButton(c, "fav-go-act", a.t("favorites.browse_actions"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.navigateTab(tabActions)
						}
					})
				} else if len(pageItems) == 0 {
					kitEmpty(c, icoSearch, a.t("actions.empty_title"), a.t("actions.empty_desc"), func() {
						if kitButton(c, "fav-act-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
							a.resetFavActionFilters()
						}
					})
				} else {
					ui.Scroll(c.Key("fav-act-list-scroll")).TrackScroll(&a.favActionScroll).Grow(1).Shrink(1).Children(func() {
						ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
							for _, act := range pageItems {
								isSel := act.ID == a.favSelectedActionID
								if a.renderActionListRow(c, fmt.Sprintf("fav-act-row-%d", act.ID), act, isSel, true) {
									a.selectFavoriteAction(act.ID, true)
								}
							}
						})
					})
				}

				a.renderPaginationBar(
					c,
					"fav-act-pg",
					page,
					totalPages,
					&a.favActionPageStr,
					func(next int) {
						a.favActionPage = next
						a.favActionPageStr = strconv.Itoa(next)
						a.favActionScroll.Y = 0
					},
				)
			})
		},
		func() {
			a.renderActionDetailWithOpts(c, actionDetailPaneOpts{
				keyPrefix:      "fav-action",
				showOpenInMain: true,
				action:         a.favAction,
				scroll:         &a.favActionDetailScroll,
				onJumpQuest:    a.inspectQuestFromOtherTab,
				onJumpAction:   a.inspectActionFromOtherTab,
			})
		},
	)
}
