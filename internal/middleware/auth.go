package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"github.com/saurav/medium-api/internal/store"
)

func Auth(keyStore *store.KeyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse{
				Error: "missing API key",
				Code:  http.StatusUnauthorized,
			})
			return
		}
		if !keyStore.ValidateKey(strings.TrimSpace(key)) {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse{
				Error: "invalid or expired API key",
				Code:  http.StatusForbidden,
			})
			return
		}
		c.Next()
	}
}

func AdminAuth(adminToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")
		if token == "" || token != adminToken {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse{
				Error: "invalid admin token",
				Code:  http.StatusUnauthorized,
			})
			return
		}
		c.Next()
	}
}
