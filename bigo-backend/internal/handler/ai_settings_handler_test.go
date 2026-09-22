package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAISettingsProfileRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewAISettingsHandler().RegisterRoutes(router.Group("/api/v1"))

	expected := map[string]bool{
		http.MethodGet + " /api/v1/admin/ai-settings":                        false,
		http.MethodPost + " /api/v1/admin/ai-settings/profiles":              false,
		http.MethodPost + " /api/v1/admin/ai-settings/profiles/test":         false,
		http.MethodPut + " /api/v1/admin/ai-settings/profiles/:profileId":    false,
		http.MethodDelete + " /api/v1/admin/ai-settings/profiles/:profileId": false,
		http.MethodPut + " /api/v1/admin/ai-settings/bindings":               false,
	}
	for _, route := range router.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	for route, found := range expected {
		if !found {
			t.Fatalf("expected route %s", route)
		}
	}
}
