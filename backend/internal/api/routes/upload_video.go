package routes

import (
	"github.com/gin-gonic/gin"
	"upload_s3.com/internal/api/handlers"
)

func SetUpUploadVideoRoutes(router *gin.RouterGroup, handler *handlers.UploadVideoHandler) {
	router.POST("/upload_video", handler.UploadVideoHandler)
	router.POST("/video_uploaded/:id", handler.VideoUploadedHandler)
	router.GET("/video/:file_name", handler.VideoStreamHandler)
	router.GET("/videos", handler.ListVideoFiles)
}
