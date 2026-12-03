package internal

import (
	"github.com/casbin/casbin/v3"
	"github.com/spf13/viper"
	"github.com/ts-gunner/forty-platform/internal/bootstrap"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	AppConfig *bootstrap.AppConfig
	Viper     *viper.Viper
	Logger    *zap.Logger
	DB        *gorm.DB
	Enforcer  *casbin.SyncedEnforcer
}

func NewApp() *App {
	cfg, viperObject := bootstrap.InitViperConfig("config/config.yaml")
	logger := bootstrap.InitZapLogger(cfg)
	db := bootstrap.NewGormDB(cfg)
	enforcer := bootstrap.NewCasbinEnforcer(db)
	return &App{
		AppConfig: cfg, Viper: viperObject, Logger: logger, DB: db, Enforcer: enforcer,
	}
}

func (a *App) Close() {

}
