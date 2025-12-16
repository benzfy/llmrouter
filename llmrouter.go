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
//	router, _ := llmrouter.NewFromFile("llm.json")
//	resp, _ := router.Chat(ctx, messages, "claude-sonnet-4.5")
//
// 配置文件示例 (llm.json):
//
//	{
//	  "providers": {
//	    "openrouter": {
//	      "name": "OpenRouter",
//	      "base_url": "https://openrouter.ai/api/v1",
//	      "api_key": "${OPENROUTER_API_KEY}",
//	      "enabled": true
//	    },
//	    "openai": {
//	      "name": "UniAPI",
//	      "base_url": "https://api.example.com/v1",
//	      "api_key": "${UNIAPI_API_KEY}",
//	      "enabled": true
//	    }
//	  },
//	  "model_routes": [
//	    {"pattern": "gemini-*", "provider": "openai"},
//	    {"pattern": "doubao-*", "provider": "volcengine"},
//	    {"pattern": "*", "provider": "openrouter"}
//	  ],
//	  "defaults": {
//	    "temperature": 0.7,
//	    "max_tokens": 4096,
//	    "timeout": 120
//	  }
//	}
package llmrouter

import (
	"context"

	"github.com/benzfy/llmrouter/pkg/types"
)

// Version 版本号
const Version = "0.1.0"

// 导出常用类型，方便使用
type (
	Message        = types.Message
	Tool           = types.Tool
	ToolCall       = types.ToolCall
	ChatRequest    = types.ChatRequest
	ChatResponse   = types.ChatResponse
	StreamCallback = types.StreamCallback
)

// 导出常用函数
var (
	SimpleMessage    = types.SimpleMessage
	UserMessage      = types.UserMessage
	SystemMessage    = types.SystemMessage
	AssistantMessage = types.AssistantMessage
	ToolMessage      = types.ToolMessage
	NewTool          = types.NewTool
)

// QuickChat 快速聊天（单轮对话）
func (r *Router) QuickChat(ctx context.Context, prompt, modelID string) (string, error) {
	messages := []types.Message{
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
	messages := []types.Message{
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
