package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sarowl/GoGin/entity"
	"github.com/sarowl/GoGin/service"
)

type VideoController interface {
	FindAll() []entity.Video
	Save(ctx *gin.Context) error
}

type controller struct {
	service service.VideoService
}

func New(service service.VideoService) VideoController {
	return &controller{
		service: service,
	}
}

func (c *controller) FindAll() []entity.Video {
	return c.service.FindAll()
}

func (c *controller) Save(ctx *gin.Context) error {
	var video entity.Video
	if err := ctx.ShouldBindJSON(&video); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return err
	}

	saved := c.service.Save(video)
	ctx.JSON(http.StatusOK, saved)
	return nil
}
