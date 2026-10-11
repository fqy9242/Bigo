package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPaperGradeTaskRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/api/v1")
	NewPaperManagementHandler().RegisterRoutes(group)
	NewPaperGradeHandler().RegisterRoutes(group)
	NewPaperGradeTaskHandler().RegisterRoutes(group)
	wanted := map[string]bool{
		"POST /api/v1/papers/:paperId/grade-tasks":              false,
		"POST /api/v1/paper-grades/:gradeId/regrade-tasks":      false,
		"GET /api/v1/paper-grade-tasks":                         false,
		"GET /api/v1/paper-grade-tasks/:taskId":                 false,
		"GET /api/v1/paper-grade-tasks/:taskId/images/:imageId": false,
		"POST /api/v1/paper-grade-tasks/:taskId/retry":          false,
	}
	for _, route := range router.Routes() {
		if _, ok := wanted[route.Method+" "+route.Path]; ok {
			wanted[route.Method+" "+route.Path] = true
		}
	}
	for path, registered := range wanted {
		if !registered {
			t.Errorf("missing route: %s", path)
		}
	}
}
