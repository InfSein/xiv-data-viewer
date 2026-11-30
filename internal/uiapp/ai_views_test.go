package uiapp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/ai"
	"github.com/InfSein/xiv-explorer/internal/config"
	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
	"github.com/egoist/mygo/ui"
)

func TestAISettingsTranslatorAndAssistantViews(t *testing.T) {
	dataDir := t.TempDir()
	app := newZHApp(t, dataDir)
	defer app.Close()

	// 准备最小内存业务数据仓库
	foodRow := make(sqpack.Row, 95)
	foodRow[30] = 101
	actRow := make(sqpack.Row, 10)
	actRow[4] = 844
	actRow[5] = 48
	actRow[6] = 501
	actRow[7] = 1800
	itFoodRow := make(sqpack.Row, 20)
	itFoodRow[1] = 27
	itFoodRow[2] = true
	itFoodRow[3] = 8
	itFoodRow[4] = 105
	itFoodRow[5] = 10
	itFoodRow[6] = 132

	store := &gamedata.Store{
		HasCN:        true,
		HasGlobal:    true,
		CNVersion:    "7.58",
		ItemsPrimary: map[int]sqpack.Row{44100: foodRow},
		ItemActions:  map[int]sqpack.Row{101: actRow},
		ItemFoods:    map[int]sqpack.Row{501: itFoodRow},
		ItemSummaries: []gamedata.ItemSummary{
			{
				ID:           44100,
				NameCn:       "莫古力炖菜",
				NameZh:       "莫古力炖菜",
				NameJa:       "モーグリシチュー",
				NameEn:       "Moogle Stew",
				ItemLevel:    710,
				CategoryID:   46,
				CategoryName: "餐食",
				CanBeHQ:      true,
			},
		},
		Duties: []gamedata.DutyEntry{
			{
				ID:     900,
				NameCn: "永恒女王回忆战",
				NameZh: "永恒女王回忆战",
				NameJa: "極エターナルクイーン討滅戦",
				NameEn: "The Minstrel's Ballad: Sphene's Burden",
			},
		},
	}
	svc := gamedata.NewService(store)
	st := svc.GetSystemStatus()
	app.service = svc
	app.status = &st
	app.mode = modeReady

	// 启动模拟 OpenAI 兼容服务器
	var lastPromptSent string
	chatTurn := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o"},{"id":"deepseek-chat"}]}`))
		case "/v1/chat/completions":
			var req ai.ChatRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			for _, m := range req.Messages {
				if m.Role == "user" {
					lastPromptSent = m.Content
				}
			}
			if !req.Stream {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"model":"gpt-4o","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}]}`))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			// 区分术语翻译与智能助手请求
			if len(req.Tools) == 0 {
				fmt.Fprint(w, `data: {"model":"gpt-4o","choices":[{"delta":{"content":"[b]永恒女王回忆战[/b] 推荐料理。"},"finish_reason":"stop"}]}`+"\n\n")
				fmt.Fprint(w, "data: [DONE]\n\n")
				return
			}
			chatTurn++
			if chatTurn == 1 {
				fmt.Fprint(w, `data: {"model":"gpt-4o","choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"search_items","arguments":"{\"filter\":\"food\",\"min_ilvl\":690,\"stat_keyword\":\"暴击\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
				fmt.Fprint(w, "data: [DONE]\n\n")
				return
			}
			fmt.Fprint(w, `data: {"model":"gpt-4o","choices":[{"delta":{"content":"### 690+ 暴击食物\n\n| 名称 | 品级 |\n|---|---|\n| **莫古力炖菜** | 710 |"},"finish_reason":"stop"}]}`+"\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	app.aiClientFactory = func(cfg ai.Config) *ai.Client {
		return ai.NewClient(cfg).WithHTTPClient(srv.Client())
	}

	tt := ui.NewTester(app.View, 1366, 768)

	// 1. 左侧栏应展示「术语翻译」与「智能助手」
	if !tt.HasText("术语翻译") || !tt.HasText("智能助手") {
		t.Fatalf("侧边栏缺少 AI 工具菜单项")
	}

	// 2. 设置页 AI 配置：拉取模型、测试连接并持久化保存
	app.navigateTab(tabSettings)
	app.draftAIBaseURL = srv.URL
	app.draftAIAPIKey = "sk-test"
	tt.Frame()
	if !tt.HasText("AI 服务配置") {
		t.Fatalf("设置页未渲染 AI 服务配置区块")
	}
	app.FetchAIModels()
	if len(app.aiFetchedModels) != 2 || app.draftAIModel == "" {
		t.Fatalf("获取模型列表失败: models=%v draft=%q err=%q", app.aiFetchedModels, app.draftAIModel, app.aiConfigError)
	}
	app.draftAIModel = "gpt-4o"
	app.TestAIConnection()
	if app.aiConfigError != "" || !strings.Contains(app.aiConfigNotice, "连接成功") {
		t.Fatalf("测试连接失败: notice=%q err=%q", app.aiConfigNotice, app.aiConfigError)
	}
	app.SaveAIConfig(app.draftAIBaseURL, app.draftAIAPIKey, app.draftAIModel)
	loadedCfg, err := config.LoadAppConfig(dataDir)
	if err != nil || loadedCfg.AI.Model != "gpt-4o" || loadedCfg.AI.APIKey != "sk-test" {
		t.Fatalf("AI 配置未正确持久化: %+v err=%v", loadedCfg.AI, err)
	}

	// 3. 术语翻译：默认 日→中，匹配术语、取消勾选一项后提交翻译
	app.navigateTab(tabTranslator)
	tt.Frame()
	if app.transSrcLang != "ja" || app.transDstLang != "zh" {
		t.Fatalf("术语翻译默认语言应为 日→中，实际: %s->%s", app.transSrcLang, app.transDstLang)
	}
	app.transSourceText = "[b]極エターナルクイーン討滅戦[/b]でモーグリシチューを食べる。"
	app.MatchTranslatorGlossary()
	tt.Frame()
	if len(app.transTerms) != 2 {
		t.Fatalf("期望匹配到 2 条游戏术语，实际 %d: %+v", len(app.transTerms), app.transTerms)
	}
	// 取消勾选莫古力炖菜
	for i := range app.transTerms {
		if app.transTerms[i].Term.Source == "モーグリシチュー" {
			app.transTerms[i].Selected = false
		}
	}
	app.StartTranslation()
	tt.Frame()
	if app.transError != "" || !strings.Contains(app.transResultText, "[b]永恒女王回忆战[/b]") {
		t.Fatalf("术语翻译输出异常: result=%q err=%q", app.transResultText, app.transError)
	}
	if strings.Contains(lastPromptSent, "莫古力炖菜") || !strings.Contains(lastPromptSent, "永恒女王回忆战") {
		t.Fatalf("取消勾选的术语不应提交给 AI: prompt=%q", lastPromptSent)
	}

	// 4. 智能助手：触发多轮工具调用并渲染 Markdown 表格，同时验证最小视口 1024×640
	app.navigateTab(tabAssistant)
	tt.Frame()
	if !tt.HasText("列举 690 以上品级且能够增加暴击的食物") {
		t.Fatalf("智能助手空态示例问题未渲染")
	}
	app.SendAssistantPrompt("列举690以上品级且能够增加暴击的食物")
	tt.Frame()
	if len(app.assistMessages) != 2 || len(app.assistMessages[1].Traces) != 1 {
		t.Fatalf("智能助手消息或工具轨迹异常: %+v", app.assistMessages)
	}
	if !tt.HasText("莫古力炖菜") || !tt.HasText("710") {
		t.Fatalf("智能助手 Markdown 表格回答未正确渲染")
	}

	ttMin := ui.NewTester(app.View, 1024, 640)
	if !ttMin.HasText("智能助手") {
		t.Fatalf("最小视口 1024×640 下智能助手渲染异常")
	}
}

func TestMarkdownStreamingAllPrefixesNoHang(t *testing.T) {
	// 覆盖所有可能触发流式半截边界的 Markdown 语法（含单 #、### 无空格、#### 四级标题、#数字ID、表格、代码块、列表、加粗与反引号）
	sample := `# 标题一
## 二级标题
### 三级标题
#### 四级标题
#29140 连续剑

| 技能名 | ID | 职业 | 数值 | 说明 |
|---|---|---|---|---|
| **连环计** Chain Stratagem | 29716 | 学者 | 10% | 若目标处于` + "`防御`" + `状态，则减半 |
| 连续剑 Relentless Rush | 29140 | 绝枪战士 | 10% | #注释测试 |

### 补充说明
- 第一条要点
* 第二条要点
• 第三条要点
1. 有序项一
> 引用段落
---
` + "```text\n# code line\n```" + `
****` + "``" + `末尾纯文本`

	toks := lightTokens()
	runes := []rune(sample)
	for i := 1; i <= len(runes); i++ {
		prefix := string(runes[:i])
		blocks := parseMarkdownBlocks(prefix)
		for _, b := range blocks {
			if b.text != "" {
				_ = parseInlineMarkdownSpans(b.text, toks, toks.foreground, toks.text.sm)
			}
			for _, row := range b.rows {
				for _, cell := range row {
					_ = parseInlineMarkdownSpans(cell, toks, toks.foreground, toks.text.xs)
				}
			}
		}
	}
}
