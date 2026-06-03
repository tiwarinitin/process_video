package data

import (
	"context"
	"database/sql"
	"time"
)

type Models struct {
	VideoMetadata *VideoMetadata
}

var db *sql.DB
var dbTimeout = 5 * time.Second

// This new instance of the Model have all the empty struct models with which query methods will be executed.
func New(dbPool *sql.DB) *Models {
	db = dbPool
	return &Models{
		VideoMetadata: &VideoMetadata{},
	}
}

type VideoMetadata struct {
	ID          int64     `json:"id"`
	FileName    string    `json:"file_name"`
	FileTitle   string    `json:"file_title"`
	FileSize    int64     `json:"file_size"`
	ObjectKey   string    `json:"object_key"`
	FileType    string    `json:"file_type"`
	IsUploaded  bool      `json:"is_uploaded"`
	IsProcessed bool      `json:"is_processed"`
	UploadURL   string    `json:"upload_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (vmd *VideoMetadata) Insert(video_object VideoMetadata, input_ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(input_ctx, dbTimeout)

	defer cancel()

	stmnt := `INSERT INTO video_metadata (file_name, file_title, file_size, object_key, file_type, is_uploaded, is_processed, upload_url)	
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id;`

	row := db.QueryRowContext(
		ctx,
		stmnt,
		video_object.FileName,
		video_object.FileTitle,
		video_object.FileSize,
		video_object.ObjectKey,
		video_object.FileType,
		video_object.IsUploaded,
		video_object.IsProcessed,
		video_object.UploadURL,
	)

	var newID int64
	err := row.Scan(&newID)

	if err != nil {
		return 0, err
	}
	return newID, nil
}

func MarkVideoAsUploaded(video_id string, input_ctx context.Context) error {
	ctx, cancel := context.WithTimeout(input_ctx, dbTimeout)
	defer cancel()

	stmnt := `UPDATE video_metadata SET is_uploaded = true, updated_at = NOW() WHERE id = $1;`
	_, err := db.ExecContext(ctx, stmnt, video_id)

	if err != nil {
		return err
	}
	return nil
}
