// Package storage handles the files in S3: the uploads bucket, which receives files from the browser
// through presigned URLs, and the user-assets bucket, which keeps the files that belong to a record.
//
// The keys match back/ (FileUploadService, UserAssetService):
// "uploads/<userId>/<fileId>" in the uploads bucket, "<assetType>/<userId>/<assetId>" in the user-assets bucket.
package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/mori-akira/jibun-dashboard/api/internal/config"
)

// AssetType is the first part of a user asset key.
type AssetType string

const QualificationCertifications AssetType = "qualification-certifications"

// PresignedURL is a URL that grants one request until ExpiresAt.
type PresignedURL struct {
	URL       string
	ExpiresAt time.Time
}

type Storage struct {
	client  *s3.Client
	presign *s3.PresignClient
	cfg     config.Config
	now     func() time.Time
}

func New(awsCfg aws.Config, cfg config.Config) *Storage {
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.S3Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.S3Endpoint)
			o.UsePathStyle = true
		}
	})
	return &Storage{client: client, presign: s3.NewPresignClient(client), cfg: cfg, now: time.Now}
}

func uploadKey(userID, fileID string) string {
	return "uploads/" + userID + "/" + fileID
}

func assetKey(assetType AssetType, userID, assetID string) string {
	return string(assetType) + "/" + userID + "/" + assetID
}

// PresignUpload returns a URL to PUT the file into the uploads bucket.
// A zero expiresIn means the configured default.
func (s *Storage) PresignUpload(ctx context.Context, userID, fileID string, expiresIn time.Duration) (PresignedURL, error) {
	if expiresIn <= 0 {
		expiresIn = s.cfg.UploadsURLExpiresIn
	}
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.cfg.UploadsBucket),
		Key:    aws.String(uploadKey(userID, fileID)),
	}, s3.WithPresignExpires(expiresIn))
	if err != nil {
		return PresignedURL{}, fmt.Errorf("presign upload: %w", err)
	}
	return PresignedURL{URL: req.URL, ExpiresAt: s.now().Add(expiresIn)}, nil
}

// PresignAssetDownload returns a URL to GET a user asset.
func (s *Storage) PresignAssetDownload(ctx context.Context, assetType AssetType, userID, assetID string) (PresignedURL, error) {
	expiresIn := s.cfg.UserAssetsURLExpiresIn
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.UserAssetsBucket),
		Key:    aws.String(assetKey(assetType, userID, assetID)),
	}, s3.WithPresignExpires(expiresIn))
	if err != nil {
		return PresignedURL{}, fmt.Errorf("presign asset download: %w", err)
	}
	return PresignedURL{URL: req.URL, ExpiresAt: s.now().Add(expiresIn)}, nil
}

// CopyUploadToAsset copies an uploaded file into the user-assets bucket, keeping its ID.
func (s *Storage) CopyUploadToAsset(ctx context.Context, assetType AssetType, userID, fileID string) error {
	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		CopySource: aws.String(s.cfg.UploadsBucket + "/" + uploadKey(userID, fileID)),
		Bucket:     aws.String(s.cfg.UserAssetsBucket),
		Key:        aws.String(assetKey(assetType, userID, fileID)),
	})
	if err != nil {
		return fmt.Errorf("copy upload to asset: %w", err)
	}
	return nil
}

// DeleteAsset deletes a user asset. Deleting a missing asset is not an error.
func (s *Storage) DeleteAsset(ctx context.Context, assetType AssetType, userID, assetID string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.cfg.UserAssetsBucket),
		Key:    aws.String(assetKey(assetType, userID, assetID)),
	})
	if err != nil {
		return fmt.Errorf("delete asset: %w", err)
	}
	return nil
}
