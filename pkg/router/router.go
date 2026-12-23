package router

import (
	"net/http"

	"github.com/dinghen/PixLink/controller"
	"github.com/dinghen/PixLink/middleware"
	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/storage/cos"
	"github.com/dinghen/PixLink/services/shorturl"
	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(middleware.Cors(), middleware.Auth())
	apiGroup := r.Group("api")

	v1Group := apiGroup.Group("v1")
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	initHomeRouter(v1Group)

	cfg := config.GetConfig()
	initUploadRouter(v1Group,
		controller.NewUploadHandler(
			cos.NewCosStorageFactory(
				cfg.Cos.BucketUrl,
				cfg.Cos.SecretId,
				cfg.Cos.SecretKey,
				cfg.Cos.CDNDomain),
			shorturl.Shorten),
	)

	r.GET("/", func(c *gin.Context) { http.ServeFile(c.Writer, c.Request, "www/index.html") })

	fileserver := http.FileServer(http.Dir("www"))
	r.NoRoute(gin.WrapH(fileserver))
}
