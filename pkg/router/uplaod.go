package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func initUploadRouter(rg *gin.RouterGroup) {
	uploadGroup := rg.Group("/file")
	{
		uploadGroup.POST("upload", func(c *gin.Context) { c.Status(http.StatusOK) })
	}

}
