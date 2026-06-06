package handlers

import (
	"log"

	"github.com/gin-gonic/gin"
	"upload_s3.com/internal/services"
)

// Video Metadata input request struct
type VideoMetaDataRequest struct {
	FileName  string `json:"file_name"`
	FileTitle string `json:"file_title"`
	FileSize  int64  `json:"file_size"`
	FileType  string `json:"file_type"`
}

type UploadVideoHandler struct {
	service *services.UploadService
}

func NewUploadVideoHandler(service *services.UploadService) *UploadVideoHandler {
	return &UploadVideoHandler{
		service: service,
	}
}

func (h *UploadVideoHandler) UploadVideoHandler(c *gin.Context) {

	var req VideoMetaDataRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return
	}

	data, err := h.service.InsertVideoMetadata(req.FileName, req.FileTitle, req.FileSize, req.FileType, false, false, "", c.Request.Context())

	if err != nil {
		log.Printf("Error inserting video metadata: %v\n", err)
		c.JSON(500, gin.H{"error": "Failed to insert video metadata"})
		return
	}

	c.PureJSON(200, gin.H{"data": data})
}

func (h *UploadVideoHandler) VideoUploadedHandler(c *gin.Context) {
	err := h.service.MarkVideoAsUploaded(c.Param("id"), c.Request.Context())

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to mark video as uploaded"})
		return
	}

	c.JSON(200, gin.H{"message": "Video marked as uploaded successfully"})
}
