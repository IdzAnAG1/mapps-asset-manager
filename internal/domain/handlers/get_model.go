package handlers

import (
	"context"
	"log/slog"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	s3svc "mapps_asset/internal/s3"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetModelHandler(ctx context.Context, req *assetv1.GetModelRequest, log *slog.Logger, s3 *s3svc.Service) (*assetv1.GetModelResponse, error) {
	log.Debug("GetModel: request received", "model_id", req.GetModelId())

	if req.GetModelId() == "" {
		log.Warn("GetModel: empty model_id in request")
		return nil, status.Error(codes.InvalidArgument, "model_id is required")
	}

	log.Debug("GetModel: fetching model metadata from S3", "model_id", req.GetModelId())

	meta, err := s3.GetModel(ctx, req.GetModelId())
	if err != nil {
		log.Error("GetModel: model not found or S3 error",
			"model_id", req.GetModelId(),
			"error", err,
		)
		return nil, status.Errorf(codes.NotFound, "get model: %v", err)
	}

	log.Info("GetModel: model fetched successfully", "model_id", req.GetModelId(), "name", meta.Name, "format", meta.Format)

	return &assetv1.GetModelResponse{
		Model: &assetv1.Model3D{
			Id:     req.GetModelId(),
			Name:   meta.Name,
			Url:    meta.URL,
			Format: meta.Format,
		},
	}, nil
}
