package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/alnoi/remote-dns-manager/generated/dnsapi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const (
	defaultAddr = "localhost:50051"
	envAddr     = "DNSCTL_ADDR"
	timeout     = 5 * time.Second
)

type commandConfig struct {
	addr string
}

func run(args []string, stdout io.Writer, stderr io.Writer) error {
	cfg := commandConfig{addr: defaultAddr}
	if value := os.Getenv(envAddr); value != "" {
		cfg.addr = value
	}

	fs := flag.NewFlagSet("dnsctl", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.addr, "addr", cfg.addr, "gRPC server address")
	fs.Usage = func() {
		printRootUsage(stderr, cfg.addr)
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	rest := fs.Args()
	if len(rest) == 0 {
		printRootUsage(stderr, cfg.addr)
		return fmt.Errorf("missing command")
	}

	switch rest[0] {
	case "add":
		return runAdd(cfg, rest[1:], stdout, stderr)
	case "remove":
		return runRemove(cfg, rest[1:], stdout, stderr)
	case "list":
		return runList(cfg, rest[1:], stdout, stderr)
	case "help":
		printRootUsage(stdout, cfg.addr)
		return nil
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
}

func runAdd(cfg commandConfig, args []string, stdout io.Writer, stderr io.Writer) error {
	fs := commandFlagSet("add", stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		printCommandUsage(stderr, "add")
		return fmt.Errorf("add expects exactly one DNS server")
	}

	server, err := parseServerArg(fs.Arg(0))
	if err != nil {
		return err
	}

	return withClient(cfg, func(ctx context.Context, client dnsapi.DNSServiceClient) error {
		_, err := client.AddDNSServer(ctx, &dnsapi.AddDNSServerRequest{Server: server})
		if err != nil {
			return formatRPCError(err)
		}
		fmt.Fprintf(stdout, "added %s\n", server)
		return nil
	})
}

func runRemove(cfg commandConfig, args []string, stdout io.Writer, stderr io.Writer) error {
	fs := commandFlagSet("remove", stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		printCommandUsage(stderr, "remove")
		return fmt.Errorf("remove expects exactly one DNS server")
	}

	server, err := parseServerArg(fs.Arg(0))
	if err != nil {
		return err
	}

	return withClient(cfg, func(ctx context.Context, client dnsapi.DNSServiceClient) error {
		_, err := client.RemoveDNSServer(ctx, &dnsapi.RemoveDNSServerRequest{Server: server})
		if err != nil {
			return formatRPCError(err)
		}
		fmt.Fprintf(stdout, "removed %s\n", server)
		return nil
	})
}

func runList(cfg commandConfig, args []string, stdout io.Writer, stderr io.Writer) error {
	fs := commandFlagSet("list", stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		printCommandUsage(stderr, "list")
		return fmt.Errorf("list does not accept arguments")
	}

	return withClient(cfg, func(ctx context.Context, client dnsapi.DNSServiceClient) error {
		resp, err := client.ListDNSServers(ctx, &dnsapi.ListDNSServersRequest{})
		if err != nil {
			return formatRPCError(err)
		}
		for _, server := range resp.GetServers() {
			fmt.Fprintln(stdout, server)
		}
		return nil
	})
}

func commandFlagSet(name string, output io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(output)
	fs.Usage = func() {
		printCommandUsage(output, name)
	}
	return fs
}

func withClient(cfg commandConfig, fn func(context.Context, dnsapi.DNSServiceClient) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	conn, err := grpc.NewClient(cfg.addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("connect to %s: %w", cfg.addr, err)
	}
	defer conn.Close()

	return fn(ctx, dnsapi.NewDNSServiceClient(conn))
}

func parseServerArg(server string) (string, error) {
	server = strings.TrimSpace(server)
	if server == "" {
		return "", fmt.Errorf("DNS server is required")
	}

	addr, err := netip.ParseAddr(server)
	if err != nil {
		return "", fmt.Errorf("invalid DNS server %q", server)
	}

	return addr.String(), nil
}

func formatRPCError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	return fmt.Errorf("%s: %s", strings.ToLower(st.Code().String()), st.Message())
}

func printRootUsage(w io.Writer, addr string) {
	fmt.Fprintf(w, `Usage:
  dnsctl [--addr %s] <command> [arguments]

Commands:
  add <server>      Add DNS server
  remove <server>   Remove DNS server
  list              List DNS servers

Options:
  --addr string     gRPC server address (default %q, env %s)
  --help            Show help

`, addr, defaultAddr, envAddr)
}

func printCommandUsage(w io.Writer, command string) {
	switch command {
	case "add":
		fmt.Fprint(w, "Usage:\n  dnsctl add <server>\n\n")
	case "remove":
		fmt.Fprint(w, "Usage:\n  dnsctl remove <server>\n\n")
	case "list":
		fmt.Fprint(w, "Usage:\n  dnsctl list\n\n")
	}
}
