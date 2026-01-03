GOCACHE_DIR := $(CURDIR)/.gocache
BIN_DIR := $(CURDIR)/bin
PLUGIN_DIR := $(CURDIR)/plugins
PLUGIN_ECHO := $(PLUGIN_DIR)/a2a-agent-echo
HOST_BIN := $(BIN_DIR)/a2a-host
BUF_VERSION := v1.34.0
BUF := $(BIN_DIR)/buf
PROTO_SRC := a2a-protocol/specification/grpc/a2a.proto
PROTO_DEST := internal/a2aplugin1/a2a.proto
PROTO_DIR := internal/a2aplugin1
PROTO_OUT := internal/a2aplugin1/gen
TOOLS_DIR := tools

.DEFAULT_GOAL := all
.PHONY: all demo proto proto-gen test tools host plugin-echo run-host

help:
	@echo "Targets:"
	@echo "  make            Run tools, proto, proto-gen, test, and demo"
	@echo "  make tools      Install pinned buf tool into ./bin"
	@echo "  make proto      Sync a2a.proto into internal/a2aplugin1"
	@echo "  make proto-gen  Generate Go protobuf code with buf"
	@echo "  make test       Run unit tests"
	@echo "  make demo       Run the in-process agent card demo"
	@echo "  make plugin-echo Build the sample echo plugin into ./plugins"
	@echo "  make host       Build the multi-agent host into ./bin"
	@echo "  make run-host   Build host + echo plugin and start server"

all: tools proto proto-gen test demo

tools:
	mkdir -p $(BIN_DIR)
	GOBIN=$(BIN_DIR) go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)

demo:
	mkdir -p $(GOCACHE_DIR)
	GOCACHE=$(GOCACHE_DIR) go run ./cmd/demo

proto:
	mkdir -p $(dir $(PROTO_DEST))
	cp $(PROTO_SRC) $(PROTO_DEST)

proto-gen:
	@if [ ! -x $(BUF) ]; then echo "buf not found; run make tools"; exit 1; fi
	mkdir -p $(PROTO_OUT)
	$(BUF) dep update $(PROTO_DIR)
	$(BUF) generate --template $(PROTO_DIR)/buf.gen.yaml $(PROTO_DIR)

test:
	mkdir -p $(GOCACHE_DIR)
	GOCACHE=$(GOCACHE_DIR) go test ./cmd/demo

host:
	mkdir -p $(BIN_DIR)
	mkdir -p $(GOCACHE_DIR)
	GOCACHE=$(GOCACHE_DIR) go build -o $(HOST_BIN) ./cmd/host

plugin-echo:
	mkdir -p $(PLUGIN_DIR)
	mkdir -p $(GOCACHE_DIR)
	GOCACHE=$(GOCACHE_DIR) go build -o $(PLUGIN_ECHO) ./cmd/agent-echo

run-host: plugin-echo host
	$(HOST_BIN) -default-agent echo
