package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func AuthRequired(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {

		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется авторизация"})
			c.Abort()
			return
		}
		c.Next()
	}
}
