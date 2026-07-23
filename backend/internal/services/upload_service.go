package services

import (
	"context"
	"database/sql"
	"io"

	"upload_s3.com/internal/data"
	"upload_s3.com/internal/utils"
	"upload_s3.com/s3_utility"
)

type FileStreamOutput struct {
	Body          io.ReadCloser
	ContentLength int64
	ContentType   string
}

type UploadService struct {
	Models *data.Models
}

func NewUploadService(db *sql.DB) *UploadService {
	return &UploadService{
		Models: data.New(db),
	}
}

func (us *UploadService) InsertVideoMetadata(
	file_name string, file_title string, file_size int64, file_type string, is_uploaded bool, is_processed bool, s3_upload_folder string, ctx context.Context,
) (*data.VideoMetadata, error) {

	// generating the file name with uuid
	object_key := file_name + "_" + utils.GenerateUUID() + "." + file_type

	if len(s3_upload_folder) > 0 {
		object_key = s3_upload_folder + "/" + object_key
	}

	url, err := s3_utility.AwsBucketClient.GenerateUploadPreSignedUrl(ctx, object_key, 360)

	if err != nil {
		return nil, err
	}

	video_md_object := data.VideoMetadata{
		FileName:    file_name,
		FileTitle:   file_title,
		FileSize:    file_size,
		ObjectKey:   object_key,
		FileType:    file_type,
		IsUploaded:  is_uploaded,
		IsProcessed: is_processed,
		UploadURL:   url.URL,
	}

	video_md_id, err := us.Models.VideoMetadata.Insert(video_md_object, ctx)

	if err != nil {
		return nil, err
	}

	video_md_object.ID = video_md_id
	return &video_md_object, nil
}

func (us *UploadService) GetInBucketVideoFiles(objectKey string, ctx context.Context) (*FileStreamOutput, error) {
	stream, content_lenght, content_type, err := s3_utility.AwsBucketClient.GetFileStream(ctx, objectKey)

	if err != nil {
		return nil, err
	}

	return &FileStreamOutput{
		Body:          *stream,
		ContentLength: content_lenght,
		ContentType:   content_type,
	}, nil
}

func (us *UploadService) MarkVideoAsUploaded(video_id string, ctx context.Context) error {
	// s3_utility.AwsBucketClient.DownloadFile(ctx, "video1_5e0a39a6-52c4-4058-8e88-518ca309218b.mp4", "/home/vishal/Desktop/video1_5e0a39a6-52c4-4058-8e88-518ca309218b.mp4")
	// s3_utility.AwsBucketClient.DownloadFileWithMultiPart(ctx, "my_first_download.mp4", "/home/vishal/Desktop")
	// t1 := time.Now()
	// err := s3_utility.AwsBucketClient.UploadFile(ctx, "/home/vishal/Desktop/4k_Thetestdata.mp4", "my_first_download.mp4")
	// if err != nil {
	// 	log.Println("Succesfully uploaded file...")
	// }
	// encode_handler := NewEncodeHandlerService()
	// err := encode_handler.DownloadEncodeAndUpload(ctx, "my_first_download.mp4", "/home/vishal/Desktop")
	// t2 := time.Now()
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println(t2.Sub(t1))

	// log.Println(err)
	return data.MarkVideoAsUploaded(video_id, ctx)
}
