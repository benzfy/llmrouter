package config

import (
	"os"
	"testing"
)

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		pattern string
		value   string
		want    bool
	}{
		// 通配符 * 匹配所有
		{"*", "anything", true},
		{"*", "claude-sonnet-4.5", true},
		{"*", "", true},

		// 前缀通配符
		{"gemini-*", "gemini-pro", true},
		{"gemini-*", "gemini-1.5-flash", true},
		{"gemini-*", "gemini-", true},
		{"gemini-*", "claude-sonnet", false},
		{"gemini-*", "geminipro", false},

		{"claude-*", "claude-sonnet-4.5", true},
		{"claude-*", "claude-haiku-3.5", true},
		{"claude-*", "gpt-4", false},

		// 精确匹配
		{"gpt-4o", "gpt-4o", true},
		{"gpt-4o", "gpt-4o-mini", false},
		{"gpt-4o", "gpt-4", false},

		// 边界情况
		{"", "", true},
		{"test", "test", true},
		{"test", "TEST", false}, // 区分大小写
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.value, func(t *testing.T) {
			got := matchPattern(tt.pattern, tt.value)
			if got != tt.want {
				t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.pattern, tt.value, got, tt.want)
			}
		})
	}
}

func TestParseConfig(t *testing.T) {
	jsonData := []byte(`{
		"providers": {
			"openrouter": {
				"name": "OpenRouter",
				"base_url": "https://openrouter.ai/api/v1",
				"api_key": "test-key",
				"enabled": true
			}
		},
		"model_routes": [
			{"pattern": "*", "provider": "openrouter"}
		],
		"defaults": {
			"temperature": 0.5,
			"max_tokens": 2048,
			"timeout": 60
		}
	}`)

	config, err := ParseConfig(jsonData)
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}

	// 验证 provider 配置
	if len(config.Providers) != 1 {
		t.Errorf("expected 1 provider, got %d", len(config.Providers))
	}

	openrouter, ok := config.Providers["openrouter"]
	if !ok {
		t.Fatal("openrouter provider not found")
	}
	if openrouter.Name != "OpenRouter" {
		t.Errorf("expected name 'OpenRouter', got %q", openrouter.Name)
	}
	if openrouter.BaseURL != "https://openrouter.ai/api/v1" {
		t.Errorf("unexpected base_url: %q", openrouter.BaseURL)
	}
	if !openrouter.Enabled {
		t.Error("expected provider to be enabled")
	}

	// 验证路由规则
	if len(config.ModelRoutes) != 1 {
		t.Errorf("expected 1 route, got %d", len(config.ModelRoutes))
	}
	if config.ModelRoutes[0].Pattern != "*" {
		t.Errorf("expected pattern '*', got %q", config.ModelRoutes[0].Pattern)
	}

	// 验证默认值
	if config.Defaults.Temperature != 0.5 {
		t.Errorf("expected temperature 0.5, got %f", config.Defaults.Temperature)
	}
	if config.Defaults.MaxTokens != 2048 {
		t.Errorf("expected max_tokens 2048, got %d", config.Defaults.MaxTokens)
	}
	if config.Defaults.Timeout != 60 {
		t.Errorf("expected timeout 60, got %d", config.Defaults.Timeout)
	}
}

func TestParseConfigDefaults(t *testing.T) {
	jsonData := []byte(`{
		"providers": {
			"test": {
				"name": "Test",
				"base_url": "https://api.test.com/v1",
				"api_key": "key",
				"enabled": true
			}
		},
		"model_routes": [
			{"pattern": "*", "provider": "test"}
		]
	}`)

	config, err := ParseConfig(jsonData)
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}

	// 验证默认值
	if config.Defaults.Temperature != 0.7 {
		t.Errorf("expected default temperature 0.7, got %f", config.Defaults.Temperature)
	}
	if config.Defaults.MaxTokens != 4096 {
		t.Errorf("expected default max_tokens 4096, got %d", config.Defaults.MaxTokens)
	}
	if config.Defaults.Timeout != 120 {
		t.Errorf("expected default timeout 120, got %d", config.Defaults.Timeout)
	}
}

func TestParseConfigEnvExpansion(t *testing.T) {
	// 设置测试环境变量
	os.Setenv("TEST_API_KEY", "expanded-key")
	defer os.Unsetenv("TEST_API_KEY")

	jsonData := []byte(`{
		"providers": {
			"test": {
				"name": "Test",
				"base_url": "https://api.test.com/v1",
				"api_key": "${TEST_API_KEY}",
				"enabled": true
			}
		},
		"model_routes": [
			{"pattern": "*", "provider": "test"}
		]
	}`)

	config, err := ParseConfig(jsonData)
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}

	if config.Providers["test"].APIKey != "expanded-key" {
		t.Errorf("expected api_key 'expanded-key', got %q", config.Providers["test"].APIKey)
	}
}

func TestParseConfigValidationNoEnabledProviders(t *testing.T) {
	jsonData := []byte(`{
		"providers": {
			"test": {
				"name": "Test",
				"base_url": "https://api.test.com/v1",
				"api_key": "key",
				"enabled": false
			}
		},
		"model_routes": []
	}`)

	_, err := ParseConfig(jsonData)
	if err == nil {
		t.Fatal("expected error for no enabled providers")
	}
}

func TestParseConfigValidationRouteToNonexistentProvider(t *testing.T) {
	jsonData := []byte(`{
		"providers": {
			"test": {
				"name": "Test",
				"base_url": "https://api.test.com/v1",
				"api_key": "key",
				"enabled": true
			}
		},
		"model_routes": [
			{"pattern": "*", "provider": "nonexistent"}
		]
	}`)

	_, err := ParseConfig(jsonData)
	if err == nil {
		t.Fatal("expected error for route to nonexistent provider")
	}
}

func TestParseConfigValidationRouteToDisabledProvider(t *testing.T) {
	jsonData := []byte(`{
		"providers": {
			"enabled": {
				"name": "Enabled",
				"base_url": "https://api.enabled.com/v1",
				"api_key": "key",
				"enabled": true
			},
			"disabled": {
				"name": "Disabled",
				"base_url": "https://api.disabled.com/v1",
				"api_key": "key",
				"enabled": false
			}
		},
		"model_routes": [
			{"pattern": "*", "provider": "disabled"}
		]
	}`)

	_, err := ParseConfig(jsonData)
	if err == nil {
		t.Fatal("expected error for route to disabled provider")
	}
}

func TestConfigRouteModel(t *testing.T) {
	config := &Config{
		Providers: map[string]ProviderConfig{
			"openrouter": {Name: "OpenRouter", Enabled: true},
			"openai":     {Name: "OpenAI", Enabled: true},
			"volcengine": {Name: "VolcEngine", Enabled: true},
		},
		ModelRoutes: []RouteRule{
			{Pattern: "gemini-*", Provider: "openai"},
			{Pattern: "doubao-*", Provider: "volcengine"},
			{Pattern: "*", Provider: "openrouter"},
		},
	}

	tests := []struct {
		modelID      string
		wantProvider string
	}{
		{"gemini-pro", "openai"},
		{"gemini-1.5-flash", "openai"},
		{"doubao-lite", "volcengine"},
		{"doubao-pro-32k", "volcengine"},
		{"claude-sonnet-4.5", "openrouter"},
		{"gpt-4o", "openrouter"},
		{"any-other-model", "openrouter"},
	}

	for _, tt := range tests {
		t.Run(tt.modelID, func(t *testing.T) {
			got, err := config.RouteModel(tt.modelID)
			if err != nil {
				t.Fatalf("RouteModel(%q) error: %v", tt.modelID, err)
			}
			if got != tt.wantProvider {
				t.Errorf("RouteModel(%q) = %q, want %q", tt.modelID, got, tt.wantProvider)
			}
		})
	}
}

func TestConfigRouteModelNoMatch(t *testing.T) {
	config := &Config{
		Providers: map[string]ProviderConfig{
			"openai": {Name: "OpenAI", Enabled: true},
		},
		ModelRoutes: []RouteRule{
			{Pattern: "gpt-*", Provider: "openai"},
		},
	}

	_, err := config.RouteModel("claude-sonnet")
	if err == nil {
		t.Fatal("expected error for no matching route")
	}
}

func TestParseConfigInvalidJSON(t *testing.T) {
	jsonData := []byte(`{invalid json}`)

	_, err := ParseConfig(jsonData)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

