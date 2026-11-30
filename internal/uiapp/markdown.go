package uiapp

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type mdBlockKind uint8

const (
	mdParagraph mdBlockKind = iota
	mdHeading
	mdBullet
	mdOrdered
	mdQuote
	mdCode
	mdTable
	mdRule
)

type mdBlock struct {
	kind   mdBlockKind
	level  int // heading 1..3
	marker string
	text   string
	lang   string
	rows   [][]string // table rows (rows[0] 为表头)
}

// parseMarkdownBlocks 将智能助手输出的常见 Markdown 文本解析为块级渲染节点（支持标题、列表、表格、引用与代码块）。
func parseMarkdownBlocks(raw string) []mdBlock {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	var blocks []mdBlock

	i := 0
	for i < len(lines) {
		startI := i
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			i++
			continue
		}

		// 1. 围栏代码块 ```
		if strings.HasPrefix(trimmed, "```") {
			lang := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			i++
			var codeLines []string
			for i < len(lines) {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					i++
					break
				}
				codeLines = append(codeLines, lines[i])
				i++
			}
			blocks = append(blocks, mdBlock{
				kind: mdCode,
				lang: lang,
				text: strings.Join(codeLines, "\n"),
			})
			continue
		}

		// 2. 分割线 --- / *** / ___
		if isMarkdownRule(trimmed) {
			blocks = append(blocks, mdBlock{kind: mdRule})
			i++
			continue
		}

		// 3. 标题 # .. ######（支持 1~6 级）
		if lvl, title, ok := splitMarkdownHeading(trimmed); ok {
			blocks = append(blocks, mdBlock{
				kind:  mdHeading,
				level: lvl,
				text:  title,
			})
			i++
			continue
		}

		// 4. Markdown 表格（当前行含 | 且下一行为对齐分隔行 |---|---）
		if strings.Contains(trimmed, "|") && i+1 < len(lines) && isMarkdownTableSeparator(lines[i+1]) {
			var rows [][]string
			rows = append(rows, splitMarkdownTableRow(trimmed))
			i += 2 // 跳过分隔行
			for i < len(lines) {
				rowTrim := strings.TrimSpace(lines[i])
				if rowTrim == "" || !strings.Contains(rowTrim, "|") {
					break
				}
				rows = append(rows, splitMarkdownTableRow(rowTrim))
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdTable, rows: rows})
			continue
		}

		// 5. 引用块 >
		if strings.HasPrefix(trimmed, ">") {
			var qLines []string
			for i < len(lines) {
				lt := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(lt, ">") {
					break
				}
				qLines = append(qLines, strings.TrimSpace(strings.TrimPrefix(lt, ">")))
				i++
			}
			blocks = append(blocks, mdBlock{kind: mdQuote, text: strings.Join(qLines, "\n")})
			continue
		}

		// 6. 无序列表 - / * / •
		if body, ok := splitMarkdownBullet(trimmed); ok {
			blocks = append(blocks, mdBlock{kind: mdBullet, text: body})
			i++
			continue
		}

		// 7. 有序列表 1. / 2.
		if marker, body, ok := splitOrderedListItem(trimmed); ok {
			blocks = append(blocks, mdBlock{kind: mdOrdered, marker: marker, text: body})
			i++
			continue
		}

		// 8. 普通段落（第一行无条件消费，后续行遇到空行或明确的新块起始再中断，杜绝流式半截语法导致死循环）
		var para []string
		for i < len(lines) {
			lt := strings.TrimSpace(lines[i])
			if len(para) > 0 {
				if lt == "" || strings.HasPrefix(lt, "```") || isMarkdownRule(lt) ||
					strings.HasPrefix(lt, ">") {
					break
				}
				if _, _, ok := splitMarkdownHeading(lt); ok {
					break
				}
				if _, ok := splitMarkdownBullet(lt); ok {
					break
				}
				if _, _, ok := splitOrderedListItem(lt); ok {
					break
				}
				if strings.Contains(lt, "|") && i+1 < len(lines) && isMarkdownTableSeparator(lines[i+1]) {
					break
				}
			}
			para = append(para, lt)
			i++
		}
		if len(para) > 0 {
			blocks = append(blocks, mdBlock{kind: mdParagraph, text: strings.Join(para, "\n")})
		}
		// 硬保底：确保外层循环索引在任何异常输入下都严格前进
		if i == startI {
			i++
		}
	}
	return blocks
}

func isMarkdownRule(trimmed string) bool {
	return trimmed == "---" || trimmed == "***" || trimmed == "___"
}

func splitMarkdownHeading(trimmed string) (int, string, bool) {
	if !strings.HasPrefix(trimmed, "#") {
		return 0, "", false
	}
	lvl := 0
	for lvl < len(trimmed) && lvl < 6 && trimmed[lvl] == '#' {
		lvl++
	}
	if lvl > 0 && lvl < len(trimmed) && trimmed[lvl] == ' ' {
		return lvl, strings.TrimSpace(trimmed[lvl+1:]), true
	}
	return 0, "", false
}

func splitMarkdownBullet(trimmed string) (string, bool) {
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
		return strings.TrimSpace(trimmed[2:]), true
	}
	if strings.HasPrefix(trimmed, "• ") {
		return strings.TrimSpace(strings.TrimPrefix(trimmed, "• ")), true
	}
	return "", false
}

func isMarkdownTableSeparator(line string) bool {
	s := strings.TrimSpace(line)
	if !strings.Contains(s, "-") || !strings.Contains(s, "|") {
		return false
	}
	for _, r := range s {
		if r != '|' && r != '-' && r != ':' && r != ' ' && r != '\t' {
			return false
		}
	}
	return true
}

func splitMarkdownTableRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

func splitOrderedListItem(trimmed string) (marker, body string, ok bool) {
	dot := strings.IndexByte(trimmed, '.')
	if dot <= 0 || dot > 4 || dot+1 >= len(trimmed) || trimmed[dot+1] != ' ' {
		return "", "", false
	}
	for i := 0; i < dot; i++ {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return "", "", false
		}
	}
	return trimmed[:dot+1], strings.TrimSpace(trimmed[dot+2:]), true
}

// parseInlineMarkdownSpans 解析行内 **加粗** 与 `代码` 片段用于原生 RichText 渲染。
func parseInlineMarkdownSpans(text string, t uiTokens, baseColor ui.Color, baseSize float32) []ui.Span {
	if !strings.Contains(text, "**") && !strings.Contains(text, "`") {
		return []ui.Span{{Text: text, Color: baseColor, Size: baseSize}}
	}
	var spans []ui.Span
	i := 0
	n := len(text)
	var plain strings.Builder
	flushPlain := func() {
		if plain.Len() > 0 {
			spans = append(spans, ui.Span{Text: plain.String(), Color: baseColor, Size: baseSize})
			plain.Reset()
		}
	}
	for i < n {
		if i+1 < n && text[i] == '*' && text[i+1] == '*' {
			end := strings.Index(text[i+2:], "**")
			if end > 0 {
				flushPlain()
				spans = append(spans, ui.Span{
					Text:   text[i+2 : i+2+end],
					Color:  t.foreground,
					Weight: 600,
					Size:   baseSize,
				})
				i = i + 2 + end + 2
				continue
			}
		}
		if text[i] == '`' {
			end := strings.IndexByte(text[i+1:], '`')
			if end > 0 {
				flushPlain()
				spans = append(spans, ui.Span{
					Text:       text[i+1 : i+1+end],
					Color:      t.infoText,
					Background: t.accentSoft,
					Radius:     t.radius.sm,
					PaddingX:   4,
					PaddingY:   1,
					Weight:     500,
					Size:       max(t.text.micro, baseSize-0.5),
				})
				i = i + 1 + end + 1
				continue
			}
		}
		plain.WriteByte(text[i])
		i++
	}
	flushPlain()
	if len(spans) == 0 {
		return []ui.Span{{Text: text, Color: baseColor, Size: baseSize}}
	}
	return spans
}

func renderMarkdownInlineText(c *ui.Context, text string, t uiTokens, baseColor ui.Color, baseSize float32) {
	spans := parseInlineMarkdownSpans(text, t, baseColor, baseSize)
	if len(spans) == 1 && spans[0].Weight == 0 && spans[0].Background.A == 0 {
		ui.Text(c, spans[0].Text).FontSize(baseSize).LineHeight(lineProse).TextColor(baseColor).FontFeatures("tnum").FillWidth()
		return
	}
	ui.RichText(c, spans...).FontSize(baseSize).LineHeight(lineProse).FontFeatures("tnum").FillWidth()
}

// renderAssistantMarkdownBlocks 使用已解析好的 Markdown 块列表执行原生渲染（供缓存复用，零重复解析开销）。
func renderAssistantMarkdownBlocks(c *ui.Context, raw string, blocks []mdBlock) {
	t := themeOf(c)
	if len(blocks) == 0 {
		ui.Text(c, raw).FontSize(t.text.sm).LineHeight(lineProse).TextColor(t.foreground).FillWidth()
		return
	}

	ui.Column(c).FillWidth().Gap(8).Children(func() {
		for _, blk := range blocks {
			switch blk.kind {
			case mdHeading:
				fs := t.text.base
				padTop := float32(6)
				if blk.level == 1 {
					fs = t.text.xl
					padTop = 8
				} else if blk.level >= 3 {
					fs = t.text.sm
					padTop = 4
				}
				ui.Box(c).FillWidth().Padding(padTop, 0, 0, 0).Children(func() {
					renderMarkdownInlineText(c, blk.text, t, t.foreground, fs)
				})

			case mdRule:
				kitSeparator(c, false).Margin(4, 0)

			case mdQuote:
				kitBlock(c, ui.Column(c).FillWidth().Padding(8, 12).Border(hairline, t.border), toneCard).Children(func() {
					renderMarkdownInlineText(c, blk.text, t, t.subdued, t.text.xs)
				})

			case mdCode:
				kitCard(c, ui.Column(c).FillWidth().Padding(10, 12).Gap(4), toneCard).Children(func() {
					if blk.lang != "" {
						ui.Text(c, blk.lang).FontSize(t.text.micro).FontWeight(500).TextColor(t.muted)
					}
					ui.Text(c, blk.text).FontSize(t.text.xs).LineHeight(lineProse).TextColor(t.foreground).FontFeatures("tnum").FillWidth()
				})

			case mdBullet:
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Padding(0, 0, 0, 4).Children(func() {
					ui.Box(c).Padding(7, 0, 0, 0).Shrink(0).Children(func() {
						ui.Box(c).Size(4, 4).Radius(t.radius.full).Background(t.muted)
					})
					ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						renderMarkdownInlineText(c, blk.text, t, t.foreground, t.text.sm)
					})
				})

			case mdOrdered:
				ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Start).Padding(0, 0, 0, 2).Children(func() {
					numText(c, blk.marker).FontSize(t.text.xs).FontWeight(600).TextColor(t.muted).Padding(2, 0, 0, 0).Shrink(0)
					ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						renderMarkdownInlineText(c, blk.text, t, t.foreground, t.text.sm)
					})
				})

			case mdTable:
				renderMarkdownTable(c, blk.rows, t)

			default:
				renderMarkdownInlineText(c, blk.text, t, t.foreground, t.text.sm)
			}
		}
	})
}

func renderMarkdownTable(c *ui.Context, rows [][]string, t uiTokens) {
	if len(rows) == 0 {
		return
	}
	colCount := 0
	for _, r := range rows {
		if len(r) > colCount {
			colCount = len(r)
		}
	}
	if colCount == 0 {
		return
	}
	if colCount > 12 {
		colCount = 12
	}

	kitCard(c, ui.Column(c).FillWidth().Clip(), toneOutline).Children(func() {
		for ri, row := range rows {
			if ri > 0 {
				kitSeparator(c, false)
			}
			bg := t.background
			fg := t.foreground
			fw := 400
			if ri == 0 {
				bg = t.card
				fg = t.subdued
				fw = 600
			}
			ui.Row(c).FillWidth().Background(bg).Padding(7, 10).Gap(10).AlignItems(ui.Start).Children(func() {
				for ci := 0; ci < colCount; ci++ {
					cell := ""
					if ci < len(row) {
						cell = row[ci]
					}
					ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						if ri == 0 {
							ui.Text(c, cell).FontSize(t.text.xs).FontWeight(fw).TextColor(fg).FontFeatures("tnum").FillWidth()
						} else {
							renderMarkdownInlineText(c, cell, t, fg, t.text.xs)
						}
					})
				}
			})
		}
	})
}
