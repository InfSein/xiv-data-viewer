package uiapp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/InfSein/xiv-explorer/internal/ai"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/egoist/mygo/ui"
)

func (a *App) cancelAllAITasks() {
	if a.aiModelsCancel != nil {
		a.aiModelsCancel()
		a.aiModelsCancel = nil
	}
	if a.aiTestCancel != nil {
		a.aiTestCancel()
		a.aiTestCancel = nil
	}
	if a.transMatchCancel != nil {
		a.transMatchCancel()
		a.transMatchCancel = nil
	}
	if a.transCancel != nil {
		a.transCancel()
		a.transCancel = nil
	}
	if a.assistCancel != nil {
		a.assistCancel()
		a.assistCancel = nil
	}
	a.aiModelsBusy = false
	a.aiTestBusy = false
	a.transMatchBusy = false
	a.transBusy = false
	a.assistBusy = false
}

func (a *App) newAIClient(cfg ai.Config) *ai.Client {
	if a.aiClientFactory != nil {
		return a.aiClientFactory(cfg)
	}
	return ai.NewClient(cfg)
}

func (a *App) isAIConfigured() bool {
	return strings.TrimSpace(a.cfg.AI.BaseURL) != "" && strings.TrimSpace(a.cfg.AI.Model) != ""
}

func (a *App) activeAIClient() *ai.Client {
	if !a.isAIConfigured() {
		return nil
	}
	return a.newAIClient(ai.Config{
		BaseURL: a.cfg.AI.BaseURL,
		APIKey:  a.cfg.AI.APIKey,
		Model:   a.cfg.AI.Model,
	})
}

// SaveAIConfig 将当前 AI 配置草稿持久化至 config.json。
func (a *App) SaveAIConfig(baseURL, apiKey, model string) {
	a.cfg.AI = config.AIConfig{
		BaseURL: strings.TrimSpace(baseURL),
		APIKey:  strings.TrimSpace(apiKey),
		Model:   strings.TrimSpace(model),
	}
	a.draftAIBaseURL = a.cfg.AI.BaseURL
	a.draftAIAPIKey = a.cfg.AI.APIKey
	a.draftAIModel = a.cfg.AI.Model
	a.aiConfigError = ""
	a.aiConfigNotice = a.t("settings.ai_saved")
	a.saveConfigAsync()
}

// FetchAIModels 根据当前草稿 API 地址与 API Key 异步拉取模型列表。
func (a *App) FetchAIModels() {
	baseURL := strings.TrimSpace(a.draftAIBaseURL)
	if baseURL == "" {
		a.aiConfigError = a.t("settings.ai_err_no_url")
		a.aiConfigNotice = ""
		return
	}
	if a.aiModelsCancel != nil {
		a.aiModelsCancel()
		a.aiModelsCancel = nil
	}
	a.aiModelsSeq++
	seq := a.aiModelsSeq
	a.aiModelsBusy = true
	a.aiConfigError = ""
	a.aiConfigNotice = ""

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	a.aiModelsCancel = cancel
	client := a.newAIClient(ai.Config{
		BaseURL: baseURL,
		APIKey:  strings.TrimSpace(a.draftAIAPIKey),
		Model:   strings.TrimSpace(a.draftAIModel),
	})

	applyDone := func(models []string, err error) {
		cancel()
		if a.aiModelsSeq != seq {
			return
		}
		a.aiModelsCancel = nil
		a.aiModelsBusy = false
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			a.aiConfigError = a.tf("settings.ai_test_failed", "err", err.Error())
			return
		}
		a.aiFetchedModels = models
		a.aiModelFilter = ""
		if len(models) == 0 {
			a.aiConfigNotice = a.t("settings.ai_models_empty")
			return
		}
		if strings.TrimSpace(a.draftAIModel) == "" {
			a.draftAIModel = models[0]
		}
		a.aiConfigNotice = a.tf("settings.ai_models_loaded", "count", strconv.Itoa(len(models)))
	}

	if a.win == nil {
		models, err := client.FetchModels(ctx)
		applyDone(models, err)
		return
	}
	go func() {
		models, err := client.FetchModels(ctx)
		a.dispatchUI(func() {
			applyDone(models, err)
		})
	}()
}

// TestAIConnection 使用当前草稿配置异步测试 API 连通性与模型响应。
func (a *App) TestAIConnection() {
	baseURL := strings.TrimSpace(a.draftAIBaseURL)
	if baseURL == "" {
		a.aiConfigError = a.t("settings.ai_err_no_url")
		a.aiConfigNotice = ""
		return
	}
	if a.aiTestCancel != nil {
		a.aiTestCancel()
		a.aiTestCancel = nil
	}
	a.aiTestSeq++
	seq := a.aiTestSeq
	a.aiTestBusy = true
	a.aiConfigError = ""
	a.aiConfigNotice = ""

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	a.aiTestCancel = cancel
	client := a.newAIClient(ai.Config{
		BaseURL: baseURL,
		APIKey:  strings.TrimSpace(a.draftAIAPIKey),
		Model:   strings.TrimSpace(a.draftAIModel),
	})

	applyDone := func(res *ai.ConnectionTestResult, err error) {
		cancel()
		if a.aiTestSeq != seq {
			return
		}
		a.aiTestCancel = nil
		a.aiTestBusy = false
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			a.aiConfigError = a.tf("settings.ai_test_failed", "err", err.Error())
			return
		}
		if res.Model != "" {
			a.aiConfigNotice = a.tf("settings.ai_test_ok_model",
				"model", res.Model,
				"ms", strconv.FormatInt(res.LatencyMs, 10),
			)
		} else {
			a.aiConfigNotice = a.tf("settings.ai_test_ok_list",
				"count", strconv.Itoa(res.ModelCount),
				"ms", strconv.FormatInt(res.LatencyMs, 10),
			)
		}
	}

	if a.win == nil {
		res, err := client.TestConnection(ctx)
		applyDone(res, err)
		return
	}
	go func() {
		res, err := client.TestConnection(ctx)
		a.dispatchUI(func() {
			applyDone(res, err)
		})
	}()
}

// renderAISettingsSection 在设置页中渲染「AI 服务配置」分组（API 地址、密钥显隐、模型手填/拉取选择与连通性测试）。
func (a *App) renderAISettingsSection(c *ui.Context) {
	t := themeOf(c)
	aiDirty := strings.TrimSpace(a.draftAIBaseURL) != strings.TrimSpace(a.cfg.AI.BaseURL) ||
		strings.TrimSpace(a.draftAIAPIKey) != strings.TrimSpace(a.cfg.AI.APIKey) ||
		strings.TrimSpace(a.draftAIModel) != strings.TrimSpace(a.cfg.AI.Model)

	drawSettingsSection(c, a.t("settings.section_ai"), a.t("settings.ai_footnote"),
		// 行 1：API 地址
		func() {
			ui.Column(c).FillWidth().Padding(14, 16).Gap(8).Children(func() {
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Gap(1).Grow(1).Shrink(1).Children(func() {
						ui.Text(c, a.t("settings.ai_base_url_label")).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground)
						ui.Text(c, a.t("settings.ai_base_url_hint")).FontSize(t.text.xs).TextColor(t.muted)
					})
					if a.isAIConfigured() {
						drawPill(c, a.t("settings.ai_pill_ready"), pillPositive)
					} else {
						drawPill(c, a.t("settings.ai_pill_empty"), pillOutline)
					}
				})
				if kitInput(c, "settings-ai-base-url", &a.draftAIBaseURL, kitInputOpts{
					placeholder: a.t("settings.ai_base_url_placeholder"),
					label:       a.t("settings.ai_base_url_label"),
					size:        btnSizeMd,
					clearable:   true,
				}).Changed() {
					a.aiConfigError = ""
					a.aiConfigNotice = ""
				}
			})
		},
		// 行 2：API Key（支持密文掩码与明文切换）
		func() {
			ui.Column(c).FillWidth().Padding(14, 16).Gap(8).Children(func() {
				ui.Column(c).Gap(1).FillWidth().Children(func() {
					ui.Text(c, a.t("settings.ai_api_key_label")).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground)
					ui.Text(c, a.t("settings.ai_api_key_hint")).FontSize(t.text.xs).TextColor(t.muted)
				})
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Grow(1).Shrink(1).Children(func() {
						if kitInput(c, "settings-ai-api-key", &a.draftAIAPIKey, kitInputOpts{
							placeholder: a.t("settings.ai_api_key_placeholder"),
							label:       a.t("settings.ai_api_key_label"),
							size:        btnSizeMd,
							password:    !a.aiKeyVisible,
							clearable:   true,
						}).Changed() {
							a.aiConfigError = ""
							a.aiConfigNotice = ""
						}
					})
					eyeIco := icoEye
					eyeTip := a.t("settings.ai_key_show")
					if a.aiKeyVisible {
						eyeIco = icoEyeOff
						eyeTip = a.t("settings.ai_key_hide")
					}
					if kitIconButton(c, "settings-ai-key-vis", eyeIco, eyeTip, btnOpts{variant: btnOutline, size: btnSizeMd}) {
						a.aiKeyVisible = !a.aiKeyVisible
					}
				})
			})
		},
		// 行 3：模型（支持手动输入 + 获取列表后搜索点选）
		func() {
			ui.Column(c).FillWidth().Padding(14, 16).Gap(8).Children(func() {
				ui.Column(c).Gap(1).FillWidth().Children(func() {
					ui.Text(c, a.t("settings.ai_model_label")).FontSize(t.text.sm).FontWeight(500).TextColor(t.foreground)
					ui.Text(c, a.t("settings.ai_model_hint")).FontSize(t.text.xs).TextColor(t.muted)
				})
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Grow(1).Shrink(1).Children(func() {
						if kitInput(c, "settings-ai-model", &a.draftAIModel, kitInputOpts{
							placeholder: a.t("settings.ai_model_placeholder"),
							label:       a.t("settings.ai_model_label"),
							size:        btnSizeMd,
							clearable:   true,
						}).Changed() {
							a.aiConfigError = ""
							a.aiConfigNotice = ""
						}
					})
					fetchLbl := a.t("settings.ai_fetch_models")
					if a.aiModelsBusy {
						fetchLbl = a.t("settings.ai_fetching_models")
					}
					if kitButton(c, "settings-ai-fetch-models", fetchLbl, btnOpts{
						variant:  btnOutline,
						size:     btnSizeMd,
						icon:     icoRefresh,
						disabled: a.aiModelsBusy || strings.TrimSpace(a.draftAIBaseURL) == "",
					}) {
						a.FetchAIModels()
					}
				})

				// 拉取到模型列表后，提供带筛选的快捷下拉面板（同时保留上方自由手填能力）
				if len(a.aiFetchedModels) > 0 {
					a.renderAIModelPickerRow(c)
				}
			})
		},
		// 行 4：反馈提示与测试/保存操作栏
		func() {
			ui.Column(c).FillWidth().Padding(12, 16).Gap(10).Children(func() {
				if a.aiConfigError != "" {
					kitInlineNotice(c, toneDanger, a.aiConfigError)
				}
				if a.aiConfigNotice != "" {
					kitInlineNotice(c, toneSuccess, a.aiConfigNotice)
				}
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						if kitButton(c, "settings-ai-revert", a.t("settings.revert"), btnOpts{
							variant:  btnGhost,
							size:     btnSizeSm,
							disabled: !aiDirty,
						}) {
							a.draftAIBaseURL = a.cfg.AI.BaseURL
							a.draftAIAPIKey = a.cfg.AI.APIKey
							a.draftAIModel = a.cfg.AI.Model
							a.aiConfigError = ""
							a.aiConfigNotice = a.t("settings.ai_reverted")
						}
						testLbl := a.t("settings.ai_test_btn")
						if a.aiTestBusy {
							testLbl = a.t("settings.ai_testing")
						}
						if kitButton(c, "settings-ai-test", testLbl, btnOpts{
							variant:  btnOutline,
							size:     btnSizeSm,
							disabled: a.aiTestBusy || strings.TrimSpace(a.draftAIBaseURL) == "",
						}) {
							a.TestAIConnection()
						}
					})

					if kitButton(c, "settings-ai-save", a.t("settings.ai_save_btn"), btnOpts{
						variant:  btnDefault,
						size:     btnSizeSm,
						disabled: !aiDirty,
					}) {
						a.SaveAIConfig(a.draftAIBaseURL, a.draftAIAPIKey, a.draftAIModel)
					}
				})
			})
		},
	)
}

func (a *App) renderAIModelPickerRow(c *ui.Context) {
	t := themeOf(c)
	trigLbl := a.tf("settings.ai_model_select_label", "count", strconv.Itoa(len(a.aiFetchedModels)))

	trig := ui.ButtonBase(c.Key("settings-ai-model-picker-trig")).Label(trigLbl).
		FillWidth().Height(28).Padding(0, 10).Radius(t.radius.md).
		Background(t.background).Border(strokeWidth, t.input).
		Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).
		Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))
	if trig.Hovered() {
		trig.Background(t.hover)
	}
	trig.Children(func() {
		ui.Text(c, trigLbl).FontSize(t.text.xs).TextColor(t.subdued).FontFeatures("tnum").SingleLine().Grow(1).Shrink(1)
		ui.Icon(c, icoChevronDown).Size(iconSm, iconSm).Shrink(0).TextColor(t.muted)
	})
	if trig.Clicked() {
		a.aiModelPopoverOpen = !a.aiModelPopoverOpen
	}

	ui.PopoverBase(c.Key("settings-ai-model-popover"), trig, &a.aiModelPopoverOpen, func(panel ui.Element) {
		panel.KeepFocus()
		applyOverlaySurface(c, panel.AttachTo(trig, ui.AnchorBottomStart, ui.AnchorTopStart).
			Margin(4, 0, 0, 0).Width(420).MaxHeight(320).Padding(6).Radius(t.radius.xl), shadowOverlay)
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			kitInput(c, "settings-ai-model-filter", &a.aiModelFilter, kitInputOpts{
				placeholder: a.t("settings.ai_model_filter_placeholder"),
				label:       a.t("settings.ai_model_filter_placeholder"),
				size:        btnSizeSm,
				tintBg:      true,
				leading:     icoSearch,
				clearable:   true,
			})
			kw := strings.ToLower(strings.TrimSpace(a.aiModelFilter))
			ui.Scroll(c.Key("settings-ai-model-list-scroll")).MaxHeight(248).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					shown := 0
					for i, m := range a.aiFetchedModels {
						if kw != "" && !strings.Contains(strings.ToLower(m), kw) {
							continue
						}
						shown++
						isCur := strings.TrimSpace(a.draftAIModel) == m
						row := ui.ButtonBase(c.Key(fmt.Sprintf("settings-ai-m-%d", i))).Label(m).
							FillWidth().Height(28).Padding(0, 8).Radius(t.radius.md).
							Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).
							Cursor(ui.CursorPointer).Transition(colorTransition(motionFast))
						if row.Hovered() {
							row.Background(t.tint(1.25))
						}
						row.Children(func() {
							fw := 400
							if isCur {
								fw = 600
							}
							ui.Text(c, m).FontSize(t.text.xs).FontWeight(fw).TextColor(t.foreground).SingleLine().Grow(1).Shrink(1)
							if isCur {
								ui.Icon(c, icoCheck).Size(iconXs, iconXs).Shrink(0).TextColor(t.primary)
							}
						})
						if row.Clicked() {
							a.draftAIModel = m
							a.aiModelPopoverOpen = false
							a.aiConfigError = ""
							a.aiConfigNotice = ""
						}
					}
					if shown == 0 {
						ui.Text(c, a.t("common.none")).FontSize(t.text.xs).TextColor(t.muted).Padding(12, 8).TextAlign(ui.Center).FillWidth()
					}
				})
			})
		})
	})
}
