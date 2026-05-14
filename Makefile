LOCAL_BIN := $(CURDIR)/bin

MODULE := $(shell go list -m)

PROTOC_GEN_GO := $(LOCAL_BIN)/protoc-gen-go
PROTOC_GEN_GO_GRPC := $(LOCAL_BIN)/protoc-gen-go-grpc
PROTOC_GEN_GRPC_GATEWAY := $(LOCAL_BIN)/protoc-gen-grpc-gateway
GOLANGCI_LINT := $(LOCAL_BIN)/golangci-lint
EASYP := $(LOCAL_BIN)/easyp
GOLANGCI_CONFIG := $(CURDIR)/.golangci.yml

.PHONY: all
all: generate lint test build

.PHONY: bin-deps
bin-deps: $(PROTOC_GEN_GO) $(PROTOC_GEN_GO_GRPC) $(PROTOC_GEN_GRPC_GATEWAY) $(GOLANGCI_LINT) $(EASYP)

$(PROTOC_GEN_GO):
	GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

$(PROTOC_GEN_GO_GRPC):
	GOBIN=$(LOCAL_BIN) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

$(PROTOC_GEN_GRPC_GATEWAY):
	GOBIN=$(LOCAL_BIN) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest

$(GOLANGCI_LINT):
	GOBIN=$(LOCAL_BIN) go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

$(EASYP):
	GOBIN=$(LOCAL_BIN) go install github.com/easyp-tech/easyp/cmd/easyp@v0.16.4

.PHONY: generate
generate: bin-deps easyp.lock
	$(EASYP) mod download
	$(EASYP) generate

.PHONY: lint
lint: generate
	$(GOLANGCI_LINT) run --config $(GOLANGCI_CONFIG) ./...

.PHONY: test
test: generate
	go test -race ./...

.PHONY: build
build: generate
	go build -o bin/server ./cmd/server
	go build -o bin/dnsctl ./cmd/dnsctl

.PHONY: up
up: generate
	docker compose up --build -d
	@echo 'Server container is up.'
	@echo 'Use local CLI with default ports, for example: bin/dnsctl list'
