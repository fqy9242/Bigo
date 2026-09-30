package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDailyQuestionRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewDailyQuestionHandler().RegisterRoutes(router.Group("/api/v1"))

	wanted := map[string]bool{
		http.MethodGet + " /api/v1/daily-questions/config":          false,
		http.MethodPut + " /api/v1/daily-questions/config":          false,
		http.MethodGet + " /api/v1/daily-questions/today":           false,
		http.MethodPost + " /api/v1/daily-questions/today/progress": false,
		http.MethodPost + " /api/v1/daily-questions/today/skip":     false,
		http.MethodGet + " /api/v1/daily-questions/history":         false,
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
