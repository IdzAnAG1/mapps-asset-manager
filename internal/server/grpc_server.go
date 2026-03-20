package server

import (
	"context"
	"log/slog"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	s3svc "mapps_asset/internal/s3"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GrpcAssetServer — gRPC сервер Asset Manager.
// Реализует assetv1.AssetManagerServer, проксируя вызовы в S3Service.
type GrpcAssetServer struct {
	assetv1.UnimplementedAssetManagerServer
	Logger *slog.Logger
	S3     *s3svc.Service
}

// GetModelUploadURL генерирует presigned PUT URL для загрузки 3D модели в S3.
func (gs *GrpcAssetServer) GetModelUploadURL(ctx context.Context, req *assetv1.GetModelUploadURLRequest) (*assetv1.GetModelUploadURLResponse, error) {
	uploadURL, modelID, err := gs.S3.GetModelUploadURL(ctx, req.GetName(), req.GetFormat(), req.GetMimeType())
	if err != nil {
		gs.Logger.Error("GetModelUploadURL failed", "error", err)
		return nil, status.Errorf(codes.Internal, "generate model upload URL: %v", err)
	}

	return &assetv1.GetModelUploadURLResponse{
		UploadUrl: uploadURL,
		ModelId:   modelID,
	}, nil
}

// GetModel возвращает метаданные 3D модели и presigned GET URL для скачивания.
func (gs *GrpcAssetServer) GetModel(ctx context.Context, req *assetv1.GetModelRequest) (*assetv1.GetModelResponse, error) {
	meta, err := gs.S3.GetModel(ctx, req.GetModelId())
	if err != nil {
		gs.Logger.Error("GetModel failed", "model_id", req.GetModelId(), "error", err)
		return nil, status.Errorf(codes.NotFound, "get model: %v", err)
	}

	return &assetv1.GetModelResponse{
		Model: &assetv1.Model3D{
			Id:     req.GetModelId(),
			Name:   meta.Name,
			Url:    meta.URL,
			Format: meta.Format,
		},
	}, nil
}

// GetAssetUploadURL генерирует presigned PUT URL для загрузки текстуры/ассета в S3.
func (gs *GrpcAssetServer) GetAssetUploadURL(ctx context.Context, req *assetv1.GetAssetUploadURLRequest) (*assetv1.GetAssetUploadURLResponse, error) {
	uploadURL, assetID, err := gs.S3.GetAssetUploadURL(ctx, req.GetName(), req.GetMimeType())
	if err != nil {
		gs.Logger.Error("GetAssetUploadURL failed", "error", err)
		return nil, status.Errorf(codes.Internal, "generate asset upload URL: %v", err)
	}

	return &assetv1.GetAssetUploadURLResponse{
		UploadUrl: uploadURL,
		AssetId:   assetID,
	}, nil
}

// GetAsset возвращает метаданные ассета и presigned GET URL для скачивания.
func (gs *GrpcAssetServer) GetAsset(ctx context.Context, req *assetv1.GetAssetRequest) (*assetv1.GetAssetResponse, error) {
	meta, err := gs.S3.GetAsset(ctx, req.GetAssetId())
	if err != nil {
		gs.Logger.Error("GetAsset failed", "asset_id", req.GetAssetId(), "error", err)
		return nil, status.Errorf(codes.NotFound, "get asset: %v", err)
	}

	return &assetv1.GetAssetResponse{
		Asset: &assetv1.Asset{
			Id:       req.GetAssetId(),
			Name:     meta.Name,
			Url:      meta.URL,
			MimeType: meta.MimeType,
			Size:     meta.Size,
		},
	}, nil
}
