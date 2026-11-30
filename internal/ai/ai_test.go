package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/InfSein/xiv-explorer/internal/gamedata"
	"github.com/InfSein/xiv-explorer/internal/sqpack"
)

func TestEndpointURLs(t *testing.T) {
	cases := []struct {
		in         string
		wantModels string
		wantChat   string
	}{
		{"https://api.openai.com", "https://api.openai.com/v1/models", "https://api.openai.com/v1/chat/completions"},
		{"https://api.openai.com/v1/", "https://api.openai.com/v1/models", "https://api.openai.com/v1/chat/completions"},
		{"https://openrouter.ai/api/v1", "https://openrouter.ai/api/v1/models", "https://openrouter.ai/api/v1/chat/completions"},
		{"https://example.com/v1/chat/completions", "https://example.com/v1/models", "https://example.com/v1/chat/completions"},
		{"http://127.0.0.1:11434/v1", "http://127.0.0.1:11434/v1/models", "http://127.0.0.1:11434/v1/chat/completions"},
	}
	for _, tc := range cases {
		m, c, err := EndpointURLs(tc.in)
		if err != nil {
			t.Fatalf("EndpointURLs(%q) unexpected err: %v", tc.in, err)
		}
		if m != tc.wantModels || c != tc.wantChat {
			t.Errorf("EndpointURLs(%q) = (%q, %q), want (%q, %q)", tc.in, m, c, tc.wantModels, tc.wantChat)
		}
	}
}

func TestClientModelsTestAndStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			http.Error(w, `{"error":{"message":"invalid api key"}}`, http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o"},{"id":"deepseek-chat"},{"id":"gpt-4o"}]}`))
		case "/v1/chat/completions":
			var req ChatRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if !req.Stream {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"model":"gpt-4o","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}]}`))
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			chunks := []string{
				`{"model":"gpt-4o","choices":[{"delta":{"content":"[b]暗影"}}]}`,
				`{"model":"gpt-4o","choices":[{"delta":{"content":"之逆焰[/b]"},"finish_reason":"stop"}]}`,
			}
			for _, ch := range chunks {
				fmt.Fprintf(w, "data: %s\n\n", ch)
				if flusher != nil {
					flusher.Flush()
				}
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, APIKey: "test-key", Model: "gpt-4o"}).WithHTTPClient(srv.Client())

	models, err := client.FetchModels(context.Background())
	if err != nil {
		t.Fatalf("FetchModels failed: %v", err)
	}
	if len(models) != 2 || models[0] != "deepseek-chat" || models[1] != "gpt-4o" {
		t.Fatalf("unexpected models: %v", models)
	}

	res, err := client.TestConnection(context.Background())
	if err != nil {
		t.Fatalf("TestConnection failed: %v", err)
	}
	if res.Model != "gpt-4o" || res.ReplyText != "OK" {
		t.Fatalf("unexpected TestConnection result: %+v", res)
	}

	var streamed strings.Builder
	translated, err := TranslateStream(context.Background(), client, TranslateRequest{
		SourceText: "[b]漆黒のヴィランズ[/b]",
		SourceLang: "ja",
		TargetLang: "zh",
		Terms: []gamedata.GlossaryTerm{
			{Source: "漆黒のヴィランズ", Target: "暗影之逆焰", SheetName: "ExVersion"},
		},
	}, func(delta string) {
		streamed.WriteString(delta)
	})
	if err != nil {
		t.Fatalf("TranslateStream failed: %v", err)
	}
	if translated != "[b]暗影之逆焰[/b]" || streamed.String() != "[b]暗影之逆焰[/b]" {
		t.Fatalf("unexpected translation: full=%q streamed=%q", translated, streamed.String())
	}
}

func makeMockAssistantService() *gamedata.Service {
	// 构造含 710 品级暴击食物、PvP 受伤加重技能与成就的最小内存 Store
	foodRow := make(sqpack.Row, 95)
	foodRow[30] = 101 // ItemAction
	foodRow[32] = 0

	itemActionRow := make(sqpack.Row, 10)
	itemActionRow[4] = 844 // food action type
	itemActionRow[5] = 48  // well fed status
	itemActionRow[6] = 501 // ItemFood ID
	itemActionRow[7] = 1800

	itemFoodRow := make(sqpack.Row, 20)
	itemFoodRow[0] = 3  // EXP +3%
	itemFoodRow[1] = 27 // Critical Hit
	itemFoodRow[2] = true
	itemFoodRow[3] = 8
	itemFoodRow[4] = 105
	itemFoodRow[5] = 10
	itemFoodRow[6] = 132

	st := &gamedata.Store{
		HasCN:     true,
		CNVersion: "7.58",
		ItemsPrimary: map[int]sqpack.Row{
			44100: foodRow,
		},
		ItemActions: map[int]sqpack.Row{
			101: itemActionRow,
		},
		ItemFoods: map[int]sqpack.Row{
			501: itemFoodRow,
		},
		ItemSummaries: []gamedata.ItemSummary{
			{
				ID:           44100,
				NameCn:       "莫古力特制暴击炖菜",
				NameZh:       "莫古力特制暴击炖菜",
				NameJa:       "モーグリシチュー",
				NameEn:       "Moogle Stew",
				ItemLevel:    710,
				CategoryID:   46,
				CategoryName: "餐食",
				CanBeHQ:      true,
				IsTradable:   true,
			},
		},
		ItemSummaryByID: map[int]gamedata.ItemSummary{
			44100: {
				ID:           44100,
				NameCn:       "莫古力特制暴击炖菜",
				ItemLevel:    710,
				CategoryID:   46,
				CategoryName: "餐食",
			},
		},
		Actions: []gamedata.JobActionEntry{
			{
				ID:           29515,
				NameCn:       "缩地奇袭",
				NameZh:       "缩地奇袭",
				NameJa:       "縮地",
				NameEn:       "Shukuchi",
				ClassJobID:   30,
				ClassJobName: "忍者",
				IsPvP:        true,
				Description:  "对目标发动物理攻击，并附加受伤加重状态，使其受到的伤害提高10%。",
			},
		},
		Achievements: []gamedata.AchievementEntry{
			{
				ID:            3501,
				NameCn:        "斗兽奇弈大师",
				DescriptionCn: "完成斗兽奇弈高段第二盘对局。",
				Points:        10,
			},
		},
	}
	return gamedata.NewService(st)
}

func TestAssistantAgentToolLoop(t *testing.T) {
	svc := makeMockAssistantService()
	turn := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ChatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		turn++
		w.Header().Set("Content-Type", "text/event-stream")
		if turn == 1 {
			// 第 1 轮：流式下发 tool_call（分片推送参数）
			fmt.Fprint(w, `data: {"model":"gpt-4o","choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_food","type":"function","function":{"name":"search_items","arguments":"{\"filter\":\"food\","}}]}}]}`+"\n\n")
			fmt.Fprint(w, `data: {"model":"gpt-4o","choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"min_ilvl\":690,\"stat_keyword\":\"暴击\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		// 核验工具返回结果已带入第二轮上下文
		foundFood := false
		for _, m := range req.Messages {
			if m.Role == "tool" && strings.Contains(m.Content, "莫古力特制暴击炖菜") {
				foundFood = true
			}
		}
		if !foundFood {
			http.Error(w, `{"error":{"message":"tool output missing expected food"}}`, http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `data: {"model":"gpt-4o","choices":[{"delta":{"content":"找到 1 款 690 以上暴击食物：**莫古力特制暴击炖菜**（iLv 710）。"},"finish_reason":"stop"}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	client := NewClient(Config{BaseURL: srv.URL, APIKey: "k", Model: "gpt-4o"}).WithHTTPClient(srv.Client())
	agent := NewAssistantAgent(client, svc, "zh")

	var startedTools, finishedTools int
	res, err := agent.Ask(context.Background(), []Message{
		{Role: "user", Content: "列举690以上品级且能够增加暴击的食物"},
	}, AssistantCallbacks{
		OnToolStart: func(tr ToolTrace) { startedTools++ },
		OnToolDone:  func(tr ToolTrace) { finishedTools++ },
	})
	if err != nil {
		t.Fatalf("AssistantAgent.Ask failed: %v", err)
	}
	if startedTools != 1 || finishedTools != 1 || len(res.ToolTraces) != 1 {
		t.Fatalf("expected 1 tool trace, got start=%d done=%d traces=%d", startedTools, finishedTools, len(res.ToolTraces))
	}
	if !strings.Contains(res.Content, "莫古力特制暴击炖菜") {
		t.Fatalf("unexpected final answer: %q", res.Content)
	}
}
