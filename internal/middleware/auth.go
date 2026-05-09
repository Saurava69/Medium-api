package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
)

func Auth(validKeys []string) gin.HandlerFunc {
	keySet := make(map[string]struct{}, len(validKeys))
	for _, k := range validKeys {
		keySet[strings.TrimSpace(k)] = struct{}{}
	}
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse{
				Error: "missing API key",
				Code:  http.StatusUnauthorized,
			})
			return
		}
		if _, ok := keySet[key]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse{
				Error: "invalid API key",
				Code:  http.StatusForbidden,
			})
			return
		}
		c.Next()
	}
}
