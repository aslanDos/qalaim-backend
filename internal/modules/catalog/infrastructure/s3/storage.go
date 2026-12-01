package s3

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/modules/catalog/application/port"
)

// ImageStorage implements port.ImageStorage using an S3-compatible object store (AWS S3 or MinIO).
type ImageStorage struct {
	client        *s3.Client
	bucket        string
	publicBaseURL string
}

// NewImageStorage constructs an S3-compatible ImageStorage client from S3Config.
func NewImageStorage(ctx context.Context, cfg config.S3Config) (*ImageStorage, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(cfg.Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load s3 config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})

	publicBaseURL := strings.TrimRight(cfg.PublicBaseURL, "/")
	if publicBaseURL == "" {
		if cfg.Endpoint != "" {
			publicBaseURL = strings.TrimRight(cfg.Endpoint, "/") + "/" + cfg.Bucket
		} else {
			publicBaseURL = fmt.Sprintf("https://%s.s3.%s.amazonaws.com", cfg.Bucket, cfg.Region)
		}
	}

	return &ImageStorage{
		client:        client,
		bucket:        cfg.Bucket,
		publicBaseURL: publicBaseURL,
	}, nil
}

// EnsureBucket verifies the configured bucket exists and creates it if missing.
func (s *ImageStorage) EnsureBucket(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.bucket),
	})
	if err == nil {
		return nil
	}

	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		_, createErr := s.client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(s.bucket),
		})
		if createErr != nil {
			var owned *types.BucketAlreadyOwnedByYou
			var exists *types.BucketAlreadyExists
			if errors.As(createErr, &owned) || errors.As(createErr, &exists) {
				return nil
			}
			return fmt.Errorf("create s3 bucket %q: %w", s.bucket, createErr)
		}
		return nil
	}

	return fmt.Errorf("head s3 bucket %q: %w", s.bucket, err)
}

// Upload stores the image object in S3/MinIO and returns its key and public URL.
func (s *ImageStorage) Upload(ctx context.Context, input port.UploadImageInput) (port.UploadImageResult, error) {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(input.Key),
		Body:          input.Body,
		ContentType:   aws.String(input.ContentType),
		ContentLength: aws.Int64(input.Size),
	})
	if err != nil {
		return port.UploadImageResult{}, fmt.Errorf("put s3 object: %w", err)
	}

	return port.UploadImageResult{
		Key:         input.Key,
		URL:         s.publicBaseURL + "/" + strings.TrimLeft(input.Key, "/"),
		ContentType: input.ContentType,
		Size:        input.Size,
	}, nil
}
