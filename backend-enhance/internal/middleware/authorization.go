package middleware

import "github.com/gin-gonic/gin"

func IdentityVerification() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
