package example

import (
	"github.com/gin-gonic/gin"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/example/http/controller"
)

type Provider struct{}

func (*Provider) Register(api *gin.RouterGroup) {
	v1 := api.Group("/example/v1")
	settings := controller.Settings{}
	v1.GET("/settings/basic", settings.Get)
	v1.PUT("/settings/basic", settings.Save)
}
