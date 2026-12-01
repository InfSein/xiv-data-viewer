package uiapp

import (
	"fmt"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

func (a *App) dutyScopeFilters() []itemScopeDef {
	return []itemScopeDef{
		{mode: "all", label: a.t("duties.scope_all")},
		{mode: "dungeon", label: a.t("duties.scope_dungeon")},
		{mode: "trial", label: a.t("duties.scope_trial")},
		{mode: "raid", label: a.t("duties.scope_raid")},
		{mode: "highend", label: a.t("duties.scope_highend")},
		{mode: "duty_support", label: a.t("duties.scope_duty_support")},
		{mode: "pvp", label: a.t("duties.scope_pvp")},
	}
}

func (a *App) renderDutiesView(c *ui.Context) {
	kitResizer(c, "duty-split", &a.listW, itemListMinWidth, itemListMaxWidth, 8, a.t("shell.resize_duty_list"),
		func() { a.renderDutyListPane(c) },
		func() { a.renderDutyDetailPane(c) },
	)
}

func (a *App) hasDutyFilter() bool {
	return strings.TrimSpace(a.dutyQuery.Q) != "" ||
		(a.dutyQuery.Filter != "" && a.dutyQuery.Filter != "all") ||
		a.dutyQuery.ContentTypeID > 0 ||
		a.dutyQuery.ExpansionID >= 0 ||
		a.dutyQuery.NewOnly
}

func (a *App) resetDutyFilters() {
	a.dutyQuery = gamedata.DutySearchQuery{
		Filter:      "all",
		ExpansionID: -1,
		Page:        1,
		PageSize:    30,
	}
	a.refreshDuties()
}

func (a *App) renderDutyListPane(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Baseline).Grow(1).Shrink(1).Children(func() {
					ui.Text(c, a.t("duties.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					numText(c, a.tf("common.items_count", "count", formatInt(a.dutyRes.Total))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				})
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.hasDutyFilter() {
						if kitButton(c, "duty-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
							a.resetDutyFilters()
						}
					}
					typeOpts := []selectOption[int]{{value: 0, label: a.t("duties.all_types")}}
					if a.status != nil {
						for _, dt := range a.status.DutyTypes {
							typeOpts = append(typeOpts, selectOption[int]{
								value: dt.ID,
								label: fmt.Sprintf("%s (%d)", dt.Name, dt.Count),
							})
						}
					}
					if kitSelect(c, "duty-type-select", &a.dutyQuery.ContentTypeID, typeOpts, 132, 220, true) {
						a.dutyQuery.Page = 1
						a.refreshDuties()
					}
				})
			})

			// 页面内置搜索栏
			a.renderPageSearchInput(c, "duty-page-search", &a.dutyQuery.Q, a.t("search.duty_placeholder"), a.t("search.duty_label"), func() {
				a.dutyQuery.Page = 1
				a.refreshDuties()
			})

			// 资料片筛选与快捷分类芯片
			ui.Row(c).FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
				for _, f := range a.dutyScopeFilters() {
					active := a.dutyQuery.Filter == f.mode
					if kitToggleChip(c, "d-scope-"+f.mode, f.label, "", active, nil) {
						a.dutyQuery.Filter = f.mode
						a.dutyQuery.Page = 1
						a.refreshDuties()
					}
				}
				if a.status != nil && len(a.status.DutyExpansions) > 1 {
					expOpts := []selectOption[int]{{value: -1, label: a.t("duties.all_expansions")}}
					for _, ex := range a.status.DutyExpansions {
						expOpts = append(expOpts, selectOption[int]{
							value: ex.ID,
							label: fmt.Sprintf("%s (%d)", ex.Name, ex.Count),
						})
					}
					if kitSelect(c, "duty-exp-select", &a.dutyQuery.ExpansionID, expOpts, 118, 210, true) {
						a.dutyQuery.Page = 1
						a.refreshDuties()
					}
				}
				if a.renderLatestFilterChip(c, "d-scope-latest-new", a.latestDutyCount(), a.dutyQuery.NewOnly) {
					a.dutyQuery.NewOnly = !a.dutyQuery.NewOnly
					a.dutyQuery.Page = 1
					a.refreshDuties()
				}
			})
		})

		if len(a.dutyRes.Items) == 0 {
			kitEmpty(c, icoDungeon, a.t("duties.empty_title"), a.t("duties.empty_desc"), func() {
				if kitButton(c, "duty-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetDutyFilters()
				}
			})
		} else {
			ui.Scroll(c.Key("duty-list-scroll")).TrackScroll(&a.dutyListScroll).Grow(1).Shrink(1).Children(func() {
				ui.Column(c).FillWidth().Padding(6, 8).Gap(2).Children(func() {
					for _, d := range a.dutyRes.Items {
						isSel := d.ID == a.selectedDutyID
						fav := a.isFavorite(config.RecordKindDuty, d.ID)
						if a.renderDutyListRow(c, fmt.Sprintf("duty-row-%d", d.ID), d, isSel, fav, &a.scrollDutyListToID) {
							a.selectDuty(d.ID)
						}
					}
				})
			})
		}

		a.renderPaginationBar(
			c,
			"duty-pg",
			a.dutyRes.Page,
			a.dutyRes.TotalPages,
			&a.dutyPageStr,
			func(next int) {
				a.dutyQuery.Page = next
				a.refreshDuties()
			},
		)
	})
}

func (a *App) formatDutyRowSubtitle(d gamedata.DutyEntry) string {
	sub := nonEmptyStr(d.ContentTypeName, d.UICategoryName)
	if sub == "" {
		sub = a.t("duties.title")
	}
	if d.TotalPlayers > 0 {
		sub += " · " + a.tf("duties.players_short", "count", formatInt(d.TotalPlayers))
	}
	return sub
}

func formatDutyRowMeta(d gamedata.DutyEntry) string {
	var parts []string
	if d.ClassJobLevelRequired > 0 {
		parts = append(parts, fmt.Sprintf("Lv.%d", d.ClassJobLevelRequired))
	}
	if d.ItemLevelRequired > 0 {
		parts = append(parts, fmt.Sprintf("iLv %d", d.ItemLevelRequired))
	}
	return strings.Join(parts, " · ")
}

// renderDutyListRow 绘制单条副本列表行（供「副本」页面与「收藏」副本标签页复用）。
func (a *App) renderDutyListRow(c *ui.Context, key string, d gamedata.DutyEntry, isSel, favorited bool, scrollToID *int) bool {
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
		if d.IconID > 0 {
			a.drawGameIcon(c, d.IconID, false, 32, t.radius.md)
		} else {
			ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoDungeon).Size(15, 15).TextColor(t.muted)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				fw := 500
				if isSel {
					fw = 600
				}
				ui.Text(c, d.NameCn).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.isNewDuty(d.ID) {
						a.drawLatestBadge(c)
					}
					if favorited {
						ui.Icon(c, icoStarFill).Size(11, 11).TextColor(t.attention)
					}
					numTextf(c, "#%d", d.ID).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				})
			})
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, a.formatDutyRowSubtitle(d)).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				if meta := formatDutyRowMeta(d); meta != "" {
					numText(c, meta).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
				}
			})
		})
	})
	a.attachDutyContextMenu(c, row, d)
	if scrollToID != nil && d.ID == *scrollToID {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
		*scrollToID = 0
	}
	return row.Clicked()
}

type dutyDetailPaneOpts struct {
	keyPrefix      string
	showOpenInMain bool
	duty           *gamedata.DutyEntry
	scroll         *ui.ScrollState
	onJumpItem     func(int)
	onJumpQuest    func(int)
	onJumpDuty     func(int)
	onJumpBGM      func(int)
}

func (a *App) renderDutyDetailPane(c *ui.Context) {
	a.renderDutyDetailWithOpts(c, dutyDetailPaneOpts{
		keyPrefix:   "wb-duty",
		duty:        a.selectedDuty,
		scroll:      &a.dutyDetailScroll,
		onJumpItem:  a.inspectItemFromOtherTab,
		onJumpQuest: a.inspectQuestFromOtherTab,
		onJumpDuty:  a.jumpToDuty,
		onJumpBGM:   a.inspectBGMFromOtherTab,
	})
}

func (a *App) renderDutyDetailWithOpts(c *ui.Context, opts dutyDetailPaneOpts) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Grow(1).Shrink(1).FillHeight().Children(func() {
		d := opts.duty
		if d == nil {
			kitEmpty(c, icoDungeon, a.t("duties.detail_empty_title"), a.t("duties.detail_empty_desc"), nil)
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
			onJumpDuty = a.jumpToDuty
		}
		onJumpBGM := opts.onJumpBGM
		if onJumpBGM == nil {
			onJumpBGM = a.inspectBGMFromOtherTab
		}
		scroll := opts.scroll
		if scroll == nil {
			scroll = &a.dutyDetailScroll
		}

		// 顶部固定条：编号/代码 + 在主页面打开 + 收藏按钮 + 资料片标签
		ui.Row(c).FillWidth().Height(42).Padding(0, 16).Gap(10).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				headerTxt := a.tf("duties.id_header", "id", fmt.Sprintf("%d", d.ID))
				if d.ShortCode != "" {
					headerTxt = a.tf("duties.id_header_code", "id", fmt.Sprintf("%d", d.ID), "code", d.ShortCode)
				}
				numText(c, headerTxt).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Shrink(1)
				if opts.showOpenInMain {
					if kitIconButton(c, opts.keyPrefix+"-open-main", icoExternalLink, a.t("recent.open_in_duties"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
						a.inspectDutyFromOtherTab(d.ID)
					}
				}
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
				fav := a.isFavorite(config.RecordKindDuty, d.ID)
				if kitFavoriteToggleButton(c, opts.keyPrefix+"-fav-btn", a.t("favorites.add_btn"), a.t("favorites.added_btn"), fav) {
					a.toggleFavorite(config.RecordKindDuty, d.ID)
				}
				if d.ExpansionName != "" {
					drawPill(c, d.ExpansionName, pillNeutral)
				}
			})
		})

		ui.Scroll(c.Key(opts.keyPrefix + "-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(20, 24, 32, 24).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(880).Gap(18).Children(func() {
					// 1. 头部摘要（图标 + 名称 + 副语言 + 分类/特性徽章）
					a.renderDutyDetailHero(c, d)

					// 2. 副本横幅插图（1128×360 / 376×120）
					a.renderDutyBannerImage(c, d)

					// 3. 副本简介
					a.renderDutyDescriptionSection(c, d)

					// 4. 参加条件、编队规模、规则特性与地图
					a.renderDutyRequirementsSection(c, opts.keyPrefix, d)

					// 5. 副本报酬（经验、金币、神典石与初见奖励）
					a.renderDutyRewardsSection(c, opts.keyPrefix, d, onJumpItem)

					// 6. 所属随机任务
					a.renderDutyRoulettesSection(c, d)

					// 7. 开放任务、前置副本与关联任务
					a.renderDutyLinksSection(c, opts.keyPrefix, d, onJumpQuest, onJumpDuty)

					// 8. 副本背景音乐与通关音乐
					a.renderDutyBGMsSection(c, opts.keyPrefix, d, onJumpBGM)
				})
			})
		})
	})
}

func (a *App) renderDutyDetailHero(c *ui.Context, d *gamedata.DutyEntry) {
	t := themeOf(c)
	ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Start).Children(func() {
		if d.IconID > 0 {
			a.drawGameIcon(c, d.IconID, false, 52, t.radius.xl)
		} else {
			ui.Box(c).Size(52, 52).Radius(t.radius.xl).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoDungeon).Size(24, 24).TextColor(t.muted)
			})
		}

		ui.Column(c).Gap(6).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Wrap().Children(func() {
				ui.Text(c, d.NameCn).FontSize(t.text.xl).FontWeight(600).LetterSpacing(-0.3).TextColor(t.foreground).Selectable()
				if a.isNewDuty(d.ID) {
					a.drawLatestBadge(c)
				}
				numTextf(c, "#%d", d.ID).FontSize(t.text.xs).TextColor(t.muted).Selectable()
			})

			if secLines := a.secondaryDataLines(d.NameCn, d.NameJa, d.NameEn); len(secLines) > 0 {
				ui.Row(c).Gap(12).Wrap().Children(func() {
					for _, sec := range secLines {
						ui.Textf(c, "%s  %s", sec.badge, sec.text).FontSize(t.text.xs).TextColor(t.muted).Selectable()
					}
				})
			}

			var meta []string
			if d.ContentTypeName != "" {
				meta = append(meta, d.ContentTypeName)
			}
			if d.UICategoryName != "" && d.UICategoryName != d.ContentTypeName {
				meta = append(meta, d.UICategoryName)
			}
			if d.PlaceName != "" && d.PlaceName != d.NameCn {
				meta = append(meta, d.PlaceName)
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				if len(meta) > 0 {
					ui.Text(c, strings.Join(meta, " · ")).FontSize(t.text.xs).TextColor(t.subdued)
				}
				if d.HighEndDuty || d.ContentTypeID == 28 || d.ContentTypeID == 37 {
					drawPill(c, a.t("duties.badge_highend"), pillNegative)
				}
				if d.IsPvP {
					drawPill(c, a.t("duties.badge_pvp"), pillWarning)
				}
				if d.HasDutySupport {
					drawPill(c, a.t("duties.badge_duty_support"), pillPositive)
				}
				if d.WeekRestriction > 0 {
					drawPill(c, a.t("duties.badge_weekly"), pillWarning)
				}
				if d.EchoStart > 0 || d.EchoDeath > 0 {
					lbl := a.t("duties.badge_echo")
					if d.EchoStart > 0 {
						lbl = a.tf("duties.badge_echo_start", "pct", fmt.Sprintf("%d", d.EchoStart))
					} else if d.EchoDeath > 0 {
						lbl = a.tf("duties.badge_echo_death", "pct", fmt.Sprintf("%d", d.EchoDeath))
					}
					drawPill(c, lbl, pillAccent)
				}
			})
		})
	})
}

func (a *App) renderDutyBannerImage(c *ui.Context, d *gamedata.DutyEntry) {
	if d.ImageID <= 0 {
		return
	}
	t := themeOf(c)
	bmp := a.bitmaps.GetIcon(a.service, a.win, d.ImageID, false)
	if bmp == nil {
		return
	}
	ui.Box(c).FillWidth().MaxWidth(564).AspectRatio(1128.0/360.0).
		Radius(t.radius.lg).Border(hairline, t.border).Background(t.card).Clip().Children(func() {
		ui.Image(c, bmp).Fill().Fit(ui.Contain)
	})
}

func (a *App) renderDutyDescriptionSection(c *ui.Context, d *gamedata.DutyEntry) {
	if strings.TrimSpace(d.Description) == "" {
		return
	}
	t := themeOf(c)
	kitBlock(c, ui.Column(c).FillWidth().Padding(12, 16), toneCard).Children(func() {
		ui.Text(c, d.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.subdued).Selectable()
	})
}

func (a *App) formatDutyPartyComposition(d *gamedata.DutyEntry) (string, string) {
	if d.TotalPlayers <= 0 {
		return a.t("common.none"), ""
	}
	mainStr := a.tf("duties.players_val", "count", formatInt(d.TotalPlayers))
	if d.FreePartyZone {
		// 自由编组公共区（如优雷卡、博兹雅、新月岛、金碟巨豆中心、虚景跳跳乐等）：
		// 展示副本区总人数上限与单队组队上限，而非将最大小队槽位数与单队人数相乘。
		if d.MembersPerParty > 1 && d.MembersPerParty < d.TotalPlayers {
			mainStr = a.tf("duties.free_zone_val",
				"total", formatInt(d.TotalPlayers),
				"per", formatInt(d.MembersPerParty),
			)
		}
	} else if d.PartyCount > 1 && d.MembersPerParty > 0 && d.PartyCount*d.MembersPerParty == d.TotalPlayers {
		mainStr = a.tf("duties.alliance_val",
			"parties", formatInt(d.PartyCount),
			"per", formatInt(d.MembersPerParty),
			"total", formatInt(d.TotalPlayers),
		)
	}
	// 优先以实际的防护/治疗/进攻槽位为准：标准 4 人/8 人副本的 RoleIndependent 标记为满编可自由职能，
	// 匹配时仍有明确职能构成，不能被提前覆盖成“不限职能”。
	dps := d.MeleesPerParty + d.RangedPerParty
	if d.TanksPerParty > 0 || d.HealersPerParty > 0 || dps > 0 {
		if d.SeparatedDpsRoles && (d.MeleesPerParty > 0 || d.RangedPerParty > 0) {
			return mainStr, a.tf("duties.role_breakdown_sep",
				"t", fmt.Sprintf("%d", d.TanksPerParty),
				"h", fmt.Sprintf("%d", d.HealersPerParty),
				"m", fmt.Sprintf("%d", d.MeleesPerParty),
				"r", fmt.Sprintf("%d", d.RangedPerParty),
			)
		}
		return mainStr, a.tf("duties.role_breakdown",
			"t", fmt.Sprintf("%d", d.TanksPerParty),
			"h", fmt.Sprintf("%d", d.HealersPerParty),
			"d", fmt.Sprintf("%d", dps),
		)
	}
	if d.RoleIndependent || d.TotalPlayers > 1 {
		return mainStr, a.t("duties.role_independent")
	}
	return mainStr, ""
}

func (a *App) renderDutyRequirementsSection(c *ui.Context, keyPrefix string, d *gamedata.DutyEntry) {
	t := themeOf(c)

	lvlStr := a.t("common.none")
	lvlSub := ""
	if d.ClassJobLevelRequired > 0 {
		lvlStr = fmt.Sprintf("Lv.%d", d.ClassJobLevelRequired)
		if d.ClassJobLevelSync > 0 && d.ClassJobLevelSync != d.ClassJobLevelRequired {
			lvlSub = a.tf("duties.level_sync", "lv", fmt.Sprintf("%d", d.ClassJobLevelSync))
		}
	}

	ilvlStr := a.t("common.none")
	ilvlSub := ""
	if d.ItemLevelRequired > 0 {
		ilvlStr = fmt.Sprintf("iLv %d", d.ItemLevelRequired)
	}
	if d.ItemLevelSync > 0 {
		syncLbl := a.tf("duties.ilvl_sync", "ilvl", fmt.Sprintf("%d", d.ItemLevelSync))
		if d.FixedItemLevelSync {
			syncLbl = a.tf("duties.ilvl_fixed_sync", "ilvl", fmt.Sprintf("%d", d.ItemLevelSync))
		}
		if d.ItemLevelRequired > 0 {
			ilvlSub = syncLbl
		} else {
			ilvlStr = syncLbl
		}
	}

	partyStr, partySub := a.formatDutyPartyComposition(d)

	timeStr := a.t("common.none")
	if d.TimeLimitMin > 0 {
		timeStr = a.tf("duties.time_limit_val", "min", formatInt(d.TimeLimitMin))
	}

	lvlVal := lvlStr
	if lvlSub != "" {
		lvlVal += " (" + lvlSub + ")"
	}
	ilvlVal := ilvlStr
	if ilvlSub != "" {
		ilvlVal += " · " + ilvlSub
	}
	partyVal := partyStr
	if partySub != "" {
		partyVal += " · " + partySub
	}

	drawDetailSection(c, a.t("duties.section_requirements"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
				drawMetricSplitCell(c, a.t("duties.kpi_level"), lvlVal, false)
				drawMetricSplitCell(c, a.t("duties.kpi_ilvl"), ilvlVal, true)
				drawMetricSplitCell(c, a.t("duties.kpi_party"), partyVal, true)
				drawMetricSplitCell(c, a.t("duties.kpi_time"), timeStr, true)
			})

			var rulePills []string
			if d.AllowUndersized {
				rulePills = append(rulePills, a.t("duties.rule_undersized"))
			}
			if d.AllowMinimumIL {
				rulePills = append(rulePills, a.t("duties.rule_min_il"))
			}
			if d.AllowExplorerMode {
				rulePills = append(rulePills, a.t("duties.rule_explorer"))
			}
			if d.AllowReplacement {
				rulePills = append(rulePills, a.t("duties.rule_replacement"))
			}
			if d.AllowPhoenixDown {
				rulePills = append(rulePills, a.t("duties.rule_phoenix"))
			}
			if d.DutyRecorderAllowed {
				rulePills = append(rulePills, a.t("duties.rule_recorder"))
			}
			if d.AllowLimitedJobs {
				rulePills = append(rulePills, a.t("duties.rule_limited_jobs"))
			}
			if d.AllowAllianceReg {
				rulePills = append(rulePills, a.t("duties.rule_alliance_reg"))
			}

			if d.AcceptClassJobCategory != "" || len(rulePills) > 0 {
				ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
					if d.AcceptClassJobCategory != "" {
						ui.Text(c, a.tf("duties.accept_jobs", "jobs", d.AcceptClassJobCategory)).
							FontSize(t.text.xs).FontWeight(500).TextColor(t.subdued)
					}
					for _, lbl := range rulePills {
						drawPill(c, lbl, pillOutline)
					}
				})
			}

			if d.MapLocation != nil || d.RegionName != "" || d.ZoneName != "" {
				var locParts []string
				if d.RegionName != "" {
					locParts = append(locParts, d.RegionName)
				}
				if d.ZoneName != "" && d.ZoneName != d.RegionName {
					locParts = append(locParts, d.ZoneName)
				}
				if d.PlaceName != "" && d.PlaceName != d.ZoneName {
					locParts = append(locParts, d.PlaceName)
				}
				if len(locParts) > 0 || d.MapLocation != nil {
					kitBlock(c, ui.Row(c).FillWidth().Padding(8, 12).Gap(10).Justify(ui.SpaceBetween).AlignItems(ui.Center), toneCard).Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
							ui.Icon(c, icoMapPin).Size(iconSm, iconSm).Shrink(0).TextColor(t.muted)
							locTxt := strings.Join(locParts, " · ")
							if locTxt == "" {
								locTxt = d.NameCn
							}
							ui.Text(c, locTxt).FontSize(t.text.xs).TextColor(t.foreground).SingleLine().Shrink(1)
							if d.TerritoryID > 0 {
								numTextf(c, "Territory #%d", d.TerritoryID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
							}
						})
						if d.MapLocation != nil && d.MapLocation.MapPath != "" {
							if kitButton(c, fmt.Sprintf("%s-map-%d", keyPrefix, d.ID), a.t("duties.view_map"), btnOpts{variant: btnOutline, size: btnSizeXs, icon: icoMapPin}) {
								a.openMap(MapMarkerData{
									Title:      d.NameCn,
									Subtitle:   d.ContentTypeName,
									RegionName: d.MapLocation.RegionName,
									ZoneName:   d.MapLocation.ZoneName,
									PlaceName:  d.MapLocation.PlaceName,
									MapPath:    d.MapLocation.MapPath,
									CoordX:     d.MapLocation.CoordX,
									CoordY:     d.MapLocation.CoordY,
									NormX:      d.MapLocation.NormX,
									NormY:      d.MapLocation.NormY,
								})
							}
						}
					})
				}
			}
		})
	})
}

func (a *App) renderDutyRewardsSection(c *ui.Context, keyPrefix string, d *gamedata.DutyEntry, onJumpItem func(int)) {
	totalExp := d.ClearExp + d.BossExpTotal + d.FinalBossExp
	hasRewards := totalExp > 0 || d.ClearGil > 0 || d.NewPlayerBonusExp > 0 || d.NewPlayerBonusGil > 0 ||
		len(d.TomestoneRewards) > 0 || len(d.BonusTomestoneRewards) > 0
	if !hasRewards {
		return
	}
	t := themeOf(c)

	drawDetailSection(c, a.t("duties.section_rewards"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			type metricPair struct {
				label string
				value string
			}
			var metrics []metricPair
			if d.ClearExp > 0 {
				metrics = append(metrics, metricPair{label: a.t("duties.reward_clear_exp"), value: formatInt(d.ClearExp)})
			}
			if d.BossExpTotal+d.FinalBossExp > 0 {
				metrics = append(metrics, metricPair{label: a.t("duties.reward_boss_exp"), value: formatInt(d.BossExpTotal + d.FinalBossExp)})
			}
			if d.ClearGil > 0 {
				metrics = append(metrics, metricPair{label: a.t("duties.reward_clear_gil"), value: a.tf("common.gil_amount", "amount", formatInt(d.ClearGil))})
			}
			if d.NewPlayerBonusExp > 0 {
				metrics = append(metrics, metricPair{label: a.t("duties.reward_bonus_exp"), value: formatInt(d.NewPlayerBonusExp)})
			}
			if d.NewPlayerBonusGil > 0 {
				metrics = append(metrics, metricPair{label: a.t("duties.reward_bonus_gil"), value: a.tf("common.gil_amount", "amount", formatInt(d.NewPlayerBonusGil))})
			}
			if len(metrics) > 0 {
				kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
					for i, m := range metrics {
						drawMetricSplitCell(c, m.label, m.value, i > 0)
					}
				})
			}

			renderCurrencyGroup := func(title string, list []gamedata.DutyCurrencyReward, tag string) {
				if len(list) == 0 {
					return
				}
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, title).FontSize(t.text.xs).FontWeight(600).TextColor(t.subdued)
					ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
						for idx, r := range list {
							renderInner := func() {
								a.drawGameIcon(c, r.IconID, false, 24, t.radius.md)
								ui.Text(c, r.ItemName).FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine()
								numTextf(c, "×%s", formatInt(r.Amount)).FontSize(t.text.xs).FontWeight(600).TextColor(t.primary).SingleLine()
							}
							if r.ItemID > 0 && onJumpItem != nil {
								btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-curr-%s-%d-%d", keyPrefix, tag, r.ItemID, idx))).
									Label(a.tf("common.view_item", "name", r.ItemName)).
									Padding(6, 10).Radius(t.radius.md).Gap(8).AlignItems(ui.Center))
								btn.Children(renderInner)
								if btn.Clicked() {
									onJumpItem(r.ItemID)
								}
							} else {
								kitBlock(c, ui.Row(c).Padding(6, 10).Gap(8).AlignItems(ui.Center), toneCard).Children(renderInner)
							}
						}
					})
				})
			}

			renderCurrencyGroup(a.t("duties.reward_tomestones"), d.TomestoneRewards, "clear")
			renderCurrencyGroup(a.t("duties.reward_bonus_tomestones"), d.BonusTomestoneRewards, "bonus")
		})
	})
}

func (a *App) renderDutyRoulettesSection(c *ui.Context, d *gamedata.DutyEntry) {
	if len(d.Roulettes) == 0 {
		return
	}
	drawDetailSection(c, a.t("duties.section_roulettes"), formatInt(len(d.Roulettes)), nil, func() {
		ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
			for _, r := range d.Roulettes {
				drawPill(c, r, pillOutline)
			}
		})
	})
}

func (a *App) renderDutyLinksSection(c *ui.Context, keyPrefix string, d *gamedata.DutyEntry, onJumpQuest, onJumpDuty func(int)) {
	if len(d.UnlockQuests) == 0 && len(d.PrerequisiteDuties) == 0 && len(d.RelatedQuests) == 0 {
		return
	}
	t := themeOf(c)

	renderLinkGroup := func(title string, refs []gamedata.DutyLinkRef, kind string, onJump func(int)) {
		if len(refs) == 0 {
			return
		}
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, title).FontSize(t.text.xs).FontWeight(600).TextColor(t.subdued)
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				for idx, ref := range refs {
					btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-link-%s-%d-%d", keyPrefix, kind, ref.ID, idx))).
						Label(ref.Name).FillWidth().Padding(6, 10).Radius(t.radius.md).
						Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8))
					btn.Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
							if ref.IconID > 0 {
								a.drawGameIcon(c, ref.IconID, false, 22, t.radius.sm)
							}
							ui.Text(c, ref.Name).FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
							numTextf(c, "#%d", ref.ID).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
						})
						ui.Icon(c, icoArrowRight).Size(12, 12).Shrink(0).TextColor(t.primary)
					})
					if btn.Clicked() && onJump != nil {
						onJump(ref.ID)
					}
				}
			})
		})
	}

	drawDetailSection(c, a.t("duties.section_links"), "", nil, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			renderLinkGroup(a.t("duties.unlock_quests"), d.UnlockQuests, "uq", onJumpQuest)
			renderLinkGroup(a.t("duties.prereq_duties"), d.PrerequisiteDuties, "pd", onJumpDuty)
			renderLinkGroup(a.t("duties.related_quests"), d.RelatedQuests, "rq", onJumpQuest)
		})
	})
}

func (a *App) renderDutyBGMsSection(c *ui.Context, keyPrefix string, d *gamedata.DutyEntry, onJumpBGM func(int)) {
	if len(d.BGMs) == 0 {
		return
	}
	t := themeOf(c)
	drawDetailSection(c, a.t("duties.section_bgms"), formatInt(len(d.BGMs)), nil, func() {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			for idx, bgm := range d.BGMs {
				btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("%s-bgm-%d-%d", keyPrefix, bgm.BGMID, idx))).
					Label(fmt.Sprintf("%s #%d", bgm.Title, bgm.BGMID)).
					FillWidth().Padding(6, 10).Radius(t.radius.md).
					Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8))
				btn.Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						ui.Icon(c, icoMusic).Size(iconXs, iconXs).Shrink(0).TextColor(t.primary)
						if bgm.Role != "" {
							drawPill(c, bgm.Role, pillNeutral)
						}
						ui.Text(c, bgm.Title).FontSize(t.text.xs).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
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
				if btn.Clicked() && bgm.BGMID > 0 && onJumpBGM != nil {
					onJumpBGM(bgm.BGMID)
				}
			}
		})
	})
}
