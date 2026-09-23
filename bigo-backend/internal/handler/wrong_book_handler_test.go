package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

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
