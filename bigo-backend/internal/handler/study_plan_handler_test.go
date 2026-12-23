package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStudyPlanRoutesProtected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewStudyPlanHandler().RegisterRoutes(router.Group("/api/v1"))
	for _, route := range []struct{ method, path string }{{"GET", ""}, {"POST", ""}, {"GET", "/1"}, {"PUT", "/1"}, {"DELETE", "/1?revision=1"}, {"POST", "/import"}} {
		out := httptest.NewRecorder()
		router.ServeHTTP(out, httptest.NewRequest(route.method, "/api/v1/study-plans"+route.path, strings.NewReader(`{}`)))
		var value struct {
			Code int `json:"code"`
		}
		if json.Unmarshal(out.Body.Bytes(), &value) != nil || value.Code != 401 {
			t.Fatalf("unprotected %s %s: %s", route.method, route.path, out.Body)
		}
	}
}

func TestStudyPlanInvalidRequestsAndImportPreview(t *testing.T) {
	router := gin.New()
	group := router.Group("/api/v1", func(c *gin.Context) { c.Set("userID", int64(3)); c.Next() })
	NewStudyPlanHandler().RegisterRoutes(group)
	for _, route := range []struct{ method, path string }{{"POST", ""}, {"PUT", "/1"}, {"DELETE", "/1?revision=0"}, {"GET", "/bad"}} {
		out := httptest.NewRecorder()
		req := httptest.NewRequest(route.method, "/api/v1/study-plans"+route.path, strings.NewReader(`{"revision":0,"document":{}}`))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(out, req)
		var value struct {
			Code int `json:"code"`
		}
		if json.Unmarshal(out.Body.Bytes(), &value) != nil || value.Code != 400 {
			t.Fatalf("invalid request hit database: %s", out.Body)
		}
	}
	// Import only returns a validated preview; creating a plan is a separate action.
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	f, err := w.CreateFormFile("file", "notes.md")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte("# 我的规划\n- 数学\n  - [ ] 积分"))
	w.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/study-plans/import", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	out := httptest.NewRecorder()
	router.ServeHTTP(out, req)
	var value struct {
		Code int `json:"code"`
		Data struct {
			Document struct {
				Title string            `json:"title"`
				Nodes []json.RawMessage `json:"nodes"`
			} `json:"document"`
		} `json:"data"`
	}
	if json.Unmarshal(out.Body.Bytes(), &value) != nil || value.Code != 200 || value.Data.Document.Title != "我的规划" || len(value.Data.Document.Nodes) != 3 {
		t.Fatalf("import preview: %s", out.Body)
	}
}
