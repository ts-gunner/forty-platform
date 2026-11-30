package main

import (
	"github.com/ts-gunner/forty-platform/internal"
)

func main() {
	app := internal.NewApp()
	defer app.Close()
	internal.NewRouter(app).Run(":" + app.AppConfig.Server.Port)
}
