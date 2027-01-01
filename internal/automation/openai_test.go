package automation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOpenAIProviderRequestAndResponse(t *testing.T) {
	var (
		mu        sync.Mutex
		gotPath   string
		gotAuth   string
		gotCT     string
		gotBody   map[string]any
		gotMethod string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		gotPath, gotAuth, gotCT, gotMethod = r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.Method
		_ = json.Unmarshal(raw, &gotBody)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_9","type":"function","function":{"name":"ui_list_pages","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`))
	}))
	defer srv.Close()

	provider, err := NewOpenAIProvider(OpenAIConfig{
		BaseURL: srv.URL + "/v1/",
		APIKey:  "sk-test-secret",
		Model:   "demo-model",
	})
	if err != nil {
		t.Fatalf("创建 Provider 失败：%v", err)
	}
	if provider.Model() != "demo-model" || provider.BaseURL() != srv.URL+"/v1/" {
		t.Fatalf("Model/BaseURL 异常：%s %s", provider.Model(), provider.BaseURL())
	}
	resp, err := provider.Chat(context.Background(), ChatRequest{
		Messages: []ChatMessage{
			{Role: "system", Content: "你是助手"},
			{Role: "user", Content: "列出页面"},
		},
		Tools: []ToolDefinition{{
			Type: "function",
			Function: ToolFunctionSchema{
				Name:        "ui_list_pages",
				Description: "列出页面",
				Parameters:  map[string]any{"type": "object", "properties": map[string]any{}},
			},
		}},
	})
	if err != nil {
		t.Fatalf("Chat 失败：%v", err)
	}
	if resp.FinishReason != "tool_calls" || len(resp.Message.ToolCalls) != 1 {
		t.Fatalf("响应解析异常：%+v", resp)
	}
	tc := resp.Message.ToolCalls[0]
	if tc.ID != "call_9" || tc.Type != "function" || tc.Function.Name != "ui_list_pages" || tc.Function.Arguments != "{}" {
		t.Fatalf("tool_calls 解析异常：%+v", tc)
	}

	mu.Lock()
	defer mu.Unlock()
	if gotMethod != http.MethodPost || gotPath != "/v1/chat/completions" {
		t.Fatalf("请求路径/方法异常：%s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer sk-test-secret" {
		t.Fatalf("Authorization 头异常：%q", gotAuth)
	}
	if !strings.HasPrefix(gotCT, "application/json") {
		t.Fatalf("Content-Type 异常：%q", gotCT)
	}
	if gotBody["model"] != "demo-model" || gotBody["tool_choice"] != "auto" {
		t.Fatalf("请求体模型或 tool_choice 异常：%#v", gotBody)
	}
	msgs, _ := gotBody["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("messages 数量异常：%#v", gotBody["messages"])
	}
	tools, _ := gotBody["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("tools 数量异常：%#v", gotBody["tools"])
	}
	toolObj, _ := tools[0].(map[string]any)
	fn, _ := toolObj["function"].(map[string]any)
	if toolObj["type"] != "function" || fn["name"] != "ui_list_pages" || fn["parameters"] == nil {
		t.Fatalf("工具 schema 序列化异常：%#v", toolObj)
	}
}

func TestOpenAIProviderNoKeyAndEndpointForms(t *testing.T) {
	var authHeader string
	var seenPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		seenPath = r.URL.Path
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"你好"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()

	// 完整 /chat/completions 地址不应被重复拼接。
	provider, err := NewOpenAIProvider(OpenAIConfig{BaseURL: srv.URL + "/custom/chat/completions", Model: "local"})
	if err != nil {
		t.Fatal(err)
	}
	if provider.chatEndpoint() != srv.URL+"/custom/chat/completions" {
		t.Fatalf("完整端点地址处理异常：%s", provider.chatEndpoint())
	}
	resp, err := provider.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message.Content != "你好" || authHeader != "" {
		t.Fatalf("无密钥请求或响应异常：%+v auth=%q", resp, authHeader)
	}
	if seenPath != "/custom/chat/completions" {
		t.Fatalf("实际请求路径异常：%s", seenPath)
	}

	// 无工具时不应发送 tools 与 tool_choice 字段。
	var body map[string]any
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv2.Close()
	p2, err := NewOpenAIProvider(OpenAIConfig{BaseURL: srv2.URL, Model: "m2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p2.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["tools"]; ok {
		t.Fatalf("无工具时不应发送 tools：%#v", body)
	}
	if _, ok := body["tool_choice"]; ok {
		t.Fatalf("无工具时不应发送 tool_choice：%#v", body)
	}
}

func TestOpenAIProviderErrorsAndConfig(t *testing.T) {
	if _, err := NewOpenAIProvider(OpenAIConfig{Model: "  "}); asstErrorCode(t, err) != "ASSISTANT_CONFIG" {
		t.Fatalf("缺少模型应返回 ASSISTANT_CONFIG：%v", err)
	}
	for _, bad := range []string{"ftp://example.com", "://bad", "https://", "not a url"} {
		if _, err := NewOpenAIProvider(OpenAIConfig{BaseURL: bad, Model: "m"}); asstErrorCode(t, err) != "ASSISTANT_CONFIG" {
			t.Fatalf("非法 BaseURL %q 应返回 ASSISTANT_CONFIG：%v", bad, err)
		}
	}
	p, err := NewOpenAIProvider(OpenAIConfig{Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	if p.BaseURL() != "https://api.openai.com/v1" || p.chatEndpoint() != "https://api.openai.com/v1/chat/completions" {
		t.Fatalf("默认 BaseURL 异常：%s -> %s", p.BaseURL(), p.chatEndpoint())
	}
	if p.client.Timeout != 60*time.Second {
		t.Fatalf("默认超时应为 60s，实际 %v", p.client.Timeout)
	}

	t.Run("http error with provider message", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
		}))
		defer srv.Close()
		provider, _ := NewOpenAIProvider(OpenAIConfig{BaseURL: srv.URL, Model: "m"})
		_, err := provider.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if code := asstErrorCode(t, err); code != "ASSISTANT_HTTP_ERROR" {
			t.Fatalf("HTTP 错误码异常：%s", code)
		}
		if !strings.Contains(err.Error(), "invalid api key") || !strings.Contains(err.Error(), "401") {
			t.Fatalf("HTTP 错误应包含状态码与错误信息：%v", err)
		}
	})

	t.Run("http error with string/fallback error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":"upstream down"}`))
		}))
		defer srv.Close()
		provider, _ := NewOpenAIProvider(OpenAIConfig{BaseURL: srv.URL, Model: "m"})
		_, err := provider.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if code := asstErrorCode(t, err); code != "ASSISTANT_HTTP_ERROR" || !strings.Contains(err.Error(), "upstream down") {
			t.Fatalf("字符串错误解析异常：%v", err)
		}
	})

	t.Run("invalid json and missing choices", func(t *testing.T) {
		for _, body := range []string{`not-json`, `{"choices":[]}`, `{"choices":null}`} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			provider, _ := NewOpenAIProvider(OpenAIConfig{BaseURL: srv.URL, Model: "m"})
			_, err := provider.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
			srv.Close()
			if code := asstErrorCode(t, err); code != "ASSISTANT_BAD_RESPONSE" {
				t.Fatalf("响应 %q 应返回 ASSISTANT_BAD_RESPONSE，实际 %s (%v)", body, code, err)
			}
		}
	})

	t.Run("200 with error payload", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"error":{"message":"model overloaded"},"choices":[]}`))
		}))
		defer srv.Close()
		provider, _ := NewOpenAIProvider(OpenAIConfig{BaseURL: srv.URL, Model: "m"})
		_, err := provider.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if code := asstErrorCode(t, err); code != "ASSISTANT_PROVIDER_ERROR" || !strings.Contains(err.Error(), "model overloaded") {
			t.Fatalf("Provider 错误解析异常：%s %v", code, err)
		}
	})

	t.Run("transport error and canceled context", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		url := srv.URL
		srv.Close()
		provider, _ := NewOpenAIProvider(OpenAIConfig{BaseURL: url, Model: "m", Timeout: 2 * time.Second})
		_, err := provider.Chat(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if code := asstErrorCode(t, err); code != "ASSISTANT_REQUEST_FAILED" {
			t.Fatalf("连接失败应返回 ASSISTANT_REQUEST_FAILED：%s %v", code, err)
		}

		slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer slow.Close()
		p2, _ := NewOpenAIProvider(OpenAIConfig{BaseURL: slow.URL, Model: "m"})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = p2.Chat(ctx, ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if code := asstErrorCode(t, err); code != "ASSISTANT_CANCELED" {
			t.Fatalf("取消上下文应返回 ASSISTANT_CANCELED：%s %v", code, err)
		}
	})

	t.Run("nil provider", func(t *testing.T) {
		var nilProvider *OpenAIProvider
		_, err := nilProvider.Chat(context.Background(), ChatRequest{})
		if code := asstErrorCode(t, err); code != "ASSISTANT_CONFIG" {
			t.Fatalf("nil Provider 应返回 ASSISTANT_CONFIG：%v", err)
		}
	})
}

func TestOpenAIConfigFromEnv(t *testing.T) {
	clear := func(t *testing.T) {
		t.Helper()
		for _, k := range []string{
			"FYNEUI_AI_BASE_URL", "FYNEUI_AI_API_KEY", "FYNEUI_AI_MODEL",
			"OPENAI_BASE_URL", "OPENAI_API_KEY", "OPENAI_MODEL",
		} {
			t.Setenv(k, "")
		}
	}

	t.Run("defaults", func(t *testing.T) {
		clear(t)
		cfg := OpenAIConfigFromEnv()
		if cfg.BaseURL != "https://api.openai.com/v1" || cfg.Model != "" || cfg.APIKey != "" {
			t.Fatalf("默认环境配置异常：%+v", cfg)
		}
	})

	t.Run("openai fallback", func(t *testing.T) {
		clear(t)
		t.Setenv("OPENAI_BASE_URL", "http://127.0.0.1:11434/v1")
		t.Setenv("OPENAI_API_KEY", "openai-key")
		t.Setenv("OPENAI_MODEL", "qwen-local")
		cfg := OpenAIConfigFromEnv()
		if cfg.BaseURL != "http://127.0.0.1:11434/v1" || cfg.APIKey != "openai-key" || cfg.Model != "qwen-local" {
			t.Fatalf("OPENAI_* 回退配置异常：%+v", cfg)
		}
	})

	t.Run("fyneui precedence", func(t *testing.T) {
		clear(t)
		t.Setenv("OPENAI_BASE_URL", "http://old/v1")
		t.Setenv("OPENAI_API_KEY", "old-key")
		t.Setenv("OPENAI_MODEL", "old-model")
		t.Setenv("FYNEUI_AI_BASE_URL", " http://new/v1 ")
		t.Setenv("FYNEUI_AI_API_KEY", " new-key ")
		t.Setenv("FYNEUI_AI_MODEL", " new-model ")
		cfg := OpenAIConfigFromEnv()
		if cfg.BaseURL != "http://new/v1" || cfg.APIKey != "new-key" || cfg.Model != "new-model" {
			t.Fatalf("FYNEUI_AI_* 应优先并去除空白：%+v", cfg)
		}
		if cfg.String() == "" || strings.Contains(cfg.String(), "new-key") || !strings.Contains(cfg.String(), "已配置") {
			t.Fatalf("配置摘要不应泄露密钥：%q", cfg.String())
		}
		empty := OpenAIConfig{}
		if !strings.Contains(empty.String(), "未配置") {
			t.Fatalf("空密钥摘要应显示未配置：%q", empty.String())
		}
	})
}
