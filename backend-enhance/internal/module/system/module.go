package system

import (
	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/ts-gunner/forty-platform/internal/module/system/handler"
	"github.com/ts-gunner/forty-platform/internal/module/system/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Module struct {
	authHandler *handler.AuthHandler
}
type Providers struct{}

func New(db *gorm.DB, logger *zap.Logger, enforcer *casbin.SyncedEnforcer) (*Module, Providers) {
	authSvc := service.NewAuthService(db, logger, enforcer)
	m := &Module{
		authHandler: handler.NewAuthHandler(authSvc),
	}
	return m, Providers{}
}

func (m *Module) RegisterRoutes(rg *gin.RouterGroup, authMW gin.HandlerFunc) {
	sys := rg.Group("/system")
	sys.POST("/auth/admin_login", m.authHandler.AdminLogin)
	
	// 之后搬 getCurrentUser 时挂这里，需要鉴权：
	// authed := sys.Use(authMW)
	// authed.GET("/auth/currentUser", m.authHandler.GetCurrentUser)
}
