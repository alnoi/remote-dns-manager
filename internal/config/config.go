package config

import (
	"flag"
	"os"

	"github.com/alnoi/remote-dns-manager/internal/dns"
)

const (
	EnvGRPCAddr       = "DNS_GRPC_ADDR"
	EnvHTTPAddr       = "DNS_HTTP_ADDR"
	EnvResolvConfPath = "DNS_RESOLV_CONF"
)

type Config struct {
	GRPCAddr       string
	HTTPAddr       string
	ResolvConfPath string
}

func Default() Config {
	return Config{
		GRPCAddr:       ":50051",
		HTTPAddr:       ":8080",
		ResolvConfPath: dns.DefaultResolvConfPath,
	}
}

func ParseFlags(args []string) (Config, error) {
	cfg := FromEnv()

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&cfg.GRPCAddr, "grpc-addr", cfg.GRPCAddr, "gRPC server address")
	fs.StringVar(&cfg.HTTPAddr, "http-addr", cfg.HTTPAddr, "HTTP gateway address")
	fs.StringVar(&cfg.ResolvConfPath, "resolv-conf", cfg.ResolvConfPath, "path to resolv.conf")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func FromEnv() Config {
	cfg := Default()

	if value := os.Getenv(EnvGRPCAddr); value != "" {
		cfg.GRPCAddr = value
	}
	if value := os.Getenv(EnvHTTPAddr); value != "" {
		cfg.HTTPAddr = value
	}
	if value := os.Getenv(EnvResolvConfPath); value != "" {
		cfg.ResolvConfPath = value
	}

	return cfg
}
