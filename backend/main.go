package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"os"
	"time"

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
var api *bool = flag.Bool("api", true, `Default Api Server: true,Transcoding Server: false`)

func initEnvs() {
	s3AccessKey = os.Getenv("SECRET_ACCESS_KEY")
	s3SecretKey = os.Getenv("ACCESS_KEY_id")
	s3BucketName = os.Getenv("S3_BUCKET")
	downloadFolder = os.Getenv("TRANSCODED_FOLDER_PATH")
}

func onStartUp() (context.Context, *sql.DB) {
	err := godotenv.Load()
	dsn := os.Getenv("DSN")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// init envs variables
	initEnvs()

	// database initialisation code...
	conn, err := db.InitDB(dsn)
	if err != nil {
		log.Fatalf("Error connecting to database: %v\n", err)
	}

	ctx := context.Background()
	// s3 bucket and presigned client initialisation code...
	err = s3_utility.InitS3Client(s3AccessKey, s3SecretKey, s3BucketName, ctx)
	if err != nil {
		log.Fatalf("Error initializing S3 client: %v\n", err)
		panic(err)
	}
	return ctx, conn
}

func mainApiServer() {

	_, conn := onStartUp()
	// closing connection after main api server function
	defer conn.Close()
	router := gin.Default()

	// CORS Middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://*", "*"}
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

func transcodeService() {
	_, conn := onStartUp()
	defer conn.Close()

	log.Println("Started the encoding server...")
	encodeHandler := services.NewEncodeHandlerService(conn)
	ctx := context.Background()

	for {
		id, objectKey, retried, err := encodeHandler.PollDb(ctx)

		if err != nil {
			log.Printf("%v is polling the db for object key\n", err)
			time.Sleep(time.Duration(time.Second * 20))
		} else {
			err := encodeHandler.DownloadEncodeAndUpload(ctx, objectKey, downloadFolder)

			if err != nil {
				log.Printf("%v occured while trying to download, encode and upload video file for object key :: %v\n", err, objectKey)
				time.Sleep(time.Duration(time.Second * 40))
				err = encodeHandler.UpdateTranscodingStatus(ctx, false, id, retried+1)
			} else {
				err = encodeHandler.UpdateTranscodingStatus(ctx, true, id, retried+1)
			}
			if err != nil {
				log.Printf("%v error occured while updating the transcoding status for video id %v", err, id)
			}
		}
	}
}

func main() {
	flag.Parse()

	if *api {
		mainApiServer()
	} else {
		// go run main.go -api=false
		transcodeService()
	}
}
