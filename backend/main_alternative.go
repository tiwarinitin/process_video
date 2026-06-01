package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
	"upload_s3.com/ffmpeg_utility"
	"upload_s3.com/s3_utility"
)

var region, s3Endpoint, s3AccessKey, s3SecretKey, s3BucketName, downloadFolder string

func main_alternative() {
	log.Println("Here is the program...")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	region = os.Getenv("BUCKET_REGION")
	s3Endpoint = os.Getenv("S3_ENDPOINT")
	s3AccessKey = os.Getenv("SECRET_ACCESS_KEY")
	s3SecretKey = os.Getenv("ACCESS_KEY_id")
	s3BucketName = os.Getenv("S3_BUCKET")
	downloadFolder = os.Getenv("DOWNLOAD_LOCAL_PATH")

	// aws bucket client initialisation code...
	ctx := context.Background()
	sdkConfig, err := config.LoadDefaultConfig(ctx)
	s3Client := s3.NewFromConfig(sdkConfig)
	preSignClient := s3.NewPresignClient(s3Client)
	s3_client := s3_utility.BucketClient{S3Client: s3Client, PresignClient: preSignClient}
	file_path := `C:\Users\VINAY JOSHI\Desktop\test_ffmpeg\sample_1.mp4`
	s3_client.DownloadFile(ctx, s3BucketName, "sample_1.mp4", file_path)

	// url, _ := s3_client.GenerateUploadPreSignedUrl(ctx, s3BucketName, "sample_video.mp4", 900)

	err = ffmpeg_utility.FfmpegUtility{}.TranscodeVideo(ctx, file_path)

	if err != nil {
		log.Printf("Error transcoding video: %v\n", err)
	}
}

// {
// 	Download a single file....
// 	s3_client.DownloadFile(ctx, s3BucketName, "main.go", "downloaded/test_download_file.txt")
// 	var waitGroup sync.WaitGroup
// 	var file_name string
// 	start := time.Now()
// 	object_list, err := s3_client.ListBucketFiles(ctx, s3BucketName)

// 	for _, file_object := range object_list {
// 		file_name = fmt.Sprintf("%s/%s", downloadFolder, *file_object.Key)
// 		waitGroup.Add(1)
// 		go func(parentCtx context.Context, bucketName string, objectKey string, fileName string) {
// 			s3_client.DownloadFile(ctx, bucketName, objectKey, fileName)
// 			waitGroup.Done()
// 		}(ctx, s3BucketName, *file_object.Key, file_name)
// 	}

// 	waitGroup.Wait()

// 	duration := time.Since(start)
// 	log.Printf("Here is the total time taken to download the bucket objects: %v\n", duration)

// }
