package router

import (
	"github.com/dinghen/PixLink/controller"
	"github.com/gin-gonic/gin"
)

func initUploadRouter(rg *gin.RouterGroup) {
	uploadGroup := rg.Group("/file")
	{
		uploadGroup.POST("upload", controller.Uplaod)
	}

}
