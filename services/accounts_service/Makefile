DOMAIN := accounts
SRC := cmd/main.go
COVERAGE_DIR := ../../coverage

PROTO_DIR := proto
PROTO_SRC := $(wildcard $(PROTO_DIR)/*.proto)

APP_NAME := $(DOMAIN)_service # Service Name
BUILD_OUT := ../../bin/$(APP_NAME) # Output Binary
COVERAGE_THRESHOLD := 60% # TODO

.PHONY: clean
clean:
	@echo "Cleaning Services..."
	@rm -f $(BUILD_OUT) $(COVERAGE_OUT)

.PHONY: proto
proto:
	@echo "Generating $(DOMAIN) Protobuf..."
	protoc \
		--proto_path=../../proto/$(DOMAIN) \
		--go_out=proto \
		--go-grpc_out=proto \
		--go_opt=paths=source_relative \
		--go-grpc_opt=paths=source_relative \
		$(DOMAIN).proto
	@echo "Protobuf Generated Successfully!"
	
.PHONY: unit-test
unit-test:
	@echo "Running $(APP_NAME) Unit Tests..."
	@mkdir -p $(COVERAGE_DIR)
	@go test -v -coverprofile=$(COVERAGE_DIR)/coverage.out ./...

.PHONY: build
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(dir $(BUILD_OUT))
	CGO_ENABLED=0 \
	@go build -o $(BUILD_OUT) $(SRC)
	
.PHONY: run
run: build
	@echo "Running $(APP_NAME)..."
	$(BUILD_OUT)

.PHONY: dev
dev: build
	@echo "Running $(APP_NAME) in Development Mode..."
	@air