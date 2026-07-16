package services

import (
	"context"

	"upload_s3.com/ffmpeg_utility"
	"upload_s3.com/s3_utility"
)

type EncodeHandlerService struct {
}

func NewEncodeHandlerService() *EncodeHandlerService {
	return &EncodeHandlerService{}
}

// This function will download the file in multipart download and then will encode the video file for normal chunk for http live streaming
func (encodeHandler *EncodeHandlerService) DownloadEncodeAndUpload(ctx context.Context, objectKey string, defaultProcessFolder string) error {

	//First: downloading the file in the multipart...
	filePath, err := s3_utility.AwsBucketClient.DownloadFileWithMultiPart(ctx, objectKey, defaultProcessFolder)

	if err != nil {
		return err
	}

	// Second: doing the transcoding the downloaded video file...
	err = ffmpeg_utility.FFmPeg.TranscodeVideo(ctx, filePath, defaultProcessFolder)

	if err != nil {
		return err
	}

	return nil
}
