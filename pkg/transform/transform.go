package transform

import "strings"

// ModelTransformer 模型名转换器
// 不同的 Provider 可能需要不同的模型名格式
type ModelTransformer interface {
	Transform(providerKey, modelID string) string
}

// DefaultTransformer 默认转换器
// OpenRouter 需要厂商前缀，其他 Provider 一般不需要
type DefaultTransformer struct {
	// 自定义前缀映射，key 是模型前缀，value 是厂商前缀
	// 例如: "claude-" -> "anthropic/"
	prefixMap map[string]string

	// 需要转换的 provider 列表
	transformProviders map[string]bool
}

// NewDefaultTransformer 创建默认转换器
func NewDefaultTransformer() *DefaultTransformer {
	return &DefaultTransformer{
		prefixMap: map[string]string{
			"gemini-":   "google/",
			"claude-":   "anthropic/",
			"gpt-":      "openai/",
			"grok-":     "x-ai/",
			"deepseek-": "deepseek/",
			"llama-":    "meta-llama/",
			"mistral-":  "mistralai/",
			"qwen-":     "qwen/",
		},
		transformProviders: map[string]bool{
			"openrouter": true,
		},
	}
}

// Transform 转换模型名
func (t *DefaultTransformer) Transform(providerKey, modelID string) string {
	// 只对需要转换的 provider 进行处理
	if !t.transformProviders[providerKey] {
		return modelID
	}

	// 如果已经有前缀（包含 /），不再添加
	if strings.Contains(modelID, "/") {
		return modelID
	}

	// 根据模型名前缀添加厂商前缀
	for modelPrefix, vendorPrefix := range t.prefixMap {
		if strings.HasPrefix(modelID, modelPrefix) {
			return vendorPrefix + modelID
		}
	}

	return modelID
}

// AddPrefix 添加自定义前缀映射
func (t *DefaultTransformer) AddPrefix(modelPrefix, vendorPrefix string) {
	t.prefixMap[modelPrefix] = vendorPrefix
}

// AddTransformProvider 添加需要转换的 provider
func (t *DefaultTransformer) AddTransformProvider(providerKey string) {
	t.transformProviders[providerKey] = true
}

// RemoveTransformProvider 移除需要转换的 provider
func (t *DefaultTransformer) RemoveTransformProvider(providerKey string) {
	delete(t.transformProviders, providerKey)
}

