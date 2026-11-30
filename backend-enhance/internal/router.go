package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/ts-gunner/forty-platform/internal/middleware"
)

func NewRouter(app *App) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.AccessLog(app.Logger))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})
	return r
}
