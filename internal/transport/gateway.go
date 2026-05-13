package transport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/alnoi/remote-dns-manager/generated/dnsapi"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

const shutdownTimeout = 5 * time.Second

type GatewayServer struct {
	addr    string
	service dnsapi.DNSServiceServer
	logger  *slog.Logger
}

func NewGatewayServer(addr string, service dnsapi.DNSServiceServer, logger *slog.Logger) *GatewayServer {
	return &GatewayServer{
		addr:    addr,
		service: service,
		logger:  logger,
	}
}

func (s *GatewayServer) Run(ctx context.Context) error {
	mux := runtime.NewServeMux()
	if err := dnsapi.RegisterDNSServiceHandlerServer(ctx, mux, s.service); err != nil {
		s.logger.Error("HTTP gateway handler registration failed", "error", err)
		return fmt.Errorf("register http gateway handlers: %w", err)
	}

	server := &http.Server{
		Addr:              s.addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		s.logger.Error("HTTP gateway listen failed", "addr", s.addr, "error", err)
		return fmt.Errorf("listen http gateway %s: %w", s.addr, err)
	}

	go func() {
		<-ctx.Done()
		s.logger.Info("stopping HTTP gateway")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("HTTP gateway shutdown failed", "error", err)
		}
	}()

	s.logger.Info("HTTP gateway started", "addr", s.addr)
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.logger.Error("HTTP gateway failed", "addr", s.addr, "error", err)
		return fmt.Errorf("serve http gateway %s: %w", s.addr, err)
	}

	s.logger.Info("HTTP gateway stopped")
	return nil
}
