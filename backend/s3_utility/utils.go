package s3_utility

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var AwsBucketClient *BucketClient
var bucketName string

// Here the initialisation is done for the single s3 bucket since we will initialize it in the begining of application  only.
func InitS3Client(access_key string, secret_key string, bucket_name string, ctx context.Context) error {

	// aws sdk configuration with static credentials provider
	// sdkConfig, err := config.LoadDefaultConfig(
	// 	ctx,
	// 	config.WithCredentialsProvider(
	// 		credentials.NewStaticCredentialsProvider(
	// 			access_key,
	// 			secret_key,
	// 			"",
	// 		),
	// 	),
	// )

	sdkConfig, err := config.LoadDefaultConfig(ctx)

	if err != nil {
		return err
	}

	// aws bucket client initialisation.
	s3Client := s3.NewFromConfig(sdkConfig)

	// presign client initialisation.
	preSignClient := s3.NewPresignClient(s3Client)

	// Multipart/Concurrent downloader initialization.
	multiPartDownloader := manager.NewDownloader(s3Client)

	s3_client := BucketClient{
		S3Client:             s3Client,
		PresignClient:        preSignClient,
		ConcurrentDownloader: multiPartDownloader,
	}

	AwsBucketClient = &s3_client

	//Initialising the bucket name
	bucketName = bucket_name
	return nil
}

// This returns the default folder where we download the s3 object.
func getMultiPartDownloadFolderName(objectKey string, defaultDownloadFolder string) string {

	//  getting the folder name where we can do multipart download...
	fileType := filepath.Ext(objectKey)
	fileName := strings.TrimSuffix(objectKey, fileType)

	if len(defaultDownloadFolder) > 0 {
		fileName = filepath.Join(defaultDownloadFolder, fileName)
	}
	return fileName
}

// Bucket Client

type BucketClient struct {
	S3Client             *s3.Client
	PresignClient        *s3.PresignClient
	ConcurrentDownloader *manager.Downloader
}

func (bucketClient *BucketClient) DownloadFile(parentCtx context.Context, objectKey string, fileName string) error {
	ctx, cancel := context.WithTimeout(parentCtx, time.Second*60)

	defer cancel()

	// getting the file path and creating all the directories in that path...
	folder_path := filepath.Dir(fileName)
	os.MkdirAll(folder_path, 0755)

	result, err := bucketClient.S3Client.GetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(bucketName),
			Key:    aws.String(objectKey),
		},
	)

	if err != nil {
		var noKey *types.NoSuchKey
		if errors.As(err, &noKey) {
			log.Printf("Can't get object %s from bucket %s. No such key exists. \n", objectKey, bucketName)
			err = noKey
		} else {
			log.Printf("Couldn't get object %v: %v. Here's why: %v\n", bucketName, objectKey, err)
		}
	}

	defer result.Body.Close()
	file, err := os.Create(fileName)

	if err != nil {
		log.Printf("Couldn't create file %v. Here's why: %v: %v\n", objectKey, err)
		return err
	}
	defer file.Close()

	body, err := io.ReadAll(result.Body)
	if err != nil {
		log.Printf("Could not read object body from %v. Here's why: %v\n", objectKey, err)
	}

	_, err = file.Write(body)

	if err != nil {
		log.Printf("File downloaded successfully: %s", fileName)
	}
	return err
}

func (bucketClient *BucketClient) ListBucketFiles(parentCtx context.Context) ([]types.Object, error) {
	ctx, cancel := context.WithTimeout(parentCtx, 20*time.Second)
	defer cancel()

	var err error
	var output *s3.ListObjectsV2Output
	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucketName),
	}

	var objects []types.Object
	objectPaginator := s3.NewListObjectsV2Paginator(bucketClient.S3Client, input)

	for objectPaginator.HasMorePages() {
		output, err = objectPaginator.NextPage(ctx)
		if err != nil {
			var noBucket *types.NoSuchBucket
			if errors.As(err, &noBucket) {
				log.Printf("Bucket %s does not exist.\n", bucketName)
				err = noBucket
			}
			break
		} else {
			objects = append(objects, output.Contents...)
		}
	}
	return objects, err
}

func (bucketClient *BucketClient) GenerateUploadPreSignedUrl(parentCtx context.Context, objectKey string, lifetimeSecs int64) (*v4.PresignedHTTPRequest, error) {
	request, err := bucketClient.PresignClient.PresignPutObject(parentCtx, &s3.PutObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = time.Duration(lifetimeSecs * int64(time.Second))
	})

	if err != nil {
		log.Printf("Couldn't get a presigned request to put %v:%v. Here's why: %v\n",
			bucketName, objectKey, err)
	}
	return request, err
}

// function for uploading the files directly to the bucket
func (bucketClient *BucketClient) UploadFile(parentCtx context.Context, filePath, objectKey string) error {
	file, err := os.Open(filePath)

	if err != nil {
		return err
	}
	defer file.Close()

	_, err = bucketClient.S3Client.PutObject(parentCtx,
		&s3.PutObjectInput{
			Bucket: aws.String(bucketName),
			Key:    aws.String(objectKey),
			Body:   file,
		})

	if err != nil {
		log.Printf("Could not upload file %v because of due to :: %v", filePath, objectKey)
		return err
	}

	// this code confirms if the object is uploaded and present in the bucket...
	err = s3.NewObjectExistsWaiter(bucketClient.S3Client).Wait(
		parentCtx, &s3.HeadObjectInput{Bucket: aws.String(bucketName), Key: aws.String(objectKey)}, time.Minute)

	if err != nil {
		log.Printf("Failed attempt to wait for object %s to exist.\n", objectKey)
	}
	return nil
}

// Function for the multi part download...
func (bucketClient *BucketClient) DownloadFileWithMultiPart(parentCtx context.Context, objectKey string, defaultDownloadFolder string) (string, error) {

	// Now creating the folder we need to download the object key
	downloadFolderName := getMultiPartDownloadFolderName(objectKey, defaultDownloadFolder)

	// creating the file path for the specified location...
	downloadObjectFullPath := filepath.Join(downloadFolderName, objectKey)
	_, err := os.Stat(downloadObjectFullPath)

	// removing the pre attempted file download incomplete files...
	if err == nil {
		if err := os.RemoveAll(downloadObjectFullPath); err != nil {
			log.Printf("Could not delete the pre downloaded file...")
			return "", err
		}
	}

	// Creating default folder and the child folder with the object key name....
	os.MkdirAll(downloadFolderName, 0755)

	fileHandler, err := os.OpenFile(downloadObjectFullPath, os.O_CREATE|os.O_RDWR, 0644)

	if err != nil {
		log.Printf("Not able to open the handler for the file :: %v", objectKey)
		return "", err
	}

	defer fileHandler.Close()

	_, err = bucketClient.ConcurrentDownloader.Download(parentCtx, fileHandler, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey),
	})

	if err != nil {
		log.Printf("Something happenend while trying to download the file from the bucket :: %v", err.Error())
		return "", err
	}

	return downloadObjectFullPath, nil
}
