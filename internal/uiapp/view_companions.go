package uiapp

import (
	"fmt"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

func (a *App) companionScopeFilters() []itemScopeDef {
	return []itemScopeDef{
		{mode: "all", label: a.t("companions.scope_all")},
		{mode: "aoe", label: a.t("companions.scope_aoe")},
		{mode: "gate", label: a.t("companions.scope_gate")},
		{mode: "eye", label: a.t("companions.scope_eye")},
		{mode: "shield", label: a.t("companions.scope_shield")},
		{mode: "arcana", label: a.t("companions.scope_arcana")},
	}
}

func (a *App) renderCompanionsView(c *ui.Context) {
	kitResizer(c, "comp-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_companion_list"),
		func() { a.renderCompanionListPane(c) },
		func() { a.renderCompanionDetailPane(c) },
	)
}

func (a *App) hasCompanionFilter() bool {
	return strings.TrimSpace(a.companionQuery.Q) != "" ||
		(a.companionQuery.Filter != "" && a.companionQuery.Filter != "all") ||
		a.companionQuery.RaceID > 0 ||
		a.companionQuery.BehaviorID > 0 ||
		a.companionQuery.NewOnly
}

func (a *App) resetCompanionFilters() {
	a.companionQuery = gamedata.CompanionSearchQuery{
		Filter:   "all",
		Page:     1,
		PageSize: 30,
	}
	a.refreshCompanions()
}

func (a *App) renderCompanionListPane(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
					ui.Text(c, a.t("companions.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					numText(c, a.tf("common.items_count", "count", formatInt(a.companionRes.Total))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.hasCompanionFilter() {
						if kitButton(c, "comp-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
							a.resetCompanionFilters()
						}
					}
					raceOpts := []selectOption[int]{{value: 0, label: a.t("companions.all_races")}}
					if a.status != nil {
						for _, r := range a.status.CompanionRaces {
							raceOpts = append(raceOpts, selectOption[int]{
								value: r.ID,
								label: fmt.Sprintf("%s (%d)", r.Name, r.Count),
							})
						}
					}
					if kitSelect(c, "comp-race-select", &a.companionQuery.RaceID, raceOpts, 118, 200, true) {
						a.companionQuery.Page = 1
						a.refreshCompanions()
					}
				})
			})

			a.renderPageSearchInput(c, "comp-page-search", &a.companionQuery.Q, a.t("search.companion_placeholder"), a.t("search.companion_label"), func() {
				a.companionQuery.Page = 1
				a.refreshCompanions()
			})

			ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
				for _, f := range a.companionScopeFilters() {
					active := a.companionQuery.Filter == f.mode
					if kitToggleChip(c, "c-scope-"+f.mode, f.label, "", active, nil) {
						a.companionQuery.Filter = f.mode
						a.companionQuery.Page = 1
						a.refreshCompanions()
					}
				}
				if a.status != nil && len(a.status.CompanionBehaviors) > 0 {
					behOpts := []selectOption[int]{{value: 0, label: a.t("companions.all_behaviors")}}
					for _, b := range a.status.CompanionBehaviors {
						behOpts = append(behOpts, selectOption[int]{
							value: b.ID,
							label: fmt.Sprintf("%s (%d)", b.Name, b.Count),
						})
					}
					if kitSelect(c, "comp-beh-select", &a.companionQuery.BehaviorID, behOpts, 110, 180, true) {
						a.companionQuery.Page = 1
						a.refreshCompanions()
					}
				}
				if a.renderLatestFilterChip(c, "c-scope-latest-new", a.latestCompanionCount(), a.companionQuery.NewOnly) {
					a.companionQuery.NewOnly = !a.companionQuery.NewOnly
					a.companionQuery.Page = 1
					a.refreshCompanions()
				}
			})
		})

		if len(a.companionRes.Items) == 0 {
			kitEmpty(c, icoCompanion, a.t("companions.empty_title"), a.t("companions.empty_desc"), func() {
				if kitButton(c, "comp-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetCompanionFilters()
				}
			})
		} else {
			ui.Scroll(c.Key("comp-list-scroll")).TrackScroll(&a.companionListScroll).Grow(1).Shrink(1).Children(func() {
				ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
					for _, comp := range a.companionRes.Items {
						isSel := comp.ID == a.selectedCompanionID
						fav := a.isFavorite(config.RecordKindCompanion, comp.ID)
						if a.renderCompanionListRow(c, fmt.Sprintf("comp-row-%d", comp.ID), comp, isSel, fav, &a.scrollCompanionListToID) {
							a.selectCompanion(comp.ID)
						}
					}
				})
			})
		}

		a.renderPaginationBar(
			c,
			"comp-pg",
			a.companionRes.Page,
			a.companionRes.TotalPages,
			&a.companionPageStr,
			func(next int) {
				a.companionQuery.Page = next
				a.refreshCompanions()
			},
		)
	})
}

func (a *App) formatCompanionRowSubtitle(comp gamedata.CompanionEntry) string {
	var parts []string
	if comp.RaceName != "" {
		parts = append(parts, comp.RaceName)
	}
	if comp.BehaviorName != "" {
		parts = append(parts, comp.BehaviorName)
	}
	if len(parts) == 0 {
		return a.t("companions.title")
	}
	return strings.Join(parts, " · ")
}

func formatCompanionRowMeta(comp gamedata.CompanionEntry) string {
	var parts []string
	if comp.Cost > 0 {
		parts = append(parts, fmt.Sprintf("Cost %d", comp.Cost))
	}
	if comp.HP > 0 {
		parts = append(parts, fmt.Sprintf("HP %d", comp.HP))
	}
	return strings.Join(parts, " · ")
}

// renderCompanionListRow 绘制单条宠物列表行（供「宠物」页面与「收藏」宠物标签页复用）。
func (a *App) renderCompanionListRow(c *ui.Context, key string, comp gamedata.CompanionEntry, isSel, favorited bool, scrollToID *int) bool {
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
		if comp.IconID > 0 {
			a.drawGameIcon(c, comp.IconID, false, 32, t.radius.md)
		} else {
			ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoCompanion).Size(15, 15).TextColor(t.muted)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				fw := 500
				if isSel {
					fw = 600
				}
				ui.Text(c, comp.NameCn).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.isNewCompanion(comp.ID) {
						a.drawLatestBadge(c)
					}
					if favorited {
						ui.Icon(c, icoStarFill).Size(11, 11).TextColor(t.attention)
					}
					numTextf(c, "#%d", comp.ID).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				})
			})
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, a.formatCompanionRowSubtitle(comp)).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				if meta := formatCompanionRowMeta(comp); meta != "" {
					numText(c, meta).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
				}
			})
		})
	})
	a.attachCompanionContextMenu(c, row, comp)
	if scrollToID != nil && comp.ID == *scrollToID {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
		*scrollToID = 0
	}
	return row.Clicked()
}

type companionDetailPaneOpts struct {
	keyPrefix      string
	showOpenInMain bool
	companion      *gamedata.CompanionEntry
	scroll         *ui.ScrollState
	onJumpItem     func(int)
}

func (a *App) renderCompanionDetailPane(c *ui.Context) {
	a.renderCompanionDetailWithOpts(c, companionDetailPaneOpts{
		keyPrefix:  "wb-comp",
		companion:  a.selectedCompanion,
		scroll:     &a.companionDetailScroll,
		onJumpItem: a.inspectItemFromOtherTab,
	})
}

func (a *App) renderCompanionDetailWithOpts(c *ui.Context, opts companionDetailPaneOpts) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Grow(1).Shrink(1).FillHeight().Children(func() {
		comp := opts.companion
		if comp == nil {
			kitEmpty(c, icoCompanion, a.t("companions.detail_empty_title"), a.t("companions.detail_empty_desc"), nil)
			return
		}

		onJumpItem := opts.onJumpItem
		if onJumpItem == nil {
			onJumpItem = a.inspectItemFromOtherTab
		}
		scroll := opts.scroll
		if scroll == nil {
			scroll = &a.companionDetailScroll
		}

		// 顶部固定条
		ui.Row(c).FillWidth().Height(42).Padding(0, 16).Gap(10).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				numText(c, a.tf("companions.id_header", "id", fmt.Sprintf("%d", comp.ID))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				if opts.showOpenInMain {
					if kitIconButton(c, opts.keyPrefix+"-open-main", icoExternalLink, a.t("recent.open_in_companions"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
						a.inspectCompanionFromOtherTab(comp.ID)
					}
				}
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
				fav := a.isFavorite(config.RecordKindCompanion, comp.ID)
				if kitFavoriteToggleButton(c, opts.keyPrefix+"-fav-btn", a.t("favorites.add_btn"), a.t("favorites.added_btn"), fav) {
					a.toggleFavorite(config.RecordKindCompanion, comp.ID)
				}
			})
		})

		ui.Scroll(c.Key(opts.keyPrefix + "-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(20, 24, 32, 24).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(880).Gap(18).Children(func() {
					a.renderCompanionHero(c, comp)
					if spec := a.service.GetCompanionModelSpec(comp.ID); spec != nil {
						a.renderModelPreviewSection(c, opts.keyPrefix+"-m3d", fmt.Sprintf("comp:%d", comp.ID), comp.NameCn, spec)
					}
					a.renderCompanionVerminionSection(c, comp)
					a.renderCompanionSkillSection(c, comp)
					a.renderCompanionLoreSection(c, comp)
					a.renderCompanionItemSection(c, opts.keyPrefix, comp, onJumpItem)
				})
			})
		})
	})
}

func (a *App) renderCompanionHero(c *ui.Context, comp *gamedata.CompanionEntry) {
	t := themeOf(c)
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Start).Children(func() {
		if comp.PortraitIconID > 0 {
			if bmp := a.bitmaps.GetIcon(a.service, a.win, comp.PortraitIconID, false); bmp != nil {
				ui.Box(c).Size(128, 128).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Clip().Children(func() {
					ui.Image(c, bmp).Fill().Fit(ui.Contain)
				})
			} else if comp.IconID > 0 {
				a.drawGameIcon(c, comp.IconID, false, 56, t.radius.xl)
			}
		} else if comp.IconID > 0 {
			a.drawGameIcon(c, comp.IconID, false, 56, t.radius.xl)
		} else {
			ui.Box(c).Size(56, 56).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoCompanion).Size(24, 24).TextColor(t.muted)
			})
		}

		ui.Column(c).Gap(6).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Wrap().Children(func() {
				ui.Text(c, comp.NameCn).FontSize(t.text.xl).FontWeight(600).LetterSpacing(-0.3).TextColor(t.foreground).Selectable()
				if a.isNewCompanion(comp.ID) {
					a.drawLatestBadge(c)
				}
				numTextf(c, "#%d", comp.ID).FontSize(t.text.xs).TextColor(t.muted).Selectable()
			})

			if secLines := a.secondaryDataLines(comp.NameCn, comp.NameJa, comp.NameEn); len(secLines) > 0 {
				ui.Row(c).Gap(12).Wrap().Children(func() {
					for _, sec := range secLines {
						ui.Textf(c, "%s  %s", sec.badge, sec.text).FontSize(t.text.xs).TextColor(t.muted).Selectable()
					}
				})
			}

			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				if comp.RaceName != "" {
					drawPill(c, comp.RaceName, pillNeutral)
				}
				if comp.BehaviorName != "" {
					drawPill(c, comp.BehaviorName, pillOutline)
				}
				if comp.HasAreaAttack {
					drawPill(c, a.t("companions.tag_aoe"), pillAccent)
				} else if comp.HP > 0 {
					drawPill(c, a.t("companions.tag_single"), pillOutline)
				}
			})
		})
	})
}

func (a *App) renderCompanionVerminionSection(c *ui.Context, comp *gamedata.CompanionEntry) {
	if comp.HP <= 0 && comp.Cost <= 0 && comp.Attack <= 0 && comp.Defense <= 0 && comp.Speed <= 0 {
		return
	}
	drawDetailSection(c, a.t("companions.section_verminion"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
				drawMetricSplitCell(c, a.t("companions.kpi_cost"), formatInt(comp.Cost), false)
				drawMetricSplitCell(c, a.t("companions.kpi_hp"), formatInt(comp.HP), true)
				drawMetricSplitCell(c, a.t("companions.kpi_atk"), formatInt(comp.Attack), true)
				drawMetricSplitCell(c, a.t("companions.kpi_def"), formatInt(comp.Defense), true)
				drawMetricSplitCell(c, a.t("companions.kpi_spd"), a.tf("companions.speed_val", "speed", formatInt(comp.Speed)), true)
			})

			var strengths []string
			if comp.StrengthGate {
				strengths = append(strengths, a.t("companions.str_gate"))
			}
			if comp.StrengthEye {
				strengths = append(strengths, a.t("companions.str_eye"))
			}
			if comp.StrengthShield {
				strengths = append(strengths, a.t("companions.str_shield"))
			}
			if comp.StrengthArcana {
				strengths = append(strengths, a.t("companions.str_arcana"))
			}
			if len(strengths) > 0 {
				ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
					for _, s := range strengths {
						drawPill(c, s, pillPositive)
					}
				})
			}
		})
	})
}

func (a *App) renderCompanionSkillSection(c *ui.Context, comp *gamedata.CompanionEntry) {
	if comp.SpecialActionName == "" && comp.SpecialActionDescription == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("companions.section_skill"), "", nil, func() {
		kitBlock(c, ui.Column(c).FillWidth().Padding(12, 14).Gap(6), toneCard).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Text(c, comp.SpecialActionName).FontSize(t.text.sm).FontWeight(600).TextColor(t.foreground).Selectable()
				if comp.SkillTypeName != "" {
					drawPill(c, comp.SkillTypeName, pillAccent)
				}
				if comp.SkillCost > 0 {
					drawPill(c, a.tf("companions.skill_cost", "cost", formatInt(comp.SkillCost)), pillOutline)
				}
			})
			if comp.SpecialActionDescription != "" {
				ui.Text(c, comp.SpecialActionDescription).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.subdued).Selectable()
			}
		})
	})
}

func (a *App) renderCompanionLoreSection(c *ui.Context, comp *gamedata.CompanionEntry) {
	if comp.Description == "" && comp.DescriptionEnhanced == "" && comp.Tooltip == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("companions.section_lore"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			// 基础说明与风味引言并排展示，风味引言宽度较小、位于右侧
			switch {
			case comp.Description != "" && comp.Tooltip != "":
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
					kitBlock(c, ui.Column(c).Grow(5).Shrink(1).MinWidth(0).Padding(10, 14).Gap(4), toneCard).Children(func() {
						ui.Text(c, a.t("companions.lore_desc")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
						ui.Text(c, comp.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).Selectable()
					})
					kitBlock(c, ui.Column(c).Grow(2).Shrink(1).MinWidth(180).Padding(10, 14).Gap(4), toneCard).Children(func() {
						ui.Text(c, a.t("companions.lore_tooltip")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
						ui.Text(c, comp.Tooltip).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.muted).Selectable()
					})
				})
			case comp.Description != "":
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(4), toneCard).Children(func() {
					ui.Text(c, a.t("companions.lore_desc")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
					ui.Text(c, comp.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).Selectable()
				})
			case comp.Tooltip != "":
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(4), toneCard).Children(func() {
					ui.Text(c, a.t("companions.lore_tooltip")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
					ui.Text(c, comp.Tooltip).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.muted).Selectable()
				})
			}
			if comp.DescriptionEnhanced != "" && comp.DescriptionEnhanced != comp.Description {
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(4), toneCard).Children(func() {
					ui.Text(c, a.t("companions.lore_enhanced")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
					ui.Text(c, comp.DescriptionEnhanced).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.subdued).Selectable()
				})
			}
		})
	})
}

func (a *App) renderCompanionItemSection(c *ui.Context, keyPrefix string, comp *gamedata.CompanionEntry, onJumpItem func(int)) {
	if comp.ItemID <= 0 || comp.ItemName == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("companions.section_item"), "", nil, func() {
		btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-item-%d", keyPrefix, comp.ItemID))).
			Label(comp.ItemName).FillWidth().Padding(8, 12).Radius(t.radius.md).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(10))
		btn.Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				a.drawGameIcon(c, comp.ItemIconID, false, 28, t.radius.md)
				ui.Text(c, comp.ItemName).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
				numTextf(c, "#%d", comp.ItemID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
			})
			ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, a.t("companions.open_item")).FontSize(t.text.xs).TextColor(t.primary).SingleLine()
				ui.Icon(c, icoArrowRight).Size(12, 12).TextColor(t.primary)
			})
		})
		if btn.Clicked() && onJumpItem != nil {
			onJumpItem(comp.ItemID)
		}
	})
}
