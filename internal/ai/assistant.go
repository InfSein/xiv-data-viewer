package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
)

// ToolTrace 记录助手在回答过程中执行的一次数据工具调用状态，供界面折叠展示。
type ToolTrace struct {
	ID         string
	Name       string
	Args       string
	Summary    string
	Done       bool
	Failed     bool
	DurationMs int64
}

// AssistantCallbacks 定义智能助手在多轮工具执行与流式回答期间的实时回调。
type AssistantCallbacks struct {
	OnToolStart    func(trace ToolTrace)
	OnToolDone     func(trace ToolTrace)
	OnContentDelta func(delta string)
}

// AssistantResult 汇总一次智能助手完整响应（包含最终文本、工具调用轨迹与耗时）。
type AssistantResult struct {
	Content    string
	ToolTraces []ToolTrace
	DurationMs int64
}

// AssistantAgent 驱动支持多轮 Tool Calling 与流式输出的 FF14 智能数据助手。
type AssistantAgent struct {
	client   *Client
	registry *ToolRegistry
	appLang  string
	maxSteps int
}

// NewAssistantAgent 创建智能助手实例。
func NewAssistantAgent(client *Client, svc *gamedata.Service, appLang string) *AssistantAgent {
	return &AssistantAgent{
		client:   client,
		registry: NewToolRegistry(svc),
		appLang:  appLang,
		maxSteps: 12,
	}
}

func (a *AssistantAgent) buildSystemPrompt() string {
	langHint := "请使用简体中文回答（若用户使用其他语言提问，则优先跟随用户语言）。"
	switch strings.ToLower(strings.TrimSpace(a.appLang)) {
	case "ja":
		langHint = "基本的には日本語で回答してください（ユーザーが別の言語で質問した場合は、質問の言語に合わせてください）。"
	case "en":
		langHint = "Answer in English by default (or match the user's question language if they ask in another language)."
	}

	versionNote := ""
	if a.registry != nil && a.registry.svc != nil {
		st := a.registry.svc.GetSystemStatus()
		var parts []string
		if st.HasCN {
			parts = append(parts, "国服 v"+st.CNVersion)
		}
		if st.HasGlobal {
			parts = append(parts, "国际服 v"+st.GlobalVersion)
		}
		if len(parts) > 0 {
			versionNote = "当前已挂载本地只读客户端：" + strings.Join(parts, " / ") + "。"
		}
	}

	return fmt.Sprintf(`你是 FFXIV Explorer 客户端内置的《最终幻想14》智能数据助手。%s
你拥有通过工具实时查询本地游戏客户端全部数据的只读权限。%s

核心工作准则：
1. 【事实绝对优先】所有游戏数值、道具属性、技能效果、成就条件、副本与底层表关联必须通过调用工具从本地客户端实时获取，严禁凭记忆猜测或编造不存在的数据。如果某项数据在客户端中未查到，请如实说明。
2. 【高效选择工具】
   - 查食物/爆发药/装备及属性加成（如“690以上品级且增加暴击的食物”）→ 优先使用 search_items，传入 filter="food"、min_ilvl、stat_keyword，单次即可获得全部完整数值。
   - 查技能/PvP技能效果（如“哪些PvP技能提供受伤加重”）→ 优先使用 search_actions，传入 mode="pvp"、desc_keyword="受伤加重"，如需进一步核对状态名可用 query_exd_sheet 查 Status 表。
   - 查成就关联或新玩法/特殊玩法（如“斗兽奇弈高段第二盘关联了哪些成就”）→ 可组合使用 search_achievements、search_full_text（精确词用英文双引号包裹）、list_exd_sheets（发现 XBM* 等底层表）和 query_exd_sheet（交叉核对 Achievement 表的 Type/Data 与玩法表行 ID）以得出 100%% 准确的关联。
   - 查单件物品配方/采集/商店/任务等完整来源 → 先搜 ID 再用 get_item_detail。
   - 遇到任何未直接封装的底层玩法数据 → 使用 list_exd_sheets + query_exd_sheet 直接读取原始 EXD 表。
3. 【清晰排版】回答应条理清晰、重点突出；列举多项同类数据（如食物清单、技能清单、成就列表）时优先使用简洁的 Markdown 表格或要点列表，并给出关键 ID、品级、属性数值、职业或解锁条件。`, versionNote, langHint)
}

// Ask 在已有对话历史（仅 user / assistant 文本轮次）基础上执行多轮工具调用并流式生成最终答复。
func (a *AssistantAgent) Ask(ctx context.Context, history []Message, cb AssistantCallbacks) (*AssistantResult, error) {
	if a.client == nil {
		return nil, fmt.Errorf("请先在「设置 → AI 服务配置」中配置 API 地址、API Key 和模型")
	}
	started := time.Now()
	messages := make([]Message, 0, len(history)+2)
	messages = append(messages, Message{Role: "system", Content: a.buildSystemPrompt()})
	for _, m := range history {
		if m.Role == "user" || m.Role == "assistant" {
			messages = append(messages, Message{Role: m.Role, Content: m.Content})
		}
	}

	tools := a.registry.Definitions()
	var traces []ToolTrace
	var finalContent strings.Builder

	for step := 0; step < a.maxSteps; step++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// 流式调用模型：若模型直接回复正文则实时推送；若模型发出 tool_calls 则静默收集参数后执行工具
		resp, err := a.client.ChatCompletionStream(ctx, ChatRequest{
			Messages: messages,
			Tools:    tools,
		}, func(d StreamDelta) {
			if d.Content != "" {
				finalContent.WriteString(d.Content)
				if cb.OnContentDelta != nil {
					cb.OnContentDelta(d.Content)
				}
			}
		})
		if err != nil {
			return nil, err
		}

		if len(resp.ToolCalls) == 0 {
			content := resp.Content
			if content == "" {
				content = finalContent.String()
			}
			return &AssistantResult{
				Content:    content,
				ToolTraces: traces,
				DurationMs: time.Since(started).Milliseconds(),
			}, nil
		}

		// 记录本轮模型的工具调用消息
		messages = append(messages, Message{
			Role:      "assistant",
			Content:   resp.Content,
			ToolCalls: resp.ToolCalls,
		})

		// 依次执行全部工具调用，向 UI 实时反馈进度
		for _, tc := range resp.ToolCalls {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			tr := ToolTrace{
				ID:   tc.ID,
				Name: tc.Function.Name,
				Args: strings.TrimSpace(tc.Function.Arguments),
			}
			if cb.OnToolStart != nil {
				cb.OnToolStart(tr)
			}

			tStart := time.Now()
			outJSON, summary, execErr := a.registry.Execute(ctx, tc.Function.Name, tc.Function.Arguments)
			tr.DurationMs = time.Since(tStart).Milliseconds()
			tr.Done = true
			tr.Summary = summary
			tr.Failed = execErr != nil
			traces = append(traces, tr)
			if cb.OnToolDone != nil {
				cb.OnToolDone(tr)
			}

			messages = append(messages, Message{
				Role:       "tool",
				Name:       tc.Function.Name,
				ToolCallID: tc.ID,
				Content:    outJSON,
			})
		}
	}

	// 达到最大工具轮次时，做一次无工具的总结收敛，确保给用户完整结论
	resp, err := a.client.ChatCompletionStream(ctx, ChatRequest{
		Messages: append(messages, Message{
			Role:    "user",
			Content: "请根据以上工具已查询到的全部数据，直接整理并给出最终回答。",
		}),
	}, func(d StreamDelta) {
		if d.Content != "" {
			finalContent.WriteString(d.Content)
			if cb.OnContentDelta != nil {
				cb.OnContentDelta(d.Content)
			}
		}
	})
	if err != nil {
		return nil, err
	}
	content := resp.Content
	if content == "" {
		content = finalContent.String()
	}
	return &AssistantResult{
		Content:    content,
		ToolTraces: traces,
		DurationMs: time.Since(started).Milliseconds(),
	}, nil
}
