package handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudyBotRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	root := r.Group("/api/v1")
	qq := NewQQBotHandler()
	qq.RegisterWebhook(root)
	qq.RegisterRoutes(root)
	RegisterWeixinBotRoutes(root)
	routes := 0
	for _, route := range r.Routes() {
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, httptest.NewRequest(route.Method, route.Path, strings.NewReader("{}")))
		if strings.HasSuffix(route.Path, "/webhook") {
			if recorder.Code != 503 {
				t.Fatal("disabled QQ webhook should not accept events")
			}
		} else {
			var body struct {
				Code int `json:"code"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Code != 401 {
				t.Fatal(route.Path, recorder.Body)
			}
		}
		routes++
	}
	if routes != 13 {
		t.Fatal("missing bot routes", routes)
	}
}
