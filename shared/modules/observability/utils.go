package observability

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
)

func StartHttpServerTracerSpan(c echo.Context, serviceName, operationName string) (context.Context, trace.Span) {
	ctx := c.Request().Context()
	ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(c.Request().Header))
	spanCtx, span := Tracer(serviceName).Start(ctx, operationName, trace.WithSpanKind(trace.SpanKindServer))
	return spanCtx, span
}

func StartHandlerTracerSpan(ctx context.Context, serviceName, operationName string) (context.Context, trace.Span) {
	spanCtx, span := Tracer(serviceName).Start(ctx, operationName, trace.WithSpanKind(trace.SpanKindInternal))
	return spanCtx, span
}

func StartGrpcServerTracerSpan(ctx context.Context, serviceName, operationName string) (context.Context, trace.Span) {
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(md))
	}
	spanCtx, span := Tracer(serviceName).Start(ctx, operationName, trace.WithSpanKind(trace.SpanKindServer))
	return spanCtx, span
}

func StartKafkaConsumerTracerSpan(ctx context.Context, headers []kafka.Header, serviceName, operationName string) (context.Context, trace.Span) {
	ctx = otel.GetTextMapPropagator().Extract(ctx, &kafkaHeaderCarrier{headers: headers})
	ctx, span := Tracer(serviceName).Start(ctx, operationName, trace.WithSpanKind(trace.SpanKindConsumer))
	return ctx, span
}

func InjectTextMapCarrierToGrpcMetaData(ctx context.Context) context.Context {
	md := metadata.New(nil)
	otel.GetTextMapPropagator().Inject(ctx, metadataCarrier(md))
	return metadata.NewOutgoingContext(ctx, md)
}

func GetKafkaTracingHeadersFromCtx(ctx context.Context) []kafka.Header {
	carrier := kafkaHeaderCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, &carrier)
	return carrier.headers
}
