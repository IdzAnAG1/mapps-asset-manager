package handlers

import (
	"context"
	"log/slog"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	s3svc "mapps_asset/internal/s3"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetAssetHandler(ctx context.Context, req *assetv1.GetAssetRequest, log *slog.Logger, s3 *s3svc.Service) (*assetv1.GetAssetResponse, error) {
	log.Debug("GetAsset: request received", "asset_id", req.GetAssetId())

	if req.GetAssetId() == "" {
		log.Warn("GetAsset: empty asset_id in request")
		return nil, status.Error(codes.InvalidArgument, "asset_id is required")
	}

	log.Debug("GetAsset: fetching asset metadata from S3", "asset_id", req.GetAssetId())

	meta, err := s3.GetAsset(ctx, req.GetAssetId())
	if err != nil {
		log.Error("GetAsset: asset not found or S3 error",
			"asset_id", req.GetAssetId(),
			"error", err,
		)
		return nil, status.Errorf(codes.NotFound, "get asset: %v", err)
	}

	log.Info("GetAsset: asset fetched successfully",
		"asset_id", req.GetAssetId(),
		"name", meta.Name,
		"mime_type", meta.MimeType,
		"size", meta.Size,
	)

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
