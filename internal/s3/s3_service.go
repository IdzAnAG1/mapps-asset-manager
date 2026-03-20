package s3

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	"mapps_asset/internal/config"
)

const (
	keyPrefixModels = "models"
	keyPrefixAssets = "assets"
)

// ModelMeta — метаданные 3D модели, хранятся как object metadata в S3.
type ModelMeta struct {
	Name   string
	Format string
	URL    string
}

// AssetMeta — метаданные текстуры/ассета, хранятся как object metadata в S3.
type AssetMeta struct {
	Name     string
	MimeType string
	URL      string
	Size     int64
}

// Service инкапсулирует работу с S3: presigned URL для upload/download,
// получение метаданных объектов через HeadObject.
type Service struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string
	presignTTL    time.Duration
	logger        *slog.Logger
}

// New создаёт и возвращает S3 Service.
// Если S3Config.Endpoint задан — используется кастомный endpoint (MinIO, LocalStack и др.)
func New(cfg config.S3Config, logger *slog.Logger) (*Service, error) {
	optFns := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}

	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		optFns = append(optFns, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), optFns...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	clientOpts := []func(*s3.Options){}
	if cfg.Endpoint != "" {
		clientOpts = append(clientOpts,
			func(o *s3.Options) {
				o.BaseEndpoint = aws.String(cfg.Endpoint)
				o.UsePathStyle = true
			},
		)
	}

	client := s3.NewFromConfig(awsCfg, clientOpts...)

	return &Service{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		bucket:        cfg.Bucket,
		presignTTL:    cfg.PresignTTL,
		logger:        logger,
	}, nil
}

// --- Models ---

// GetModelUploadURL генерирует presigned PUT URL для загрузки 3D модели.
// Возвращает URL и сгенерированный model_id.
func (s *Service) GetModelUploadURL(ctx context.Context, name, format, mimeType string) (uploadURL, modelID string, err error) {
	modelID = uuid.NewString()
	key := s.modelKey(modelID, format)

	req, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(mimeType),
		Metadata: map[string]string{
			"name":   name,
			"format": format,
		},
	}, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		return "", "", fmt.Errorf("presign model upload: %w", err)
	}

	s.logger.Info("model upload URL generated", "model_id", modelID, "key", key)
	return req.URL, modelID, nil
}

// GetModel возвращает метаданные модели и presigned GET URL для скачивания.
func (s *Service) GetModel(ctx context.Context, modelID string) (*ModelMeta, error) {
	// Ищем объект по prefix, так как расширение (.glb, .obj, ...) может варьироваться
	prefix := fmt.Sprintf("%s/%s", keyPrefixModels, modelID)

	listOut, err := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, fmt.Errorf("list model objects: %w", err)
	}
	if len(listOut.Contents) == 0 {
		return nil, fmt.Errorf("model %q not found", modelID)
	}

	key := aws.ToString(listOut.Contents[0].Key)

	head, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("head model object: %w", err)
	}

	downloadURL, err := s.presignGetURL(ctx, key)
	if err != nil {
		return nil, err
	}

	return &ModelMeta{
		Name:   head.Metadata["name"],
		Format: head.Metadata["format"],
		URL:    downloadURL,
	}, nil
}

// --- Assets ---

// GetAssetUploadURL генерирует presigned PUT URL для загрузки текстуры/ассета.
// Возвращает URL и сгенерированный asset_id.
func (s *Service) GetAssetUploadURL(ctx context.Context, name, mimeType string) (uploadURL, assetID string, err error) {
	assetID = uuid.NewString()
	key := s.assetKey(assetID)

	req, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(mimeType),
		Metadata: map[string]string{
			"name":      name,
			"mime-type": mimeType,
		},
	}, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		return "", "", fmt.Errorf("presign asset upload: %w", err)
	}

	s.logger.Info("asset upload URL generated", "asset_id", assetID, "key", key)
	return req.URL, assetID, nil
}

// GetAsset возвращает метаданные ассета и presigned GET URL для скачивания.
func (s *Service) GetAsset(ctx context.Context, assetID string) (*AssetMeta, error) {
	key := s.assetKey(assetID)

	head, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("head asset object %q: %w", assetID, err)
	}

	downloadURL, err := s.presignGetURL(ctx, key)
	if err != nil {
		return nil, err
	}

	size := int64(0)
	if head.ContentLength != nil {
		size = *head.ContentLength
	}

	return &AssetMeta{
		Name:     head.Metadata["name"],
		MimeType: head.Metadata["mime-type"],
		URL:      downloadURL,
		Size:     size,
	}, nil
}

// --- helpers ---

func (s *Service) modelKey(modelID, format string) string {
	if format != "" {
		return fmt.Sprintf("%s/%s.%s", keyPrefixModels, modelID, format)
	}
	return fmt.Sprintf("%s/%s", keyPrefixModels, modelID)
}

func (s *Service) assetKey(assetID string) string {
	return fmt.Sprintf("%s/%s", keyPrefixAssets, assetID)
}

func (s *Service) presignGetURL(ctx context.Context, key string) (string, error) {
	req, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		return "", fmt.Errorf("presign get object %q: %w", key, err)
	}
	return req.URL, nil
}
