package shared

import (
	"context"
	"errors"
	"mime/multipart"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/daniel-ojo-williams/FDA/backend/internal/config"
	"github.com/daniel-ojo-williams/FDA/backend/internal/server"
)

var ErrFileNotFound = errors.New("File not found")

type CloudinaryProvider struct {
	cld *cloudinary.Cloudinary
}

func NewCloudinaryProvider(cfg config.Config) (*CloudinaryProvider, error) {
	cld, err := cloudinary.NewFromURL(cfg.CLOUDINARY_URL)
	if err != nil {
		return nil, err
	}
	cld.Config.URL.Secure = true

	return &CloudinaryProvider{
		cld: cld,
	}, nil
}

func (c *CloudinaryProvider) Upload(ctx context.Context, f multipart.File) (*server.UploadResult, error) {
	res, err := c.cld.Upload.Upload(ctx, f, uploader.UploadParams{
		ResourceType: "image",
	})

	if err != nil {
		return nil, err
	}

	return &server.UploadResult{
		Key: res.PublicID,
		SecureURL: res.SecureURL,
	}, nil
}
