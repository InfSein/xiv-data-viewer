package uiapp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

const (
	actionJobsDefaultWidth   float32 = 148
	actionJobsMinWidth       float32 = 132
	actionJobsMaxWidth       float32 = 220
	actionDetailDefaultWidth float32 = 316
	actionDetailMinWidth     float32 = 260
	actionDetailMaxWidth     float32 = 440
	actionGridMinWidth       float32 = 316
	actionSplitterGap        float32 = 8
)

func (a *App) actionRoleGroupLabel(group string) string {
	switch group {
	case gamedata.JobRoleTank:
		return a.t("actions.role_tank")
	case gamedata.JobRoleHealer:
		return a.t("actions.role_healer")
	case gamedata.JobRoleMelee:
		return a.t("actions.role_melee")
	case gamedata.JobRoleRanged:
		return a.t("actions.role_ranged")
	case gamedata.JobRoleCaster:
		return a.t("actions.role_caster")
	case gamedata.JobRoleLimited:
		return a.t("actions.role_limited")
	case gamedata.JobRoleCrafter:
		return a.t("actions.role_crafter")
	case gamedata.JobRoleGatherer:
		return a.t("actions.role_gatherer")
	default:
		return a.t("common.other")
	}
}

func (a *App) formatActionDuration(d100ms int, isCast bool) string {
	if d100ms <= 0 {
		if isCast {
			return a.t("actions.cast_instant")
		}
		return emptyPlaceholder
	}
	var num string
	if d100ms%10 == 0 {
		num = strconv.Itoa(d100ms / 10)
	} else {
		num = strconv.FormatFloat(float64(d100ms)/10.0, 'f', 1, 64)
	}
	return a.tf("actions.seconds_val", "sec", num)
}

func (a *App) formatActionRange(act *gamedata.JobActionEntry) string {
	if act == nil || act.Source == "craft" {
		return emptyPlaceholder
	}
	if act.EffectiveRange <= 0 {
		return a.t("actions.range_self")
	}
	return a.tf("actions.meters_val", "m", strconv.Itoa(act.EffectiveRange))
}

func (a *App) formatActionRadius(act *gamedata.JobActionEntry) string {
	if act == nil || act.Source == "craft" {
		return emptyPlaceholder
	}
	if act.EffectRange <= 0 {
		return a.t("actions.radius_single")
	}
	m := strconv.Itoa(act.EffectRange)
	switch act.CastType {
	case 2, 5:
		return a.tf("actions.radius_circle", "m", m)
	case 3:
		return a.tf("actions.radius_cone", "m", m)
	case 4, 8, 15:
		if act.XAxisModifier > 0 {
			return a.tf("actions.radius_line_val", "len", m, "wid", strconv.Itoa(act.XAxisModifier))
		}
		return a.tf("actions.radius_line_len", "len", m)
	case 7:
		return a.tf("actions.radius_ground", "m", m)
	case 10:
		return a.tf("actions.radius_donut", "m", m)
	case 11:
		return a.tf("actions.radius_cross", "m", m)
	default:
		return a.tf("actions.meters_val", "m", m)
	}
}

func (a *App) formatActionRowSubtitle(act gamedata.JobActionEntry) string {
	var parts []string
	if act.IsPvP {
		parts = append(parts, "PvP")
	}
	if act.ClassJobName != "" {
		parts = append(parts, act.ClassJobName)
	} else if act.IsRoleAction {
		parts = append(parts, a.t("actions.group_role"))
	} else if act.IsPvP {
		parts = append(parts, a.t("actions.pvp_group_common"))
	}
	if act.CategoryName != "" {
		parts = append(parts, act.CategoryName)
	}
	if len(parts) == 0 {
		return a.t("actions.title")
	}
	return strings.Join(parts, " · ")
}

func (a *App) formatActionRowMeta(act gamedata.JobActionEntry) string {
	var parts []string
	if act.Level > 0 {
		parts = append(parts, a.tf("actions.level_badge", "lv", strconv.Itoa(act.Level)))
	}
	if act.RecastTime100ms > 0 {
		parts = append(parts, a.formatActionDuration(act.RecastTime100ms, false))
	}
	return strings.Join(parts, " · ")
}

func (a *App) renderActionListRow(c *ui.Context, key string, act gamedata.JobActionEntry, isSel, favorited bool) bool {
	t := themeOf(c)
	row := ui.ButtonBase(c.Key(key)).Label(act.NameCn).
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
		if act.IconID > 0 {
			a.drawGameIcon(c, act.IconID, false, 32, t.radius.md)
		} else {
			ui.Box(c).Size(32, 32).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoAction).Size(15, 15).TextColor(t.muted)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
				fw := 500
				if isSel {
					fw = 600
				}
				ui.Text(c, act.NameCn).FontSize(t.text.sm).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if a.isNewAction(act.ID) {
						a.drawLatestBadge(c)
					}
					if favorited {
						ui.Icon(c, icoStarFill).Size(11, 11).TextColor(t.attention)
					}
					numTextf(c, "#%d", act.ID).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				})
			})
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, a.formatActionRowSubtitle(act)).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Grow(1).Shrink(1)
				if meta := a.formatActionRowMeta(act); meta != "" {
					numText(c, meta).FontSize(t.text.micro).TextColor(t.muted).SingleLine().Shrink(0)
				}
			})
		})
	})
	a.attachActionContextMenu(c, row, act)
	return row.Clicked()
}

func (a *App) hasActionFilter() bool {
	return strings.TrimSpace(a.actionSearchQ) != "" || a.actionNewOnly || a.actionCrossJob
}

func (a *App) resetActionFilters() {
	a.actionSearchQ = ""
	a.actionNewOnly = false
	a.actionCrossJob = false
	a.actionGridScroll.Y = 0
}

// computeActionLayoutWidths 根据容器真实宽度计算三栏安全宽度与网格列数，
// 确保 1366×768 默认一行 4 列且无空白，1024×640 最小窗口下三栏零溢出截断。
func computeActionLayoutWidths(totalW, prefJobsW, prefDetailW float32) (effJobsW, effDetailW, gridW float32, cols int) {
	if prefJobsW < actionJobsMinWidth {
		prefJobsW = actionJobsDefaultWidth
	}
	if prefDetailW < actionDetailMinWidth {
		prefDetailW = actionDetailDefaultWidth
	}
	effJobsW = min(max(prefJobsW, actionJobsMinWidth), actionJobsMaxWidth)
	effDetailW = min(max(prefDetailW, actionDetailMinWidth), actionDetailMaxWidth)

	const gaps = actionSplitterGap * 2
	if totalW > 0 {
		// 优先为中间网格保留至少 actionGridMinWidth；不足时依次优雅收窄右侧详情与左侧职业栏
		maxSideBudget := totalW - gaps - actionGridMinWidth
		if maxSideBudget < actionJobsMinWidth+actionDetailMinWidth {
			effJobsW = actionJobsMinWidth
			effDetailW = max(236, totalW-gaps-effJobsW-260)
		} else if effJobsW+effDetailW > maxSideBudget {
			overflow := (effJobsW + effDetailW) - maxSideBudget
			shrinkDetail := min(overflow, effDetailW-actionDetailMinWidth)
			effDetailW -= shrinkDetail
			overflow -= shrinkDetail
			if overflow > 0 {
				effJobsW = max(actionJobsMinWidth, effJobsW-overflow)
			}
		}
		gridW = max(200, totalW-gaps-effJobsW-effDetailW)
	} else {
		// 首帧尚未完成布局测量时按默认 1366 窗口净宽估算
		gridW = 634
	}

	switch {
	case gridW >= 540:
		cols = 4
	case gridW >= 390:
		cols = 3
	case gridW >= 250:
		cols = 2
	default:
		cols = 1
	}
	return effJobsW, effDetailW, gridW, cols
}

// renderRightSplitterGrip 绘制用于调节右侧固定栏宽度的反向竖向分隔握柄（向左拖拽加宽，向右拖拽收窄）。
func renderRightSplitterGrip(c *ui.Context, key any, size *float32, minW, maxW, width float32, label string) {
	t := themeOf(c)
	grip := ui.Box(c.Key(key)).Width(width).Shrink(0).Center().
		Role(ui.RoleSplitter).Label(label).Cursor(ui.CursorResizeEW)
	dx, _, held := grip.Dragged()
	if dx != 0 {
		*size = min(max(*size-dx, minW), maxW)
	}
	if held || grip.Hovered() {
		grip.Children(func() {
			ui.Box(c).Width(gripWidth).Height(gripHeight).Radius(t.radius.full).Background(t.foreground.Alpha(0.24))
		})
	}
}

// renderActionsView 渲染「数据 → 技能」三栏工作台：左侧职能分组职业栏 + 中央响应式四列网格 + 右侧可调宽技能详情面板。
func (a *App) renderActionsView(c *ui.Context) {
	if a.actionJobsW < actionJobsMinWidth {
		a.actionJobsW = actionJobsDefaultWidth
	}
	if a.actionDetailW < actionDetailMinWidth {
		a.actionDetailW = actionDetailDefaultWidth
	}

	root := ui.Row(c.Key("action-view-root")).Grow(1).Shrink(1).FillHeight().AlignItems(ui.Stretch)
	effJobsW, effDetailW, _, cols := computeActionLayoutWidths(root.Bounds().W, a.actionJobsW, a.actionDetailW)

	root.Children(func() {
		ui.Column(c).Width(effJobsW).Shrink(0).FillHeight().ClipX().Children(func() {
			a.renderActionJobsPane(c)
		})
		renderSplitterGrip(c, "action-jobs-grip", &a.actionJobsW, actionJobsMinWidth, actionJobsMaxWidth, actionSplitterGap, a.t("shell.resize_action_jobs"))
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().ClipX().Children(func() {
			a.renderActionGridPane(c, cols)
		})
		renderRightSplitterGrip(c, "action-detail-grip", &a.actionDetailW, actionDetailMinWidth, actionDetailMaxWidth, actionSplitterGap, a.t("shell.resize_action_detail"))
		ui.Column(c).Width(effDetailW).Shrink(0).FillHeight().ClipX().Children(func() {
			a.renderActionDetailPane(c)
		})
	})
}

func (a *App) renderActionJobsPane(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		ui.Row(c).FillWidth().Padding(10, 10).Justify(ui.SpaceBetween).AlignItems(ui.Center).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Text(c, a.t("actions.jobs_header")).FontSize(t.text.sm).FontWeight(600).TextColor(t.foreground).SingleLine()
			numText(c, formatInt(len(a.actionJobs))).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
		})

		if len(a.actionJobs) == 0 {
			kitEmpty(c, icoAction, a.t("actions.empty_title"), a.t("actions.empty_desc"), nil)
			return
		}

		ui.Scroll(c.Key("action-jobs-scroll")).TrackScroll(&a.actionJobsScroll).Grow(1).Shrink(1).Children(func() {
			ui.Column(c).FillWidth().Padding(6, 5, 12, 5).Gap(1).Children(func() {
				lastGroup := ""
				for _, job := range a.actionJobs {
					if job.RoleGroup != lastGroup {
						topPad := float32(8)
						if lastGroup == "" {
							topPad = 2
						}
						ui.Text(c, a.actionRoleGroupLabel(job.RoleGroup)).
							FontSize(t.text.micro).FontWeight(600).TextColor(t.muted).
							Padding(topPad, 7, 3, 7).SingleLine()
						lastGroup = job.RoleGroup
					}
					isSel := !a.actionCrossJob && job.ID == a.selectedActionJobID
					row := ui.ButtonBase(c.Key(fmt.Sprintf("act-job-%d", job.ID))).
						Label(job.NameCn).Selected(isSel).
						FillWidth().Height(28).Padding(0, 7).Gap(7).Radius(t.radius.md).
						AlignItems(ui.Center).Justify(ui.Start).
						Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))
					switch {
					case isSel && row.Hovered():
						row.Background(t.tint(2.25))
					case isSel:
						row.Background(t.tint(1.75))
					case row.Hovered():
						row.Background(t.tint(1))
					}
					row.Children(func() {
						a.drawGameIcon(c, job.IconID, false, 18, t.radius.sm)
						fw := 400
						fg := t.subdued
						if isSel {
							fw = 600
							fg = t.foreground
						} else if row.Hovered() {
							fg = t.foreground
						}
						ui.Text(c, job.NameCn).FontSize(t.text.xs).FontWeight(fw).TextColor(fg).SingleLine().Grow(1).Shrink(1)
					})
					if a.scrollActionJobToID == job.ID {
						row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
						a.scrollActionJobToID = 0
					}
					if row.Clicked() {
						a.actionCrossJob = false
						a.selectActionJob(job.ID, true)
					}
				}
			})
		})
	})
}

func (a *App) renderActionGridPane(c *ui.Context, cols int) {
	t := themeOf(c)
	roster := a.selectedActionRoster()

	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		// 紧凑双层顶栏：第 1 行职业头卡 + PvE/PvP 切换，第 2 行子标签 + 搜索与跨职业筛选
		ui.Column(c).FillWidth().Padding(10, 12, 10, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			// 第一行：当前职业头卡 + PvE/PvP 切换器
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(140).Children(func() {
					if a.actionCrossJob || roster == nil {
						ui.Icon(c, icoAction).Size(18, 18).TextColor(t.primary).Shrink(0)
						ui.Text(c, a.t("actions.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					} else {
						a.drawGameIcon(c, roster.Job.IconID, false, 24, t.radius.md)
						ui.Column(c).Gap(1).Grow(1).Shrink(1).MinWidth(0).Children(func() {
							ui.Row(c).Gap(6).AlignItems(ui.Baseline).Children(func() {
								ui.Text(c, roster.Job.NameCn).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
								ui.Text(c, roster.Job.Abbreviation).FontSize(t.text.micro).FontWeight(500).TextColor(t.muted).SingleLine()
							})
							if sec := a.secondaryDataLines(roster.Job.NameCn, roster.Job.NameJa, roster.Job.NameEn); len(sec) > 0 {
								var parts []string
								for _, s := range sec {
									parts = append(parts, s.text)
								}
								ui.Text(c, strings.Join(parts, " / ")).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
							}
						})
					}
				})

				if !a.actionCrossJob && roster != nil {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
						modeIdx := 0
						if a.actionMode == "pvp" {
							modeIdx = 1
						}
						if roster.Job.HasPvP {
							if next, chg := kitSegmentedTabs(c, "action-mode-seg", modeIdx, []string{
								a.t("actions.mode_pve"),
								a.t("actions.mode_pvp"),
							}); chg {
								if next == 1 {
									a.actionMode = "pvp"
								} else {
									a.actionMode = "pve"
								}
								a.actionGridScroll.Y = 0
								a.ensureActionSelectionForCurrentView(true)
							}
						} else {
							drawPill(c, a.t("actions.mode_pve"), pillOutline)
						}

						if kitButton(c, "action-export-btn", a.t("actions_export.btn"), btnOpts{
							variant: btnOutline,
							size:    btnSizeSm,
							icon:    icoDownload,
						}) {
							a.openActionExportModal()
						}
					})
				}
			})

			// 第二行：左侧 PvE 子标签 + 右侧搜索框与跨职业/最新筛选（窄屏自动优雅换行）
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				if !a.actionCrossJob && roster != nil && a.actionMode != "pvp" {
					a.renderPvESubTabBar(c, roster)
				}

				ph := a.t("search.action_placeholder")
				if a.actionCrossJob {
					ph = a.t("search.action_all_placeholder")
				}
				ui.Box(c).Grow(1).MinWidth(150).Children(func() {
					a.renderPageSearchInput(c, "action-page-search", &a.actionSearchQ, ph, a.t("search.action_label"), func() {
						a.actionGridScroll.Y = 0
					})
				})
				if kitToggleChip(c, "action-cross-job-chip", a.t("actions.cross_job_toggle"), "", a.actionCrossJob, nil) {
					a.actionCrossJob = !a.actionCrossJob
					a.actionGridScroll.Y = 0
				}
				if a.renderLatestFilterChip(c, "action-scope-latest-new", a.latestActionCount(), a.actionNewOnly) {
					a.actionNewOnly = !a.actionNewOnly
					a.actionGridScroll.Y = 0
				}
				if a.hasActionFilter() {
					if kitButton(c, "action-reset-btn", a.t("common.reset"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
						a.resetActionFilters()
					}
				}
			})
		})

		// 主内容区
		ui.Scroll(c.Key("action-grid-scroll")).TrackScroll(&a.actionGridScroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(12, 12, 24, 12).Gap(14).Children(func() {
				if a.actionCrossJob {
					a.renderCrossJobActionResults(c, cols)
					return
				}
				if roster == nil {
					kitEmpty(c, icoAction, a.t("actions.empty_title"), a.t("actions.empty_desc"), nil)
					return
				}
				if a.actionMode == "pvp" {
					a.renderPvPActionSections(c, roster, cols)
				} else {
					a.renderPvEActionSections(c, roster, cols)
				}
			})
		})
	})
}

func (a *App) renderPvESubTabBar(c *ui.Context, roster *gamedata.JobSkillRoster) {
	jobTotal := len(roster.PvEBaseActions) + len(roster.PvEJobActions)
	type subDef struct {
		key   string
		label string
		count int
	}
	tabs := []subDef{
		{key: "job", label: a.t("actions.subtab_job"), count: jobTotal},
	}
	if len(roster.PvERoleActions) > 0 {
		tabs = append(tabs, subDef{key: "role", label: a.t("actions.subtab_role"), count: len(roster.PvERoleActions)})
	}
	if len(roster.PvETraits) > 0 {
		tabs = append(tabs, subDef{key: "trait", label: a.t("actions.subtab_trait"), count: len(roster.PvETraits)})
	}

	// 若当前子标签在切换职业后不存在（如生产职业无职能技能），自动回退至 "job"
	valid := false
	for _, tb := range tabs {
		if tb.key == a.actionPvESubTab {
			valid = true
			break
		}
	}
	if !valid {
		a.actionPvESubTab = "job"
	}

	ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, tb := range tabs {
			active := a.actionPvESubTab == tb.key
			if kitToggleChip(c, "action-subtab-"+tb.key, tb.label, formatInt(tb.count), active, nil) {
				if a.actionPvESubTab != tb.key {
					a.actionPvESubTab = tb.key
					a.actionGridScroll.Y = 0
					if tb.key == "trait" && len(roster.PvETraits) > 0 {
						a.selectActionTrait(roster.PvETraits[0])
					} else {
						a.ensureActionSelectionForCurrentView(false)
					}
				}
			}
		}
	})
}

func (a *App) filterActionIDsInCurrentView(ids []int, qLower string, numericID int) []gamedata.JobActionEntry {
	if a.service == nil || len(ids) == 0 {
		return nil
	}
	out := make([]gamedata.JobActionEntry, 0, len(ids))
	for _, id := range ids {
		act := a.service.GetActionDetail(id, a.selectedActionJobID)
		if act == nil {
			continue
		}
		if a.actionNewOnly && !a.isNewAction(act.ID) {
			continue
		}
		if qLower != "" {
			if numericID > 0 && act.ID == numericID {
				out = append(out, *act)
				continue
			}
			if !matchActionKeyword(*act, qLower) {
				continue
			}
		}
		out = append(out, *act)
	}
	return out
}

func matchActionKeyword(act gamedata.JobActionEntry, qLower string) bool {
	for _, s := range []string{act.NameCn, act.NameZh, act.NameEn, act.NameJa, act.Description, act.CategoryName} {
		if s != "" && strings.Contains(strings.ToLower(s), qLower) {
			return true
		}
	}
	return false
}

func matchTraitKeyword(tr gamedata.JobTraitEntry, qLower string, numericID int) bool {
	if numericID > 0 && tr.ID == numericID {
		return true
	}
	for _, s := range []string{tr.NameCn, tr.NameZh, tr.NameEn, tr.NameJa, tr.Description} {
		if s != "" && strings.Contains(strings.ToLower(s), qLower) {
			return true
		}
	}
	return false
}

func (a *App) renderPvEActionSections(c *ui.Context, roster *gamedata.JobSkillRoster, cols int) {
	qRaw := strings.TrimSpace(a.actionSearchQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)

	switch a.actionPvESubTab {
	case "role":
		items := a.filterActionIDsInCurrentView(roster.PvERoleActions, qLower, numID)
		if len(items) == 0 {
			a.renderActionEmptyState(c)
			return
		}
		a.renderActionCardSection(c, "pve-role", a.t("actions.group_role"), items, cols, false)

	case "trait":
		var matched []gamedata.JobTraitEntry
		for _, tr := range roster.PvETraits {
			if qLower != "" && !matchTraitKeyword(tr, qLower, numID) {
				continue
			}
			matched = append(matched, tr)
		}
		if len(matched) == 0 {
			a.renderActionEmptyState(c)
			return
		}
		a.renderTraitCardSection(c, matched, cols)

	default:
		baseItems := a.filterActionIDsInCurrentView(roster.PvEBaseActions, qLower, numID)
		jobItems := a.filterActionIDsInCurrentView(roster.PvEJobActions, qLower, numID)
		if len(baseItems) == 0 && len(jobItems) == 0 {
			a.renderActionEmptyState(c)
			return
		}
		if len(baseItems) > 0 {
			title := a.tf("actions.group_base_class", "job", roster.Job.ParentNameCn)
			if roster.Job.ParentNameCn == "" {
				title = a.t("actions.group_class_skills")
			}
			a.renderActionCardSection(c, "pve-base", title, baseItems, cols, false)
		}
		if len(jobItems) > 0 {
			title := a.t("actions.group_job_skills")
			if roster.Job.ParentID == 0 && (roster.Job.RoleGroup == gamedata.JobRoleCrafter || roster.Job.RoleGroup == gamedata.JobRoleGatherer) {
				title = a.t("actions.group_class_skills")
			}
			a.renderActionCardSection(c, "pve-job", title, jobItems, cols, false)
		}
	}
}

func (a *App) renderPvPActionSections(c *ui.Context, roster *gamedata.JobSkillRoster, cols int) {
	if !roster.Job.HasPvP {
		kitEmpty(c, icoAction, a.t("actions.pvp_unavailable_title"), a.t("actions.pvp_unavailable_desc"), func() {
			if kitButton(c, "action-back-pve", a.t("actions.mode_pve"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
				a.actionMode = "pve"
				a.ensureActionSelectionForCurrentView(false)
			}
		})
		return
	}

	if roster.Job.PvPHastePercent > 0 {
		kitAlert(c, toneInfo, a.tf("actions.pvp_haste_notice",
			"job", roster.Job.NameCn,
			"pct", strconv.Itoa(roster.Job.PvPHastePercent),
		))
	}

	qRaw := strings.TrimSpace(a.actionSearchQ)
	qLower := strings.ToLower(qRaw)
	numID := parseSearchNumericID(qRaw)

	genItems := a.filterActionIDsInCurrentView(roster.PvPGeneralActions, qLower, numID)
	lbItems := a.filterActionIDsInCurrentView(roster.PvPLimitBreakActions, qLower, numID)
	comItems := a.filterActionIDsInCurrentView(roster.PvPCommonActions, qLower, numID)
	roleItems := a.filterActionIDsInCurrentView(roster.PvPRoleActions, qLower, numID)

	if len(genItems) == 0 && len(lbItems) == 0 && len(comItems) == 0 && len(roleItems) == 0 {
		a.renderActionEmptyState(c)
		return
	}
	if len(genItems) > 0 {
		a.renderActionCardSection(c, "pvp-gen", a.t("actions.pvp_group_general"), genItems, cols, false)
	}
	if len(lbItems) > 0 {
		a.renderActionCardSection(c, "pvp-lb", a.t("actions.pvp_group_limitbreak"), lbItems, cols, false)
	}
	if len(comItems) > 0 {
		a.renderActionCardSection(c, "pvp-com", a.t("actions.pvp_group_common"), comItems, cols, false)
	}
	if len(roleItems) > 0 {
		a.renderActionCardSection(c, "pvp-role", a.t("actions.pvp_group_role"), roleItems, cols, false)
	}
}

func (a *App) renderCrossJobActionResults(c *ui.Context, cols int) {
	if a.service == nil {
		return
	}
	res := a.service.SearchActions(gamedata.ActionSearchQuery{
		Q:       a.actionSearchQ,
		Mode:    "all",
		NewOnly: a.actionNewOnly,
	})
	if res.Total == 0 {
		a.renderActionEmptyState(c)
		return
	}
	items := res.Items
	const maxDisplay = 200
	capped := len(items) > maxDisplay
	if capped {
		items = items[:maxDisplay]
	}
	title := a.tf("actions.cross_job_results", "count", formatInt(res.Total))
	a.renderActionCardSection(c, "cross-all", title, items, cols, true)
	if capped {
		kitAlert(c, toneInfo, a.tf("actions.cross_job_capped",
			"shown", formatInt(maxDisplay),
			"total", formatInt(res.Total),
		))
	}
}

func (a *App) renderActionEmptyState(c *ui.Context) {
	kitEmpty(c, icoAction, a.t("actions.empty_title"), a.t("actions.empty_desc"), func() {
		if a.hasActionFilter() {
			if kitButton(c, "action-empty-reset", a.t("common.reset_filters"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
				a.resetActionFilters()
			}
		}
	})
}

// renderActionCardSection 使用按行等宽铺满的网格渲染技能卡片（默认一行 4 个、尾行透明补位，零右侧留白）。
func (a *App) renderActionCardSection(c *ui.Context, secKey, title string, items []gamedata.JobActionEntry, cols int, showJobMeta bool) {
	if cols < 1 {
		cols = 1
	}
	t := themeOf(c)
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
			ui.Text(c, title).FontSize(t.text.sm).FontWeight(600).TextColor(t.foreground).SingleLine()
			numText(c, a.tf("common.items_count", "count", formatInt(len(items)))).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
		})

		ui.Column(c).FillWidth().Gap(6).Children(func() {
			for rowStart := 0; rowStart < len(items); rowStart += cols {
				rowEnd := min(rowStart+cols, len(items))
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Stretch).Children(func() {
					// 每个格位统一使用无内边距、无边框的外层容器占位，避免卡片自身的 Padding/Border
					// 抬高 flex-basis，从而确保未满行（1/2/3 张卡片）与满行卡片宽度完全一致。
					for i := rowStart; i < rowEnd; i++ {
						act := items[i]
						isSel := a.selectedActionTrait == nil && a.selectedActionID == act.ID
						ui.Column(c).Grow(1).Shrink(1).Basis(0).MinWidth(0).Children(func() {
							a.renderActionCard(c, fmt.Sprintf("act-card-%s-%d", secKey, act.ID), act, isSel, showJobMeta)
						})
					}
					for pad := rowEnd - rowStart; pad < cols; pad++ {
						ui.Column(c).Grow(1).Shrink(1).Basis(0).MinWidth(0)
					}
				})
			}
		})
	})
}

func (a *App) renderActionCard(c *ui.Context, key string, act gamedata.JobActionEntry, isSel bool, showJobMeta bool) {
	t := themeOf(c)
	card := ui.ButtonBase(c.Key(key)).Label(act.NameCn).Selected(isSel).
		FillWidth().Grow(1).MinWidth(0).
		Padding(6, 8).Gap(7).Radius(t.radius.md).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Border(hairline, t.border).Transition(colorTransition(motionFast))
	switch {
	case isSel:
		card.Background(t.tint(1.85)).Border(hairline, t.primary)
	case card.Hovered():
		card.Background(t.tint(1.1))
	default:
		card.Background(t.card)
	}

	card.Children(func() {
		if act.IconID > 0 {
			a.drawGameIcon(c, act.IconID, false, 30, t.radius.md)
		} else {
			ui.Box(c).Size(30, 30).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoAction).Size(14, 14).TextColor(t.muted)
			})
		}

		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			fw := 500
			if isSel {
				fw = 600
			}
			ui.Row(c).FillWidth().Gap(3).AlignItems(ui.Center).Children(func() {
				ui.Text(c, act.NameCn).FontSize(t.text.xs).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
				if a.isNewAction(act.ID) {
					a.drawLatestBadge(c)
				}
			})

			var metaParts []string
			if showJobMeta {
				if act.IsPvP {
					metaParts = append(metaParts, "PvP")
				}
				if act.ClassJobName != "" {
					metaParts = append(metaParts, act.ClassJobName)
				} else if act.IsRoleAction {
					metaParts = append(metaParts, a.t("actions.badge_role"))
				}
			} else {
				if act.AozNumber > 0 {
					metaParts = append(metaParts, fmt.Sprintf("#%03d", act.AozNumber))
				} else if act.Level > 0 {
					metaParts = append(metaParts, a.tf("actions.level_short", "lv", strconv.Itoa(act.Level)))
				}
				if act.IsDerived {
					metaParts = append(metaParts, a.t("actions.badge_derived"))
				} else if act.RecastTime100ms > 0 && act.RecastTime100ms != 25 {
					metaParts = append(metaParts, a.formatActionDuration(act.RecastTime100ms, false))
				} else if act.CategoryName != "" && act.Level == 0 {
					metaParts = append(metaParts, act.CategoryName)
				}
			}
			if len(metaParts) > 0 {
				numText(c, strings.Join(metaParts, " · ")).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			}
		})
	})

	a.attachActionContextMenu(c, card, act)
	if a.scrollActionCardToID == act.ID {
		card.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter})
		a.scrollActionCardToID = 0
	}
	if card.Clicked() {
		a.selectAction(act.ID, true)
	}
}

// renderTraitCardSection 与技能列表保持完全一致的四列等宽网格卡片排布。
func (a *App) renderTraitCardSection(c *ui.Context, traits []gamedata.JobTraitEntry, cols int) {
	if cols < 1 {
		cols = 1
	}
	t := themeOf(c)
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
			ui.Text(c, a.t("actions.group_traits")).FontSize(t.text.sm).FontWeight(600).TextColor(t.foreground).SingleLine()
			numText(c, a.tf("common.items_count", "count", formatInt(len(traits)))).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
		})

		ui.Column(c).FillWidth().Gap(6).Children(func() {
			for rowStart := 0; rowStart < len(traits); rowStart += cols {
				rowEnd := min(rowStart+cols, len(traits))
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Stretch).Children(func() {
					// 与技能网格一致：使用统一无边距外层格位保证满行与未满行卡片宽度严格相等
					for i := rowStart; i < rowEnd; i++ {
						tr := traits[i]
						isSel := a.selectedActionTrait != nil && a.selectedActionTrait.ID == tr.ID
						ui.Column(c).Grow(1).Shrink(1).Basis(0).MinWidth(0).Children(func() {
							a.renderTraitCard(c, fmt.Sprintf("act-trait-%d", tr.ID), tr, isSel)
						})
					}
					for pad := rowEnd - rowStart; pad < cols; pad++ {
						ui.Column(c).Grow(1).Shrink(1).Basis(0).MinWidth(0)
					}
				})
			}
		})
	})
}

func (a *App) renderTraitCard(c *ui.Context, key string, tr gamedata.JobTraitEntry, isSel bool) {
	t := themeOf(c)
	card := ui.ButtonBase(c.Key(key)).Label(tr.NameCn).Selected(isSel).
		FillWidth().Grow(1).MinWidth(0).
		Padding(6, 8).Gap(7).Radius(t.radius.md).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Border(hairline, t.border).Transition(colorTransition(motionFast))
	switch {
	case isSel:
		card.Background(t.tint(1.85)).Border(hairline, t.primary)
	case card.Hovered():
		card.Background(t.tint(1.1))
	default:
		card.Background(t.card)
	}

	card.Children(func() {
		if tr.IconID > 0 {
			a.drawGameIcon(c, tr.IconID, false, 30, t.radius.md)
		} else {
			ui.Box(c).Size(30, 30).Radius(t.radius.md).Background(t.tint(1)).Border(hairline, t.border).Center().Shrink(0).Children(func() {
				ui.Icon(c, icoAction).Size(14, 14).TextColor(t.muted)
			})
		}

		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			fw := 500
			if isSel {
				fw = 600
			}
			ui.Text(c, tr.NameCn).FontSize(t.text.xs).FontWeight(fw).TextColor(t.foreground).SingleLine()
			if tr.Level > 0 {
				numText(c, a.tf("actions.level_short", "lv", strconv.Itoa(tr.Level))).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			}
		})
	})

	a.attachTraitContextMenu(c, card, tr)
	if card.Clicked() {
		a.selectActionTrait(tr)
	}
}

type actionDetailPaneOpts struct {
	keyPrefix      string
	showOpenInMain bool
	contextJobID   int
	action         *gamedata.JobActionEntry
	trait          *gamedata.JobTraitEntry
	scroll         *ui.ScrollState
	onJumpQuest    func(int)
	onJumpAction   func(int)
	onSwitchJob    func(int)
}

func (a *App) renderActionDetailPane(c *ui.Context) {
	a.renderActionDetailWithOpts(c, actionDetailPaneOpts{
		keyPrefix:    "wb-action",
		contextJobID: a.selectedActionJobID,
		action:       a.selectedAction,
		trait:        a.selectedActionTrait,
		scroll:       &a.actionDetailScroll,
		onJumpQuest:  a.inspectQuestFromOtherTab,
		onJumpAction: func(id int) { a.inspectActionFromOtherTab(id) },
		onSwitchJob: func(jobID int) {
			a.actionCrossJob = false
			a.selectActionJob(jobID, true)
		},
	})
}

func (a *App) renderActionDetailWithOpts(c *ui.Context, opts actionDetailPaneOpts) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		scroll := opts.scroll
		if scroll == nil {
			scroll = &a.actionDetailScroll
		}
		if opts.trait != nil {
			a.renderTraitDetailContent(c, opts.keyPrefix, opts.trait, scroll, opts.onJumpQuest)
			return
		}
		act := opts.action
		if act == nil {
			kitEmpty(c, icoAction, a.t("actions.detail_empty_title"), a.t("actions.detail_empty_desc"), nil)
			return
		}

		displayAct := *act
		if a.service != nil && opts.contextJobID > 0 {
			if fresh := a.service.GetActionDetail(act.ID, opts.contextJobID); fresh != nil {
				displayAct = *fresh
			}
		}

		onJumpQuest := opts.onJumpQuest
		if onJumpQuest == nil {
			onJumpQuest = a.inspectQuestFromOtherTab
		}
		onJumpAction := opts.onJumpAction
		if onJumpAction == nil {
			onJumpAction = a.inspectActionFromOtherTab
		}

		// 顶部固定条
		ui.Row(c).FillWidth().Height(42).Padding(0, 12).Gap(8).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				numText(c, a.tf("actions.id_header", "id", strconv.Itoa(displayAct.ID))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
				if opts.showOpenInMain {
					if kitIconButton(c, opts.keyPrefix+"-open-main", icoExternalLink, a.t("recent.open_in_actions"), btnOpts{variant: btnGhost, size: btnSizeXs}) {
						a.inspectActionFromOtherTab(displayAct.ID)
					}
				} else if a.actionCrossJob && displayAct.PrimaryJobID > 0 && opts.onSwitchJob != nil {
					if roster := a.service.GetJobSkillRoster(displayAct.PrimaryJobID); roster != nil {
						if kitButton(c, opts.keyPrefix+"-switch-job", a.tf("actions.switch_to_job", "job", roster.Job.NameCn), btnOpts{variant: btnGhost, size: btnSizeXs}) {
							opts.onSwitchJob(displayAct.PrimaryJobID)
							a.inspectActionFromOtherTab(displayAct.ID)
						}
					}
				}
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				fav := a.isFavorite(config.RecordKindAction, displayAct.ID)
				if kitFavoriteToggleButton(c, opts.keyPrefix+"-fav-btn", a.t("favorites.add_btn"), a.t("favorites.added_btn"), fav) {
					a.toggleFavorite(config.RecordKindAction, displayAct.ID)
				}
			})
		})

		ui.Scroll(c.Key(opts.keyPrefix + "-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(14, 14, 24, 14).Gap(14).Children(func() {
				// 1. 头部：技能图标 + 名称 + 副语言 + 胶囊标签
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
					if displayAct.IconID > 0 {
						a.drawGameIcon(c, displayAct.IconID, false, 44, t.radius.lg)
					} else {
						ui.Box(c).Size(44, 44).Radius(t.radius.lg).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Children(func() {
							ui.Icon(c, icoAction).Size(20, 20).TextColor(t.muted)
						})
					}
					ui.Column(c).Gap(4).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Baseline).Wrap().Children(func() {
							ui.Text(c, displayAct.NameCn).FontSize(t.text.xl).FontWeight(600).LetterSpacing(-0.3).TextColor(t.foreground).Selectable()
							if a.isNewAction(displayAct.ID) {
								a.drawLatestBadge(c)
							}
						})
						if secLines := a.secondaryDataLines(displayAct.NameCn, displayAct.NameJa, displayAct.NameEn); len(secLines) > 0 {
							ui.Column(c).Gap(1).Children(func() {
								for _, sec := range secLines {
									ui.Textf(c, "%s  %s", sec.badge, sec.text).FontSize(t.text.xs).TextColor(t.muted).Selectable()
								}
							})
						}
						var metaParts []string
						if displayAct.CategoryName != "" {
							metaParts = append(metaParts, displayAct.CategoryName)
						}
						if displayAct.Level > 0 {
							metaParts = append(metaParts, a.tf("actions.level_badge", "lv", strconv.Itoa(displayAct.Level)))
						}
						hasPills := displayAct.IsPvP || displayAct.IsRoleAction || displayAct.IsDerived || displayAct.IsSpecialist
						if len(metaParts) > 0 || hasPills {
							ui.Row(c).Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
								if len(metaParts) > 0 {
									numText(c, strings.Join(metaParts, " · ")).FontSize(t.text.xs).TextColor(t.subdued).Selectable()
								}
								if displayAct.IsPvP {
									drawPill(c, a.t("actions.badge_pvp"), pillWarning)
								}
								if displayAct.IsRoleAction {
									drawPill(c, a.t("actions.badge_role"), pillAccent)
								}
								if displayAct.IsDerived {
									drawPill(c, a.t("actions.badge_derived"), pillOutline)
								}
								if displayAct.IsSpecialist {
									drawPill(c, a.t("actions.badge_specialist"), pillPositive)
								}
							})
						}
					})
				})

				// 2. 核心战斗参数卡片（咏唱 / 复唱 CD / 消耗 / 距离 / 范围）
				a.renderActionMetricsBlock(c, &displayAct)

				// 3. 技能说明
				if displayAct.Description != "" {
					drawDetailSection(c, a.t("actions.section_desc"), "", nil, func() {
						kitBlock(c, ui.Column(c).FillWidth().Padding(10, 12), toneCard).Children(func() {
							ui.Text(c, displayAct.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).Selectable()
						})
					})
				}

				// 4. 青魔法师专属图鉴信息
				if displayAct.AozNumber > 0 || displayAct.AozLore != "" {
					drawDetailSection(c, a.t("actions.section_aoz"), "", nil, func() {
						kitBlock(c, ui.Column(c).FillWidth().Padding(10, 12).Gap(6), toneCard).Children(func() {
							ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
								if displayAct.AozNumber > 0 {
									drawPill(c, a.tf("actions.aoz_no", "num", fmt.Sprintf("%03d", displayAct.AozNumber)), pillAccent)
								}
								if displayAct.AozRank > 0 {
									drawPill(c, a.tf("common.stars", "stars", strconv.Itoa(displayAct.AozRank)), pillOutline)
								}
							})
							if displayAct.AozLore != "" {
								ui.Text(c, displayAct.AozLore).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.muted).Selectable()
							}
						})
					})
				}

				// 5. 关联与解锁（任务 / 连击 / 衍生来源 / 可衍生为 / 升级替换 / 适用职业）
				a.renderActionRelationsSection(c, opts.keyPrefix, &displayAct, onJumpQuest, onJumpAction)
			})
		})
	})
}

func (a *App) renderActionMetricsBlock(c *ui.Context, act *gamedata.JobActionEntry) {
	t := themeOf(c)
	castStr := a.formatActionDuration(act.CastTime100ms, true)
	recastStr := a.formatActionDuration(act.RecastTime100ms, false)
	costStr := act.CostLabel
	if costStr == "" {
		costStr = a.t("common.none")
	}
	rangeStr := a.formatActionRange(act)
	radiusStr := a.formatActionRadius(act)

	ui.Column(c).FillWidth().Gap(8).Children(func() {
		kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
			drawMetricSplitCell(c, a.t("actions.kpi_cast"), castStr, false)
			drawMetricSplitCell(c, a.t("actions.kpi_recast"), recastStr, true)
			drawMetricSplitCell(c, a.t("actions.kpi_cost"), costStr, true)
		})

		if act.Source != "craft" {
			kitBlock(c, ui.Row(c).FillWidth().Clip(), toneCard).Children(func() {
				drawMetricSplitCell(c, a.t("actions.kpi_range"), rangeStr, false)
				drawMetricSplitCell(c, a.t("actions.kpi_radius"), radiusStr, true)
			})
		}

		if act.MaxCharges > 1 {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				drawPill(c, a.tf("actions.charges_badge", "count", strconv.Itoa(act.MaxCharges)), pillAccent)
				if act.CooldownGroup > 0 {
					numTextf(c, "CD #%d", act.CooldownGroup).FontSize(t.text.micro).TextColor(t.muted)
				}
			})
		}
	})
}

func (a *App) renderActionRelationsSection(c *ui.Context, keyPrefix string, act *gamedata.JobActionEntry, onJumpQuest func(int), onJumpAction func(int)) {
	hasLinks := act.UnlockQuestID > 0 || act.ActionComboID > 0 || act.PreviousActionID > 0 ||
		len(act.DerivedActions) > 0 || act.UpgradesFromID > 0 || act.UpgradesToID > 0
	if !hasLinks && act.ClassJobCategory == "" {
		return
	}
	t := themeOf(c)

	// 仅含「适用职业」而无任何可跳转关联时，采用轻量分割元数据行，避免孤立嵌套卡片
	if !hasLinks {
		ui.Column(c).FillWidth().Padding(10, 2, 0, 2).Gap(3).
			BorderWidth(hairline, 0, 0, 0).BorderColor(t.border).Children(func() {
			ui.Text(c, a.t("actions.rel_jobs")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted).SingleLine()
			ui.Text(c, act.ClassJobCategory).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.subdued).Selectable()
		})
		return
	}

	renderLinkRow := func(rowKey, label, targetName string, onClick func()) {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, label).FontSize(t.text.xs).TextColor(t.muted).SingleLine().Shrink(0)
			if onClick != nil {
				if kitButton(c, rowKey, targetName, btnOpts{variant: btnGhost, size: btnSizeXs, icon: icoChevronRight}) {
					onClick()
				}
			} else {
				ui.Text(c, targetName).FontSize(t.text.xs).TextColor(t.foreground).Selectable()
			}
		})
	}

	drawDetailSection(c, a.t("actions.section_relations"), "", nil, func() {
		kitBlock(c, ui.Column(c).FillWidth().Padding(10, 12).Gap(8), toneCard).Children(func() {
			if act.UnlockQuestID > 0 && act.UnlockQuestName != "" {
				renderLinkRow(keyPrefix+"-rel-quest", a.t("actions.rel_unlock_quest"), act.UnlockQuestName, func() {
					onJumpQuest(act.UnlockQuestID)
				})
			}
			if act.ActionComboID > 0 && act.ActionComboName != "" {
				var fn func()
				if a.service != nil && a.service.GetActionDetail(act.ActionComboID, 0) != nil {
					fn = func() { onJumpAction(act.ActionComboID) }
				}
				renderLinkRow(keyPrefix+"-rel-combo", a.t("actions.rel_combo"), act.ActionComboName, fn)
			}
			if act.PreviousActionID > 0 && act.PreviousActionName != "" {
				var fn func()
				if a.service != nil && a.service.GetActionDetail(act.PreviousActionID, 0) != nil {
					fn = func() { onJumpAction(act.PreviousActionID) }
				}
				renderLinkRow(keyPrefix+"-rel-prev", a.t("actions.rel_derived_from"), act.PreviousActionName, fn)
			}
			for _, drv := range act.DerivedActions {
				drvID := drv.ID
				var fn func()
				if a.service != nil && a.service.GetActionDetail(drvID, 0) != nil {
					fn = func() { onJumpAction(drvID) }
				}
				renderLinkRow(fmt.Sprintf("%s-rel-drv-%d", keyPrefix, drvID), a.t("actions.rel_derived_to"), drv.Name, fn)
			}
			if act.UpgradesFromID > 0 && act.UpgradesFromName != "" {
				var fn func()
				if a.service != nil && a.service.GetActionDetail(act.UpgradesFromID, 0) != nil {
					fn = func() { onJumpAction(act.UpgradesFromID) }
				}
				renderLinkRow(keyPrefix+"-rel-from", a.t("actions.rel_upgrades_from"), act.UpgradesFromName, fn)
			}
			if act.UpgradesToID > 0 && act.UpgradesToName != "" {
				var fn func()
				if a.service != nil && a.service.GetActionDetail(act.UpgradesToID, 0) != nil {
					fn = func() { onJumpAction(act.UpgradesToID) }
				}
				renderLinkRow(keyPrefix+"-rel-to", a.t("actions.rel_upgrades_to"), act.UpgradesToName, fn)
			}
			if act.ClassJobCategory != "" {
				ui.Column(c).FillWidth().Gap(3).Children(func() {
					ui.Text(c, a.t("actions.rel_jobs")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
					ui.Text(c, act.ClassJobCategory).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.foreground).Selectable()
				})
			}
		})
	})
}

func (a *App) renderTraitDetailContent(c *ui.Context, keyPrefix string, tr *gamedata.JobTraitEntry, scroll *ui.ScrollState, onJumpQuest func(int)) {
	t := themeOf(c)
	ui.Row(c).FillWidth().Height(42).Padding(0, 12).Gap(8).
		BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
		AlignItems(ui.Center).Children(func() {
		numText(c, a.tf("actions.trait_id_header", "id", strconv.Itoa(tr.ID))).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
	})

	ui.Scroll(c.Key(keyPrefix + "-trait-scroll")).TrackScroll(scroll).Grow(1).Shrink(1).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Padding(14, 14, 24, 14).Gap(14).Children(func() {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
				if tr.IconID > 0 {
					a.drawGameIcon(c, tr.IconID, false, 44, t.radius.lg)
				} else {
					ui.Box(c).Size(44, 44).Radius(t.radius.lg).Background(t.card).Border(hairline, t.border).Center().Shrink(0).Children(func() {
						ui.Icon(c, icoAction).Size(20, 20).TextColor(t.muted)
					})
				}
				ui.Column(c).Gap(4).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					ui.Text(c, tr.NameCn).FontSize(t.text.xl).FontWeight(600).LetterSpacing(-0.3).TextColor(t.foreground).Selectable()
					if secLines := a.secondaryDataLines(tr.NameCn, tr.NameJa, tr.NameEn); len(secLines) > 0 {
						ui.Column(c).Gap(1).Children(func() {
							for _, sec := range secLines {
								ui.Textf(c, "%s  %s", sec.badge, sec.text).FontSize(t.text.xs).TextColor(t.muted).Selectable()
							}
						})
					}
					ui.Row(c).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						drawPill(c, a.t("actions.group_traits"), pillAccent)
						if tr.Level > 0 {
							drawPill(c, a.tf("actions.level_badge", "lv", strconv.Itoa(tr.Level)), pillOutline)
						}
					})
				})
			})

			if tr.Description != "" {
				drawDetailSection(c, a.t("actions.section_trait_desc"), "", nil, func() {
					kitBlock(c, ui.Column(c).FillWidth().Padding(10, 12), toneCard).Children(func() {
						ui.Text(c, tr.Description).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).Selectable()
					})
				})
			}

			if tr.UnlockQuestID > 0 && tr.UnlockQuestName != "" {
				drawDetailSection(c, a.t("actions.section_relations"), "", nil, func() {
					kitBlock(c, ui.Column(c).FillWidth().Padding(10, 12).Gap(8), toneCard).Children(func() {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Text(c, a.t("actions.rel_unlock_quest")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
							if onJumpQuest != nil {
								if kitButton(c, keyPrefix+"-trait-quest", tr.UnlockQuestName, btnOpts{variant: btnGhost, size: btnSizeXs, icon: icoChevronRight}) {
									onJumpQuest(tr.UnlockQuestID)
								}
							}
						})
						if tr.ClassJobCategory != "" {
							ui.Column(c).FillWidth().Gap(3).Children(func() {
								ui.Text(c, a.t("actions.rel_jobs")).FontSize(t.text.xs).TextColor(t.muted).SingleLine()
								ui.Text(c, tr.ClassJobCategory).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.foreground).Selectable()
							})
						}
					})
				})
			} else if tr.ClassJobCategory != "" {
				ui.Column(c).FillWidth().Padding(10, 2, 0, 2).Gap(3).
					BorderWidth(hairline, 0, 0, 0).BorderColor(t.border).Children(func() {
					ui.Text(c, a.t("actions.rel_jobs")).FontSize(t.text.micro).FontWeight(600).TextColor(t.muted).SingleLine()
					ui.Text(c, tr.ClassJobCategory).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.subdued).Selectable()
				})
			}
		})
	})
}
