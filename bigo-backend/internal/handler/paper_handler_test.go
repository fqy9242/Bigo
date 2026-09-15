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
