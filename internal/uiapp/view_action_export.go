package uiapp

import (
	"strconv"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/exporter"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// openActionExportModal 打开当前职业的技能表导出弹窗，并自动对齐当前的 PvE/PvP 模式与输出目录缓存。
func (a *App) openActionExportModal() {
	roster := a.selectedActionRoster()
	if roster == nil {
		return
	}
	a.langPopoverOpen = false
	a.statusPopoverOpen = false
	a.globalSearchOpen = false

	isRunning := a.actionExportProgress != nil && a.actionExportProgress.IsRunning
	if !isRunning {
		if a.actionMode == "pvp" && roster.Job.HasPvP {
			a.actionExportMode = exporter.ActionExportPvP
		} else {
			a.actionExportMode = exporter.ActionExportPvE
		}
		if a.actionExportFormat == "" {
			a.actionExportFormat = exporter.ActionExportImage
		}
		if strings.TrimSpace(a.actionExportDirDraft) == "" {
			switch {
			case strings.TrimSpace(a.cfg.ActionExportOutputDir) != "":
				a.actionExportDirDraft = a.cfg.ActionExportOutputDir
			case strings.TrimSpace(a.cfg.DiffExportOutputDir) != "":
				a.actionExportDirDraft = a.cfg.DiffExportOutputDir
			case strings.TrimSpace(a.cfg.IconExportOutputDir) != "":
				a.actionExportDirDraft = a.cfg.IconExportOutputDir
			}
		}
		a.actionExportProgress = nil
		a.actionExportError = ""
	}
	a.actionExportOpen = true
}

func (a *App) persistActionExportDir(dir string) {
	a.cfg.ActionExportOutputDir = strings.TrimSpace(dir)
	if strings.TrimSpace(a.dataDir) != "" {
		_ = config.SaveAppConfig(a.dataDir, a.cfg)
	}
}

func (a *App) buildActionExportOptions(roster *gamedata.JobSkillRoster, outPath string, toZip bool) exporter.ActionExportOptions {
	mode := a.actionExportMode
	if mode != exporter.ActionExportPvP || !roster.Job.HasPvP {
		mode = exporter.ActionExportPvE
	}
	format := a.actionExportFormat
	if format == "" {
		format = exporter.ActionExportImage
	}
	return exporter.ActionExportOptions{
		JobID:               roster.Job.ID,
		Mode:                mode,
		Format:              format,
		Lang:                a.Language(),
		ToZip:               toZip,
		OutputPath:          outPath,
		MaxSliceBytes:       exporter.DefaultMaxActionSliceBytes,
		TargetPageHeightDIP: exporter.DefaultActionPageHeightDIP,
	}
}

func (a *App) startActionExportTask(opts exporter.ActionExportOptions) {
	if a.actionExporterSvc == nil {
		return
	}
	a.actionExportError = ""
	onUpdate := func(p exporter.ActionExportProgress) {
		cp := p
		a.dispatchUI(func() {
			a.actionExportProgress = &cp
		})
	}
	if err := a.actionExporterSvc.StartExport(opts, onUpdate); err != nil {
		a.actionExportError = err.Error()
	}
}

func (a *App) startActionLocalExportFlow() {
	roster := a.selectedActionRoster()
	if roster == nil {
		return
	}
	dir := strings.TrimSpace(a.actionExportDirDraft)
	if dir == "" {
		a.actionExportError = a.t("actions_export.err_no_dir")
		return
	}
	a.persistActionExportDir(dir)
	a.startActionExportTask(a.buildActionExportOptions(roster, dir, false))
}

func (a *App) startActionZipExportFlow() {
	roster := a.selectedActionRoster()
	if roster == nil || a.actionExporterSvc == nil || a.win == nil {
		return
	}
	a.actionExportError = ""
	optsTemplate := a.buildActionExportOptions(roster, "", true)
	base := exporter.DefaultActionExportBaseName(roster.Job, optsTemplate.Mode)
	defaultName := base + ".zip"
	title := a.t("actions_export.zip_dialog_title")
	filterName := a.t("icon_export.zip_filter_name")

	go func() {
		savePath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:            a.win,
			Title:             title,
			DefaultPath:       defaultName,
			CreateDirectories: true,
			Filters:           []mygo.FileFilter{{Name: filterName, Extensions: []string{"zip"}}},
		})
		if err != nil || strings.TrimSpace(savePath) == "" {
			return
		}
		a.dispatchUI(func() {
			optsTemplate.OutputPath = savePath
			a.startActionExportTask(optsTemplate)
		})
	}()
}

func (a *App) startActionXLSXExportFlow() {
	roster := a.selectedActionRoster()
	if roster == nil || a.actionExporterSvc == nil || a.win == nil {
		return
	}
	a.actionExportError = ""
	optsTemplate := a.buildActionExportOptions(roster, "", false)
	base := exporter.DefaultActionExportBaseName(roster.Job, optsTemplate.Mode)
	defaultName := exporter.ActionXLSXFileName(base, a.Language())
	title := a.t("actions_export.xlsx_dialog_title")
	filterName := a.t("actions_export.filter_xlsx")

	go func() {
		savePath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:            a.win,
			Title:             title,
			DefaultPath:       defaultName,
			CreateDirectories: true,
			Filters:           []mygo.FileFilter{{Name: filterName, Extensions: []string{"xlsx"}}},
		})
		if err != nil || strings.TrimSpace(savePath) == "" {
			return
		}
		a.dispatchUI(func() {
			optsTemplate.OutputPath = savePath
			a.startActionExportTask(optsTemplate)
		})
	}()
}

func (a *App) actionExportModeStats(roster *gamedata.JobSkillRoster, mode exporter.ActionExportMode) (total, skills, role, traits int) {
	if roster == nil {
		return 0, 0, 0, 0
	}
	if mode == exporter.ActionExportPvP && roster.Job.HasPvP {
		skills = len(roster.PvPGeneralActions) + len(roster.PvPLimitBreakActions) + len(roster.PvPCommonActions)
		role = len(roster.PvPRoleActions)
		total = skills + role
		return total, skills, role, 0
	}
	skills = len(roster.PvEBaseActions) + len(roster.PvEJobActions)
	role = len(roster.PvERoleActions)
	traits = len(roster.PvETraits)
	total = skills + role + traits
	return total, skills, role, traits
}

// renderActionExportModal 绘制「职业技能表导出」弹窗（支持完整+均分图片、Excel .xlsx 与组合打包）。
func (a *App) renderActionExportModal(c *ui.Context) {
	isRunning := a.actionExportProgress != nil && a.actionExportProgress.IsRunning
	if !a.actionExportOpen && !isRunning {
		return
	}
	roster := a.selectedActionRoster()
	if roster == nil {
		if !isRunning {
			a.actionExportOpen = false
		}
		return
	}
	t := themeOf(c)

	if !roster.Job.HasPvP && a.actionExportMode == exporter.ActionExportPvP {
		a.actionExportMode = exporter.ActionExportPvE
	}
	if a.actionExportFormat == "" {
		a.actionExportFormat = exporter.ActionExportImage
	}

	total, skills, role, traits := a.actionExportModeStats(roster, a.actionExportMode)
	baseName := exporter.DefaultActionExportBaseName(roster.Job, a.actionExportMode)
	isExcelOnly := a.actionExportFormat == exporter.ActionExportExcel

	ui.DialogBase(c.Key("action-export-modal"), &a.actionExportOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(t.scrim)
		applyOverlaySurface(c, panel.Width(560).Radius(t.radius.x2l).Clip(), shadowDialog)

		// 1. 弹窗标题栏
		ui.Row(c).FillWidth().Padding(16, 20, 12, 20).
			BorderWidth(0, 0, hairline, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Start).Gap(12).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				if roster.Job.IconID > 0 {
					a.drawGameIcon(c, roster.Job.IconID, false, 32, t.radius.md)
				}
				ui.Column(c).Gap(3).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					ui.Text(c, a.t("actions_export.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()
					var sub string
					if a.actionExportMode == exporter.ActionExportPvP {
						sub = a.tf("actions_export.subtitle_pvp",
							"job", roster.Job.NameCn,
							"abbr", roster.Job.Abbreviation,
							"total", formatInt(total),
						)
					} else {
						sub = a.tf("actions_export.subtitle_pve",
							"job", roster.Job.NameCn,
							"abbr", roster.Job.Abbreviation,
							"total", formatInt(total),
							"skills", formatInt(skills),
							"role", formatInt(role),
							"traits", formatInt(traits),
						)
					}
					numText(c, sub).FontSize(t.text.xs).TextColor(t.muted)
				})
			})
			if kitIconButton(c, "action-exp-close-top", icoClose, a.t("common.close"), btnOpts{variant: btnGhost, size: btnSizeSm, disabled: isRunning}) {
				a.actionExportOpen = false
			}
		})

		// 2. 可滚动配置区
		ui.Scroll(c.Key("action-exp-body-scroll")).FillWidth().MaxHeight(410).Children(func() {
			ui.Column(c).FillWidth().Padding(14, 20, 16, 20).Gap(14).Children(func() {
				// 模式切换（PvE / PvP）
				if roster.Job.HasPvP {
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, a.t("actions_export.mode_label")).FontSize(t.text.xs).FontWeight(500).TextColor(t.subdued)
						ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
							if kitToggleChip(c, "action-exp-mode-pve", a.t("actions.mode_pve"), "", a.actionExportMode != exporter.ActionExportPvP, nil) && !isRunning {
								a.actionExportMode = exporter.ActionExportPvE
								a.actionExportError = ""
							}
							if kitToggleChip(c, "action-exp-mode-pvp", a.t("actions.mode_pvp"), "", a.actionExportMode == exporter.ActionExportPvP, nil) && !isRunning {
								a.actionExportMode = exporter.ActionExportPvP
								a.actionExportError = ""
							}
						})
					})
				}

				// 导出格式选择
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, a.t("actions_export.format_label")).FontSize(t.text.xs).FontWeight(500).TextColor(t.subdued)
					ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
						if kitToggleChip(c, "action-exp-fmt-img", a.t("actions_export.format_image"), "", a.actionExportFormat == exporter.ActionExportImage, nil) && !isRunning {
							a.actionExportFormat = exporter.ActionExportImage
							a.actionExportError = ""
						}
						if kitToggleChip(c, "action-exp-fmt-xlsx", a.t("actions_export.format_xlsx"), "", a.actionExportFormat == exporter.ActionExportExcel, nil) && !isRunning {
							a.actionExportFormat = exporter.ActionExportExcel
							a.actionExportError = ""
						}
						if kitToggleChip(c, "action-exp-fmt-both", a.t("actions_export.format_both"), "", a.actionExportFormat == exporter.ActionExportBoth, nil) && !isRunning {
							a.actionExportFormat = exporter.ActionExportBoth
							a.actionExportError = ""
						}
					})
				})

				// 格式说明与输出文件预览
				kitBlock(c, ui.Column(c).FillWidth().Padding(12).Gap(6), toneCard).Children(func() {
					if a.actionExportFormat == exporter.ActionExportImage || a.actionExportFormat == exporter.ActionExportBoth {
						ui.Text(c, a.t("actions_export.image_desc")).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.subdued)
						fullName := exporter.ActionFullImageFileName(baseName, a.Language())
						splitPattern := exporter.ActionSliceImageFileName(baseName, 1, 10)
						numText(c, a.tf("actions_export.image_preview_full", "name", fullName)).FontSize(t.text.xs).TextColor(t.foreground)
						numText(c, a.tf("actions_export.image_preview_split", "pattern", splitPattern)).FontSize(t.text.xs).TextColor(t.foreground)
					}
					if a.actionExportFormat == exporter.ActionExportExcel || a.actionExportFormat == exporter.ActionExportBoth {
						if a.actionExportFormat == exporter.ActionExportExcel {
							ui.Text(c, a.t("actions_export.xlsx_desc")).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.subdued)
						}
						xlsxName := exporter.ActionXLSXFileName(baseName, a.Language())
						numText(c, a.tf("actions_export.xlsx_preview", "name", xlsxName)).FontSize(t.text.xs).TextColor(t.foreground)
					}
				})

				// 多文件导出时展示本地输出目录选择
				if !isExcelOnly {
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, a.t("actions_export.output_dir")).FontSize(t.text.xs).FontWeight(500).TextColor(t.subdued)
						ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Grow(1).Shrink(1).Children(func() {
								kitInput(c, "action-exp-dir-input", &a.actionExportDirDraft, kitInputOpts{
									placeholder: a.t("actions_export.output_placeholder"),
									label:       a.t("actions_export.output_dir"),
									size:        btnSizeMd,
									disabled:    isRunning,
									clearable:   true,
								})
							})
							if kitButton(c, "action-exp-dir-browse", a.t("common.browse_short"), btnOpts{
								variant:  btnOutline,
								size:     btnSizeMd,
								icon:     icoFolder,
								disabled: isRunning,
							}) {
								cur := a.actionExportDirDraft
								a.pickDirectoryAsync(a.t("actions_export.dialog_dir_title"), cur, func(picked string) {
									a.actionExportDirDraft = picked
									a.persistActionExportDir(picked)
								})
							}
						})
						ui.Text(c, a.t("actions_export.dir_hint")).FontSize(t.text.micro).TextColor(t.muted)
					})
				}

				if a.actionExportError != "" {
					kitAlert(c, toneDanger, a.actionExportError)
				}
			})
		})

		// 3. 实时进度与结果摘要栏
		if a.actionExportProgress != nil {
			p := a.actionExportProgress
			ui.Column(c).FillWidth().Padding(10, 20).Gap(6).Background(t.card).
				BorderWidth(hairline, 0, 0, 0).BorderColor(t.border).Children(func() {
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
					statusTxt := a.t("actions_export.status_running")
					statusCol := t.primary
					switch {
					case p.IsRunning:
						if p.Stage != "" {
							statusTxt = p.Stage
						}
					case p.IsCancelled:
						statusTxt = a.t("actions_export.status_cancelled")
						statusCol = t.warningText
					case p.IsCompleted:
						statusTxt = a.tf("actions_export.status_done", "path", p.OutputPath)
						statusCol = t.successText
					case p.ErrorMessage != "":
						statusTxt = p.ErrorMessage
						statusCol = t.dangerText
					}
					ui.Text(c, statusTxt).FontSize(t.text.xs).FontWeight(600).TextColor(statusCol).SingleLine().Grow(1).Shrink(1)
					numTextf(c, "%d%%", min(max(p.Percent, 0), 100)).FontSize(t.text.xs).FontWeight(600).TextColor(t.foreground).Shrink(0)
				})

				pct := min(max(p.Percent, 0), 100)
				done := float32(pct)
				if p.IsRunning && done < 2 {
					done = 2
				}
				kitProgressBar(c, done)

				if p.IsRunning && p.CurrentItem != "" {
					ui.Text(c, p.CurrentItem).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				}
				if p.IsCompleted {
					var summary string
					switch {
					case p.FullImageBytes > 0 && p.XLSXBytes > 0:
						summary = a.tf("actions_export.summary_both",
							"fullSize", exporter.FormatActionBytes(p.FullImageBytes),
							"count", strconv.Itoa(p.SliceCount),
							"maxSize", exporter.FormatActionBytes(p.MaxSliceBytes),
						)
					case p.FullImageBytes > 0:
						summary = a.tf("actions_export.summary_images",
							"fullSize", exporter.FormatActionBytes(p.FullImageBytes),
							"count", strconv.Itoa(p.SliceCount),
							"maxSize", exporter.FormatActionBytes(p.MaxSliceBytes),
						)
					case p.XLSXBytes > 0:
						summary = a.tf("actions_export.summary_xlsx", "count", formatInt(p.TotalItems))
					}
					if summary != "" {
						numText(c, summary).FontSize(t.text.micro).TextColor(t.muted)
					}
				}
			})
		}

		// 4. 底部操作栏
		ui.Row(c).FillWidth().Padding(12, 20).Background(t.sidebar).
			BorderWidth(hairline, 0, 0, 0).BorderColor(t.border).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			if isRunning {
				if kitButton(c, "action-exp-cancel-btn", a.t("actions_export.cancel_task"), btnOpts{variant: btnOutline, size: btnSizeSm}) {
					if a.actionExporterSvc != nil {
						a.actionExporterSvc.Cancel()
					}
				}
			} else {
				if kitButton(c, "action-exp-close-bottom", a.t("common.close"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
					a.actionExportOpen = false
				}
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				canExport := !isRunning && total > 0 && a.actionExporterSvc != nil
				if isExcelOnly {
					if kitButton(c, "action-exp-save-xlsx", a.t("actions_export.save_xlsx_btn"), btnOpts{
						variant:  btnDefault,
						size:     btnSizeSm,
						icon:     icoDownload,
						disabled: !canExport,
					}) {
						a.startActionXLSXExportFlow()
					}
				} else {
					if kitButton(c, "action-exp-zip-btn", a.t("actions_export.zip_btn"), btnOpts{
						variant:  btnOutline,
						size:     btnSizeSm,
						disabled: !canExport,
					}) {
						a.startActionZipExportFlow()
					}
					canLocal := canExport && strings.TrimSpace(a.actionExportDirDraft) != ""
					if kitButton(c, "action-exp-local-btn", a.t("actions_export.local_btn"), btnOpts{
						variant:  btnDefault,
						size:     btnSizeSm,
						icon:     icoDownload,
						disabled: !canLocal,
					}) {
						a.startActionLocalExportFlow()
					}
				}
			})
		})
	})

	if isRunning && !a.actionExportOpen {
		a.actionExportOpen = true
	}
}
