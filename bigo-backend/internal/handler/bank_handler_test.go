package handler

import (
	"bytes"
	"mime/multipart"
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

func TestQuestionSearchRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))

	for _, route := range router.Routes() {
		if route.Method == http.MethodGet && route.Path == "/api/v1/banks/search/questions" {
			return
		}
	}
	t.Fatal("expected GET /api/v1/banks/search/questions route")
}

func TestQuestionAnswerRecordRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))

	for _, route := range router.Routes() {
		if route.Method == http.MethodGet && route.Path == "/api/v1/banks/:bankId/questions/:questionId/answer-records" {
			return
		}
	}
	t.Fatal("expected GET /api/v1/banks/:bankId/questions/:questionId/answer-records route")
}

func TestPaperGradingRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))

	wanted := map[string]bool{
		http.MethodGet + " /api/v1/banks/:bankId/papers":                 false,
		http.MethodPost + " /api/v1/banks/:bankId/papers/:paperId/grade": false,
		http.MethodPost + " /api/v1/banks/:bankId/wrong-book/export":     false,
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

func TestPaperGradingRequiresExternalAIConsent(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("confirmExternalAI", "false"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	NewBankHandler().RegisterRoutes(router.Group("/api/v1"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/banks/1/papers/1/grade", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "请先确认") {
		t.Fatalf("expected consent error response, status=%d body=%s", rec.Code, rec.Body.String())
	}
}
