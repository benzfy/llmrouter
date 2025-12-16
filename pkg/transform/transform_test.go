package transform

import "testing"

func TestDefaultTransformerTransform(t *testing.T) {
	transformer := NewDefaultTransformer()

	tests := []struct {
		providerKey string
		modelID     string
		want        string
	}{
		// OpenRouter 需要添加厂商前缀
		{"openrouter", "gemini-pro", "google/gemini-pro"},
		{"openrouter", "gemini-1.5-flash", "google/gemini-1.5-flash"},
		{"openrouter", "claude-sonnet-4.5", "anthropic/claude-sonnet-4.5"},
		{"openrouter", "claude-haiku-3.5", "anthropic/claude-haiku-3.5"},
		{"openrouter", "gpt-4o", "openai/gpt-4o"},
		{"openrouter", "gpt-4o-mini", "openai/gpt-4o-mini"},
		{"openrouter", "grok-beta", "x-ai/grok-beta"},
		{"openrouter", "deepseek-chat", "deepseek/deepseek-chat"},
		{"openrouter", "llama-3.2-90b", "meta-llama/llama-3.2-90b"},
		{"openrouter", "mistral-large", "mistralai/mistral-large"},
		{"openrouter", "qwen-72b", "qwen/qwen-72b"},

		// 已有前缀的不重复添加
		{"openrouter", "anthropic/claude-sonnet-4.5", "anthropic/claude-sonnet-4.5"},
		{"openrouter", "google/gemini-pro", "google/gemini-pro"},
		{"openrouter", "openai/gpt-4o", "openai/gpt-4o"},

		// 未知前缀保持原样
		{"openrouter", "unknown-model", "unknown-model"},
		{"openrouter", "custom-model-v1", "custom-model-v1"},

		// 其他 provider 不转换
		{"openai", "gpt-4o", "gpt-4o"},
		{"openai", "claude-sonnet", "claude-sonnet"},
		{"volcengine", "doubao-pro", "doubao-pro"},
		{"azure", "gpt-4o", "gpt-4o"},
		{"custom", "any-model", "any-model"},
	}

	for _, tt := range tests {
		t.Run(tt.providerKey+"_"+tt.modelID, func(t *testing.T) {
			got := transformer.Transform(tt.providerKey, tt.modelID)
			if got != tt.want {
				t.Errorf("Transform(%q, %q) = %q, want %q", tt.providerKey, tt.modelID, got, tt.want)
			}
		})
	}
}

func TestDefaultTransformerAddPrefix(t *testing.T) {
	transformer := NewDefaultTransformer()

	// 添加自定义前缀
	transformer.AddPrefix("doubao-", "volcengine/")

	got := transformer.Transform("openrouter", "doubao-pro")
	want := "volcengine/doubao-pro"
	if got != want {
		t.Errorf("Transform after AddPrefix = %q, want %q", got, want)
	}
}

func TestDefaultTransformerAddTransformProvider(t *testing.T) {
	transformer := NewDefaultTransformer()

	// 默认情况下 custom 不转换
	got := transformer.Transform("custom", "claude-sonnet")
	if got != "claude-sonnet" {
		t.Errorf("expected no transform for 'custom' provider, got %q", got)
	}

	// 添加 custom 到转换列表
	transformer.AddTransformProvider("custom")

	got = transformer.Transform("custom", "claude-sonnet")
	want := "anthropic/claude-sonnet"
	if got != want {
		t.Errorf("Transform after AddTransformProvider = %q, want %q", got, want)
	}
}

func TestDefaultTransformerRemoveTransformProvider(t *testing.T) {
	transformer := NewDefaultTransformer()

	// 默认情况下 openrouter 转换
	got := transformer.Transform("openrouter", "claude-sonnet")
	if got != "anthropic/claude-sonnet" {
		t.Errorf("expected transform for 'openrouter', got %q", got)
	}

	// 移除 openrouter
	transformer.RemoveTransformProvider("openrouter")

	got = transformer.Transform("openrouter", "claude-sonnet")
	if got != "claude-sonnet" {
		t.Errorf("expected no transform after RemoveTransformProvider, got %q", got)
	}
}

func TestNewDefaultTransformer(t *testing.T) {
	transformer := NewDefaultTransformer()

	// 验证默认前缀映射
	expectedPrefixes := []string{
		"gemini-", "claude-", "gpt-", "grok-",
		"deepseek-", "llama-", "mistral-", "qwen-",
	}

	for _, prefix := range expectedPrefixes {
		if _, ok := transformer.prefixMap[prefix]; !ok {
			t.Errorf("expected prefix %q in default transformer", prefix)
		}
	}

	// 验证默认转换 provider
	if !transformer.transformProviders["openrouter"] {
		t.Error("expected 'openrouter' in transformProviders")
	}
}

