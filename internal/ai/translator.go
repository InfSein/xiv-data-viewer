package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
)

// TranslateRequest 描述一次保格式、带官方术语表的翻译任务。
type TranslateRequest struct {
	SourceText string
	SourceLang string // "zh" | "ja" | "en"
	TargetLang string // "zh" | "ja" | "en"
	Terms      []gamedata.GlossaryTerm
}

func translationLangDisplayName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "ja", "jp":
		return "日语 (Japanese)"
	case "en":
		return "英语 (English)"
	default:
		return "简体中文 (Simplified Chinese)"
	}
}

// BuildTranslationMessages 构造带官方术语表约束与严格保格式指令的翻译消息序列。
func BuildTranslationMessages(req TranslateRequest) []Message {
	srcName := translationLangDisplayName(req.SourceLang)
	dstName := translationLangDisplayName(req.TargetLang)

	systemPrompt := fmt.Sprintf(`你是一位精通《最终幻想14》（FINAL FANTASY XIV）国服与国际服官方本地化规范的专业翻译专家。
你的任务是将用户提供的 %s 文本精准、自然地翻译为 %s。

必须严格遵守以下规则：
1. 【术语对齐】下方提供了从游戏客户端数据中提取并经用户确认的官方术语表。原文中出现的术语必须严格采用术语表中指定的译名，不得擅自改译或省略。
2. 【严格保留格式】必须 100%% 保留原文中的所有排版与标记语法结构，严禁破坏、丢失、增删或转义任何标记：
   - Markdown 语法：标题（#）、加粗（**...**）、斜体（*...*）、删除线（~~...~~）、行内代码与代码块（`+"`"+` / `+"```"+`）、引用（>）、列表（- / 1.）、表格（| ... |）、链接（[文本](URL) 仅翻译文本，绝不修改 URL）。
   - BBCode 语法：[b]...[/b]、[i]...[/i]、[u]...[/u]、[s]...[/s]、[color=...]...[/color]、[size=...]...[/size]、[url=...]...[/url]、[img]...[/img]、[quote]...[/quote]、[collapse=...]...[/collapse]、[list][*]...[/list]、[align=...]...[/align] 等全部标签名称、属性参数与闭合配对必须保持原样，仅翻译标签内部的可读文字（如 [collapse=标题] 可翻译标题文字，但保留标签格式）。
   - HTML 标签、占位符（如 {0}、%%s、<value>）、缩进、空行与换行结构必须原样保留。
3. 【纯净输出】仅输出翻译后的最终文本本身，不要添加任何前言、注释、术语解释或外层代码块包裹。`, srcName, dstName)

	var userBuf strings.Builder
	if len(req.Terms) > 0 {
		userBuf.WriteString("【已确认官方术语表（请严格遵循）】\n")
		for _, term := range req.Terms {
			src := strings.TrimSpace(term.Source)
			dst := strings.TrimSpace(term.Target)
			if src == "" || dst == "" {
				continue
			}
			if term.SheetName != "" {
				fmt.Fprintf(&userBuf, "- %s => %s (%s)\n", src, dst, term.SheetName)
			} else {
				fmt.Fprintf(&userBuf, "- %s => %s\n", src, dst)
			}
		}
		userBuf.WriteString("\n")
	}
	userBuf.WriteString("【待翻译原文】\n")
	userBuf.WriteString(req.SourceText)

	return []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userBuf.String()},
	}
}

// TranslateStream 流式执行术语翻译，通过 onDelta 实时回调译文增量。
func TranslateStream(ctx context.Context, client *Client, req TranslateRequest, onDelta func(string)) (string, error) {
	if client == nil {
		return "", fmt.Errorf("AI 客户端未初始化")
	}
	if strings.TrimSpace(req.SourceText) == "" {
		return "", fmt.Errorf("请输入待翻译原文")
	}
	temp := 0.2
	resp, err := client.ChatCompletionStream(ctx, ChatRequest{
		Messages:    BuildTranslationMessages(req),
		Temperature: &temp,
	}, func(d StreamDelta) {
		if d.Content != "" && onDelta != nil {
			onDelta(d.Content)
		}
	})
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}
