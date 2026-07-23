package services

import (
	"context"
	"database/sql"
	"log"
	"os"

	"upload_s3.com/ffmpeg_utility"
	"upload_s3.com/internal/data"
	"upload_s3.com/s3_utility"
)

type EncodeHandlerService struct {
	Models *data.Models
}

func NewEncodeHandlerService(db *sql.DB) *EncodeHandlerService {
	return &EncodeHandlerService{
		Models: data.New(db),
	}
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

// Function polls the video to be transcoded...
func (encodeHandler *EncodeHandlerService) PollDb(ctx context.Context) (int64, string, int, error) {

	id, objectKey, retry_attempt, err := encodeHandler.Models.VideoMetadata.PollNonEncodedVideo(ctx)
	if err != nil {
		return 0, "", 0, err
	}
	return id, objectKey, retry_attempt, nil
}

// Updates transcoding status in the db...
func (encodeHandler *EncodeHandlerService) UpdateTranscodingStatus(ctx context.Context, status bool, id int64, retry_attempt int) error {
	return encodeHandler.Models.VideoMetadata.UpdatingTranscodeStatus(ctx, status, id, retry_attempt)
}
