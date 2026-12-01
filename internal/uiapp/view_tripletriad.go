package uiapp

import (
	"fmt"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

func (a *App) tripleTriadScopeFilters() []itemScopeDef {
	return []itemScopeDef{
		{mode: "all", label: a.t("tripletriad.scope_all")},
		{mode: "ex", label: a.t("tripletriad.scope_ex")},
		{mode: "with_opponent", label: a.t("tripletriad.scope_with_opponent")},
		{mode: "with_duty", label: a.t("tripletriad.scope_with_duty")},
		{mode: "sellable", label: a.t("tripletriad.scope_sellable")},
	}
}

func (a *App) renderTripleTriadView(c *ui.Context) {
	kitResizer(c, "tt-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_tripletriad_list"),
		func() { a.renderTripleTriadListPane(c) },
		func() { a.renderTripleTriadDetailPane(c) },
	)
}

func (a *App) hasTripleTriadFilter() bool {
	return strings.TrimSpace(a.ttQuery.Q) != "" ||
		(a.ttQuery.Filter != "" && a.ttQuery.Filter != "all") ||
		a.ttQuery.Rarity > 0 ||
		a.ttQuery.CardTypeID >= 0 ||
		a.ttQuery.NewOnly
}

func (a *App) resetTripleTriadFilters() {
	a.ttQuery = gamedata.TripleTriadCardSearchQuery{
		CardTypeID: -1,
		Filter:     "all",
		Page:       1,
		PageSize:   30,
	}
	a.refreshTripleTriad()
}

func (a *App) renderTripleTriadListPane(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
					ui.Text(c, a.t("tripletriad.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					numText(c, a.tf("common.items_count", "count", formatInt(a.ttRes.Total))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.hasTripleTriadFilter() {
						if kitButton(c, "tt-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
							a.resetTripleTriadFilters()
						}
					}
					rarityOpts := []selectOption[int]{{value: 0, label: a.t("tripletriad.all_rarities")}}
					for r := 1; r <= 5; r++ {
						rarityOpts = append(rarityOpts, selectOption[int]{
							value: r,
							label: a.tf("tripletriad.rarity_val", "stars", fmt.Sprintf("%d", r)),
						})
					}
					if kitSelect(c, "tt-rarity-select", &a.ttQuery.Rarity, rarityOpts, 108, 160, true) {
						a.ttQuery.Page = 1
						a.refreshTripleTriad()
					}
				})
			})

			a.renderPageSearchInput(c, "tt-page-search", &a.ttQuery.Q, a.t("search.tripletriad_placeholder"), a.t("search.tripletriad_label"), func() {
				a.ttQuery.Page = 1
				a.refreshTripleTriad()
			})

			ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
				for _, f := range a.tripleTriadScopeFilters() {
					active := a.ttQuery.Filter == f.mode
					if kitToggleChip(c, "tt-scope-"+f.mode, f.label, "", active, nil) {
						a.ttQuery.Filter = f.mode
						a.ttQuery.Page = 1
						a.refreshTripleTriad()
					}
				}
				typeOpts := []selectOption[int]{
					{value: -1, label: a.t("tripletriad.all_types")},
					{value: 0, label: a.t("tripletriad.type_none")},
				}
				if a.status != nil {
					for _, ct := range a.status.TripleTriadCardTypes {
						typeOpts = append(typeOpts, selectOption[int]{
							value: ct.ID,
							label: fmt.Sprintf("%s (%d)", ct.Name, ct.Count),
						})
					}
				}
				if kitSelect(c, "tt-type-select", &a.ttQuery.CardTypeID, typeOpts, 112, 180, true) {
					a.ttQuery.Page = 1
					a.refreshTripleTriad()
				}
				if a.renderLatestFilterChip(c, "tt-scope-latest-new", a.latestTripleTriadCount(), a.ttQuery.NewOnly) {
					a.ttQuery.NewOnly = !a.ttQuery.NewOnly
					a.ttQuery.Page = 1
					a.refreshTripleTriad()
				}
			})
		})

		if len(a.ttRes.Items) == 0 {
			kitEmpty(c, icoTripleTriad, a.t("tripletriad.empty_title"), a.t("tripletriad.empty_desc"), func() {
				if kitButton(c, "tt-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetTripleTriadFilters()
				}
			})
		} else {
			ui.Scroll(c.Key("tt-list-scroll")).TrackScroll(&a.ttListScroll).Grow(1).Shrink(1).Children(func() {
				ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
					for _, card := range a.ttRes.Items {
						isSel := card.ID == a.selectedTTCardID
						fav := a.isFavorite(config.RecordKindTripleTriadCard, card.ID)
						if a.renderTripleTriadListRow(c, fmt.Sprintf("tt-row-%d", card.ID), card, isSel, fav, &a.scrollTTListToID) {
							a.selectTripleTriadCard(card.ID)
						}
					}
				})
			})
		}

		a.renderPaginationBar(
			c,
			"tt-pg",
			a.ttRes.Page,
			a.ttRes.TotalPages,
			&a.ttPageStr,
			func(next int) {
				a.ttQuery.Page = next
				a.refreshTripleTriad()
			},
		)
	})
}

func formatTripleTriadStars(rarity int) string {
	if rarity <= 0 {
		return ""
	}
	return strings.Repeat("★", rarity)
}

func tripleTriadListIconID(card gamedata.TripleTriadCardEntry) int {
	if card.PortraitIconID > 0 {
		return card.PortraitIconID
	}
	return card.IconID
}

func (a *App) formatTripleTriadRowSubtitle(card gamedata.TripleTriadCardEntry) string {
	var parts []string
	if stars := formatTripleTriadStars(card.Rarity); stars != "" {
		parts = append(parts, stars)
	}
	if card.CardTypeName != "" {
		parts = append(parts, card.CardTypeName)
	}
	return strings.Join(parts, " · ")
}

func formatTripleTriadSidesCompact(card gamedata.TripleTriadCardEntry) string {
	return fmt.Sprintf("%s/%s/%s/%s",
		gamedata.FormatTripleTriadValue(card.Top),
		gamedata.FormatTripleTriadValue(card.Right),
		gamedata.FormatTripleTriadValue(card.Bottom),
		gamedata.FormatTripleTriadValue(card.Left),
	)
}

// renderTripleTriadListRow 绘制单条幻卡列表行（供「幻卡」页面与「收藏」幻卡标签页复用）。
func (a *App) renderTripleTriadListRow(c *ui.Context, key string, card gamedata.TripleTriadCardEntry, isSel, favorited bool, scrollToID *int) bool {
	t := themeOf(c)
	row := ui.ButtonBase(c.Key(key)).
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
		if iconID := tripleTriadListIconID(card); iconID > 0 {
			a.drawGameIcon(c, iconID, false, 32, t.radius.md)
		} else {
			ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoTripleTriad).Size(15, 15).TextColor(t.muted)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				fw := 500
				if isSel {
					fw = 600
				}
				ui.Text(c, card.NameCn).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.isNewTripleTriadCard(card.ID) {
						a.drawLatestBadge(c)
					}
					if favorited {
						ui.Icon(c, icoStarFill).Size(11, 11).TextColor(t.attention)
					}
					badge := card.CardNumberLabel
					if badge == "" {
						badge = fmt.Sprintf("#%d", card.ID)
					}
					numText(c, badge).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				})
			})
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, a.formatTripleTriadRowSubtitle(card)).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				numText(c, formatTripleTriadSidesCompact(card)).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
			})
		})
	})
	a.attachTripleTriadContextMenu(c, row, card)
	if scrollToID != nil && card.ID == *scrollToID {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
		*scrollToID = 0
	}
	return row.Clicked()
}

type tripleTriadDetailPaneOpts struct {
	keyPrefix      string
	showOpenInMain bool
	card           *gamedata.TripleTriadCardEntry
	scroll         *ui.ScrollState
	onJumpItem     func(int)
	onJumpQuest    func(int)
	onJumpDuty     func(int)
	onJumpAch      func(int, int)
}

func (a *App) renderTripleTriadDetailPane(c *ui.Context) {
	a.renderTripleTriadDetailWithOpts(c, tripleTriadDetailPaneOpts{
		keyPrefix:   "wb-tt",
		card:        a.selectedTTCard,
		scroll:      &a.ttDetailScroll,
		onJumpItem:  a.inspectItemFromOtherTab,
		onJumpQuest: a.inspectQuestFromOtherTab,
		onJumpDuty:  a.inspectDutyFromOtherTab,
		onJumpAch:   a.inspectAchievementFromOtherTab,
	})
}

func (a *App) renderTripleTriadDetailWithOpts(c *ui.Context, opts tripleTriadDetailPaneOpts) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Grow(1).Shrink(1).FillHeight().Children(func() {
		card := opts.card
		if card == nil {
			kitEmpty(c, icoTripleTriad, a.t("tripletriad.detail_empty_title"), a.t("tripletriad.detail_empty_desc"), nil)
			return
		}

		onJumpItem := opts.onJumpItem
		if onJumpItem == nil {
			onJumpItem = a.inspectItemFromOtherTab
		}
		onJumpQuest := opts.onJumpQuest
		if onJumpQuest == nil {
			onJumpQuest = a.inspectQuestFromOtherTab
		}
		onJumpDuty := opts.onJumpDuty
		if onJumpDuty == nil {
			onJumpDuty = a.inspectDutyFromOtherTab
		}
		onJumpAch := opts.onJumpAch
		if onJumpAch == nil {
			onJumpAch = a.inspectAchievementFromOtherTab
		}
		scroll := opts.scroll
		if scroll == nil {
			scroll = &a.ttDetailScroll
		}

		// 顶部固定条
		ui.Row(c).FillWidth().Height(42).Padding(0, 16).Gap(10).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				headerTxt := a.tf("tripletriad.id_header", "id", fmt.Sprintf("%d", card.ID))
				if card.CardNumberLabel != "" {
					headerTxt = a.tf("tripletriad.id_header_no", "id", fmt.Sprintf("%d", card.ID), "no", card.CardNumberLabel)
				}
				numText(c, headerTxt).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				if opts.showOpenInMain {
					if kitIconButton(c, opts.keyPrefix+"-open-main", icoExternalLink, a.t("recent.open_in_tripletriad"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
						a.inspectTripleTriadFromOtherTab(card.ID)
					}
				}
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
				fav := a.isFavorite(config.RecordKindTripleTriadCard, card.ID)
				if kitFavoriteToggleButton(c, opts.keyPrefix+"-fav-btn", a.t("favorites.add_btn"), a.t("favorites.added_btn"), fav) {
					a.toggleFavorite(config.RecordKindTripleTriadCard, card.ID)
				}
			})
		})

		ui.Scroll(c.Key(opts.keyPrefix + "-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(20, 24, 32, 24).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(880).Gap(18).Children(func() {
					a.renderTripleTriadHero(c, card)
					a.renderTripleTriadStatsSection(c, card)
					a.renderTripleTriadLoreSection(c, card)
					a.renderTripleTriadItemSection(c, opts.keyPrefix, card, onJumpItem)
					a.renderTripleTriadAcquisitionSection(c, opts.keyPrefix, card, onJumpItem, onJumpQuest, onJumpDuty, onJumpAch)
					a.renderTripleTriadOpponentsSection(c, opts.keyPrefix, card, onJumpQuest)
				})
			})
		})
	})
}

func (a *App) renderTripleTriadHero(c *ui.Context, card *gamedata.TripleTriadCardEntry) {
	t := themeOf(c)
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Start).Children(func() {
		if card.PortraitIconID > 0 {
			if bmp := a.bitmaps.GetIcon(a.service, a.win, card.PortraitIconID, false); bmp != nil {
				ui.Box(c).Size(120, 152).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Clip().Children(func() {
					ui.Image(c, bmp).Fill().Fit(ui.Contain)
				})
			} else if card.IconID > 0 {
				a.drawGameIcon(c, card.IconID, false, 52, t.radius.xl)
			}
		} else if card.IconID > 0 {
			a.drawGameIcon(c, card.IconID, false, 52, t.radius.xl)
		} else {
			ui.Box(c).Size(52, 52).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoTripleTriad).Size(24, 24).TextColor(t.muted)
			})
		}

		ui.Column(c).Gap(8).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Wrap().Children(func() {
				ui.Text(c, card.NameCn).FontSize(t.text.xl).FontWeight(600).LetterSpacing(-0.3).TextColor(t.foreground).Selectable()
				if a.isNewTripleTriadCard(card.ID) {
					a.drawLatestBadge(c)
				}
				numTextf(c, "#%d", card.ID).FontSize(t.text.xs).TextColor(t.muted).Selectable()
			})

			if secLines := a.secondaryDataLines(card.NameCn, card.NameJa, card.NameEn); len(secLines) > 0 {
				ui.Row(c).Gap(12).Wrap().Children(func() {
					for _, sec := range secLines {
						ui.Textf(c, "%s  %s", sec.badge, sec.text).FontSize(t.text.xs).TextColor(t.muted).Selectable()
					}
				})
			}

			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				drawPill(c, a.tf("tripletriad.rarity_val", "stars", fmt.Sprintf("%d", card.Rarity)), pillWarning)
				if card.CardNumberLabel != "" {
					drawPill(c, card.CardNumberLabel, pillNeutral)
				}
				if card.UIPriority > 0 {
					drawPill(c, a.t("tripletriad.badge_ex"), pillAccent)
				}
				if card.CardTypeName != "" {
					drawPill(c, card.CardTypeName, pillOutline)
				}
			})

			// 十字四向数值直接排布（上 / 左 右 / 下）
			a.renderTripleTriadCompass(c, card)
		})
	})
}

func (a *App) renderTripleTriadCompass(c *ui.Context, card *gamedata.TripleTriadCardEntry) {
	t := themeOf(c)
	renderNum := func(val int) {
		valTxt := gamedata.FormatTripleTriadValue(val)
		col := t.foreground
		if val == 10 {
			col = t.primary
		}
		ui.Box(c).Size(24, 22).Center().Children(func() {
			numText(c, valTxt).FontSize(t.text.base).FontWeight(700).TextColor(col).SingleLine()
		})
	}

	ui.Row(c).Padding(4, 0, 0, 0).Children(func() {
		kitBlock(c, ui.Column(c).Width(104).Padding(6, 10).Gap(2).AlignItems(ui.Center), toneCard).Children(func() {
			renderNum(card.Top)
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				renderNum(card.Left)
				renderNum(card.Right)
			})
			renderNum(card.Bottom)
		})
	})
}

func (a *App) renderTripleTriadStatsSection(c *ui.Context, card *gamedata.TripleTriadCardEntry) {
	numVal := fmt.Sprintf("#%d", card.ID)
	if card.CardNumberLabel != "" {
		numVal = card.CardNumberLabel
	}
	typeVal := a.t("tripletriad.type_none")
	if card.CardTypeName != "" {
		typeVal = card.CardTypeName
	}
	saleVal := a.t("tripletriad.unsellable")
	if card.SaleValue > 0 {
		saleVal = a.tf("tripletriad.mgp_val", "amount", formatInt(card.SaleValue))
	}

	drawDetailSection(c, a.t("tripletriad.section_stats"), "", nil, func() {
		kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
			drawMetricSplitCell(c, a.t("tripletriad.kpi_number"), numVal, false)
			drawMetricSplitCell(c, a.t("tripletriad.kpi_rarity"), a.tf("tripletriad.rarity_val", "stars", fmt.Sprintf("%d", card.Rarity)), true)
			drawMetricSplitCell(c, a.t("tripletriad.kpi_type"), typeVal, true)
			drawMetricSplitCell(c, a.t("tripletriad.kpi_sale"), saleVal, true)
		})
	})
}

func (a *App) renderTripleTriadLoreSection(c *ui.Context, card *gamedata.TripleTriadCardEntry) {
	if strings.TrimSpace(card.Description) == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("tripletriad.section_lore"), "", nil, func() {
		kitBlock(c, ui.Column(c).FillWidth().Padding(12, 16), toneCard).Children(func() {
			ui.Text(c, card.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.subdued).Selectable()
		})
	})
}

func (a *App) renderTripleTriadItemSection(c *ui.Context, keyPrefix string, card *gamedata.TripleTriadCardEntry, onJumpItem func(int)) {
	if card.ItemID <= 0 || card.ItemName == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("tripletriad.section_item"), "", nil, func() {
		btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-item-%d", keyPrefix, card.ItemID))).
			Label(card.ItemName).FillWidth().Padding(8, 12).Radius(t.radius.md).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(10))
		btn.Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				a.drawGameIcon(c, card.ItemIconID, false, 28, t.radius.md)
				ui.Text(c, card.ItemName).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
				numTextf(c, "#%d", card.ItemID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
			})
			ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, a.t("tripletriad.open_item")).FontSize(t.text.xs).TextColor(t.primary).SingleLine()
				ui.Icon(c, icoArrowRight).Size(12, 12).TextColor(t.primary)
			})
		})
		if btn.Clicked() && onJumpItem != nil {
			onJumpItem(card.ItemID)
		}
	})
}

func (a *App) renderTripleTriadAcquisitionSection(
	c *ui.Context,
	keyPrefix string,
	card *gamedata.TripleTriadCardEntry,
	onJumpItem, onJumpQuest, onJumpDuty func(int),
	onJumpAch func(int, int),
) {
	if card.AcquisitionLabel == "" && card.AcquisitionTargetName == "" && card.UnlockQuestID <= 0 {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("tripletriad.section_acquisition"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if card.AcquisitionLabel != "" || card.AcquisitionTargetName != "" {
				canJump := (card.AcquisitionTargetKind == "duty" && card.AcquisitionTargetID > 0 && onJumpDuty != nil) ||
					(card.AcquisitionTargetKind == "item" && card.AcquisitionTargetID > 0 && onJumpItem != nil) ||
					(card.AcquisitionTargetKind == "achievement" && card.AcquisitionTargetID > 0 && onJumpAch != nil)

				renderContent := func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						if card.AcquisitionIconID > 0 {
							a.drawGameIcon(c, card.AcquisitionIconID, false, 24, t.radius.sm)
						}
						if card.AcquisitionLabel != "" {
							drawPill(c, card.AcquisitionLabel, pillNeutral)
						}
						if card.AcquisitionTargetName != "" {
							ui.Text(c, card.AcquisitionTargetName).FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
						}
						if card.AcquisitionLocation != nil && card.AcquisitionLocation.ZoneName != "" {
							locTxt := card.AcquisitionLocation.ZoneName
							if card.AcquisitionLocation.CoordX > 0 || card.AcquisitionLocation.CoordY > 0 {
								locTxt += fmt.Sprintf(" (%.1f, %.1f)", card.AcquisitionLocation.CoordX, card.AcquisitionLocation.CoordY)
							}
							numText(c, locTxt).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(1)
						}
					})
				}

				if canJump {
					btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-acq-%d", keyPrefix, card.ID))).
						Label(nonEmptyStr(card.AcquisitionTargetName, card.AcquisitionLabel)).
						FillWidth().Padding(8, 12).Radius(t.radius.md).
						Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8))
					btn.Children(func() {
						renderContent()
						ui.Icon(c, icoArrowRight).Size(12, 12).Shrink(0).TextColor(t.primary)
					})
					if btn.Clicked() {
						switch card.AcquisitionTargetKind {
						case "duty":
							onJumpDuty(card.AcquisitionTargetID)
						case "item":
							onJumpItem(card.AcquisitionTargetID)
						case "achievement":
							onJumpAch(card.AcquisitionTargetID, 0)
						}
					}
				} else {
					kitBlock(c, ui.Row(c).FillWidth().Padding(8, 12).Gap(8).Justify(ui.SpaceBetween).AlignItems(ui.Center), toneCard).Children(func() {
						renderContent()
						if card.AcquisitionLocation != nil && card.AcquisitionLocation.MapPath != "" {
							if kitButton(c, fmt.Sprintf("%s-acq-map-%d", keyPrefix, card.ID), a.t("tripletriad.view_map"), btnOpts{variant: btnOutline, size: btnSizeXs, icon: icoMapPin}) {
								a.openMap(MapMarkerData{
									Title:      nonEmptyStr(card.AcquisitionTargetName, card.NameCn),
									Subtitle:   card.AcquisitionLabel,
									RegionName: card.AcquisitionLocation.RegionName,
									ZoneName:   card.AcquisitionLocation.ZoneName,
									PlaceName:  card.AcquisitionLocation.PlaceName,
									MapPath:    card.AcquisitionLocation.MapPath,
									CoordX:     card.AcquisitionLocation.CoordX,
									CoordY:     card.AcquisitionLocation.CoordY,
									NormX:      card.AcquisitionLocation.NormX,
									NormY:      card.AcquisitionLocation.NormY,
								})
							}
						}
					})
				}
			}

			if card.UnlockQuestID > 0 && card.UnlockQuestName != "" {
				btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-uq-%d", keyPrefix, card.UnlockQuestID))).
					Label(card.UnlockQuestName).FillWidth().Padding(6, 10).Radius(t.radius.md).
					Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8))
				btn.Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						if card.UnlockQuestIconID > 0 {
							a.drawGameIcon(c, card.UnlockQuestIconID, false, 20, t.radius.sm)
						}
						drawPill(c, a.t("tripletriad.unlock_quest"), pillOutline)
						ui.Text(c, card.UnlockQuestName).FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
						numTextf(c, "#%d", card.UnlockQuestID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
					})
					ui.Icon(c, icoArrowRight).Size(12, 12).Shrink(0).TextColor(t.primary)
				})
				if btn.Clicked() && onJumpQuest != nil {
					onJumpQuest(card.UnlockQuestID)
				}
			}
		})
	})
}

func (a *App) renderTripleTriadOpponentsSection(c *ui.Context, keyPrefix string, card *gamedata.TripleTriadCardEntry, onJumpQuest func(int)) {
	if len(card.Opponents) == 0 {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("tripletriad.section_opponents"), formatInt(len(card.Opponents)), nil, func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			for idx, opp := range card.Opponents {
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(6), toneCard).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).MinWidth(0).Wrap().Children(func() {
							ui.Text(c, opp.NpcName).FontSize(t.text.sm).FontWeight(600).TextColor(t.foreground).Selectable()
							if opp.NpcTitle != "" {
								ui.Text(c, opp.NpcTitle).FontSize(t.text.xs).TextColor(t.muted)
							}
							if opp.Fee > 0 {
								drawPill(c, a.tf("tripletriad.opp_fee", "fee", formatInt(opp.Fee)), pillNeutral)
							}
							if opp.StartTime > 0 || opp.EndTime > 0 {
								drawPill(c, a.tf("tripletriad.opp_time", "start", fmt.Sprintf("%02d", opp.StartTime), "end", fmt.Sprintf("%02d", opp.EndTime)), pillWarning)
							}
						})
						if opp.Location != nil && opp.Location.MapPath != "" {
							if kitButton(c, fmt.Sprintf("%s-opp-map-%d-%d", keyPrefix, opp.NpcID, idx), a.t("tripletriad.view_map"), btnOpts{variant: btnOutline, size: btnSizeXs, icon: icoMapPin}) {
								a.openMap(MapMarkerData{
									Title:      opp.NpcName,
									Subtitle:   opp.NpcTitle,
									RegionName: opp.Location.RegionName,
									ZoneName:   opp.Location.ZoneName,
									PlaceName:  opp.Location.PlaceName,
									MapPath:    opp.Location.MapPath,
									CoordX:     opp.Location.CoordX,
									CoordY:     opp.Location.CoordY,
									NormX:      opp.Location.NormX,
									NormY:      opp.Location.NormY,
								})
							}
						}
					})

					if opp.Location != nil && opp.Location.ZoneName != "" {
						locTxt := opp.Location.ZoneName
						if opp.Location.CoordX > 0 || opp.Location.CoordY > 0 {
							locTxt += fmt.Sprintf(" (X: %.1f, Y: %.1f)", opp.Location.CoordX, opp.Location.CoordY)
						}
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, icoMapPin).Size(iconXs, iconXs).Shrink(0).TextColor(t.muted)
							numText(c, locTxt).FontSize(t.text.xs).TextColor(t.subdued).SingleLine()
						})
					}

					if len(opp.Rules) > 0 || opp.UsesRegionalRules {
						ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
							for _, rule := range opp.Rules {
								drawPill(c, rule, pillOutline)
							}
							if opp.UsesRegionalRules {
								drawPill(c, a.t("tripletriad.opp_regional"), pillAccent)
							}
						})
					}

					if opp.PreviousQuestID > 0 && opp.PreviousQuestName != "" {
						qBtn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-opp-q-%d-%d", keyPrefix, opp.NpcID, idx))).
							Label(opp.PreviousQuestName).Padding(2, 0).Gap(4).AlignItems(ui.Center).
							Cursor(ui.CursorPointer)
						qBtn.Children(func() {
							ui.Text(c, a.tf("tripletriad.opp_prereq", "name", opp.PreviousQuestName)).FontSize(t.text.xs).TextColor(t.primary)
							ui.Icon(c, icoArrowRight).Size(11, 11).TextColor(t.primary)
						})
						if qBtn.Clicked() && onJumpQuest != nil {
							onJumpQuest(opp.PreviousQuestID)
						}
					}
				})
			}
		})
	})
}
