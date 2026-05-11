package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/repository"
	"bigo-backend-go/pkg/response"
	"bigo-backend-go/pkg/utils"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.AuthError(c, "未提供认证Token")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.AuthError(c, "Token格式错误")
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			response.AuthError(c, "Token无效或已过期")
			c.Abort()
			return
		}

		// 验证 Token 是否被注销
		var session model.AuthTokenSession
		if err := repository.DB.Where("token = ? AND revoked = ?", tokenString, false).First(&session).Error; err != nil {
			response.AuthError(c, "Token已被注销或不存在")
			c.Abort()
			return
		}

		// 将 UserID 保存到上下文中
		c.Set("userID", claims.UserID)
		c.Next()
	}
}
