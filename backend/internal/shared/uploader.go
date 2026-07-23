package shared

import (
	"context"
	"mime/multipart"
)

type UploadResult struct {
	SecureURL string
	Key       string
}

type UploadSignatureResult struct {
	Signature string `json:"signature"`
	Timestamp string `json:"timestamp"`
}

type UploadSignatureRequest struct {
	Folder string `json:"folder"`
	Tag    string `json:"tag"`
}

type Uploader interface {
	Upload(ctx context.Context, file multipart.File) (*UploadResult, error)
	GenerateUploadSignature(ctx context.Context, data UploadSignatureRequest) (UploadSignatureResult, error)
}
