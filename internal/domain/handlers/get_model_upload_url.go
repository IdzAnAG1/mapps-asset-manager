package handlers

import (
	"context"
	"log/slog"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	s3svc "mapps_asset/internal/s3"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetModelUploadURLHandler(ctx context.Context, req *assetv1.GetModelUploadURLRequest, log *slog.Logger, s3 *s3svc.Service) (*assetv1.GetModelUploadURLResponse, error) {
	log.Debug("GetModelUploadURL: request received", "name", req.GetName(), "format", req.GetFormat(), "mime_type", req.GetMimeType())

	if req.GetName() == "" {
		log.Warn("GetModelUploadURL: empty name in request")
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetFormat() == "" {
		log.Warn("GetModelUploadURL: empty format in request", "name", req.GetName())
		return nil, status.Error(codes.InvalidArgument, "format is required")
	}
	if req.GetMimeType() == "" {
		log.Warn("GetModelUploadURL: empty mime_type in request", "name", req.GetName())
		return nil, status.Error(codes.InvalidArgument, "mime_type is required")
	}

	log.Debug("GetModelUploadURL: generating presigned upload URL", "name", req.GetName(), "format", req.GetFormat())

	uploadURL, modelID, err := s3.GetModelUploadURL(ctx, req.GetName(), req.GetFormat(), req.GetMimeType())
	if err != nil {
		log.Error("GetModelUploadURL: failed to generate presigned URL",
			"name", req.GetName(),
			"format", req.GetFormat(),
			"error", err,
		)
		return nil, status.Errorf(codes.Internal, "generate model upload URL: %v", err)
	}

	log.Info("GetModelUploadURL: presigned URL generated", "model_id", modelID, "name", req.GetName())

	return &assetv1.GetModelUploadURLResponse{
		UploadUrl: uploadURL,
		ModelId:   modelID,
	}, nil
}
