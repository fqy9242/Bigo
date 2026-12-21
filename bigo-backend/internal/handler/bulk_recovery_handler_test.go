package handler

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBulkDeleteRequiresExplicitConfirmationBeforeDatabaseWork(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/api/v1")
	NewPaperManagementHandler().RegisterRoutes(group)
	NewWrongBookHandler().RegisterRoutes(group)
	for _, path := range []string{"/api/v1/papers/delete-all", "/api/v1/wrong-books/clear-all", "/api/v1/wrong-books/4/clear"} {
		for _, body := range []string{`{}`, `{"confirm":false}`, `{"confirm":"true"}`} {
			request := httptest.NewRequest("POST", path, strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			result := httptest.NewRecorder()
			router.ServeHTTP(result, request)
			if !strings.Contains(result.Body.String(), "请先确认") {
				t.Fatalf("%s: %s", path, result.Body.String())
			}
		}
	}
}
func TestRecoveryPublicRoutesValidateBeforeDatabaseWork(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewAuthHandler().RegisterRoutes(router.Group("/api/v1"))
	request := httptest.NewRequest("POST", "/api/v1/auth/password-reset/confirm", strings.NewReader(`{"challengeId":"invalid","code":"12345678"}`))
	request.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	router.ServeHTTP(result, request)
	if !strings.Contains(result.Body.String(), "验证码无效或已过期") {
		t.Fatal(result.Body.String())
	}
}
