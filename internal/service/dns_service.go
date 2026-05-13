package service

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"strings"

	"github.com/alnoi/remote-dns-manager/generated/dnsapi"
	"github.com/alnoi/remote-dns-manager/internal/dns"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DNSManager interface {
	List(ctx context.Context) ([]netip.Addr, error)
	Add(ctx context.Context, server netip.Addr) error
	Remove(ctx context.Context, server netip.Addr) error
}

type DNSService struct {
	dnsapi.UnimplementedDNSServiceServer

	manager DNSManager
	logger  *slog.Logger
}

var _ dnsapi.DNSServiceServer = (*DNSService)(nil)

func NewDNSService(manager DNSManager, logger *slog.Logger) *DNSService {
	return &DNSService{
		manager: manager,
		logger:  logger,
	}
}

func (s *DNSService) AddDNSServer(ctx context.Context, req *dnsapi.AddDNSServerRequest) (*dnsapi.AddDNSServerResponse, error) {
	server, err := parseServer(req.GetServer())
	if err != nil {
		s.logger.Warn("add DNS server rejected", "server", req.GetServer(), "error", err)
		return nil, err
	}

	if err := s.manager.Add(ctx, server); err != nil {
		s.logger.Error("add DNS server failed", "server", server.String(), "error", err)
		return nil, status.Errorf(codes.Internal, "add DNS server: %v", err)
	}

	s.logger.Info("DNS server added", "server", server.String())
	return &dnsapi.AddDNSServerResponse{}, nil
}

func (s *DNSService) RemoveDNSServer(ctx context.Context, req *dnsapi.RemoveDNSServerRequest) (*dnsapi.RemoveDNSServerResponse, error) {
	server, err := parseServer(req.GetServer())
	if err != nil {
		s.logger.Warn("remove DNS server rejected", "server", req.GetServer(), "error", err)
		return nil, err
	}

	if err := s.manager.Remove(ctx, server); err != nil {
		if errors.Is(err, dns.ErrServerNotFound) {
			s.logger.Warn("DNS server not found", "server", server.String())
			return nil, status.Errorf(codes.NotFound, "DNS server %s not found", server)
		}
		s.logger.Error("remove DNS server failed", "server", server.String(), "error", err)
		return nil, status.Errorf(codes.Internal, "remove DNS server: %v", err)
	}

	s.logger.Info("DNS server removed", "server", server.String())
	return &dnsapi.RemoveDNSServerResponse{}, nil
}

func (s *DNSService) ListDNSServers(ctx context.Context, _ *dnsapi.ListDNSServersRequest) (*dnsapi.ListDNSServersResponse, error) {
	servers, err := s.manager.List(ctx)
	if err != nil {
		s.logger.Error("list DNS servers failed", "error", err)
		return nil, status.Errorf(codes.Internal, "list DNS servers: %v", err)
	}

	resp := &dnsapi.ListDNSServersResponse{
		Servers: make([]string, 0, len(servers)),
	}
	for _, server := range servers {
		resp.Servers = append(resp.Servers, server.String())
	}

	s.logger.Info("DNS servers listed", "count", len(resp.Servers))
	return resp, nil
}

func parseServer(server string) (netip.Addr, error) {
	server = strings.TrimSpace(server)
	if server == "" {
		return netip.Addr{}, status.Error(codes.InvalidArgument, "DNS server is required")
	}

	addr, err := netip.ParseAddr(server)
	if err != nil {
		return netip.Addr{}, status.Errorf(codes.InvalidArgument, "invalid DNS server %q", server)
	}

	return addr, nil
}
