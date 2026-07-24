package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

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
		c.JSON(500, gin.H{"error": "Failed to insert video metadata"})
		return
	}

	c.JSON(200, gin.H{"data": data})
}

func (h *UploadVideoHandler) VideoUploadedHandler(c *gin.Context) {
	err := h.service.MarkVideoAsUploaded(c.Param("id"), c.Request.Context())

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to mark video as uploaded"})
		log.Println(err)
		return
	}

	c.JSON(200, gin.H{"message": "Video marked as uploaded successfully"})
}

func (h *UploadVideoHandler) VideoStreamHandler(c *gin.Context) {
	file_name := c.Param("file_name")

	var content_type string
	var content_length int64 = -1

	if strings.HasSuffix(file_name, ".m3u8") {
		content_type = "application/x-mpegURL"
	} else if strings.HasSuffix(file_name, ".m4s") {
		content_type = "video/iso.segment"
	} else if strings.HasSuffix(file_name, ".mp4") {
		content_type = "video/mp4"
	}

	stream_obj, err := h.service.GetInBucketVideoFiles(file_name, c.Request.Context())

	if err != nil {
		c.JSON(400, gin.H{"error": "Failed to fetch the file..."})
		return
	}

	// we need to close the network socket connection which is provided by os
	// we do this after the handler function...
	defer stream_obj.Body.Close()

	content_length = (*stream_obj).ContentLength

	extraHeaders := map[string]string{}
	c.DataFromReader(
		http.StatusOK,
		content_length,
		content_type,
		(*stream_obj).Body, // Passes the io.Reader stream from S3 directly
		extraHeaders,
	)
}

func (h *UploadVideoHandler) ListVideoFiles(c *gin.Context) {
	var offset, limit int
	var err error

	offset_string := c.Query("offset")
	limit_string := c.Query("limit")

	// fetching offset
	if offset_string == "" {
		offset = 10
	} else {
		offset, err = strconv.Atoi(offset_string)

		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid offset value"})
			return
		}
	}

	// fetchig limit
	if limit_string == "" {
		limit = 10
	} else {
		limit, err = strconv.Atoi(limit_string)

		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid limit value"})
			return
		}
	}

	data, err := h.service.ListVideosService(c.Request.Context(), offset, limit)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"data": data})
}
