package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	apiGroup := r.Group("api")

	v1Group := apiGroup.Group("v1")

	initHomeRouter(v1Group)
	initUploadRouter(v1Group)

}
