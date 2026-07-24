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

func NewModel() Models {
	return Models{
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

func (vmd *VideoMetadata) ListVideos(input_ctx context.Context, offset, limit int) ([]*VideoMetadata, error) {
	stmnt := `SELECT id, file_name, file_title, file_size, object_key, created_at, updated_at FROM video_metadata WHERE is_uploaded = True AND is_processed = True ORDER BY updated_at offset $1 limit $2;`
	ctx, cancel := context.WithTimeout(input_ctx, dbTimeout)
	defer cancel()

	rows, err := db.QueryContext(
		ctx,
		stmnt,
		offset,
		limit,
	)

	if err != nil {
		return nil, err
	}

	var db_rows []*VideoMetadata

	for rows.Next() {
		var item VideoMetadata
		err = rows.Scan(&item.ID, &item.FileName, &item.FileTitle, &item.FileSize, &item.ObjectKey, &item.CreatedAt, &item.UpdatedAt)

		if err != nil {
			return nil, err
		}
		db_rows = append(db_rows, &item)

	}

	return db_rows, err
}

func (vmd *VideoMetadata) PollNonEncodedVideo(input_ctx context.Context) (int64, string, int, error) {
	ctx, cancel := context.WithTimeout(input_ctx, dbTimeout)
	defer cancel()
	stmnt := `SELECT id, object_key, transcode_retry from video_metadata WHERE is_uploaded = True AND is_processed = False AND transcode_retry < 3 order by CREATED_AT LIMIT 1;`

	row := db.QueryRowContext(
		ctx,
		stmnt,
	)

	var id int64
	var objectKey string
	var retry int

	err := row.Scan(&id, &objectKey, &retry)

	if err != nil {
		return 0, "", 0, err
	}

	return id, objectKey, retry, nil
}

func (vmd *VideoMetadata) UpdatingTranscodeStatus(ctx context.Context, status bool, video_id int64, retry_attempt int) error {
	// This query works fine with single worker instance of the transcode service.
	// If there are multiple servers in that case there might be race condition
	// And multiple servers might actually process a single video.
	// Better solution that can of thought of to put messaging queues
	// And let the task be pulled and pushed from the messaging queue.

	stmnt := `UPDATE video_metadata set is_processed = $2, transcode_retry = $3, updated_at = NOW() WHERE id = $1;`

	_, err := db.ExecContext(ctx, stmnt, video_id, status, retry_attempt)

	if err != nil {
		return err
	}

	return nil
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
