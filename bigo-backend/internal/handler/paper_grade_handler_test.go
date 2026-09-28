package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPaperGradeHistoryRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewPaperGradeHandler().RegisterRoutes(router.Group("/api/v1"))

	wanted := map[string]bool{
		http.MethodGet + " /api/v1/paper-grades":                          false,
		http.MethodGet + " /api/v1/paper-grades/:gradeId":                 false,
		http.MethodGet + " /api/v1/paper-grades/:gradeId/images/:imageId": false,
		http.MethodPost + " /api/v1/paper-grades/:gradeId/regrade":        false,
		http.MethodDelete + " /api/v1/paper-grades/:gradeId":              false,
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
