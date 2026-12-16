package router

import (
	"github.com/dinghen/PixLink/controller"
	"github.com/gin-gonic/gin"
)

func initHomeRouter(rg *gin.RouterGroup) {
	homeGroup := rg.Group("/home")
	{
		homeGroup.GET("", controller.Hanledata)
	}
}
