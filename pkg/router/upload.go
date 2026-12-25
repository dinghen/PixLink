package router

import (
	"github.com/gin-gonic/gin"
)

func initUploadRouter(rg *gin.RouterGroup, upload gin.HandlerFunc) {
	uploadGroup := rg.Group("/file")
	uploadGroup.POST("upload", upload)
}
