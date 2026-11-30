package uiapp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/InfSein/xiv-explorer/internal/ai"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/egoist/mygo/ui"
)

type translatorTermItem struct {
	Term     gamedata.GlossaryTerm
	Selected bool
}

func (a *App) translatorLangOptions() []selectOption[string] {
	return []selectOption[string]{
		{value: "ja", label: a.t("translator.lang_ja")},
		{value: "zh", label: a.t("translator.lang_zh")},
		{value: "en", label: a.t("translator.lang_en")},
	}
}

func (a *App) translatorLangLabel(code string) string {
	switch code {
	case "ja":
		return a.t("translator.lang_ja")
	case "en":
		return a.t("translator.lang_en")
	default:
		return a.t("translator.lang_zh")
	}
}

func (a *App) translatorCategoryLabel(cat string) string {
	key := "translator.cat_" + cat
	lbl := a.t(key)
	if lbl == key {
		return a.t("translator.cat_core")
	}
	return lbl
}

func (a *App) selectedGlossaryTerms() []gamedata.GlossaryTerm {
	var out []gamedata.GlossaryTerm
	for _, it := range a.transTerms {
		if it.Selected {
			out = append(out, it.Term)
		}
	}
	return out
}

func (a *App) countSelectedGlossaryTerms() int {
	n := 0
	for _, it := range a.transTerms {
		if it.Selected {
			n++
		}
	}
	return n
}

// MatchTranslatorGlossary 根据当前原文与源/目标语言匹配本地游戏数据术语表（默认全部勾选）。
func (a *App) MatchTranslatorGlossary() {
	src := strings.TrimSpace(a.transSourceText)
	if src == "" {
		a.transError = a.t("translator.err_empty_source")
		return
	}
	if a.service == nil {
		return
	}
	if a.transMatchCancel != nil {
		a.transMatchCancel()
		a.transMatchCancel = nil
	}
	a.transMatchSeq++
	seq := a.transMatchSeq
	a.transMatchBusy = true
	a.transError = ""

	ctx, cancel := context.WithCancel(context.Background())
	a.transMatchCancel = cancel
	svc := a.service
	srcLang := a.transSrcLang
	dstLang := a.transDstLang
	rawText := a.transSourceText

	applyDone := func(res gamedata.GlossaryMatchResult) {
		cancel()
		if a.transMatchSeq != seq {
			return
		}
		a.transMatchCancel = nil
		a.transMatchBusy = false
		a.transMatchedOnce = true
		a.transUsedFullIndex = res.UsedFullIndex
		a.transMissingTargetDB = res.MissingTargetDB
		a.transMatchMs = res.ElapsedMs
		a.transTermFilter = ""
		a.transGlossaryScroll.Y = 0

		items := make([]translatorTermItem, len(res.Terms))
		for i, term := range res.Terms {
			items[i] = translatorTermItem{Term: term, Selected: true}
		}
		a.transTerms = items
	}

	if a.win == nil {
		res := svc.MatchGlossaryTerms(ctx, rawText, srcLang, dstLang, 200)
		applyDone(res)
		return
	}
	go func() {
		res := svc.MatchGlossaryTerms(ctx, rawText, srcLang, dstLang, 200)
		a.dispatchUI(func() {
			applyDone(res)
		})
	}()
}

// StartTranslation 将当前原文与已勾选术语表提交给 AI 进行保格式流式翻译。
func (a *App) StartTranslation() {
	if strings.TrimSpace(a.transSourceText) == "" {
		a.transError = a.t("translator.err_empty_source")
		return
	}
	client := a.activeAIClient()
	if client == nil {
		a.transError = a.t("translator.ai_unconfigured")
		return
	}

	if a.transCancel != nil {
		a.transCancel()
		a.transCancel = nil
	}
	a.transSeq++
	seq := a.transSeq
	a.transBusy = true
	a.transError = ""
	a.transResultText = ""
	a.transStartedAt = time.Now()
	a.transResultScroll.Y = 0

	ctx, cancel := context.WithCancel(context.Background())
	a.transCancel = cancel
	req := ai.TranslateRequest{
		SourceText: a.transSourceText,
		SourceLang: a.transSrcLang,
		TargetLang: a.transDstLang,
		Terms:      a.selectedGlossaryTerms(),
	}

	if a.win == nil {
		res, err := ai.TranslateStream(ctx, client, req, func(delta string) {
			a.transResultText += delta
		})
		cancel()
		if a.transSeq == seq {
			a.transCancel = nil
			a.transBusy = false
			if err != nil && !errors.Is(err, context.Canceled) {
				a.transError = a.tf("translator.err_failed", "err", err.Error())
			} else if res != "" {
				a.transResultText = res
			}
		}
		return
	}

	batcher := newStreamDeltaBatcher(func(chunk string) {
		a.dispatchUI(func() {
			if a.transSeq == seq {
				a.transResultText += chunk
			}
		})
	})

	go func() {
		res, err := ai.TranslateStream(ctx, client, req, func(delta string) {
			batcher.Push(delta)
		})
		batcher.FlushAndClose()
		a.dispatchUI(func() {
			cancel()
			if a.transSeq != seq {
				return
			}
			a.transCancel = nil
			a.transBusy = false
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				a.transError = a.tf("translator.err_failed", "err", err.Error())
				return
			}
			if res != "" {
				a.transResultText = res
			}
		})
	}()
}

// StopTranslation 中止当前进行中的流式翻译请求。
func (a *App) StopTranslation() {
	if a.transCancel != nil {
		a.transCancel()
		a.transCancel = nil
	}
	a.transBusy = false
}

func (a *App) renderTranslatorView(c *ui.Context) {
	t := themeOf(c)
	kitPanel(c, a.panelRadius(c)).Fill().Children(func() {
		// 1. 顶部工具栏：语言方向选择（默认 日 → 中）+ AI 状态与清空
		a.renderTranslatorHeader(c)

		// 按需内联提示条（未配置 AI / 单服跨语提示 / 后台索引构建提示 / 错误）
		a.renderTranslatorBanners(c)

		// 2. 主工作区：上方左右双栏（原文输入 / 译文对照）+ 下方匹配术语表
		ui.Column(c).Grow(1).Shrink(1).FillWidth().MinHeight(0).Children(func() {
			// 上半区：原文与译文左右 50/50 并排
			ui.Row(c).Grow(1.15).Shrink(1).FillWidth().MinHeight(200).AlignItems(ui.Stretch).Children(func() {
				a.renderTranslatorSourcePane(c)
				kitSeparator(c, true).FillHeight()
				a.renderTranslatorResultPane(c)
			})

			kitSeparator(c, false)

			// 下半区：匹配术语表（默认全选、可逐条取消勾选与筛选）
			a.renderTranslatorGlossaryPane(c)
		})
	})

	_ = t
}

func (a *App) renderTranslatorHeader(c *ui.Context) {
	t := themeOf(c)
	langOpts := a.translatorLangOptions()

	ui.Row(c).FillWidth().Padding(10, 16).Gap(12).Justify(ui.SpaceBetween).AlignItems(ui.Center).
		BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Wrap().Grow(1).Shrink(1).Children(func() {
			ui.Text(c, a.t("translator.title")).FontSize(t.text.base).FontWeight(600).TextColor(t.foreground).SingleLine()

			// 源语言 ⇄ 目标语言组合控件
			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				prevSrc := a.transSrcLang
				if kitSelect(c, "trans-src-lang", &a.transSrcLang, langOpts, 96, 120, false) {
					if a.transSrcLang == a.transDstLang {
						a.transDstLang = prevSrc
					}
					a.transTerms = nil
					a.transMatchedOnce = false
				}
				if kitIconButton(c, "trans-swap-lang", icoSwap, a.t("translator.swap_langs"), btnOpts{variant: btnGhost, size: btnSizeSm}) {
					a.transSrcLang, a.transDstLang = a.transDstLang, a.transSrcLang
					a.transTerms = nil
					a.transMatchedOnce = false
				}
				prevDst := a.transDstLang
				if kitSelect(c, "trans-dst-lang", &a.transDstLang, langOpts, 96, 120, false) {
					if a.transDstLang == a.transSrcLang {
						a.transSrcLang = prevDst
					}
					a.transTerms = nil
					a.transMatchedOnce = false
				}
			})
		})

		ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			if a.isAIConfigured() {
				drawPill(c, a.cfg.AI.Model, pillNeutral)
			} else {
				if kitButton(c, "trans-go-settings", a.t("settings.ai_go_configure"), btnOpts{variant: btnOutline, size: btnSizeSm, icon: icoSettings}) {
					a.navigateTab(tabSettings)
				}
			}
			hasContent := a.transSourceText != "" || a.transResultText != "" || len(a.transTerms) > 0
			if kitButton(c, "trans-clear-all", a.t("common.clear"), btnOpts{variant: btnGhost, size: btnSizeSm, disabled: !hasContent || a.transBusy}) {
				a.transSourceText = ""
				a.transResultText = ""
				a.transTerms = nil
				a.transMatchedOnce = false
				a.transTermFilter = ""
				a.transError = ""
			}
		})
	})
}

func (a *App) renderTranslatorBanners(c *ui.Context) {
	t := themeOf(c)
	showSingleWarn := a.transMissingTargetDB && a.transMatchedOnce
	showIndexHint := a.isTextIndexPending() && !showSingleWarn
	if a.transError == "" && !showSingleWarn && !showIndexHint {
		return
	}
	ui.Column(c).FillWidth().Padding(8, 16, 0, 16).Gap(6).Children(func() {
		if a.transError != "" {
			kitAlert(c, toneDanger, a.transError)
		}
		if showSingleWarn {
			kitAlert(c, toneWarning, a.t("translator.single_client_warn"))
		} else if showIndexHint {
			kitBlock(c, ui.Row(c).FillWidth().Padding(7, 12).Gap(8).AlignItems(ui.Center), toneInfo).Children(func() {
				ui.Spinner(c).FontSize(iconSm).TextColor(t.primary)
				ui.Text(c, a.t("translator.index_building_hint")).FontSize(t.text.xs).Grow(1).Shrink(1)
			})
		}
	})
}

func (a *App) renderTranslatorSourcePane(c *ui.Context) {
	t := themeOf(c)
	charCnt := utf8.RuneCountInString(a.transSourceText)

	ui.Column(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Padding(10, 14, 12, 16).Gap(8).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
				ui.Text(c, a.t("translator.source_title")+" · "+a.translatorLangLabel(a.transSrcLang)).
					FontSize(t.text.xs).FontWeight(600).TextColor(t.subdued).SingleLine()
				numText(c, a.tf("translator.char_count", "count", formatInt(charCnt))).
					FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				if kitButton(c, "trans-paste-btn", a.t("translator.paste_btn"), btnOpts{variant: btnGhost, size: btnSizeXs, disabled: a.transBusy}) {
					if clip := c.ReadClipboard(); clip != "" {
						a.transSourceText = clip
						a.transError = ""
					}
				}
				matchLbl := a.t("translator.match_btn")
				if a.transMatchBusy {
					matchLbl = a.t("translator.matching")
				}
				if kitButton(c, "trans-match-btn", matchLbl, btnOpts{
					variant:  btnSecondary,
					size:     btnSizeSm,
					icon:     icoSearch,
					disabled: a.transMatchBusy || strings.TrimSpace(a.transSourceText) == "",
				}) {
					a.MatchTranslatorGlossary()
				}
			})
		})

		if kitTextArea(c, "trans-source-area", &a.transSourceText, kitTextAreaOpts{
			placeholder: a.t("translator.source_placeholder"),
			label:       a.t("translator.source_title"),
			disabled:    a.transBusy,
			fillHeight:  true,
		}).Changed() {
			a.transError = ""
		}
	})
}

func (a *App) renderTranslatorResultPane(c *ui.Context) {
	t := themeOf(c)
	copied := time.Now().Before(a.transCopiedUntil)

	ui.Column(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Padding(10, 16, 12, 14).Gap(8).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.t("translator.target_title")+" · "+a.translatorLangLabel(a.transDstLang)).
					FontSize(t.text.xs).FontWeight(600).TextColor(t.subdued).SingleLine()
				if a.transBusy {
					ui.Spinner(c).FontSize(iconSm).TextColor(t.primary)
					numTextf(c, "%.1fs", time.Since(a.transStartedAt).Seconds()).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				}
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				copyLbl := a.t("translator.copy_result")
				if copied {
					copyLbl = a.t("translator.copied")
				}
				if kitButton(c, "trans-copy-btn", copyLbl, btnOpts{
					variant:  btnOutline,
					size:     btnSizeSm,
					icon:     icoCopy,
					disabled: strings.TrimSpace(a.transResultText) == "",
				}) {
					c.WriteClipboard(a.transResultText)
					a.transCopiedUntil = time.Now().Add(2 * time.Second)
				}

				if a.transBusy {
					if kitButton(c, "trans-stop-btn", a.t("translator.stop_btn"), btnOpts{
						variant: btnDanger,
						size:    btnSizeSm,
						icon:    icoStop,
					}) {
						a.StopTranslation()
					}
				} else {
					if kitButton(c, "trans-run-btn", a.t("translator.translate_btn"), btnOpts{
						variant:  btnDefault,
						size:     btnSizeSm,
						icon:     icoTranslate,
						disabled: strings.TrimSpace(a.transSourceText) == "" || !a.isAIConfigured(),
					}) {
						a.StartTranslation()
					}
				}
			})
		})

		// 译文展示容器（与左侧输入框等高对齐、支持自由拖选复制）
		ui.Column(c).FillWidth().Grow(1).Shrink(1).Radius(t.radius.lg).Background(t.card).Border(hairline, t.border).Clip().Children(func() {
			switch {
			case a.transResultText != "":
				ui.Scroll(c.Key("trans-result-scroll")).TrackScroll(&a.transResultScroll).Grow(1).FillWidth().Children(func() {
					ui.Column(c).FillWidth().Padding(10, 12).Selectable().Children(func() {
						ui.Text(c, a.transResultText).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).FillWidth()
					})
				})
			case a.transBusy:
				kitLoading(c, a.t("translator.translating"), "")
			default:
				kitEmpty(c, icoTranslate, a.t("translator.result_empty_title"), a.t("translator.result_empty_desc"), nil)
			}
		})
	})
}

func (a *App) renderTranslatorGlossaryPane(c *ui.Context) {
	t := themeOf(c)
	total := len(a.transTerms)
	selectedCnt := a.countSelectedGlossaryTerms()

	ui.Column(c).Grow(0.85).Shrink(1).FillWidth().MinHeight(170).Children(func() {
		// 术语表工具条
		ui.Row(c).FillWidth().Padding(8, 16).Gap(10).Justify(ui.SpaceBetween).AlignItems(ui.Center).
			Background(t.card).BorderWidth(0, 0, hairline, 0).BorderColor(t.border).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Baseline).Children(func() {
				ui.Text(c, a.t("translator.glossary_title")).FontSize(t.text.xs).FontWeight(600).TextColor(t.foreground).SingleLine()
				if a.transMatchedOnce {
					numText(c, a.tf("translator.glossary_stats",
						"selected", strconv.Itoa(selectedCnt),
						"total", strconv.Itoa(total),
						"ms", formatElapsedMs(a.transMatchMs),
					)).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
				}
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				if total > 0 {
					ui.Box(c).Width(180).Children(func() {
						kitInput(c, "trans-term-filter", &a.transTermFilter, kitInputOpts{
							placeholder: a.t("translator.glossary_filter_placeholder"),
							label:       a.t("translator.glossary_filter_placeholder"),
							size:        btnSizeXs,
							leading:     icoSearch,
							clearable:   true,
						})
					})
					if kitButton(c, "trans-sel-all", a.t("translator.glossary_select_all"), btnOpts{variant: btnGhost, size: btnSizeXs, disabled: selectedCnt == total}) {
						for i := range a.transTerms {
							a.transTerms[i].Selected = true
						}
					}
					if kitButton(c, "trans-sel-none", a.t("translator.glossary_select_none"), btnOpts{variant: btnGhost, size: btnSizeXs, disabled: selectedCnt == 0}) {
						for i := range a.transTerms {
							a.transTerms[i].Selected = false
						}
					}
				}
			})
		})

		// 术语列表内容
		switch {
		case a.transMatchBusy:
			kitLoading(c, a.t("translator.matching"), "")
		case !a.transMatchedOnce:
			kitEmpty(c, icoTextSearch, a.t("translator.glossary_empty_title"), a.t("translator.glossary_empty_desc"), nil)
		case total == 0:
			kitEmpty(c, icoCheck, a.t("translator.glossary_none_found"), "", nil)
		default:
			kw := strings.ToLower(strings.TrimSpace(a.transTermFilter))
			ui.Scroll(c.Key("trans-glossary-scroll")).TrackScroll(&a.transGlossaryScroll).Grow(1).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					rowIdx := 0
					for i := range a.transTerms {
						item := &a.transTerms[i]
						if kw != "" &&
							!strings.Contains(strings.ToLower(item.Term.Source), kw) &&
							!strings.Contains(strings.ToLower(item.Term.Target), kw) &&
							!strings.Contains(strings.ToLower(item.Term.SheetName), kw) {
							continue
						}
						if rowIdx > 0 {
							kitSeparator(c, false).Margin(0, 16)
						}
						rowIdx++
						a.renderGlossaryRow(c, i, item)
					}
					if rowIdx == 0 {
						ui.Text(c, a.t("common.none")).FontSize(t.text.xs).TextColor(t.muted).Padding(20, 16).TextAlign(ui.Center).FillWidth()
					}
				})
			})
		}
	})
}

func (a *App) renderGlossaryRow(c *ui.Context, idx int, item *translatorTermItem) {
	t := themeOf(c)
	row := ui.Row(c.Key(fmt.Sprintf("trans-term-row-%d", idx))).FillWidth().Padding(6, 16).Gap(10).
		AlignItems(ui.Center).Transition(colorTransition(motionFast))
	if row.Hovered() {
		row.Background(t.tint(0.8))
	}
	row.Children(func() {
		kitCheckbox(c, fmt.Sprintf("trans-term-cb-%d", idx), &item.Selected, item.Term.Source)

		srcCol := t.foreground
		dstCol := t.primary
		if !item.Selected {
			srcCol = t.idle
			dstCol = t.idle
		}

		// 原文术语 → 目标译名
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Selectable().Children(func() {
			ui.Text(c, item.Term.Source).FontSize(t.text.xs).FontWeight(500).TextColor(srcCol).SingleLine().Shrink(1)
			ui.Icon(c, icoArrowRight).Size(iconXs, iconXs).Shrink(0).TextColor(t.muted)
			ui.Text(c, item.Term.Target).FontSize(t.text.xs).FontWeight(600).TextColor(dstCol).SingleLine().Grow(1).Shrink(1)
		})

		// 分类徽章 + 来源表 + 可选跳转详情
		ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
			drawPill(c, a.translatorCategoryLabel(item.Term.Category), pillNeutral)
			if item.Term.SheetName != "" {
				numText(c, item.Term.SheetName).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			}
			if item.Term.Occurrences > 1 {
				numTextf(c, "×%d", item.Term.Occurrences).FontSize(t.text.micro).TextColor(t.muted).SingleLine()
			}
			if item.Term.JumpKind != "" && item.Term.JumpID > 0 {
				tip := a.textSearchJumpTooltip(item.Term.JumpKind)
				if kitIconButton(c, fmt.Sprintf("trans-term-jump-%d", idx), icoExternalLink, tip, btnOpts{variant: btnGhost, size: btnSizeXs}) {
					a.inspectTextSearchHit(gamedata.TextSearchHit{
						JumpKind: item.Term.JumpKind,
						JumpID:   item.Term.JumpID,
					})
				}
			}
		})
	})
}
