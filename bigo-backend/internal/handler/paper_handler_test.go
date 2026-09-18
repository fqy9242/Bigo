package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPaperBarcodeLocatorRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))
	for _, route := range router.Routes() {
		if route.Method == http.MethodGet && route.Path == "/api/v1/papers/by-code/:paperCode" {
			return
		}
	}
	t.Fatal("expected GET /api/v1/papers/by-code/:paperCode route")
}

func TestPaperManagementRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/api/v1")
	NewBankHandler().RegisterRoutes(group)
	NewPaperManagementHandler().RegisterRoutes(group)
	wanted := map[string]bool{
		http.MethodGet + " /api/v1/papers":                 false,
		http.MethodGet + " /api/v1/papers/:paperId":        false,
		http.MethodGet + " /api/v1/papers/:paperId/pdf":    false,
		http.MethodPost + " /api/v1/papers/:paperId/grade": false,
		http.MethodDelete + " /api/v1/papers/:paperId":     false,
	}
	for _, route := range router.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := wanted[key]; ok {
			wanted[key] = true
		}
	}
	for route, registered := range wanted {
		if !registered {
			t.Fatalf("expected route %s", route)
		}
	}
}
