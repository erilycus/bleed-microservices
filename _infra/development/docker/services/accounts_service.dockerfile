# Stage 1: Build and generate
FROM golang:1.24-alpine AS builder

# Set environment variables
ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# Set default service name
ARG SERVICE=account_service
ENV SERVICE=${SERVICE}

# Install build tools and protobuf
RUN apk update && apk add --no-cache \
    git \
    make \
    protobuf \
    protobuf-dev \
    build-base

# Install Go protobuf tools
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.30.0
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

# Create and move to work directory
WORKDIR /app

# Copy files
COPY services/${SERVICE} ./services/${SERVICE}
COPY shared ./shared
COPY go.mod go.sum ./

RUN go mod tidy && go mod download

# Build service binary
RUN go build -o /bin/account_service services/${SERVICE}/cmd/main.go

# Stage 2: Dev runtime with hot reload
FROM golang:1.24-alpine AS dev

# Install Air for hot reloading
RUN go install github.com/air-verse/air@latest

WORKDIR /app

COPY --from=builder /app /app
COPY .air.toml .

EXPOSE 50041 50042 50043

# Use shell form to properly interpret the command
ENTRYPOINT ["air", "--config", "air.toml"]

# Stage 3: Production slim runtime image
FROM alpine:latest AS prod

ARG SERVICE
ENV SERVICE=${SERVICE}

COPY --from=builder /bin/${SERVICE} /app/bin/account_service

EXPOSE 50051 50052 50053

ENTRYPOINT ["/app/bin/account_service"]
