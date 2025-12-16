package llmrouter

import (
	"testing"
	"time"

	"github.com/benzfy/llmrouter/pkg/config"
	"github.com/benzfy/llmrouter/pkg/transform"
)

func TestNew(t *testing.T) {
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
		Defaults: config.DefaultsConfig{
			Temperature: 0.7,
			MaxTokens:   4096,
			Timeout:     120,
		},
	}

	router := New(cfg)

	if router.config != cfg {
		t.Error("router config not set correctly")
	}
	if router.clients == nil {
		t.Error("router clients map not initialized")
	}
	if router.transformer == nil {
		t.Error("router transformer not set")
	}
	if router.timeout != 120*time.Second {
		t.Errorf("expected timeout 120s, got %v", router.timeout)
	}
}

func TestNewWithOptions(t *testing.T) {
	cfg := &config.Config{
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	customTransformer := transform.NewDefaultTransformer()
	customTransformer.AddPrefix("test-", "test/")

	router := New(cfg,
		WithTransformer(customTransformer),
		WithTimeout(30*time.Second),
		WithReferer("https://example.com"),
	)

	if router.timeout != 30*time.Second {
		t.Errorf("expected timeout 30s, got %v", router.timeout)
	}
	if router.referer != "https://example.com" {
		t.Errorf("expected referer 'https://example.com', got %q", router.referer)
	}
	if router.transformer != customTransformer {
		t.Error("custom transformer not set")
	}
}

func TestNewFromJSON(t *testing.T) {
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
		]
	}`)

	router, err := NewFromJSON(jsonData)
	if err != nil {
		t.Fatalf("NewFromJSON failed: %v", err)
	}

	if router == nil {
		t.Fatal("router is nil")
	}
	if router.config == nil {
		t.Fatal("router config is nil")
	}
}

func TestNewFromJSONInvalid(t *testing.T) {
	jsonData := []byte(`{invalid}`)

	_, err := NewFromJSON(jsonData)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestRouterRoute(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openrouter": {
				Name:    "OpenRouter",
				BaseURL: "https://openrouter.ai/api/v1",
				APIKey:  "test-key",
				Enabled: true,
			},
			"openai": {
				Name:    "OpenAI",
				BaseURL: "https://api.openai.com/v1",
				APIKey:  "openai-key",
				Enabled: true,
			},
		},
		ModelRoutes: []config.RouteRule{
			{Pattern: "gpt-*", Provider: "openai"},
			{Pattern: "*", Provider: "openrouter"},
		},
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)

	tests := []struct {
		modelID          string
		wantProvider     string
		wantActualModel  string
	}{
		{"gpt-4o", "openai", "gpt-4o"},
		{"gpt-4o-mini", "openai", "gpt-4o-mini"},
		{"claude-sonnet-4.5", "openrouter", "anthropic/claude-sonnet-4.5"},
		{"gemini-pro", "openrouter", "google/gemini-pro"},
	}

	for _, tt := range tests {
		t.Run(tt.modelID, func(t *testing.T) {
			providerKey, actualModel, client, err := router.Route(tt.modelID)
			if err != nil {
				t.Fatalf("Route(%q) error: %v", tt.modelID, err)
			}
			if providerKey != tt.wantProvider {
				t.Errorf("Route(%q) provider = %q, want %q", tt.modelID, providerKey, tt.wantProvider)
			}
			if actualModel != tt.wantActualModel {
				t.Errorf("Route(%q) actualModel = %q, want %q", tt.modelID, actualModel, tt.wantActualModel)
			}
			if client == nil {
				t.Error("client is nil")
			}
		})
	}
}

func TestRouterRouteProviderNotFound(t *testing.T) {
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
			{Pattern: "gpt-*", Provider: "nonexistent"},
			{Pattern: "*", Provider: "openrouter"},
		},
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)

	_, _, _, err := router.Route("gpt-4o")
	if err == nil {
		t.Fatal("expected error for nonexistent provider")
	}
}

func TestRouterRouteProviderDisabled(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openrouter": {
				Name:    "OpenRouter",
				BaseURL: "https://openrouter.ai/api/v1",
				APIKey:  "test-key",
				Enabled: true,
			},
			"disabled": {
				Name:    "Disabled",
				BaseURL: "https://api.disabled.com/v1",
				APIKey:  "key",
				Enabled: false,
			},
		},
		ModelRoutes: []config.RouteRule{
			{Pattern: "test-*", Provider: "disabled"},
			{Pattern: "*", Provider: "openrouter"},
		},
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)

	_, _, _, err := router.Route("test-model")
	if err == nil {
		t.Fatal("expected error for disabled provider")
	}
}

func TestRouterRouteNoAPIKey(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"nokey": {
				Name:    "NoKey",
				BaseURL: "https://api.nokey.com/v1",
				APIKey:  "",
				Enabled: true,
			},
		},
		ModelRoutes: []config.RouteRule{
			{Pattern: "*", Provider: "nokey"},
		},
		Defaults: config.DefaultsConfig{Timeout: 60},
	}

	router := New(cfg)

	_, _, _, err := router.Route("any-model")
	if err == nil {
		t.Fatal("expected error for missing API key")
	}
}

func TestRouterGetConfig(t *testing.T) {
	cfg := &config.Config{
		Defaults: config.DefaultsConfig{Temperature: 0.5},
	}

	router := New(cfg)

	if router.GetConfig() != cfg {
		t.Error("GetConfig returned wrong config")
	}
}

func TestRouterGetProviderForModel(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openrouter": {Enabled: true},
			"openai":     {Enabled: true},
		},
		ModelRoutes: []config.RouteRule{
			{Pattern: "gpt-*", Provider: "openai"},
			{Pattern: "*", Provider: "openrouter"},
		},
	}

	router := New(cfg)

	provider, err := router.GetProviderForModel("gpt-4o")
	if err != nil {
		t.Fatalf("GetProviderForModel error: %v", err)
	}
	if provider != "openai" {
		t.Errorf("expected 'openai', got %q", provider)
	}

	provider, err = router.GetProviderForModel("claude-sonnet")
	if err != nil {
		t.Fatalf("GetProviderForModel error: %v", err)
	}
	if provider != "openrouter" {
		t.Errorf("expected 'openrouter', got %q", provider)
	}
}

func TestRouterClientCaching(t *testing.T) {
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

	// 获取两次客户端，应该是同一个实例
	_, _, client1, _ := router.Route("model-1")
	_, _, client2, _ := router.Route("model-2")

	if client1 != client2 {
		t.Error("expected same client instance for same provider")
	}
}

func TestVersion(t *testing.T) {
	if Version == "" {
		t.Error("Version should not be empty")
	}
}
