package main

import (
	"io"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sarowl/GoGin/controller"
	"github.com/sarowl/GoGin/middlewares"
	"github.com/sarowl/GoGin/service"
)

var (
	videoService    service.VideoService       = service.New()
	videoController controller.VideoController = controller.New(videoService)
)

func setupLogOutput() {
	f, _ := os.Create("gin.log")
	gin.DefaultWriter = io.MultiWriter(f, os.Stdout)
}

func main() {
	setupLogOutput()
	server := gin.New()

	server.Use(gin.Recovery(), middlewares.Logger(), middlewares.BasicAuth())

	server.GET("/videos", func(ctx *gin.Context) {
		ctx.JSON(200, videoController.FindAll())
	})

	server.POST("/videos", func(ctx *gin.Context) {
		videoController.Save(ctx)
	})

	server.Run() // Default runs on :8080
}
