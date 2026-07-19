package services

import (
	"context"
	"log"
	"os"

	"upload_s3.com/ffmpeg_utility"
	"upload_s3.com/s3_utility"
)

type EncodeHandlerService struct {
}

func NewEncodeHandlerService() *EncodeHandlerService {
	return &EncodeHandlerService{}
}

func deleteFiles(files ...string) {
	for _, file := range files {
		err := os.Remove(file)

		if err != nil {
			log.Printf("%v error occured while trying to clean the file :: %v\n", err, file)
		}
	}
}

// This function will download the file in multipart download and then will encode the video file for normal chunk for http live streaming
func (encodeHandler *EncodeHandlerService) DownloadEncodeAndUpload(ctx context.Context, objectKey string, defaultProcessFolder string) error {

	//First: downloading the file in the multipart...
	filePath, err := s3_utility.AwsBucketClient.DownloadFileWithMultiPart(ctx, objectKey, defaultProcessFolder)
	defer deleteFiles(filePath)

	log.Println(filePath, "this is the file path....")

	if err != nil {
		return err
	}

	// Second: doing the transcoding the downloaded video file...
	listOfFiles, err := ffmpeg_utility.FFmPeg.TranscodeVideo(ctx, filePath, defaultProcessFolder)
	for _, file := range listOfFiles {
		log.Println(file, "these are the files...")
	}
	defer deleteFiles(listOfFiles...)

	if err != nil {
		return err
	}

	// Uploading the files
	err = s3_utility.AwsBucketClient.UploadFiles(ctx, listOfFiles...)

	if err != nil {
		return err
	}

	return nil
}
