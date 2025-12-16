// Package llmrouter 提供 LLM 模型智能路由功能
//
// 特性:
//   - 多 Provider 支持（OpenRouter、OpenAI、Azure、火山引擎等）
//   - 基于模型名的自动路由
//   - 模型名自动转换（如 claude-sonnet-4.5 -> anthropic/claude-sonnet-4.5）
//   - OpenAI 兼容 API
//   - 流式输出支持
//
// 快速开始:
//
//	router, _ := llmrouter.NewFromFile("llm.yaml")
//	resp, _ := router.Chat(ctx, messages, "claude-sonnet-4.5")
//
// 配置文件示例 (llm.yaml):
//
//	providers:
//	  openrouter:
//	    name: OpenRouter
//	    base_url: https://openrouter.ai/api/v1
//	    api_key: ${OPENROUTER_API_KEY}
//	    enabled: true
//	  openai:
//	    name: UniAPI
//	    base_url: https://api.example.com/v1
//	    api_key: ${UNIAPI_API_KEY}
//	    enabled: true
//
//	model_routes:
//	  "gemini-*": openai      # Gemini 模型走 UniAPI
//	  "doubao-*": volcengine  # 豆包模型走火山引擎
//	  "*": openrouter         # 其他模型走 OpenRouter
//
//	defaults:
//	  temperature: 0.7
//	  max_tokens: 4096
//	  timeout: 120
package llmrouter

import "context"

// Version 版本号
const Version = "0.1.0"

// QuickChat 快速聊天（单轮对话）
func (r *Router) QuickChat(ctx context.Context, prompt, modelID string) (string, error) {
	messages := []Message{
		{Role: "user", Content: prompt},
	}

	resp, err := r.Chat(ctx, messages, modelID)
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", nil
	}

	return resp.Choices[0].Message.Content, nil
}

// QuickChatWithSystem 带系统提示的快速聊天
func (r *Router) QuickChatWithSystem(ctx context.Context, systemPrompt, userPrompt, modelID string) (string, error) {
	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	resp, err := r.Chat(ctx, messages, modelID)
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", nil
	}

	return resp.Choices[0].Message.Content, nil
}

// SimpleMessage 创建简单消息
func SimpleMessage(role, content string) Message {
	return Message{Role: role, Content: content}
}

// UserMessage 创建用户消息
func UserMessage(content string) Message {
	return Message{Role: "user", Content: content}
}

// SystemMessage 创建系统消息
func SystemMessage(content string) Message {
	return Message{Role: "system", Content: content}
}

// AssistantMessage 创建助手消息
func AssistantMessage(content string) Message {
	return Message{Role: "assistant", Content: content}
}

// ToolMessage 创建工具结果消息
func ToolMessage(toolCallID, content string) Message {
	return Message{Role: "tool", Content: content, ToolCallID: toolCallID}
}

// NewTool 创建工具定义
func NewTool(name, description string, parameters map[string]interface{}) Tool {
	return Tool{
		Type: "function",
		Function: ToolFuncDef{
			Name:        name,
			Description: description,
			Parameters:  parameters,
		},
	}
}
