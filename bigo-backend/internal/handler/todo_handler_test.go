package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTodoRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewTodoHandler().RegisterRoutes(router.Group("/api/v1"))

	wanted := map[string]bool{
		http.MethodGet + " /api/v1/todos":                  false,
		http.MethodPost + " /api/v1/todos":                 false,
		http.MethodPut + " /api/v1/todos/:todoId":          false,
		http.MethodPatch + " /api/v1/todos/:todoId/status": false,
		http.MethodDelete + " /api/v1/todos/:todoId":       false,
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
