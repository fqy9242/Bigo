package handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestStudyImageRouteRequiresLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewStudyPlanHandler().RegisterRoutes(router.Group("/api/v1"))
	out := httptest.NewRecorder()
	router.ServeHTTP(out, httptest.NewRequest("GET", "/api/v1/study-plans/3/images/node", nil))
	var result struct {
		Code int `json:"code"`
	}
	if json.Unmarshal(out.Body.Bytes(), &result) != nil || result.Code != 401 {
		t.Fatalf("image endpoint unprotected: %s", out.Body)
	}
}
