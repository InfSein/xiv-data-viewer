package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Config 描述 OpenAI 兼容接口的连接参数。
type Config struct {
	BaseURL string
	APIKey  string
	Model   string
}

// Client 为纯 Go 零外部依赖的 OpenAI 兼容协议客户端，支持模型拉取、连通性测试、Function Calling 与 SSE 流式输出。
type Client struct {
	cfg        Config
	httpClient *http.Client
}

// NewClient 创建 AI 客户端实例（自动继承系统代理）。
func NewClient(cfg Config) *Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          16,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second,
	}
	return &Client{
		cfg: Config{
			BaseURL: strings.TrimSpace(cfg.BaseURL),
			APIKey:  strings.TrimSpace(cfg.APIKey),
			Model:   strings.TrimSpace(cfg.Model),
		},
		httpClient: &http.Client{Transport: transport},
	}
}

// WithHTTPClient 允许测试或调用方注入自定义 HTTP Client。
func (c *Client) WithHTTPClient(hc *http.Client) *Client {
	if hc != nil {
		c.httpClient = hc
	}
	return c
}

// EndpointURLs 将用户输入的任意格式 API 地址规范化为 models 与 chat/completions 完整 URL。
func EndpointURLs(rawBase string) (modelsURL, chatURL string, err error) {
	base := strings.TrimSpace(rawBase)
	if base == "" {
		return "", "", errors.New("API 地址不能为空")
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "https://" + base
	}
	u, parseErr := url.Parse(base)
	if parseErr != nil || u.Host == "" {
		return "", "", fmt.Errorf("API 地址格式无效: %q", rawBase)
	}

	path := strings.TrimRight(u.Path, "/")
	lowerPath := strings.ToLower(path)

	switch {
	case strings.HasSuffix(lowerPath, "/chat/completions"):
		prefix := path[:len(path)-len("/chat/completions")]
		uChat := *u
		uChat.Path = path
		uModels := *u
		uModels.Path = prefix + "/models"
		return uModels.String(), uChat.String(), nil

	case strings.HasSuffix(lowerPath, "/models"):
		prefix := path[:len(path)-len("/models")]
		uModels := *u
		uModels.Path = path
		uChat := *u
		uChat.Path = prefix + "/chat/completions"
		return uModels.String(), uChat.String(), nil

	case hasVersionPathSuffix(lowerPath):
		uModels := *u
		uModels.Path = path + "/models"
		uChat := *u
		uChat.Path = path + "/chat/completions"
		return uModels.String(), uChat.String(), nil

	default:
		// 仅填写域名根路径（如 https://api.openai.com 或 https://api.deepseek.com）时自动补全 /v1
		uModels := *u
		uModels.Path = path + "/v1/models"
		uChat := *u
		uChat.Path = path + "/v1/chat/completions"
		return uModels.String(), uChat.String(), nil
	}
}

func hasVersionPathSuffix(lowerPath string) bool {
	if lowerPath == "" {
		return false
	}
	for _, suf := range []string{"/v1", "/v2", "/v3", "/v4", "/openai", "/compatible-mode/v1", "/api/v1", "/api/v3", "/v1beta/openai"} {
		if strings.HasSuffix(lowerPath, suf) {
			return true
		}
	}
	// 若用户显式提供了任意深层子路径（如 /proxy/openai），不再强行补 /v1
	return strings.Count(lowerPath, "/") >= 2
}

// ToolDefinition 描述 OpenAI Function Calling 工具定义。
type ToolDefinition struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}

// FunctionDefinition 描述单个函数工具的名称、说明与 JSON Schema 参数。
type FunctionDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolCall 表示模型发出的一次工具调用请求。
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

// ToolCallFunction 包含工具名与 JSON 字符串参数。
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Message 表示对话上下文中的一条消息（system / user / assistant / tool）。
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	Name       string     `json:"name,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}

// ChatRequest 表示一次 Chat Completions 请求载荷。
type ChatRequest struct {
	Model       string           `json:"model"`
	Messages    []Message        `json:"messages"`
	Tools       []ToolDefinition `json:"tools,omitempty"`
	ToolChoice  any              `json:"tool_choice,omitempty"`
	Temperature *float64         `json:"temperature,omitempty"`
	MaxTokens   int              `json:"max_tokens,omitempty"`
	Stream      bool             `json:"stream,omitempty"`
}

// ChatResponse 表示一次完整（或流式聚合后）的对话响应。
type ChatResponse struct {
	Content          string
	ReasoningContent string
	ToolCalls        []ToolCall
	FinishReason     string
	Model            string
}

// StreamDelta 表示流式响应中的单步文本增量。
type StreamDelta struct {
	Content          string
	ReasoningContent string
}

// ConnectionTestResult 保存连接测试的耗时与返回摘要。
type ConnectionTestResult struct {
	Model      string
	LatencyMs  int64
	ReplyText  string
	ModelCount int
}

type apiErrorEnvelope struct {
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
	Message string `json:"message"`
}

func parseAPIError(status int, body []byte) error {
	trimmed := strings.TrimSpace(string(body))
	var env apiErrorEnvelope
	if json.Unmarshal(body, &env) == nil {
		if env.Error != nil && strings.TrimSpace(env.Error.Message) != "" {
			return fmt.Errorf("HTTP %d: %s", status, strings.TrimSpace(env.Error.Message))
		}
		if strings.TrimSpace(env.Message) != "" {
			return fmt.Errorf("HTTP %d: %s", status, strings.TrimSpace(env.Message))
		}
	}
	if len(trimmed) > 260 {
		trimmed = trimmed[:260] + "..."
	}
	if trimmed == "" {
		return fmt.Errorf("HTTP %d %s", status, http.StatusText(status))
	}
	return fmt.Errorf("HTTP %d: %s", status, trimmed)
}

func (c *Client) applyAuthHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}
}

// FetchModels 请求 OpenAI 兼容接口的 /models 端点获取可用模型 ID 列表。
func (c *Client) FetchModels(ctx context.Context) ([]string, error) {
	modelsURL, _, err := EndpointURLs(c.cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	models, status, fetchErr := c.fetchModelsFromURL(ctx, modelsURL)
	// 若自动补了 /v1/models 返回 404，回退尝试直接 <base>/models
	if fetchErr != nil && status == http.StatusNotFound && strings.Contains(modelsURL, "/v1/models") {
		alt := strings.Replace(modelsURL, "/v1/models", "/models", 1)
		if altModels, _, altErr := c.fetchModelsFromURL(ctx, alt); altErr == nil {
			return altModels, nil
		}
	}
	return models, fetchErr
}

func (c *Client) fetchModelsFromURL(ctx context.Context, endpoint string) ([]string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	c.applyAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("请求模型列表失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("读取模型列表响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, parseAPIError(resp.StatusCode, body)
	}

	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("解析模型列表 JSON 失败: %w", err)
	}

	seen := make(map[string]struct{}, len(parsed.Data)+len(parsed.Models))
	var out []string
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id != "" {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				out = append(out, id)
			}
		}
	}
	for _, item := range parsed.Models {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = strings.TrimSpace(item.Name)
		}
		if id != "" {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out, resp.StatusCode, nil
}

// TestConnection 验证 API 地址、密钥与所选模型的连通性。
// 若已指定模型，直接发送极简对话请求验证模型可用性；若未指定模型，则验证模型列表接口连通性。
func (c *Client) TestConnection(ctx context.Context) (*ConnectionTestResult, error) {
	started := time.Now()
	if c.cfg.Model == "" {
		models, err := c.FetchModels(ctx)
		if err != nil {
			return nil, err
		}
		return &ConnectionTestResult{
			LatencyMs:  time.Since(started).Milliseconds(),
			ModelCount: len(models),
		}, nil
	}

	req := ChatRequest{
		Model: c.cfg.Model,
		Messages: []Message{
			{Role: "user", Content: "Reply with OK only."},
		},
		MaxTokens: 16,
	}
	resp, err := c.ChatCompletion(ctx, req)
	if err != nil {
		// 部分新推理模型不接受 max_tokens 参数，去除后重试一次
		if strings.Contains(strings.ToLower(err.Error()), "max_tokens") {
			req.MaxTokens = 0
			resp, err = c.ChatCompletion(ctx, req)
		}
	}
	if err != nil {
		return nil, err
	}
	usedModel := resp.Model
	if usedModel == "" {
		usedModel = c.cfg.Model
	}
	return &ConnectionTestResult{
		Model:     usedModel,
		LatencyMs: time.Since(started).Milliseconds(),
		ReplyText: strings.TrimSpace(resp.Content),
	}, nil
}

// ChatCompletion 执行一次非流式 Chat Completions 调用。
func (c *Client) ChatCompletion(ctx context.Context, reqBody ChatRequest) (*ChatResponse, error) {
	reqBody.Stream = false
	if reqBody.Model == "" {
		reqBody.Model = c.cfg.Model
	}
	if reqBody.Model == "" {
		return nil, errors.New("未指定 AI 模型")
	}
	_, chatURL, err := EndpointURLs(c.cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, chatURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	c.applyAuthHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求 AI 服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("读取 AI 响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, body)
	}
	return decodeNonStreamChatResponse(body)
}

// ChatCompletionStream 执行 SSE 流式 Chat Completions 调用，实时推送文本增量并自动聚合完整工具调用。
// 若远端网关忽略 stream=true 而直接返回普通 JSON，自动透明兼容解析。
func (c *Client) ChatCompletionStream(ctx context.Context, reqBody ChatRequest, onDelta func(StreamDelta)) (*ChatResponse, error) {
	reqBody.Stream = true
	if reqBody.Model == "" {
		reqBody.Model = c.cfg.Model
	}
	if reqBody.Model == "" {
		return nil, errors.New("未指定 AI 模型")
	}
	_, chatURL, err := EndpointURLs(c.cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, chatURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	c.applyAuthHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream, application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求 AI 服务失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		return nil, parseAPIError(resp.StatusCode, body)
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		if err != nil {
			return nil, fmt.Errorf("读取 AI 响应失败: %w", err)
		}
		parsed, err := decodeNonStreamChatResponse(body)
		if err != nil {
			return nil, err
		}
		if onDelta != nil && (parsed.Content != "" || parsed.ReasoningContent != "") {
			onDelta(StreamDelta{Content: parsed.Content, ReasoningContent: parsed.ReasoningContent})
		}
		return parsed, nil
	}

	return readSSEChatStream(ctx, resp.Body, onDelta)
}

type nonStreamChatPayload struct {
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role             string     `json:"role"`
			Content          string     `json:"content"`
			ReasoningContent string     `json:"reasoning_content"`
			ToolCalls        []ToolCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
}

func decodeNonStreamChatResponse(body []byte) (*ChatResponse, error) {
	var parsed nonStreamChatPayload
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("解析 AI 响应 JSON 失败: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, errors.New("AI 响应中未包含有效候选结果")
	}
	ch := parsed.Choices[0]
	return &ChatResponse{
		Content:          ch.Message.Content,
		ReasoningContent: ch.Message.ReasoningContent,
		ToolCalls:        ch.Message.ToolCalls,
		FinishReason:     ch.FinishReason,
		Model:            parsed.Model,
	}, nil
}

type sseChatChunk struct {
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Delta        struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
			ToolCalls        []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
}

func readSSEChatStream(ctx context.Context, r io.Reader, onDelta func(StreamDelta)) (*ChatResponse, error) {
	reader := bufio.NewReaderSize(r, 32*1024)
	var (
		contentBuf   strings.Builder
		reasoningBuf strings.Builder
		finishReason string
		modelName    string
		tcByIdx      = make(map[int]*ToolCall)
		maxTCIdx     = -1
		rawFallback  bytes.Buffer
		sawSSE       bool
	)

	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			trimmed := strings.TrimSpace(line)
			if !sawSSE && rawFallback.Len() < 1<<20 {
				rawFallback.WriteString(line)
			}
			if strings.HasPrefix(trimmed, "data:") {
				sawSSE = true
				data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
				if data == "" {
					continue
				}
				if data == "[DONE]" {
					break
				}
				var chunk sseChatChunk
				if uErr := json.Unmarshal([]byte(data), &chunk); uErr != nil {
					continue
				}
				if chunk.Model != "" {
					modelName = chunk.Model
				}
				if len(chunk.Choices) == 0 {
					continue
				}
				ch := chunk.Choices[0]
				if ch.FinishReason != "" {
					finishReason = ch.FinishReason
				}
				if ch.Delta.Content != "" || ch.Delta.ReasoningContent != "" {
					contentBuf.WriteString(ch.Delta.Content)
					reasoningBuf.WriteString(ch.Delta.ReasoningContent)
					if onDelta != nil {
						onDelta(StreamDelta{
							Content:          ch.Delta.Content,
							ReasoningContent: ch.Delta.ReasoningContent,
						})
					}
				}
				for _, tcDelta := range ch.Delta.ToolCalls {
					idx := tcDelta.Index
					if idx < 0 {
						idx = 0
					}
					if idx > maxTCIdx {
						maxTCIdx = idx
					}
					tc := tcByIdx[idx]
					if tc == nil {
						tc = &ToolCall{Type: "function"}
						tcByIdx[idx] = tc
					}
					if tcDelta.ID != "" {
						tc.ID = tcDelta.ID
					}
					if tcDelta.Type != "" {
						tc.Type = tcDelta.Type
					}
					if tcDelta.Function.Name != "" {
						tc.Function.Name += tcDelta.Function.Name
					}
					if tcDelta.Function.Arguments != "" {
						tc.Function.Arguments += tcDelta.Function.Arguments
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("读取流式响应中断: %w", err)
		}
	}

	// 若未检测到任何 data: 行，尝试把整段内容作为普通 JSON 解析
	if !sawSSE && rawFallback.Len() > 0 {
		parsed, err := decodeNonStreamChatResponse(rawFallback.Bytes())
		if err == nil {
			if onDelta != nil && (parsed.Content != "" || parsed.ReasoningContent != "") {
				onDelta(StreamDelta{Content: parsed.Content, ReasoningContent: parsed.ReasoningContent})
			}
			return parsed, nil
		}
	}

	var toolCalls []ToolCall
	if maxTCIdx >= 0 {
		for i := 0; i <= maxTCIdx; i++ {
			if tc, ok := tcByIdx[i]; ok && tc != nil && tc.Function.Name != "" {
				if tc.ID == "" {
					tc.ID = fmt.Sprintf("call_%d", i)
				}
				toolCalls = append(toolCalls, *tc)
			}
		}
	}

	return &ChatResponse{
		Content:          contentBuf.String(),
		ReasoningContent: reasoningBuf.String(),
		ToolCalls:        toolCalls,
		FinishReason:     finishReason,
		Model:            modelName,
	}, nil
}
