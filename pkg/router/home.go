package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func initHomeRouter(rg *gin.RouterGroup) {
	homeGroup := rg.Group("/home")
	{
		homeGroup.GET("", func(c *gin.Context) { c.Status(http.StatusOK) })
	}
}
