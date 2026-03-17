# Makefile for Go Microservices Project
# ===============================================================================
# Setup
# ==============================================================================
export GOPATH=$(CURDIR)
export PATH=$PATH:$GOROOT/bin:$GOPATH/bin
export PATH=$PATH:$(go env GOPATH)/bin

# ==============================================================================
# Directories
# ==============================================================================
ORG:=bleed
ENTRYPOINT:=cmd/main.go
SERVICES_DIR:=services

# ==============================================================================
# Build
# ==============================================================================
BUILD_DIR:=bin
BUILD_FLAGS:=-v
LD_FLAGS:=-s -w
GO_TAGS:=netgo

# ==============================================================================
# Test
# ==============================================================================
COVERAGE_DIR:=coverage
COVERAGE_THRESHOLD:=60%

# ==============================================================================
# Protobuf
# =============================================================================
PROTO_DIR:=proto
PROTO_SRC := $(shell find $(PROTO_DIR) -name "*.proto")
PROTO_OUT_DIR:=shared/proto

# ==============================================================================
# Containerization
# ==============================================================================
INFRA_DIR:=_infra/development



# ==============================================================================
# Generating Go code
# ==============================================================================
.PHONY: proto

proto:
	@echo "Cleaning Protobuf..."
	@rm -rf $(PROTO_OUT_DIR)/*
	@mkdir -p $(PROTO_OUT_DIR)
	@echo "Generating Protobuf..."
	@protoc \
		--proto_path=$(PROTO_DIR) \
		--go_out=$(PROTO_OUT_DIR) \
		--go-grpc_out=$(PROTO_OUT_DIR) \
		--go_opt=paths=source_relative \
		--go-grpc_opt=paths=source_relative \
		$(PROTO_SRC)
	@echo "✅ Protobuf Generated Successfully!"

# ==============================================================================
# Run In Docker: For Starting Microservices with docker for development
# TODO: ADD Parallelization support
# ==============================================================================
.PHONY: infra-up infra-down docker-build docker-up docker-down

infra-up: 
	@echo "Starting Local Infrastructure..."
	@docker-compose -f $(INFRA_DIR)/docker/docker-compose-local.yaml up -d
	@echo "✅ Local Infrastructure Started!"

infra-down:
	@echo "Stopping Local Infrastructure..."
	@docker-compose -f $(INFRA_DIR)/docker/docker-compose-local.yaml down
	@echo "✅ Local Infrastructure Stopped!"

docker-build:
	@echo "Building Container Images..."
	@docker-compose -f $(INFRA_DIR)/docker/docker-compose.yaml build

docker-up:
	@echo "Starting Microservices in Docker..."
	@docker-compose -f $(INFRA_DIR)/docker/docker-compose.yaml up -d
	@echo "✅ Microservices Started in Docker!"
	
docker-down:
	@echo "Stopping Microservices in Docker..."
	@docker-compose -f $(INFRA_DIR)/docker/docker-compose.yaml down
	@echo "✅ Microservices Stopped in Docker!"	

# ==============================================================================
# Run In Kubernetes: For Starting Microservices with kubernetes for development
# ==============================================================================
.PHONY: up down

up:
	@echo "Starting Microservices in Kubernetes..."
	# @kubectl apply -f $(INFRA_DIR)/k8s/
	@echo "✅ Microservices Started in Kubernetes!"

down:
	@echo "Stopping Microservices in Kubernetes..."
	@kubectl delete -f $(INFRA_DIR)/k8s/
	@echo "✅ Microservices Stopped in Kubernetes!"