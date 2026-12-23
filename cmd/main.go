package main

import (
	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/router"
	"github.com/gin-gonic/gin"
)

func main() {
	newEngine().Run()
}

func newEngine() *gin.Engine {
	config.InitConfig("dev.config.yaml")
	rootRouter := gin.Default()
	router.Setup(rootRouter)
	return rootRouter
}
