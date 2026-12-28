package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMemoryCardProtectedRoutesAndBadInput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, auth := range []bool{false, true} {
		r := gin.New()
		group := r.Group("/api/v1")
		want := 401
		if auth {
			want = 400
			group.Use(func(c *gin.Context) { c.Set("userID", int64(7)); c.Next() })
		}
		NewMemoryCardHandler().RegisterRoutes(group)
		for _, test := range []struct{ method, path, body string }{
			{"GET", "?scope=invalid", ""},
			{"GET", "/summary", ""},
			{"POST", "", `{"question":" "}`},
			{"PUT", "/0", `{}`},
			{"POST", "/1/review", `{"revision":1}`},
			{"POST", "/1/review", `{"revision":1,"mastered":"false"}`},
			{"DELETE", "/1?revision=0", ""},
		} {
			if auth && test.path == "/summary" {
				continue
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(test.method, "/api/v1/memory-cards"+test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			var result struct {
				Code int `json:"code"`
			}
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Code != want {
				t.Fatalf("%v expected %d: %s", test, want, w.Body)
			}
		}
	}
}
