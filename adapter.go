package llmrouter

import (
	"context"

	"github.com/benzfy/llmrouter/pkg/types"
)

// LLMClient 通用 LLM 客户端接口
// 其他包可以定义自己的接口，只要方法签名兼容即可
type LLMClient interface {
	ChatWithTools(ctx context.Context, messages []types.Message, tools []types.Tool, model string) (*LLMResponse, error)
	ChatWithToolsStream(ctx context.Context, messages []types.Message, tools []types.Tool, model string, streamCallback func(content string)) (*LLMResponse, error)
}

// LLMResponse LLM 响应
type LLMResponse struct {
	Content   string        `json:"content"`
	ToolCalls []LLMToolCall `json:"tool_calls,omitempty"`
}

// LLMToolCall 工具调用
type LLMToolCall struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Arguments        string `json:"arguments"`
	ThoughtSignature string `json:"thought_signature,omitempty"` // Gemini 专用
}

// RouterAdapter 将 Router 适配为 LLMClient 接口
type RouterAdapter struct {
	router *Router
}

// NewAdapter 创建适配器
func NewAdapter(router *Router) *RouterAdapter {
	return &RouterAdapter{router: router}
}

// ChatWithTools 实现 LLMClient 接口
func (a *RouterAdapter) ChatWithTools(ctx context.Context, messages []types.Message, tools []types.Tool, model string) (*LLMResponse, error) {
	resp, err := a.router.ChatWithOptions(ctx, messages, model, tools, 0, 0)
	if err != nil {
		return nil, err
	}

	return convertResponse(resp), nil
}

// ChatWithToolsStream 实现 LLMClient 接口
func (a *RouterAdapter) ChatWithToolsStream(ctx context.Context, messages []types.Message, tools []types.Tool, model string, streamCallback func(content string)) (*LLMResponse, error) {
	resp, err := a.router.ChatStreamWithOptions(ctx, messages, model, tools, 0, 0, streamCallback)
	if err != nil {
		return nil, err
	}

	return convertResponse(resp), nil
}

// convertResponse 转换响应格式
func convertResponse(resp *types.ChatResponse) *LLMResponse {
	if len(resp.Choices) == 0 {
		return &LLMResponse{}
	}

	choice := resp.Choices[0].Message

	result := &LLMResponse{
		Content: choice.Content,
	}

	if len(choice.ToolCalls) > 0 {
		result.ToolCalls = make([]LLMToolCall, len(choice.ToolCalls))
		for i, tc := range choice.ToolCalls {
			result.ToolCalls[i] = LLMToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			}
		}
	}

	return result
}

// GetRouter 获取底层 Router
func (a *RouterAdapter) GetRouter() *Router {
	return a.router
}
