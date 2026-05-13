package app

import (
	"context"
	"log/slog"

	"github.com/alnoi/remote-dns-manager/internal/config"
	"github.com/alnoi/remote-dns-manager/internal/dns"
	"github.com/alnoi/remote-dns-manager/internal/service"
	"github.com/alnoi/remote-dns-manager/internal/transport"
	"golang.org/x/sync/errgroup"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
}

func New(cfg config.Config, logger *slog.Logger) *App {
	return &App{
		cfg:    cfg,
		logger: logger,
	}
}

func (a *App) Run(ctx context.Context) error {
	a.logger.Info("starting application",
		"grpc_addr", a.cfg.GRPCAddr,
		"http_addr", a.cfg.HTTPAddr,
		"resolv_conf", a.cfg.ResolvConfPath,
	)

	storage := dns.NewFileStorage(a.cfg.ResolvConfPath)
	manager := dns.NewManager(storage)
	dnsService := service.NewDNSService(manager, a.logger.With("component", "service"))

	grpcServer := transport.NewGRPCServer(a.cfg.GRPCAddr, dnsService, a.logger.With("component", "grpc"))
	gatewayServer := transport.NewGatewayServer(a.cfg.HTTPAddr, dnsService, a.logger.With("component", "gateway"))

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		return grpcServer.Run(ctx)
	})
	group.Go(func() error {
		return gatewayServer.Run(ctx)
	})

	if err := group.Wait(); err != nil {
		a.logger.Error("application stopped with error", "error", err)
		return err
	}

	a.logger.Info("application stopped")
	return nil
}
