package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"upload_s3.com/internal/db"
	"upload_s3.com/internal/services"
	"upload_s3.com/s3_utility"
)

var s3AccessKey, s3SecretKey, s3BucketName, downloadFolder string

func initEnvs() {
	s3AccessKey = os.Getenv("SECRET_ACCESS_KEY")
	s3SecretKey = os.Getenv("ACCESS_KEY_id")
	s3BucketName = os.Getenv("S3_BUCKET")
	downloadFolder = os.Getenv("DOWNLOAD_LOCAL_PATH")
}

func main() {

	err := godotenv.Load()
	dsn := os.Getenv("DSN")
	ctx := context.Background()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// init envs variables
	initEnvs()

	// database initialisation code...
	conn, err := db.InitDB(dsn)
	if err != nil {
		log.Fatalf("Error connecting to database: %v\n", err)
		panic(err)
	}
	defer conn.Close()

	// s3 bucket and presigned client initialisation code...
	err = s3_utility.InitS3Client(s3AccessKey, s3SecretKey, s3BucketName, ctx)
	if err != nil {
		log.Fatalf("Error initializing S3 client: %v\n", err)
		panic(err)
	}
	upload_service := services.NewUploadService(conn)

	func() {

		obj, err := upload_service.InsertVideoMetadata("third_coded_video_upload", "Third Sample Video", 1024, "mp4", false, false, "", ctx)

		if err != nil {
			log.Printf("Error inserting video metadata: %v\n", err)
		}

		log.Println(obj.UploadURL)
	}()

}
