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

	r.GET("/", func(c *gin.Context) { http.ServeFile(c.Writer, c.Request, "www/index.html") })

	fileserver := http.FileServer(http.Dir("www"))
	r.NoRoute(gin.WrapH(fileserver))
}
