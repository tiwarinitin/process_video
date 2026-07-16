package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"upload_s3.com/internal/api/handlers"
	"upload_s3.com/internal/api/routes"
	"upload_s3.com/internal/db"
	"upload_s3.com/internal/services"
	"upload_s3.com/s3_utility"
)

var s3AccessKey, s3SecretKey, s3BucketName, downloadFolder string

func initEnvs() {
	s3AccessKey = os.Getenv("SECRET_ACCESS_KEY")
	s3SecretKey = os.Getenv("ACCESS_KEY_id")
	s3BucketName = os.Getenv("S3_BUCKET")
	downloadFolder = os.Getenv("TRANSCODED_FOLDER_PATH")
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

	router := gin.Default()

	// CORS Middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://*"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true

	// Allowing router to use the cors middleware.
	router.Use(cors.New(config))

	// api in the path for all the routes
	api_routes := router.Group("/api")

	// initialising the services
	upload_service := services.NewUploadService(conn)

	// initialising the handlers
	video_upload_handler := handlers.NewUploadVideoHandler(upload_service)

	// setting up the routes.
	routes.SetUpUploadVideoRoutes(api_routes, video_upload_handler)

	// running the app
	router.Run()
}
