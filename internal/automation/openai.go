package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// OpenAIConfig 配置 OpenAI-compatible /chat/completions 服务。
type OpenAIConfig struct {
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
	Timeout    time.Duration // HTTPClient 为 nil 时生效，默认 60s
}

// OpenAIConfigFromEnv 从环境变量读取配置：优先 FYNEUI_AI_*，其次 OPENAI_*。
// BaseURL 默认 https://api.openai.com/v1；Model 必须显式配置。
func OpenAIConfigFromEnv() OpenAIConfig {
	get := func(keys ...string) string {
		for _, k := range keys {
			if v := strings.TrimSpace(os.Getenv(k)); v != "" {
				return v
			}
		}
		return ""
	}
	base := get("FYNEUI_AI_BASE_URL", "OPENAI_BASE_URL")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	return OpenAIConfig{
		BaseURL: base,
		APIKey:  get("FYNEUI_AI_API_KEY", "OPENAI_API_KEY"),
		Model:   get("FYNEUI_AI_MODEL", "OPENAI_MODEL"),
	}
}

// OpenAIProvider 是纯标准库实现的 OpenAI-compatible ChatProvider。
type OpenAIProvider struct {
	cfg    OpenAIConfig
	client *http.Client
}

// NewOpenAIProvider 校验配置并创建 Provider。
func NewOpenAIProvider(cfg OpenAIConfig) (*OpenAIProvider, error) {
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com/v1"
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, Errorf("ASSISTANT_CONFIG", "模型接口地址必须是 http(s) URL：%q", cfg.BaseURL)
	}
	cfg.Model = strings.TrimSpace(cfg.Model)
	if cfg.Model == "" {
		return nil, Errorf("ASSISTANT_CONFIG", "缺少模型名称，请设置 FYNEUI_AI_MODEL（或 OPENAI_MODEL）")
	}
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	if cfg.HTTPClient == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = 60 * time.Second
		}
		cfg.HTTPClient = &http.Client{Timeout: timeout}
	}
	return &OpenAIProvider{cfg: cfg, client: cfg.HTTPClient}, nil
}

// Model 返回当前配置的模型名。
func (p *OpenAIProvider) Model() string {
	if p == nil {
		return ""
	}
	return p.cfg.Model
}

// BaseURL 返回当前配置的接口地址。
func (p *OpenAIProvider) BaseURL() string {
	if p == nil {
		return ""
	}
	return p.cfg.BaseURL
}

type openAIChatRequest struct {
	Model      string           `json:"model"`
	Messages   []ChatMessage    `json:"messages"`
	Tools      []ToolDefinition `json:"tools,omitempty"`
	ToolChoice string           `json:"tool_choice,omitempty"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message      ChatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Error json.RawMessage `json:"error"`
}

// Chat 调用 {BaseURL}/chat/completions 并解析助手消息与 tool_calls。
func (p *OpenAIProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if p == nil {
		return ChatResponse{}, Errorf("ASSISTANT_CONFIG", "模型 Provider 为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	endpoint := p.chatEndpoint()
	body := openAIChatRequest{
		Model:    p.cfg.Model,
		Messages: req.Messages,
		Tools:    req.Tools,
	}
	if len(req.Tools) > 0 {
		body.ToolChoice = "auto"
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return ChatResponse{}, Errorf("ASSISTANT_REQUEST_FAILED", "编码模型请求失败：%v", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return ChatResponse{}, Errorf("ASSISTANT_REQUEST_FAILED", "构造模型请求失败：%v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if p.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	}
	resp, err := p.client.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return ChatResponse{}, Errorf("ASSISTANT_CANCELED", "模型请求已取消：%v", ctx.Err())
		}
		return ChatResponse{}, Errorf("ASSISTANT_REQUEST_FAILED", "请求模型服务失败：%v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return ChatResponse{}, Errorf("ASSISTANT_REQUEST_FAILED", "读取模型响应失败：%v", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := extractProviderErrorMessage(raw)
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		if len(msg) > 400 {
			msg = msg[:400] + "…"
		}
		if msg == "" {
			msg = resp.Status
		}
		return ChatResponse{}, Errorf("ASSISTANT_HTTP_ERROR", "模型服务返回 HTTP %d：%s", resp.StatusCode, msg)
	}
	var parsed openAIChatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ChatResponse{}, Errorf("ASSISTANT_BAD_RESPONSE", "解析模型响应失败：%v", err)
	}
	if len(parsed.Error) > 0 && string(parsed.Error) != "null" {
		if msg := extractProviderErrorMessage(raw); msg != "" {
			return ChatResponse{}, Errorf("ASSISTANT_PROVIDER_ERROR", "模型服务返回错误：%s", msg)
		}
	}
	if len(parsed.Choices) == 0 {
		return ChatResponse{}, Errorf("ASSISTANT_BAD_RESPONSE", "模型响应缺少 choices")
	}
	choice := parsed.Choices[0]
	if choice.Message.Role == "" {
		choice.Message.Role = "assistant"
	}
	return ChatResponse{
		Message:      choice.Message,
		FinishReason: choice.FinishReason,
	}, nil
}

func (p *OpenAIProvider) chatEndpoint() string {
	base := strings.TrimRight(p.cfg.BaseURL, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "/chat/completions"
}

func extractProviderErrorMessage(raw []byte) string {
	var env struct {
		Error json.RawMessage `json:"error"`
		Msg   string          `json:"message"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return ""
	}
	if len(env.Error) > 0 && string(env.Error) != "null" {
		var obj struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(env.Error, &obj); err == nil && strings.TrimSpace(obj.Message) != "" {
			return strings.TrimSpace(obj.Message)
		}
		var s string
		if err := json.Unmarshal(env.Error, &s); err == nil && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return strings.TrimSpace(env.Msg)
}

var _ ChatProvider = (*OpenAIProvider)(nil)

func (c OpenAIConfig) String() string {
	return fmt.Sprintf("model=%s base=%s key=%s", c.Model, c.BaseURL, maskSecret(c.APIKey))
}

func maskSecret(s string) string {
	if s == "" {
		return "<未配置>"
	}
	return "<已配置>"
}
