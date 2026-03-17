package observability

import (
	"context"

	"github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

func Tracer(serviceName string) trace.Tracer {
	return otel.Tracer(serviceName)
}

// NewTracer sets up an OpenTelemetry tracer and returns it with a shutdown function.
func NewTracer(ctx context.Context, cfg *Config, res *resource.Resource, serviceName string) (trace.Tracer, func() error) {
	// Exporter
	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlptracegrpc.WithInsecure(), // If using http:// or without TLS
		otlptracegrpc.WithDialOption(
			grpc.WithAuthority(serviceName),
		),
	)
	if err != nil {
		return nil, func() error {
			return errors.Wrap(err, "failed to create trace exporter")
		}
	}

	// Provider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)

	// Return the tracer and a closer for cleanup
	shutdown := func() error {
		if err := tp.Shutdown(ctx); err != nil {
			return errors.Wrap(err, "failed to shut down tracer provider")
		}
		if err := exporter.Shutdown(ctx); err != nil {
			return errors.Wrap(err, "failed to shut down trace exporter")
		}
		return nil
	}

	return tp.Tracer(serviceName), shutdown
}
