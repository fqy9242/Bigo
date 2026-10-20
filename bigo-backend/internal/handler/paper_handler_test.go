package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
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
		http.MethodGet + " /api/v1/papers":                        false,
		http.MethodGet + " /api/v1/papers/:paperId":               false,
		http.MethodGet + " /api/v1/papers/:paperId/pdf":           false,
		http.MethodPost + " /api/v1/papers/:paperId/grade":        false,
		http.MethodGet + " /api/v1/papers/:paperId/manual-grade":  false,
		http.MethodPost + " /api/v1/papers/:paperId/manual-grade": false,
		http.MethodDelete + " /api/v1/papers/:paperId":            false,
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

func TestManualGradeRejectsUnmarkedVerdictBeforeDatabaseWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewPaperManagementHandler().RegisterRoutes(router.Group("/api/v1"))
	for _, body := range []string{
		`{"requestKey":"manual","items":[{"questionId":1}]}`,
		`{"requestKey":"manual","items":[{"questionId":1,"correct":"false"}]}`,
		`{"requestKey":"manual","items":[]}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/papers/42/manual-grade", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if !strings.Contains(response.Body.String(), "请完整标记每题的对错") {
			t.Fatalf("invalid verdict reached database: %s", response.Body.String())
		}
	}
}
