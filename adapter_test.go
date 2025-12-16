package llmrouter

import (
	"testing"

	"github.com/benzfy/llmrouter/pkg/config"
	"github.com/benzfy/llmrouter/pkg/types"
)

func TestNewAdapter(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openrouter": {
				Name:    "OpenRouter",
				BaseURL: "https://openrouter.ai/api/v1",
				APIKey:  "test-key",
				Enabled: true,
			},
		},
		ModelRoutes: []config.RouteRule{
			{Pattern: "*", Provider: "openrouter"},
		},
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)
	adapter := NewAdapter(router)

	if adapter == nil {
		t.Fatal("adapter is nil")
	}
	if adapter.router != router {
		t.Error("adapter router not set correctly")
	}
}

func TestAdapterGetRouter(t *testing.T) {
	cfg := &config.Config{
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)
	adapter := NewAdapter(router)

	if adapter.GetRouter() != router {
		t.Error("GetRouter returned wrong router")
	}
}

func TestConvertResponse(t *testing.T) {
	// 测试空响应
	emptyResp := &types.ChatResponse{
		Choices: []struct {
			Message      types.Message `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{},
	}

	result := convertResponse(emptyResp)
	if result.Content != "" {
		t.Errorf("expected empty content for empty response, got %q", result.Content)
	}
	if len(result.ToolCalls) != 0 {
		t.Errorf("expected no tool calls for empty response, got %d", len(result.ToolCalls))
	}

	// 测试带内容的响应
	contentResp := &types.ChatResponse{
		Choices: []struct {
			Message      types.Message `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			{
				Message: types.Message{
					Role:    "assistant",
					Content: "Hello, world!",
				},
				FinishReason: "stop",
			},
		},
	}

	result = convertResponse(contentResp)
	if result.Content != "Hello, world!" {
		t.Errorf("expected content 'Hello, world!', got %q", result.Content)
	}

	// 测试带 tool calls 的响应
	toolCallResp := &types.ChatResponse{
		Choices: []struct {
			Message      types.Message `json:"message"`
			FinishReason string        `json:"finish_reason"`
		}{
			{
				Message: types.Message{
					Role:    "assistant",
					Content: "",
					ToolCalls: []types.ToolCall{
						{
							ID:   "call-123",
							Type: "function",
							Function: types.FuncCall{
								Name:      "search",
								Arguments: `{"query": "test"}`,
							},
						},
						{
							ID:   "call-456",
							Type: "function",
							Function: types.FuncCall{
								Name:      "calculate",
								Arguments: `{"expression": "1+1"}`,
							},
						},
					},
				},
				FinishReason: "tool_calls",
			},
		},
	}

	result = convertResponse(toolCallResp)
	if len(result.ToolCalls) != 2 {
		t.Fatalf("expected 2 tool calls, got %d", len(result.ToolCalls))
	}

	if result.ToolCalls[0].ID != "call-123" {
		t.Errorf("expected first tool call ID 'call-123', got %q", result.ToolCalls[0].ID)
	}
	if result.ToolCalls[0].Name != "search" {
		t.Errorf("expected first tool call name 'search', got %q", result.ToolCalls[0].Name)
	}
	if result.ToolCalls[0].Arguments != `{"query": "test"}` {
		t.Errorf("expected first tool call arguments, got %q", result.ToolCalls[0].Arguments)
	}

	if result.ToolCalls[1].ID != "call-456" {
		t.Errorf("expected second tool call ID 'call-456', got %q", result.ToolCalls[1].ID)
	}
	if result.ToolCalls[1].Name != "calculate" {
		t.Errorf("expected second tool call name 'calculate', got %q", result.ToolCalls[1].Name)
	}
}

func TestLLMClientInterface(t *testing.T) {
	// 验证 RouterAdapter 实现了 LLMClient 接口
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openrouter": {
				Name:    "OpenRouter",
				BaseURL: "https://openrouter.ai/api/v1",
				APIKey:  "test-key",
				Enabled: true,
			},
		},
		ModelRoutes: []config.RouteRule{
			{Pattern: "*", Provider: "openrouter"},
		},
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)
	adapter := NewAdapter(router)

	// 编译时检查接口实现
	var _ LLMClient = adapter
}
