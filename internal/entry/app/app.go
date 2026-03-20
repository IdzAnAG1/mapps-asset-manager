package app

import (
	"errors"
	"fmt"
	"log/slog"
	"net"

	assetv1 "mapps_asset/generated/mobileapps/proto/asset_manager/v1"
	"mapps_asset/internal/config"
	"mapps_asset/internal/interruptor"
	logger "mapps_asset/internal/logger"
	s3svc "mapps_asset/internal/s3"
	"mapps_asset/internal/server"

	"google.golang.org/grpc"
)

type App struct {
	tcpPort string
	logger  *slog.Logger
	s3      *s3svc.Service
}

func NewApp() (*App, error) {
	cfg, err := config.LoadAndGetConfig()
	if err != nil {
		return nil, err
	}
	log := logger.New(cfg.Logger.Level)
	log.Info("logger is created")

	s3Service, err := s3svc.New(cfg.S3, log)
	if err != nil {
		return nil, fmt.Errorf("init s3 service: %w", err)
	}
	log.Info("s3 service is created", "bucket", cfg.S3.Bucket, "region", cfg.S3.Region)

	return &App{
		tcpPort: cfg.Server.Port,
		logger:  log,
		s3:      s3Service,
	}, nil
}

func (app *App) Run() error {
	app.logger.Info("Starting Asset Manager gRPC Server", "port", app.tcpPort)

	tcp, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%s", app.tcpPort),
	)
	if err != nil {
		return err
	}
	defer func() {
		err = tcp.Close()
		if err == nil || errors.Is(err, net.ErrClosed) {
			app.logger.Info("tcp listener is closed")
			return
		}
		app.logger.Error("closing tcp listener is failed", "error", err)
	}()

	srv := grpc.NewServer()
	app.logger.Info("grpc server is created")

	iter := interruptor.NewInterruptor(srv, app.logger)
	iter.Run()

	assetServer := &server.GrpcAssetServer{
		Logger: app.logger,
		S3:     app.s3,
	}
	assetv1.RegisterAssetManagerServer(srv, assetServer)
	app.logger.Info("asset manager gRPC server registered")

	err = srv.Serve(tcp)
	if err != nil {
		return err
	}
	return nil
}
