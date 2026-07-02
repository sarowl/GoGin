// service/video-service.go
package service

import "github.com/sarowl/GoGin/entity"

type VideoService interface {
	Save(entity.Video) entity.Video
	FindAll() []entity.Video
	// You can add fields here if needed, such as a database connection or configuration
}

type videoService struct {
	videos []entity.Video
}

func New() VideoService {
	return &videoService{}
}

func (s *videoService) Save(video entity.Video) entity.Video {
	s.videos = append(s.videos, video)
	return video
}

func (service *videoService) FindAll() []entity.Video {
	return service.videos
}
