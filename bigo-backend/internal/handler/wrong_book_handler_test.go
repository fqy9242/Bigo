package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bigo-backend-go/pkg/response"
	"github.com/gin-gonic/gin"
)

func TestWrongBookItemsRejectUnsupportedQuestionType(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewWrongBookHandler().RegisterRoutes(router.Group("/api/v1"))
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/wrong-books/1/items?questionType=calculation",
		nil,
	)
	responseRecorder := httptest.NewRecorder()

	router.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected transport status %d, got %d", http.StatusOK, responseRecorder.Code)
	}
	var result response.Result
	if err := json.Unmarshal(responseRecorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Code != http.StatusBadRequest || result.Message != "题型筛选参数错误" {
		t.Fatalf("expected validation error, got %#v", result)
	}
}

func TestWrongBookPaperDeleteRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewWrongBookHandler().RegisterRoutes(router.Group("/api/v1"))

	for _, route := range router.Routes() {
		if route.Method == http.MethodDelete && route.Path == "/api/v1/wrong-books/:bookId/papers/:paperId" {
			return
		}
	}
	t.Fatal("expected DELETE /api/v1/wrong-books/:bookId/papers/:paperId route")
}

func TestWrongBookDefaultImportRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewWrongBookHandler().RegisterRoutes(router.Group("/api/v1"))

	for _, route := range router.Routes() {
		if route.Method == http.MethodPut && route.Path == "/api/v1/wrong-books/default-import" {
			return
		}
	}
	t.Fatal("expected PUT /api/v1/wrong-books/default-import route")
}

func TestWrongBookItemUpdateRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	NewWrongBookHandler().RegisterRoutes(router.Group("/api/v1"))

	for _, route := range router.Routes() {
		if route.Method == http.MethodPut && route.Path == "/api/v1/wrong-books/:bookId/items/:itemId" {
			return
		}
	}
	t.Fatal("expected PUT /api/v1/wrong-books/:bookId/items/:itemId route")
}
