package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestAIProfileConnectionRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-secret" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		var payload struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Model != "test-model" {
			t.Fatalf("unexpected model: %q", payload.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-test",
			"object":"chat.completion",
			"created":1,
			"model":"test-model",
			"choices":[{"index":0,"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}
		}`))
	}))
	defer server.Close()

	latency, responseText, err := testAIProviderRequest(context.Background(), config.AIProviderConfig{
		Model:   "test-model",
		BaseURL: server.URL + "/v1",
		APIKey:  "test-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	if latency < 0 {
		t.Fatalf("expected non-negative latency, got %s", latency)
	}
	if responseText != "OK" {
		t.Fatalf("expected model response to be returned, got %q", responseText)
	}
}

func TestAIProfileConnectionErrorMasksBearerToken(t *testing.T) {
	err := formatAIProfileTestError(
		errors.New("403 authorization: Bearer another-secret is forbidden"),
		"",
	)
	if strings.Contains(err.Error(), "another-secret") {
		t.Fatalf("expected bearer token to be masked, got %q", err)
	}
}

func TestAIProfileConnectionErrorIsClassifiedAndSecretIsMasked(t *testing.T) {
	err := formatAIProfileTestError(
		errors.New("401 Authentication Fails, key test-secret is invalid"),
		"test-secret",
	)
	if !strings.Contains(err.Error(), "鉴权失败") {
		t.Fatalf("expected authentication error, got %q", err)
	}
	if !strings.Contains(err.Error(), "Authentication Fails") {
		t.Fatalf("expected sanitized upstream detail, got %q", err)
	}
	if strings.Contains(err.Error(), "test-secret") {
		t.Fatalf("expected API key to be masked, got %q", err)
	}
}

func TestAIProfileConnectionErrorExplainsCloudflareEgressBlock(t *testing.T) {
	err := formatAIProfileTestError(
		errors.New("403 Forbidden: Attention Required! | Cloudflare"),
		"",
	)
	if !strings.Contains(err.Error(), "服务器网络出口") {
		t.Fatalf("expected Cloudflare egress guidance, got %q", err)
	}
}

func TestAISettingsAPIKeyEncryptionRoundTrip(t *testing.T) {
	service := &AISettingsService{encryptionKey: "test-only-key"}
	encrypted, err := service.encryptAPIKey("secret-api-key")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "secret-api-key" {
		t.Fatal("expected encrypted API key")
	}
	decrypted, err := service.decryptAPIKey(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "secret-api-key" {
		t.Fatalf("unexpected decrypted key: %q", decrypted)
	}
}

func TestValidateAIProviderSetting(t *testing.T) {
	valid := dto.SaveAIProviderSettingRequest{
		Model:    "gpt-4o-mini",
		BaseURL:  "https://api.example.com/v1",
		ProxyURL: "socks5h://127.0.0.1:19090",
	}
	if err := validateAIProviderSetting("文本模型", valid); err != nil {
		t.Fatal(err)
	}
	valid.BaseURL = "file:///tmp/model"
	if err := validateAIProviderSetting("文本模型", valid); err == nil {
		t.Fatal("expected invalid AI base URL")
	}
}

func TestValidateAIProviderSettingRejectsUnsafeProxyURLs(t *testing.T) {
	tests := []string{
		"ftp://127.0.0.1:19090",
		"socks5h://user:password@127.0.0.1:19090",
		"http://127.0.0.1:19090/private/path",
		"http://127.0.0.1:19090?token=secret",
	}
	for _, proxyURL := range tests {
		t.Run(proxyURL, func(t *testing.T) {
			req := dto.SaveAIProviderSettingRequest{
				Model:    "gpt-4o-mini",
				BaseURL:  "https://api.example.com/v1",
				ProxyURL: proxyURL,
			}
			if err := validateAIProviderSetting("文本模型", req); err == nil {
				t.Fatalf("expected proxy URL %q to fail validation", proxyURL)
			}
		})
	}
}

func TestAIHTTPClientUsesConfiguredHTTPProxy(t *testing.T) {
	requestSeen := make(chan *http.Request, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestSeen <- r.Clone(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()

	client, err := newAIHTTPClient(config.AIProviderConfig{ProxyURL: proxy.URL}, false)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Get("http://provider.example/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected status: %d", response.StatusCode)
	}
	select {
	case request := <-requestSeen:
		if request.URL.Host != "provider.example" {
			t.Fatalf("expected proxy to receive target host, got %q", request.URL.Host)
		}
	default:
		t.Fatal("expected request to pass through configured proxy")
	}
}

func TestConfigForUsageCanBindEitherEnvironmentProfile(t *testing.T) {
	service := &AISettingsService{baseConfig: config.AIConfig{
		Chat: config.AIProviderConfig{
			Model: "chat-model", BaseURL: "https://chat.example/v1", APIKey: "chat-key", ProxyURL: "http://chat-proxy:8080",
		},
		Multimodal: config.AIProviderConfig{
			Model: "vision-model", BaseURL: "https://vision.example/v1", APIKey: "vision-key", ProxyURL: "socks5h://vision-proxy:1080",
		},
	}}
	effective, err := service.configForUsage(model.SystemAIUsageSetting{
		ChatProfileID:       environmentMultimodalProfileID,
		MultimodalProfileID: environmentChatProfileID,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if effective.Chat.Model != "vision-model" || effective.Multimodal.Model != "chat-model" {
		t.Fatalf("expected usage bindings to select reusable profiles, got %#v", effective)
	}
	if effective.Chat.ProxyURL != "socks5h://vision-proxy:1080" || effective.Multimodal.ProxyURL != "http://chat-proxy:8080" {
		t.Fatalf("expected usage bindings to preserve profile proxies, got %#v", effective)
	}
}

func TestValidateAIProfileSettingRequiresNameAndHTTPURL(t *testing.T) {
	valid := dto.SaveAIProfileRequest{Name: "主模型", Model: "model", BaseURL: "https://api.example.com/v1"}
	if err := validateAIProfileSetting(valid); err != nil {
		t.Fatal(err)
	}
	valid.Name = ""
	if err := validateAIProfileSetting(valid); err == nil {
		t.Fatal("expected empty profile name to fail")
	}
}

func TestProfileAPIKeyPreservesLegacyEnvironmentFallback(t *testing.T) {
	service := &AISettingsService{baseConfig: config.AIConfig{
		Chat:       config.AIProviderConfig{APIKey: "chat-environment-key"},
		Multimodal: config.AIProviderConfig{APIKey: "vision-environment-key"},
	}}
	chatKey, err := service.profileAPIKey(model.SystemAIProfile{APIKeyFallback: "chat"})
	if err != nil {
		t.Fatal(err)
	}
	visionKey, err := service.profileAPIKey(model.SystemAIProfile{APIKeyFallback: "multimodal"})
	if err != nil {
		t.Fatal(err)
	}
	if chatKey != "chat-environment-key" || visionKey != "vision-environment-key" {
		t.Fatalf("expected legacy profiles to retain environment keys, got chat=%q vision=%q", chatKey, visionKey)
	}
}
