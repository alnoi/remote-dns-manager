# Remote DNS Manager

Remote DNS Manager is a small client-server application for managing DNS servers on a remote machine.

The server runs on the target machine and updates `resolv.conf`. The CLI client can run locally and talks to the server over gRPC.

## Features

- add a DNS server
- remove a DNS server
- list configured DNS servers
- gRPC API
- HTTP gateway for REST-like requests
- CLI client with `--help`
- environment-based server configuration
- structured JSON logs on the server side
- unit tests for DNS management logic

Authentication is intentionally not implemented because it is not required by the task.

## Architecture

The project is split by responsibility:

```text
api/                  protobuf API contract
generated/            generated gRPC and HTTP gateway code
cmd/server/           server entrypoint
cmd/dnsctl/           CLI client entrypoint
internal/config/      server configuration
internal/dns/         resolv.conf parsing and DNS management
internal/service/     gRPC service implementation
internal/transport/   gRPC and HTTP gateway servers
internal/app/         application wiring
```

The core package is `internal/dns`.

- `Manager` works with `netip.Addr` and depends only on the `Storage` interface.
- `FileStorage` knows how to read and safely replace a file on disk.
- `parser` preserves comments, empty lines, `search`, `options`, and other non-`nameserver` lines.
- invalid `nameserver` lines are treated as an error, because silently rewriting a broken resolver config would make debugging harder.
- concurrent requests inside one server process are guarded by `sync.RWMutex`, so read-modify-write operations cannot overwrite each other.

The service layer validates string input from the API and maps domain errors to gRPC status codes.

## Requirements

- Go 1.25+
- Docker and Docker Compose, optional
- `make`

Build tools used for protobuf generation and linting are installed into the local `bin/` directory by `make`.

## Build And Check

```bash
make generate
make lint
make test
make build
```

Or run the full local pipeline:

```bash
make
```

Generated files are placed under `generated/`. They are intentionally not committed; Makefile generates them before `build`, `test`, `lint`, and `up`.

## Server Configuration

Server config is read from environment variables first and can be overridden by flags.

| Env | Flag | Default | Description |
| --- | --- | --- | --- |
| `DNS_GRPC_ADDR` | `-grpc-addr` | `:50051` | gRPC listen address |
| `DNS_HTTP_ADDR` | `-http-addr` | `:8080` | HTTP gateway listen address |
| `DNS_RESOLV_CONF` | `-resolv-conf` | `/etc/resolv.conf` | path to resolver config |

Example local run with a test file:

```bash
printf 'nameserver 1.1.1.1\n' > ./resolv.conf.test
DNS_RESOLV_CONF=./resolv.conf.test bin/server
```

## Run With Docker

The Docker setup runs only the server. The CLI is expected to run locally.

```bash
make up
```

The container listens on the standard project ports:

- gRPC: `localhost:50051`
- HTTP: `localhost:8080`

Inside the container the server uses `/tmp/resolv.conf`, so it is safe for manual testing and does not modify the host resolver config.

## CLI Usage

Build binaries first:

```bash
make build
```

Show help:

```bash
bin/dnsctl --help
```

List DNS servers:

```bash
bin/dnsctl list
```

Add DNS server:

```bash
bin/dnsctl add 8.8.8.8
```

Remove DNS server:

```bash
bin/dnsctl remove 8.8.8.8
```

Use a custom server address:

```bash
bin/dnsctl --addr localhost:50051 list
```

or:

```bash
DNSCTL_ADDR=localhost:50051 bin/dnsctl list
```

## HTTP API Examples

The HTTP gateway is generated from protobuf annotations.

List DNS servers:

```bash
curl http://localhost:8080/v1/dns
```

Add DNS server:

```bash
curl -X POST http://localhost:8080/v1/dns \
  -H 'Content-Type: application/json' \
  -d '{"server":"8.8.8.8"}'
```

Remove DNS server:

```bash
curl -X DELETE http://localhost:8080/v1/dns/8.8.8.8
```

## Error Handling

The server handles invalid user input without crashing:

- invalid DNS server input returns `InvalidArgument`
- removing a missing DNS server returns `NotFound`
- file, parsing, and storage failures return `Internal`

The DNS manager uses one domain-level sentinel error:

```go
var ErrServerNotFound = errors.New("dns server not found")
```

Other errors are wrapped with context near the place where they occur.

## Logs And Debugging

The server writes structured JSON logs to stdout.

Logs include:

- application startup and shutdown
- gRPC and HTTP gateway startup and shutdown
- rejected invalid requests
- failed DNS operations
- successful add, remove, and list operations

This is intended to help diagnose runtime issues when the server behaves incorrectly after deployment.

## Tests

The DNS package is covered with unit tests:

- listing IPv4 and IPv6 nameservers
- adding a DNS server
- avoiding duplicate DNS servers
- removing a DNS server
- returning `ErrServerNotFound`
- preserving non-DNS lines in `resolv.conf`
- rejecting invalid `nameserver` lines
- replacing resolver config through `FileStorage` while preserving file permissions

Run tests:

```bash
make test
```
