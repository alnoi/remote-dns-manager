package transport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"

	"github.com/alnoi/remote-dns-manager/generated/dnsapi"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	addr    string
	service dnsapi.DNSServiceServer
	logger  *slog.Logger
}

func NewGRPCServer(addr string, service dnsapi.DNSServiceServer, logger *slog.Logger) *GRPCServer {
	return &GRPCServer{
		addr:    addr,
		service: service,
		logger:  logger,
	}
}

func (s *GRPCServer) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		s.logger.Error("gRPC listen failed", "addr", s.addr, "error", err)
		return fmt.Errorf("listen grpc %s: %w", s.addr, err)
	}

	server := grpc.NewServer()
	dnsapi.RegisterDNSServiceServer(server, s.service)

	go func() {
		<-ctx.Done()
		s.logger.Info("stopping gRPC server")
		server.GracefulStop()
	}()

	s.logger.Info("gRPC server started", "addr", s.addr)
	if err := server.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		s.logger.Error("gRPC server failed", "addr", s.addr, "error", err)
		return fmt.Errorf("serve grpc %s: %w", s.addr, err)
	}

	s.logger.Info("gRPC server stopped")
	return nil
}
