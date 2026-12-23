package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHomeCountdownRoutesAndAuthentication(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewUserHandler().RegisterRoutes(router.Group("/api/v1"))
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, "/api/v1/user/home/countdown", strings.NewReader(`{"enabled":true}`)))
		var value struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil || value.Code != 401 {
			t.Fatalf("route %s is missing or unprotected: %s", method, response.Body)
		}
	}
}

func TestHomeCountdownInvalidDateDoesNotReachDatabase(t *testing.T) {
	router := gin.New()
	group := router.Group("/api/v1", func(c *gin.Context) { c.Set("userID", int64(3)); c.Next() })
	NewUserHandler().RegisterRoutes(group)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/user/home/countdown", strings.NewReader(`{"enabled":true,"title":"考研","targetDate":"2027-02-29","quotes":[]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	var value struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil || value.Code != 400 {
		t.Fatalf("bad date was accepted: %s", response.Body)
	}
}
