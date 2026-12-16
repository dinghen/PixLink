package main

import (
	"github.com/dinghen/PixLink/pkg/router"
	"github.com/gin-gonic/gin"
)

func main() {
	newEngine().Run()
}

func newEngine() *gin.Engine {
	rootRouter := gin.Default()
	router.Setup(rootRouter)
	return rootRouter
}
