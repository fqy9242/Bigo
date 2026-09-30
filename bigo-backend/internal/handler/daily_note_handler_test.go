package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDailyNoteRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewDailyNoteHandler().RegisterRoutes(router.Group("/api/v1"))

	wanted := map[string]bool{
		http.MethodGet + " /api/v1/daily-notes":                      false,
		http.MethodPost + " /api/v1/daily-notes":                     false,
		http.MethodPut + " /api/v1/daily-notes/:noteId":              false,
		http.MethodDelete + " /api/v1/daily-notes/:noteId":           false,
		http.MethodPost + " /api/v1/daily-notes/:noteId/export/pdf":  false,
		http.MethodGet + " /api/v1/daily-notes/:noteId/export/image": false,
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
