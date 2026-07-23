package shared

import (
	"context"
	"errors"
	"mime/multipart"
	"net/url"
	"strconv"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/daniel-ojo-williams/FDA/backend/internal/config"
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

func (c *CloudinaryProvider) Upload(ctx context.Context, f multipart.File) (*UploadResult, error) {
	res, err := c.cld.Upload.Upload(ctx, f, uploader.UploadParams{
		ResourceType: "image",
	})

	if err != nil {
		return nil, err
	}

	return &UploadResult{
		Key:       res.PublicID,
		SecureURL: res.SecureURL,
	}, nil
}

func (c *CloudinaryProvider) GenerateUploadSignature(ctx context.Context, data UploadSignatureRequest) (UploadSignatureResult, error) {
	params := url.Values{}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	params.Set("timestamp", timestamp)

	if data.Folder != "" {
		params.Set("folder", data.Folder)
	}
	if data.Tag != "" {
		params.Set("folder", data.Tag)
	}
	signature, err := api.SignParameters(params, c.cld.Config.Cloud.APISecret)

	if err != nil {
		return UploadSignatureResult{}, err
	}

	return UploadSignatureResult{Signature: signature, Timestamp: timestamp}, nil
}
