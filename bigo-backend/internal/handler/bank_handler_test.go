package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAIParseGetReturnsMethodHint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/105/questions/ai-parse", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected HTTP 405, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"code":405`) {
		t.Fatalf("expected JSON code 405, got %s", rec.Body.String())
	}
}

func TestSubjectDeleteRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))

	for _, route := range router.Routes() {
		if route.Method == http.MethodDelete && route.Path == "/api/v1/banks/subjects/:subjectId" {
			return
		}
	}
	t.Fatal("expected DELETE /api/v1/banks/subjects/:subjectId route")
}
