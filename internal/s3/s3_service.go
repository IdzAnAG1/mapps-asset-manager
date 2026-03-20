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

type ModelMeta struct {
	Name   string
	Format string
	URL    string
}

type AssetMeta struct {
	Name     string
	MimeType string
	URL      string
	Size     int64
}

type Service struct {
	client              *s3.Client
	presignClient       *s3.PresignClient
	publicPresignClient *s3.PresignClient
	bucket              string
	presignTTL          time.Duration
	logger              *slog.Logger
}

func New(cfg config.S3Config, logger *slog.Logger) (*Service, error) {
	logger.Debug("s3: initializing client", "endpoint", cfg.Endpoint, "region", cfg.Region, "bucket", cfg.Bucket)

	optFns := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}

	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		logger.Debug("s3: using static credentials")
		optFns = append(optFns, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		))
	} else {
		logger.Warn("s3: no credentials provided, falling back to default credential chain")
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), optFns...)
	if err != nil {
		logger.Error("s3: failed to load aws config", "error", err)
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	clientOpts := []func(*s3.Options){}
	if cfg.Endpoint != "" {
		logger.Debug("s3: using custom endpoint", "endpoint", cfg.Endpoint)
		clientOpts = append(clientOpts,
			func(o *s3.Options) {
				o.BaseEndpoint = aws.String(cfg.Endpoint)
				o.UsePathStyle = true
			},
		)
	}

	client := s3.NewFromConfig(awsCfg, clientOpts...)

	publicClientOpts := []func(*s3.Options){}
	if cfg.PublicEndpoint != "" {
		logger.Debug("s3: using public endpoint for presign", "public_endpoint", cfg.PublicEndpoint)
		publicClientOpts = append(publicClientOpts,
			func(o *s3.Options) {
				o.BaseEndpoint = aws.String(cfg.PublicEndpoint)
				o.UsePathStyle = true
			},
		)
	} else {
		publicClientOpts = clientOpts
	}
	publicClient := s3.NewFromConfig(awsCfg, publicClientOpts...)

	logger.Info("s3: client initialized", "bucket", cfg.Bucket, "region", cfg.Region, "presign_ttl", cfg.PresignTTL)

	return &Service{
		client:              client,
		presignClient:       s3.NewPresignClient(client),
		publicPresignClient: s3.NewPresignClient(publicClient),
		bucket:              cfg.Bucket,
		presignTTL:          cfg.PresignTTL,
		logger:              logger,
	}, nil
}

func (s *Service) GetModelUploadURL(ctx context.Context, name, format, mimeType string) (uploadURL, modelID string, err error) {
	modelID = uuid.NewString()
	key := s.modelKey(modelID, format)

	s.logger.Debug("s3: generating model presigned PUT URL", "model_id", modelID, "key", key, "mime_type", mimeType)

	req, err := s.publicPresignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(mimeType),
		Metadata: map[string]string{
			"name":   name,
			"format": format,
		},
	}, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		s.logger.Error("s3: failed to presign model PUT", "model_id", modelID, "key", key, "error", err)
		return "", "", fmt.Errorf("presign model upload: %w", err)
	}

	s.logger.Info("s3: model upload URL generated", "model_id", modelID, "key", key, "ttl", s.presignTTL)
	return req.URL, modelID, nil
}

func (s *Service) GetModel(ctx context.Context, modelID string) (*ModelMeta, error) {
	prefix := fmt.Sprintf("%s/%s", keyPrefixModels, modelID)

	s.logger.Debug("s3: listing objects for model", "model_id", modelID, "prefix", prefix)

	listOut, err := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		s.logger.Error("s3: failed to list model objects", "model_id", modelID, "prefix", prefix, "error", err)
		return nil, fmt.Errorf("list model objects: %w", err)
	}
	if len(listOut.Contents) == 0 {
		s.logger.Warn("s3: model not found", "model_id", modelID, "prefix", prefix)
		return nil, fmt.Errorf("model %q not found", modelID)
	}

	key := aws.ToString(listOut.Contents[0].Key)
	s.logger.Debug("s3: model object found", "model_id", modelID, "key", key)

	head, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		s.logger.Error("s3: failed to head model object", "model_id", modelID, "key", key, "error", err)
		return nil, fmt.Errorf("head model object: %w", err)
	}

	downloadURL, err := s.presignGetURL(ctx, key)
	if err != nil {
		return nil, err
	}

	s.logger.Info("s3: model metadata fetched", "model_id", modelID, "name", head.Metadata["name"], "format", head.Metadata["format"])

	return &ModelMeta{
		Name:   head.Metadata["name"],
		Format: head.Metadata["format"],
		URL:    downloadURL,
	}, nil
}

func (s *Service) GetAssetUploadURL(ctx context.Context, name, mimeType string) (uploadURL, assetID string, err error) {
	assetID = uuid.NewString()
	key := s.assetKey(assetID)

	s.logger.Debug("s3: generating asset presigned PUT URL", "asset_id", assetID, "key", key, "mime_type", mimeType)

	req, err := s.publicPresignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(mimeType),
		Metadata: map[string]string{
			"name":      name,
			"mime-type": mimeType,
		},
	}, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		s.logger.Error("s3: failed to presign asset PUT", "asset_id", assetID, "key", key, "error", err)
		return "", "", fmt.Errorf("presign asset upload: %w", err)
	}

	s.logger.Info("s3: asset upload URL generated", "asset_id", assetID, "key", key, "ttl", s.presignTTL)
	return req.URL, assetID, nil
}

func (s *Service) GetAsset(ctx context.Context, assetID string) (*AssetMeta, error) {
	key := s.assetKey(assetID)

	s.logger.Debug("s3: fetching asset metadata", "asset_id", assetID, "key", key)

	head, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		s.logger.Error("s3: failed to head asset object", "asset_id", assetID, "key", key, "error", err)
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

	s.logger.Info("s3: asset metadata fetched", "asset_id", assetID, "name", head.Metadata["name"], "size", size)

	return &AssetMeta{
		Name:     head.Metadata["name"],
		MimeType: head.Metadata["mime-type"],
		URL:      downloadURL,
		Size:     size,
	}, nil
}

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
	s.logger.Debug("s3: generating presigned GET URL", "key", key, "ttl", s.presignTTL)

	req, err := s.publicPresignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(s.presignTTL))
	if err != nil {
		s.logger.Error("s3: failed to presign GET", "key", key, "error", err)
		return "", fmt.Errorf("presign get object %q: %w", key, err)
	}

	s.logger.Debug("s3: presigned GET URL generated", "key", key)
	return req.URL, nil
}
