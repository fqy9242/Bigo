package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Result 统一响应结构
type Result struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

const (
	CodeSuccess = 200
	CodeError   = 500
	CodeAuth    = 401
)

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Result{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Result{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

func ServerError(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Result{
		Code:    CodeError,
		Message: message,
		Data:    nil,
	})
}

func AuthError(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Result{
		Code:    CodeAuth,
		Message: message,
		Data:    nil,
	})
}
