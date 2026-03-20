package handlers

import (
	"context"
	"log/slog"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	s3svc "mapps_asset/internal/s3"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetAssetUploadURLHandler(ctx context.Context, req *assetv1.GetAssetUploadURLRequest, log *slog.Logger, s3 *s3svc.Service) (*assetv1.GetAssetUploadURLResponse, error) {
	log.Debug("GetAssetUploadURL: request received", "name", req.GetName(), "mime_type", req.GetMimeType())

	if req.GetName() == "" {
		log.Warn("GetAssetUploadURL: empty name in request")
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetMimeType() == "" {
		log.Warn("GetAssetUploadURL: empty mime_type in request", "name", req.GetName())
		return nil, status.Error(codes.InvalidArgument, "mime_type is required")
	}

	log.Debug("GetAssetUploadURL: generating presigned upload URL", "name", req.GetName(), "mime_type", req.GetMimeType())

	uploadURL, assetID, err := s3.GetAssetUploadURL(ctx, req.GetName(), req.GetMimeType())
	if err != nil {
		log.Error("GetAssetUploadURL: failed to generate presigned URL",
			"name", req.GetName(),
			"mime_type", req.GetMimeType(),
			"error", err,
		)
		return nil, status.Errorf(codes.Internal, "generate asset upload URL: %v", err)
	}

	log.Info("GetAssetUploadURL: presigned URL generated", "asset_id", assetID, "name", req.GetName())

	return &assetv1.GetAssetUploadURLResponse{
		UploadUrl: uploadURL,
		AssetId:   assetID,
	}, nil
}
