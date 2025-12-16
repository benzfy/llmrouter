# llmrouter

LLM 模型智能路由库 - 根据模型名自动选择 Provider

## 特性

- 🔀 **多 Provider 支持** - OpenRouter、OpenAI、Azure、火山引擎等
- 🎯 **自动路由** - 基于模型名前缀自动选择 Provider（按配置顺序匹配）
- 🔄 **模型名转换** - 自动添加厂商前缀（如 `claude-sonnet-4.5` → `anthropic/claude-sonnet-4.5`）
- 📡 **OpenAI 兼容** - 支持 chat/completions API
- 🌊 **流式输出** - 支持 SSE 流式响应

## 安装

```bash
go get github.com/zhoufangyuan/llmrouter
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "github.com/zhoufangyuan/llmrouter"
)

func main() {
    // 从配置文件创建路由器
    router, _ := llmrouter.NewFromFile("llm.json")

    // 发送请求，自动路由
    resp, _ := router.QuickChat(context.Background(), "Hello!", "claude-sonnet-4.5")
    fmt.Println(resp)
}
```

## 配置文件

```json
{
  "providers": {
    "openrouter": {
      "name": "OpenRouter",
      "base_url": "https://openrouter.ai/api/v1",
      "api_key": "${OPENROUTER_API_KEY}",
      "enabled": true
    },
    "openai": {
      "name": "UniAPI",
      "base_url": "https://api.example.com/v1",
      "api_key": "${UNIAPI_API_KEY}",
      "enabled": true
    },
    "volcengine": {
      "name": "Volcengine",
      "base_url": "https://ark.cn-beijing.volces.com/api/v3",
      "api_key": "${VOLCENGINE_API_KEY}",
      "enabled": true
    }
  },
  "model_routes": [
    {"pattern": "gemini-*", "provider": "openai"},
    {"pattern": "doubao-*", "provider": "volcengine"},
    {"pattern": "*", "provider": "openrouter"}
  ],
  "defaults": {
    "temperature": 0.7,
    "max_tokens": 4096,
    "timeout": 120
  }
}
```

## 路由规则

路由按配置顺序匹配，第一个匹配的规则胜出：

| 模型名 | 匹配规则 | Provider | 实际请求 |
|--------|----------|----------|----------|
| `claude-sonnet-4.5` | `*` | OpenRouter | `anthropic/claude-sonnet-4.5` |
| `gpt-4o` | `*` | OpenRouter | `openai/gpt-4o` |
| `gemini-2.5-flash` | `gemini-*` | UniAPI | `gemini-2.5-flash` |
| `doubao-seed` | `doubao-*` | Volcengine | `doubao-seed` |

## API

### 创建路由器

```go
// 从文件加载
router, err := llmrouter.NewFromFile("llm.json")

// 从 JSON 字符串加载
router, err := llmrouter.NewFromJSON(jsonBytes)

// 从配置对象创建
router := llmrouter.New(config)
```

### 发送请求

```go
// 快速聊天
resp, err := router.QuickChat(ctx, "Hello!", "claude-sonnet-4.5")

// 带系统提示
resp, err := router.QuickChatWithSystem(ctx, "You are a helper", "Hello!", "claude-sonnet-4.5")

// 完整请求
messages := []llmrouter.Message{
    llmrouter.SystemMessage("You are a helper"),
    llmrouter.UserMessage("Hello!"),
}
chatResp, err := router.Chat(ctx, messages, "claude-sonnet-4.5")

// 流式输出
chatResp, err := router.ChatStream(ctx, messages, "claude-sonnet-4.5", func(content string) {
    fmt.Print(content)
})
```

### 工具调用

```go
tools := []llmrouter.Tool{
    llmrouter.NewTool("get_weather", "获取天气", map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "city": map[string]interface{}{"type": "string"},
        },
    }),
}

resp, err := router.ChatWithOptions(ctx, messages, "claude-sonnet-4.5", tools, 0.7, 4096)
```

## License

MIT
