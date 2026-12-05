package common

import (
	"github.com/gin-gonic/gin"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/common/command"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/common/http/controller"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/common/http/middleware"
	"github.com/we7coreteam/w7-rangine-go/v2/pkg/support/console"
	"github.com/we7coreteam/w7-rangine-go/v2/pkg/support/facade"
)

type Provider struct{}

func (*Provider) Register(engine *gin.Engine, api *gin.RouterGroup) {
	home := engine.Group("/home", middleware.Home{}.Process)
	home.GET("/index", controller.Home{}.Index)
	home.GET("/ws", controller.Home{}.Ws)

	engine.GET("/favicon.ico", controller.Home{}.Fav)
	api.GET("/common/home/health", controller.Home{}.Health)
	if facade.GetConfig().GetString("app.env") == "debug" {
		engine.GET("/", controller.Home{}.Debug)
	}
}

func (*Provider) RegisterCommands(c console.Console) {
	c.RegisterCommand(new(command.Test))
}
