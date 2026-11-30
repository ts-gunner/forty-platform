package internal

import (
	"github.com/spf13/viper"
	"github.com/ts-gunner/forty-platform/internal/bootstrap"
	"go.uber.org/zap"
)

type App struct {
	AppConfig *bootstrap.AppConfig
	Viper     *viper.Viper
	Logger    *zap.Logger
}

func NewApp() *App {
	cfg, viperObject := bootstrap.InitViperConfig("config/config.yaml")
	logger := bootstrap.InitZapLogger(cfg)
	return &App{
		AppConfig: cfg, Viper: viperObject, Logger: logger,
	}
}

func (a *App) Close() {

}
