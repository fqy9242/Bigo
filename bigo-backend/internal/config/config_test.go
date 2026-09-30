package config

import (
	"strings"
	"testing"
)

func TestExpandEnvPlaceholders(t *testing.T) {
	t.Setenv("BIGO_TEST_API_KEY", "test-key")
	t.Setenv("BIGO_TEST_LEGACY_KEY", "legacy-key")

	content := strings.Join([]string{
		`api_key: "${BIGO_TEST_API_KEY}"`,
		`model: "${BIGO_TEST_MODEL:gpt-4o-mini}"`,
		`base_url: "${BIGO_TEST_BASE_URL}"`,
		`fallback_key: "${BIGO_TEST_CHAT_KEY:${BIGO_TEST_LEGACY_KEY}}"`,
	}, "\n")

	expanded := expandEnvPlaceholders(content)
	if !strings.Contains(expanded, `api_key: "test-key"`) {
		t.Fatalf("expected api key placeholder to be expanded, got: %s", expanded)
	}
	if !strings.Contains(expanded, `model: "gpt-4o-mini"`) {
		t.Fatalf("expected default value to be used, got: %s", expanded)
	}
	if !strings.Contains(expanded, `base_url: ""`) {
		t.Fatalf("expected missing placeholder to become empty string, got: %s", expanded)
	}
	if !strings.Contains(expanded, `fallback_key: "legacy-key"`) {
		t.Fatalf("expected nested default placeholder to be expanded, got: %s", expanded)
	}
}

func TestNormalizeAIConfigCopiesLegacyConfig(t *testing.T) {
	cfg := &Config{
		AI: AIConfig{
			Model:   "legacy-model",
			APIKey:  "legacy-key",
			BaseURL: "https://legacy.example/v1",
		},
	}

	normalizeAIConfig(cfg)

	if cfg.AI.Chat.Model != "legacy-model" || cfg.AI.Multimodal.Model != "legacy-model" {
		t.Fatalf("expected legacy model to fill both AI providers, got chat=%q multimodal=%q", cfg.AI.Chat.Model, cfg.AI.Multimodal.Model)
	}
	if cfg.AI.Chat.APIKey != "legacy-key" || cfg.AI.Multimodal.APIKey != "legacy-key" {
		t.Fatalf("expected legacy api key to fill both AI providers")
	}
	if cfg.AI.Chat.BaseURL != "https://legacy.example/v1" || cfg.AI.Multimodal.BaseURL != "https://legacy.example/v1" {
		t.Fatalf("expected legacy base url to fill both AI providers")
	}
}

func TestApplicationYAMLParses(t *testing.T) {
	cfg := defaultConfig()
	if err := loadYAMLFile("../../config/application.yml", cfg, true); err != nil {
		t.Fatalf("expected application.yml to parse: %v", err)
	}
	normalizeAIConfig(cfg)

	if cfg.AI.Chat.Model == "" || cfg.AI.Multimodal.Model == "" {
		t.Fatalf("expected both AI providers to have models")
	}
	if cfg.Database.MaxIdleConns == 0 || cfg.Database.MaxOpenConns == 0 {
		t.Fatalf("expected database pool settings to parse")
	}
}

func TestApplyEnvOverridesPrefersDeepSeekKeyOverLegacyProviderKeys(t *testing.T) {
	t.Setenv("BIGO_AI_CHAT_API_KEY", "")
	t.Setenv("BIGO_AI_MULTIMODAL_API_KEY", "")
	t.Setenv("DEEPSEEK_KEY", "new-deepseek-key")
	t.Setenv("MIMO_KEY", "old-mimo-key-d7ap")
	t.Setenv("OPENAI_API_KEY", "old-openai-key")

	cfg := defaultConfig()
	applyEnvOverrides(cfg)

	if cfg.AI.Chat.APIKey != "new-deepseek-key" {
		t.Fatalf("expected DeepSeek key for chat, got a different provider key")
	}
	if cfg.AI.Multimodal.APIKey != "new-deepseek-key" {
		t.Fatalf("expected DeepSeek key for multimodal, got a different provider key")
	}
}

func TestApplyEnvOverridesSupportsSeparateAIProxies(t *testing.T) {
	t.Setenv("BIGO_AI_CHAT_PROXY_URL", "socks5h://127.0.0.1:19090")
	t.Setenv("BIGO_AI_MULTIMODAL_PROXY_URL", "http://127.0.0.1:19091")

	cfg := defaultConfig()
	applyEnvOverrides(cfg)

	if cfg.AI.Chat.ProxyURL != "socks5h://127.0.0.1:19090" {
		t.Fatalf("unexpected chat proxy URL: %q", cfg.AI.Chat.ProxyURL)
	}
	if cfg.AI.Multimodal.ProxyURL != "http://127.0.0.1:19091" {
		t.Fatalf("unexpected multimodal proxy URL: %q", cfg.AI.Multimodal.ProxyURL)
	}
}

func TestMaskedAPIKey(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{name: "empty", key: "", want: "<empty>"},
		{name: "short", key: "abc", want: "****"},
		{name: "normal", key: "deepseek-key-1234", want: "****1234"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			provider := AIProviderConfig{APIKey: test.key}
			if got := provider.MaskedAPIKey(); got != test.want {
				t.Fatalf("expected %q, got %q", test.want, got)
			}
		})
	}
}
