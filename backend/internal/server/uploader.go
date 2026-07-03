package server

import (
	"context"
	"mime/multipart"
)

type UploadResult struct {
	SecureURL string
	Key       string
}

type Uploader interface {
	Upload(ctx context.Context, file multipart.File) (*UploadResult, error)
}
