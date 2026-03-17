package accounts_service

import (
	"context"
	"log"

	"google.golang.org/grpc"
)

func AuthInterceptorUniary(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	// Add Auth logic here
	log.Printf("======================AuthInterceptorStream==================: \n%v\n", info.FullMethod)

	// Call the handler
	_, err = handler(ctx, req)
	if err != nil {
		return nil, err
	}
	return nil, nil
}

func LoggerInterceptorUnary(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	log.Printf("LoggingUnaryInterceptor PRE: %v\n", info.FullMethod)

	_, err = handler(ctx, req)
	if err != nil {
		return nil, err
	}
	return nil, nil
}

func TracingInterceptorUnary(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	log.Printf("TracingInterceptor PRE: %v\n", info.FullMethod)

	_, err = handler(ctx, req)
	if err != nil {
		return nil, err
	}

	log.Printf("TracingInterceptor POST: %v\n", info.FullMethod)
	return nil, nil
}
