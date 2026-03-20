package server

import (
	"context"
	"log/slog"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	"mapps_asset/internal/domain/handlers"
	s3svc "mapps_asset/internal/s3"
)

type GrpcAssetServer struct {
	assetv1.UnimplementedAssetManagerServer
	Logger *slog.Logger
	S3     *s3svc.Service
}

func (gs *GrpcAssetServer) GetModelUploadURL(ctx context.Context, req *assetv1.GetModelUploadURLRequest) (*assetv1.GetModelUploadURLResponse, error) {
	return handlers.GetModelUploadURLHandler(ctx, req, gs.Logger, gs.S3)
}

func (gs *GrpcAssetServer) GetModel(ctx context.Context, req *assetv1.GetModelRequest) (*assetv1.GetModelResponse, error) {
	return handlers.GetModelHandler(ctx, req, gs.Logger, gs.S3)
}

func (gs *GrpcAssetServer) GetAssetUploadURL(ctx context.Context, req *assetv1.GetAssetUploadURLRequest) (*assetv1.GetAssetUploadURLResponse, error) {
	return handlers.GetAssetUploadURLHandler(ctx, req, gs.Logger, gs.S3)
}

func (gs *GrpcAssetServer) GetAsset(ctx context.Context, req *assetv1.GetAssetRequest) (*assetv1.GetAssetResponse, error) {
	return handlers.GetAssetHandler(ctx, req, gs.Logger, gs.S3)
}
