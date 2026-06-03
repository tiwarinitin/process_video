CREATE TABLE IF NOT EXISTS VIDEO_METADATA (
    id SERIAL PRIMARY KEY,
    file_name  TEXT NOT NULL, 
    file_title VARCHAR(128) NOT NULL, 
    file_size BIGINT NOT NULL, 
    object_key TEXT NOT NULL, 
    file_type VARCHAR(64) NOT NULL, 
    is_uploaded boolean NOT NULL DEFAULT FALSE,
    is_processed boolean NOT NULL DEFAULT FALSE,
    upload_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)