package router

import (
	"context"
	"errors"
	"net/http"

	"github.com/dinghen/PixLink/controller"
	"github.com/dinghen/PixLink/middleware"
	"github.com/dinghen/PixLink/pkg/storage"
	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	SetupWithDependencies(r, func(c *gin.Context) { c.Next() }, nil, func(context.Context, string, int64, bool) (string, error) {
		return "", errors.New("short-url client is not configured")
	})
}

func SetupWithDependencies(r *gin.Engine, auth gin.HandlerFunc, storageFactory storage.StorageFactory, shorten controller.ShortenFunc) {
	if auth == nil {
		auth = func(c *gin.Context) { c.Next() }
	}
	r.Use(middleware.Cors(), auth)
	apiGroup := r.Group("api")

	v1Group := apiGroup.Group("v1")
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	initHomeRouter(v1Group)

	initUploadRouter(v1Group,
		controller.NewUploadHandler(storageFactory, shorten),
	)

	r.GET("/", func(c *gin.Context) { http.ServeFile(c.Writer, c.Request, "www/index.html") })

	fileserver := http.FileServer(http.Dir("www"))
	r.NoRoute(gin.WrapH(fileserver))
}
