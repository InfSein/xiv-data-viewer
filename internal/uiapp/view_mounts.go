package uiapp

import (
	"fmt"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

func (a *App) mountScopeFilters() []itemScopeDef {
	return []itemScopeDef{
		{mode: "all", label: a.t("mounts.scope_all")},
		{mode: "multi_seat", label: a.t("mounts.scope_multi_seat")},
		{mode: "airborne", label: a.t("mounts.scope_airborne")},
		{mode: "with_action", label: a.t("mounts.scope_with_action")},
		{mode: "with_bgm", label: a.t("mounts.scope_with_bgm")},
		{mode: "with_item", label: a.t("mounts.scope_with_item")},
	}
}

func (a *App) renderMountsView(c *ui.Context) {
	kitResizer(c, "mount-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_mount_list"),
		func() { a.renderMountListPane(c) },
		func() { a.renderMountDetailPane(c) },
	)
}

func (a *App) hasMountFilter() bool {
	return strings.TrimSpace(a.mountQuery.Q) != "" ||
		(a.mountQuery.Filter != "" && a.mountQuery.Filter != "all") ||
		a.mountQuery.NewOnly
}

func (a *App) resetMountFilters() {
	a.mountQuery = gamedata.MountSearchQuery{
		Filter:   "all",
		Page:     1,
		PageSize: 30,
	}
	a.refreshMounts()
}

func (a *App) renderMountListPane(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
					ui.Text(c, a.t("mounts.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					numText(c, a.tf("common.items_count", "count", formatInt(a.mountRes.Total))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})
				if a.hasMountFilter() {
					if kitButton(c, "mount-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
						a.resetMountFilters()
					}
				}
			})

			a.renderPageSearchInput(c, "mount-page-search", &a.mountQuery.Q, a.t("search.mount_placeholder"), a.t("search.mount_label"), func() {
				a.mountQuery.Page = 1
				a.refreshMounts()
			})

			ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
				for _, f := range a.mountScopeFilters() {
					active := a.mountQuery.Filter == f.mode
					if kitToggleChip(c, "m-scope-"+f.mode, f.label, "", active, nil) {
						a.mountQuery.Filter = f.mode
						a.mountQuery.Page = 1
						a.refreshMounts()
					}
				}
				if a.renderLatestFilterChip(c, "m-scope-latest-new", a.latestMountCount(), a.mountQuery.NewOnly) {
					a.mountQuery.NewOnly = !a.mountQuery.NewOnly
					a.mountQuery.Page = 1
					a.refreshMounts()
				}
			})
		})

		if len(a.mountRes.Items) == 0 {
			kitEmpty(c, icoMount, a.t("mounts.empty_title"), a.t("mounts.empty_desc"), func() {
				if kitButton(c, "mount-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetMountFilters()
				}
			})
		} else {
			ui.Scroll(c.Key("mount-list-scroll")).TrackScroll(&a.mountListScroll).Grow(1).Shrink(1).Children(func() {
				ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
					for _, m := range a.mountRes.Items {
						isSel := m.ID == a.selectedMountID
						fav := a.isFavorite(config.RecordKindMount, m.ID)
						if a.renderMountListRow(c, fmt.Sprintf("mount-row-%d", m.ID), m, isSel, fav, &a.scrollMountListToID) {
							a.selectMount(m.ID)
						}
					}
				})
			})
		}

		a.renderPaginationBar(
			c,
			"mount-pg",
			a.mountRes.Page,
			a.mountRes.TotalPages,
			&a.mountPageStr,
			func(next int) {
				a.mountQuery.Page = next
				a.refreshMounts()
			},
		)
	})
}

func (a *App) formatMountRowSubtitle(m gamedata.MountEntry) string {
	var parts []string
	if m.RideBGM != nil && m.RideBGM.Title != "" {
		parts = append(parts, m.RideBGM.Title)
	} else if m.ItemName != "" {
		parts = append(parts, m.ItemName)
	}
	if len(parts) == 0 {
		return a.t("mounts.title")
	}
	return strings.Join(parts, " · ")
}

func (a *App) formatMountRowMeta(m gamedata.MountEntry) string {
	var parts []string
	if m.Seats > 1 {
		parts = append(parts, a.tf("mounts.seats_short", "count", formatInt(m.Seats)))
	}
	if len(m.Actions) > 0 {
		parts = append(parts, a.t("mounts.scope_with_action"))
	}
	return strings.Join(parts, " · ")
}

// renderMountListRow 绘制单条坐骑列表行（供「坐骑」页面与「收藏」坐骑标签页复用）。
func (a *App) renderMountListRow(c *ui.Context, key string, m gamedata.MountEntry, isSel, favorited bool, scrollToID *int) bool {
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
		if m.IconID > 0 {
			a.drawGameIcon(c, m.IconID, false, 32, t.radius.md)
		} else {
			ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoMount).Size(15, 15).TextColor(t.muted)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				fw := 500
				if isSel {
					fw = 600
				}
				ui.Text(c, m.NameCn).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.isNewMount(m.ID) {
						a.drawLatestBadge(c)
					}
					if favorited {
						ui.Icon(c, icoStarFill).Size(11, 11).TextColor(t.attention)
					}
					numTextf(c, "#%d", m.ID).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				})
			})
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, a.formatMountRowSubtitle(m)).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				if meta := a.formatMountRowMeta(m); meta != "" {
					numText(c, meta).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
				}
			})
		})
	})
	a.attachMountContextMenu(c, row, m)
	if scrollToID != nil && m.ID == *scrollToID {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
		*scrollToID = 0
	}
	return row.Clicked()
}

type mountDetailPaneOpts struct {
	keyPrefix      string
	showOpenInMain bool
	mount          *gamedata.MountEntry
	scroll         *ui.ScrollState
	onJumpItem     func(int)
	onJumpBGM      func(int)
}

func (a *App) renderMountDetailPane(c *ui.Context) {
	a.renderMountDetailWithOpts(c, mountDetailPaneOpts{
		keyPrefix:  "wb-mount",
		mount:      a.selectedMount,
		scroll:     &a.mountDetailScroll,
		onJumpItem: a.inspectItemFromOtherTab,
		onJumpBGM:  a.inspectBGMFromOtherTab,
	})
}

func (a *App) renderMountDetailWithOpts(c *ui.Context, opts mountDetailPaneOpts) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Grow(1).Shrink(1).FillHeight().Children(func() {
		m := opts.mount
		if m == nil {
			kitEmpty(c, icoMount, a.t("mounts.detail_empty_title"), a.t("mounts.detail_empty_desc"), nil)
			return
		}

		onJumpItem := opts.onJumpItem
		if onJumpItem == nil {
			onJumpItem = a.inspectItemFromOtherTab
		}
		onJumpBGM := opts.onJumpBGM
		if onJumpBGM == nil {
			onJumpBGM = a.inspectBGMFromOtherTab
		}
		scroll := opts.scroll
		if scroll == nil {
			scroll = &a.mountDetailScroll
		}

		// 顶部固定条
		ui.Row(c).FillWidth().Height(42).Padding(0, 16).Gap(10).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				numText(c, a.tf("mounts.id_header", "id", fmt.Sprintf("%d", m.ID))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				if opts.showOpenInMain {
					if kitIconButton(c, opts.keyPrefix+"-open-main", icoExternalLink, a.t("recent.open_in_mounts"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
						a.inspectMountFromOtherTab(m.ID)
					}
				}
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
				fav := a.isFavorite(config.RecordKindMount, m.ID)
				if kitFavoriteToggleButton(c, opts.keyPrefix+"-fav-btn", a.t("favorites.add_btn"), a.t("favorites.added_btn"), fav) {
					a.toggleFavorite(config.RecordKindMount, m.ID)
				}
			})
		})

		ui.Scroll(c.Key(opts.keyPrefix + "-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(20, 24, 32, 24).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(880).Gap(18).Children(func() {
					a.renderMountHero(c, m)
					if spec := a.service.GetMountModelSpec(m.ID); spec != nil {
						a.renderModelPreviewSection(c, opts.keyPrefix+"-m3d", fmt.Sprintf("mount:%d", m.ID), m.NameCn, spec)
					}
					a.renderMountSpecsSection(c, m)
					a.renderMountLoreSection(c, m)
					a.renderMountItemSection(c, opts.keyPrefix, m, onJumpItem)
					a.renderMountBGMSection(c, opts.keyPrefix, m, onJumpBGM)
					a.renderMountActionsSection(c, m)
				})
			})
		})
	})
}

func (a *App) renderMountHero(c *ui.Context, m *gamedata.MountEntry) {
	t := themeOf(c)
	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Start).Children(func() {
		if m.PortraitIconID > 0 {
			if bmp := a.bitmaps.GetIcon(a.service, a.win, m.PortraitIconID, false); bmp != nil {
				ui.Box(c).Size(128, 128).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Clip().Children(func() {
					ui.Image(c, bmp).Fill().Fit(ui.Contain)
				})
			} else if m.IconID > 0 {
				a.drawGameIcon(c, m.IconID, false, 56, t.radius.xl)
			}
		} else if m.IconID > 0 {
			a.drawGameIcon(c, m.IconID, false, 56, t.radius.xl)
		} else {
			ui.Box(c).Size(56, 56).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoMount).Size(24, 24).TextColor(t.muted)
			})
		}

		ui.Column(c).Gap(6).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Wrap().Children(func() {
				ui.Text(c, m.NameCn).FontSize(t.text.xl).FontWeight(600).LetterSpacing(-0.3).TextColor(t.foreground).Selectable()
				if a.isNewMount(m.ID) {
					a.drawLatestBadge(c)
				}
				numTextf(c, "#%d", m.ID).FontSize(t.text.xs).TextColor(t.muted).Selectable()
			})

			if secLines := a.secondaryDataLines(m.NameCn, m.NameJa, m.NameEn); len(secLines) > 0 {
				ui.Row(c).Gap(12).Wrap().Children(func() {
					for _, sec := range secLines {
						ui.Textf(c, "%s  %s", sec.badge, sec.text).FontSize(t.text.xs).TextColor(t.muted).Selectable()
					}
				})
			}

			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				if m.Seats > 1 {
					drawPill(c, a.tf("mounts.badge_multi_seat", "count", formatInt(m.Seats)), pillPositive)
				}
				if m.IsAirborne {
					drawPill(c, a.t("mounts.badge_airborne"), pillAccent)
				}
				if m.IsImmobile {
					drawPill(c, a.t("mounts.badge_immobile"), pillWarning)
				}
				if m.HideHeadgear {
					drawPill(c, a.t("mounts.badge_hide_headgear"), pillOutline)
				}
			})
		})
	})
}

func (a *App) renderMountSpecsSection(c *ui.Context, m *gamedata.MountEntry) {
	orderVal := a.t("mounts.unlisted")
	if m.Order >= 0 {
		orderVal = fmt.Sprintf("#%d", m.Order+1)
	}
	airVal := a.t("mounts.no")
	if m.IsAirborne {
		airVal = a.t("mounts.yes")
	}
	actVal := formatInt(len(m.Actions))

	drawDetailSection(c, a.t("mounts.section_specs"), "", nil, func() {
		kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
			drawMetricSplitCell(c, a.t("mounts.kpi_seats"), a.tf("mounts.seats_val", "count", formatInt(m.Seats)), false)
			drawMetricSplitCell(c, a.t("mounts.kpi_order"), orderVal, true)
			drawMetricSplitCell(c, a.t("mounts.kpi_airborne"), airVal, true)
			drawMetricSplitCell(c, a.t("mounts.kpi_actions"), actVal, true)
		})
	})
}

func (a *App) renderMountLoreSection(c *ui.Context, m *gamedata.MountEntry) {
	if m.Description == "" && m.DescriptionEnhanced == "" && m.Tooltip == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("mounts.section_lore"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			// 基础说明与风味引言并排展示，风味引言宽度较小、位于右侧
			switch {
			case m.Description != "" && m.Tooltip != "":
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
					kitBlock(c, ui.Column(c).Grow(5).Shrink(1).MinWidth(0).Padding(10, 14).Gap(4), toneCard).Children(func() {
						ui.Text(c, a.t("mounts.lore_desc")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
						ui.Text(c, m.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).Selectable()
					})
					kitBlock(c, ui.Column(c).Grow(2).Shrink(1).MinWidth(180).Padding(10, 14).Gap(4), toneCard).Children(func() {
						ui.Text(c, a.t("mounts.lore_tooltip")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
						ui.Text(c, m.Tooltip).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.muted).Selectable()
					})
				})
			case m.Description != "":
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(4), toneCard).Children(func() {
					ui.Text(c, a.t("mounts.lore_desc")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
					ui.Text(c, m.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).Selectable()
				})
			case m.Tooltip != "":
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(4), toneCard).Children(func() {
					ui.Text(c, a.t("mounts.lore_tooltip")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
					ui.Text(c, m.Tooltip).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.muted).Selectable()
				})
			}
			if m.DescriptionEnhanced != "" && m.DescriptionEnhanced != m.Description {
				kitBlock(c, ui.Column(c).FillWidth().Padding(10, 14).Gap(4), toneCard).Children(func() {
					ui.Text(c, a.t("mounts.lore_enhanced")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted)
					ui.Text(c, m.DescriptionEnhanced).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.subdued).Selectable()
				})
			}
		})
	})
}

func (a *App) renderMountItemSection(c *ui.Context, keyPrefix string, m *gamedata.MountEntry, onJumpItem func(int)) {
	if m.ItemID <= 0 || m.ItemName == "" {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("mounts.section_item"), "", nil, func() {
		btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-item-%d", keyPrefix, m.ItemID))).
			Label(m.ItemName).FillWidth().Padding(8, 12).Radius(t.radius.md).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(10))
		btn.Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				a.drawGameIcon(c, m.ItemIconID, false, 28, t.radius.md)
				ui.Text(c, m.ItemName).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
				numTextf(c, "#%d", m.ItemID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
			})
			ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, a.t("mounts.open_item")).FontSize(t.text.xs).TextColor(t.primary).SingleLine()
				ui.Icon(c, icoArrowRight).Size(12, 12).TextColor(t.primary)
			})
		})
		if btn.Clicked() && onJumpItem != nil {
			onJumpItem(m.ItemID)
		}
	})
}

func (a *App) renderMountBGMSection(c *ui.Context, keyPrefix string, m *gamedata.MountEntry, onJumpBGM func(int)) {
	if m.RideBGM == nil || m.RideBGM.BGMID <= 0 {
		return
	}
	t := themeOf(c)
	bgm := m.RideBGM
	drawDetailSection(c, a.t("mounts.section_bgm"), "", nil, func() {
		btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-bgm-%d", keyPrefix, bgm.BGMID))).
			Label(bgm.Title).FillWidth().Padding(8, 12).Radius(t.radius.md).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8))
		btn.Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Icon(c, icoMusic).Size(iconXs, iconXs).Shrink(0).TextColor(t.primary)
				ui.Text(c, bgm.Title).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
				if bgm.SubTitle != "" {
					ui.Text(c, bgm.SubTitle).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(1)
				}
				numTextf(c, "#%d", bgm.BGMID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
			})
			ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, a.t("quests.cutscene_jump_bgm")).FontSize(t.text.xs).TextColor(t.primary).SingleLine()
				ui.Icon(c, icoArrowRight).Size(12, 12).TextColor(t.primary)
			})
		})
		if btn.Clicked() && onJumpBGM != nil {
			onJumpBGM(bgm.BGMID)
		}
	})
}

func (a *App) renderMountActionsSection(c *ui.Context, m *gamedata.MountEntry) {
	if len(m.Actions) == 0 {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("mounts.section_actions"), formatInt(len(m.Actions)), nil, func() {
		ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
			for _, act := range m.Actions {
				kitBlock(c, ui.Row(c).Padding(6, 10).Gap(8).AlignItems(ui.Center), toneCard).Children(func() {
					if act.IconID > 0 {
						a.drawGameIcon(c, act.IconID, false, 24, t.radius.md)
					}
					ui.Text(c, act.Name).FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine()
					numTextf(c, "#%d", act.ID).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				})
			}
		})
	})
}
