package uiapp

import (
	"fmt"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

var achFilterModes = []string{"all", "with_title", "with_item"}

func (a *App) achFilterLabels() []string {
	return []string{
		a.t("achievements.filter_all"),
		a.t("achievements.filter_title"),
		a.t("achievements.filter_item"),
	}
}

const (
	achColIDW     float32 = 50
	achColNameW   float32 = 198
	achColCatW    float32 = 104
	achColPointsW float32 = 84
	achColCondMin float32 = 88
	achColRewardW float32 = 142
	achColFavW    float32 = 34
)

func (a *App) hasAchievementFilter() bool {
	return strings.TrimSpace(a.achQuery.Q) != "" ||
		a.achQuery.KindID != 0 ||
		a.achQuery.CategoryID != 0 ||
		a.achQuery.Filter != "all" ||
		a.achQuery.NewOnly
}

func (a *App) resetAchievementFilters() {
	a.achQuery = gamedata.AchievementSearchQuery{Filter: "all", Page: 1, PageSize: 30}
	a.refreshAchievements()
	a.persistLastVisitedAchPage(1)
}

// allAchievementCategories 返回当前加载状态下的全部有效二级分类（兼容仅填充大类或扁平列表的测试数据）。
func (a *App) allAchievementCategories() []gamedata.AchievementCategoryInfo {
	if a.status == nil {
		return nil
	}
	if len(a.status.AchievementCategories) > 0 {
		return a.status.AchievementCategories
	}
	var out []gamedata.AchievementCategoryInfo
	for _, k := range a.status.AchievementKinds {
		out = append(out, k.Categories...)
	}
	return out
}

func (a *App) buildAchievementKindOptions() []selectOption[int] {
	opts := []selectOption[int]{{value: 0, label: a.t("achievements.all_kinds")}}
	if a.status == nil {
		return opts
	}
	opts[0].label = a.tf("achievements.all_kinds_count", "count", fmt.Sprintf("%d", len(a.status.AchievementKinds)))
	for _, k := range a.status.AchievementKinds {
		opts = append(opts, selectOption[int]{
			value: k.ID,
			label: fmt.Sprintf("%s (%d)", k.Name, k.Count),
		})
	}
	return opts
}

func (a *App) buildAchievementCategoryOptions() []selectOption[int] {
	opts := []selectOption[int]{{value: 0, label: a.t("achievements.all_cats")}}
	allCats := a.allAchievementCategories()
	if len(allCats) == 0 {
		return opts
	}

	var matched []gamedata.AchievementCategoryInfo
	for _, cat := range allCats {
		if a.achQuery.KindID == 0 || cat.KindID == a.achQuery.KindID {
			matched = append(matched, cat)
		}
	}
	opts[0].label = a.tf("achievements.all_cats_count", "count", fmt.Sprintf("%d", len(matched)))
	for _, cat := range matched {
		label := fmt.Sprintf("%s (%d)", cat.Name, cat.Count)
		// 未锁定大类时加上大类前缀，避免“整体”“战斗”等重名二级分类难以区分
		if a.achQuery.KindID == 0 && cat.KindName != "" {
			label = fmt.Sprintf("%s · %s (%d)", cat.KindName, cat.Name, cat.Count)
		}
		opts = append(opts, selectOption[int]{
			value: cat.ID,
			label: label,
		})
	}
	return opts
}

func (a *App) onAchievementKindChanged() {
	if a.achQuery.KindID == 0 {
		a.achQuery.CategoryID = 0
	} else if a.achQuery.CategoryID > 0 {
		belongs := false
		for _, cat := range a.allAchievementCategories() {
			if cat.ID == a.achQuery.CategoryID && cat.KindID == a.achQuery.KindID {
				belongs = true
				break
			}
		}
		if !belongs {
			a.achQuery.CategoryID = 0
		}
	}
	a.achQuery.Page = 1
	a.refreshAchievements()
}

func (a *App) onAchievementCategoryChanged() {
	if a.achQuery.CategoryID > 0 {
		for _, cat := range a.allAchievementCategories() {
			if cat.ID == a.achQuery.CategoryID && cat.KindID > 0 {
				a.achQuery.KindID = cat.KindID
				break
			}
		}
	}
	a.achQuery.Page = 1
	a.refreshAchievements()
}

func (a *App) renderAchievementRewardCell(c *ui.Context, ach gamedata.AchievementEntry) {
	t := themeOf(c)
	hasTitle := ach.TitleID > 0 && (ach.TitleMasculineCn != "" || ach.TitleFeminineCn != "")
	hasItem := ach.RewardItemID > 0 && ach.RewardItemNameCn != ""

	ui.Column(c).Width(achColRewardW).Shrink(0).Gap(4).Children(func() {
		if !hasTitle && !hasItem {
			ui.Text(c, emptyPlaceholder).FontSize(t.text.xs).TextColor(t.idle)
			return
		}
		if hasTitle {
			titleTxt := ach.TitleMasculineCn
			if titleTxt == "" {
				titleTxt = ach.TitleFeminineCn
			} else if ach.TitleFeminineCn != "" && ach.TitleFeminineCn != ach.TitleMasculineCn {
				titleTxt += " / " + ach.TitleFeminineCn
			}
			ui.Text(c, a.tf("achievements.title_format", "title", titleTxt)).FontSize(t.text.xs).FontWeight(500).TextColor(t.warningText).SingleLine()
			for _, sec := range a.secondaryDataLines(titleTxt, ach.TitleNameJa, ach.TitleNameEn) {
				ui.Text(c, sec.text).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			}
		}
		if hasItem {
			btn := kitLinkSurface(c, ui.ButtonBase(c.Key(fmt.Sprintf("ach-rew-%d", ach.ID))).Label(a.tf("common.view_item", "name", ach.RewardItemNameCn)).
				FillWidth().Padding(4, 7).Radius(t.radius.md))
			btn.Children(func() {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					a.drawGameIcon(c, ach.RewardItemIconID, false, 18, t.radius.xs)
					ui.Text(c, ach.RewardItemNameCn).FontSize(t.text.xs).FontWeight(500).TextColor(t.infoText).SingleLine().Grow(1).Shrink(1)
				})
			})
			if btn.Clicked() {
				a.inspectItemFromOtherTab(ach.RewardItemID)
			}
		}
	})
}

func (a *App) renderAchievementsView(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		// 1. 集成页头、页面内置搜索栏与筛选控制条（对齐统一页头规范）
		ui.Column(c).FillWidth().Padding(12, 16, 10, 16).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
				ui.Row(c).Gap(10).AlignItems(ui.Baseline).Children(func() {
					ui.Text(c, a.t("achievements.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					if a.status != nil {
						numText(c, a.tf("achievements.summary",
							"achs", formatInt(a.status.Stats.TotalAchievements),
							"titles", formatInt(a.status.Stats.TotalTitles),
							"cur", formatInt(a.achRes.Total),
						)).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
					}
				})

				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					if a.hasAchievementFilter() {
						if kitButton(c, "ach-reset", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
							a.resetAchievementFilters()
						}
					}

					kindOpts := a.buildAchievementKindOptions()
					if kitSelect(c, "ach-kind-select", &a.achQuery.KindID, kindOpts, 152, 204, true) {
						a.onAchievementKindChanged()
					}

					catOpts := a.buildAchievementCategoryOptions()
					if kitSelect(c, "ach-cat-select", &a.achQuery.CategoryID, catOpts, 176, 244, true) {
						a.onAchievementCategoryChanged()
					}
				})
			})

			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
				ui.Box(c).Grow(1).MinWidth(220).MaxWidth(380).Children(func() {
					a.renderPageSearchInput(c, "ach-page-search", &a.achQuery.Q, a.t("search.ach_placeholder"), a.t("search.ach_label"), func() {
						a.achQuery.Page = 1
						a.refreshAchievements()
					})
				})

				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					curIdx := 0
					for i, m := range achFilterModes {
						if m == a.achQuery.Filter {
							curIdx = i
							break
						}
					}
					if nextIdx, chg := kitSegmentedTabs(c, "ach-flt", curIdx, a.achFilterLabels()); chg {
						a.achQuery.Filter = achFilterModes[nextIdx]
						a.achQuery.Page = 1
						a.refreshAchievements()
					}
					if a.renderLatestFilterChip(c, "ach-flt-latest-new", a.latestAchievementCount(), a.achQuery.NewOnly) {
						a.achQuery.NewOnly = !a.achQuery.NewOnly
						a.achQuery.Page = 1
						a.refreshAchievements()
					}
				})
			})
		})

		// 2. 表头（紧凑列宽以兼容最小 1024px 窗口，避免挤占达成条件列）
		a.renderAchievementTableHeader(c)

		// 3. 成就列表行
		if len(a.achRes.Items) == 0 {
			kitEmpty(c, icoTrophy, a.t("achievements.empty_title"), a.t("achievements.empty_desc"), func() {
				if kitButton(c, "ach-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					a.resetAchievementFilters()
				}
			})
		} else {
			a.renderAchievementTableRows(c, "ach", a.achRes.Items, &a.achScroll, &a.scrollAchToID)
		}

		// 4. 分页底栏（成就页宽幅展示，采用图标 + 文字）
		a.renderWidePaginationBar(
			c,
			"ach-pg",
			a.achRes.Page,
			a.achRes.TotalPages,
			&a.achPageStr,
			func(next int) {
				a.achQuery.Page = next
				a.refreshAchievements()
				if !a.hasAchievementFilter() {
					a.persistLastVisitedAchPage(a.achRes.Page)
				}
			},
		)
	})
}

func (a *App) renderAchievementTableHeader(c *ui.Context) {
	t := themeOf(c)
	ui.Row(c).FillWidth().Padding(8, 16).Background(t.card).
		BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.t("achievements.col_id")).FontSize(t.text.xs).FontWeight(500).TextColor(t.muted).Width(achColIDW).Shrink(0).TextAlign(ui.End)
		ui.Text(c, a.t("achievements.col_name")).FontSize(t.text.xs).FontWeight(500).TextColor(t.muted).Width(achColNameW).Shrink(0)
		ui.Text(c, a.t("achievements.col_category")).FontSize(t.text.xs).FontWeight(500).TextColor(t.muted).Width(achColCatW).Shrink(0)
		ui.Text(c, a.t("achievements.col_points")).FontSize(t.text.xs).FontWeight(500).TextColor(t.muted).Width(achColPointsW).Shrink(0).TextAlign(ui.End)
		ui.Text(c, a.t("achievements.col_condition")).FontSize(t.text.xs).FontWeight(500).TextColor(t.muted).Grow(1).Shrink(1).MinWidth(achColCondMin)
		ui.Text(c, a.t("achievements.col_reward")).FontSize(t.text.xs).FontWeight(500).TextColor(t.muted).Width(achColRewardW).Shrink(0)
		ui.Box(c).Width(achColFavW).Shrink(0).Center().Children(func() {
			ui.Icon(c, icoStar).Size(iconSm, iconSm).TextColor(t.muted)
		})
	})
}

func (a *App) renderAchievementTableRows(
	c *ui.Context,
	keyPrefix string,
	items []gamedata.AchievementEntry,
	scroll *ui.ScrollState,
	scrollToID *int,
) {
	t := themeOf(c)
	ui.Scroll(c.Key(keyPrefix + "-table-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).Children(func() {
		// 每行独立启用文字框选，确保行内文字仍可自由复制且右键准确触发该行的上下文菜单
		ui.Column(c).FillWidth().Children(func() {
			for i, ach := range items {
				if i > 0 {
					kitSeparator(c, false).Margin(0, 16)
				}
				row := ui.Row(c.Key(fmt.Sprintf("%s-row-%d", keyPrefix, ach.ID))).FillWidth().Padding(10, 16).Gap(10).
					AlignItems(ui.Center).Selectable().Transition(colorTransition(motionFast))
				if row.Hovered() {
					row.Background(t.tint(0.85))
				}
				row.Children(func() {
					numTextf(c, "#%d", ach.ID).FontSize(t.text.micro).TextColor(t.muted).Width(achColIDW).Shrink(0).TextAlign(ui.End).SingleLine()

					ui.Row(c).Width(achColNameW).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
						a.drawGameIcon(c, ach.IconID, false, 28, t.radius.md)
						ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
							ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
								ui.Text(c, ach.NameCn).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground).SingleLine().Shrink(1)
								if a.isNewAchievement(ach.ID) {
									a.drawLatestBadge(c)
								}
							})
							for _, sec := range a.secondaryDataLines(ach.NameCn, ach.NameJa, ach.NameEn) {
								ui.Text(c, sec.text).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
							}
						})
					})

					// 分类：清爽双行纯文本，不再每行贴灰色药丸
					ui.Column(c).Width(achColCatW).Shrink(0).Gap(1).Children(func() {
						ui.Text(c, ach.KindName).FontSize(t.text.xs).TextColor(t.subdued).SingleLine()
						ui.Text(c, ach.CategoryName).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
					})

					numTextf(c, "%d", ach.Points).FontSize(t.text.xs).FontWeight(600).TextColor(t.foreground).Width(achColPointsW).Shrink(0).TextAlign(ui.End).SingleLine()

					desc := ach.DescriptionCn
					if desc == "" {
						desc = emptyPlaceholder
					}
					ui.Text(c, desc).FontSize(t.text.xs).TextColor(t.subdued).Grow(1).Shrink(1).MinWidth(achColCondMin)

					a.renderAchievementRewardCell(c, ach)

					ui.Box(c).Width(achColFavW).Shrink(0).Center().Children(func() {
						fav := a.isFavorite(config.RecordKindAchievement, ach.ID)
						tip := a.tf("favorites.add_tip", "name", ach.NameCn)
						if fav {
							tip = a.tf("favorites.remove_tip", "name", ach.NameCn)
						}
						if kitFavoriteStarIconButton(c, fmt.Sprintf("%s-fav-%d", keyPrefix, ach.ID), tip, fav) {
							a.toggleFavorite(config.RecordKindAchievement, ach.ID)
						}
					})
				})
				a.attachAchievementContextMenu(c, row, ach, true)
				if scrollToID != nil && ach.ID == *scrollToID {
					row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
					*scrollToID = 0
				}
			}
		})
	})
}
