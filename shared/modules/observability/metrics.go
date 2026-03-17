package observability

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bitbucket.org/assguard-securities/bleed-microservices/shared/modules/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"google.golang.org/grpc"
)

const (
	stackSize = 1 << 10 // 1KB
)

type MetricsServer struct {
	echo     *echo.Echo
	provider *metric.MeterProvider
	exporter *otlpmetricgrpc.Exporter
	log      logger.Logger
	cfg      *Config
}

func NewMetricsServer(ctx context.Context, cfg *Config, res *resource.Resource, serviceName string, log logger.Logger) (*MetricsServer, error) {
	// Exporters
	metricsExporter, err := otlpmetricgrpc.New(
		ctx,
		otlpmetricgrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlpmetricgrpc.WithInsecure(), // If using http:// or without TLS
		otlpmetricgrpc.WithDialOption(
			grpc.WithAuthority(serviceName),
		),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create prometheus exporter")
	}

	// Reader
	reader := metric.NewPeriodicReader(
		metricsExporter,
		metric.WithInterval(time.Duration(cfg.CheckIntervalSeconds)*time.Second),
	)

	// Provider
	metricsProvider := metric.NewMeterProvider(
		metric.WithReader(reader),
		metric.WithResource(res),
	)

	otel.SetMeterProvider(metricsProvider)

	return &MetricsServer{
		echo:     echo.New(),
		provider: metricsProvider,
		exporter: metricsExporter,
		log:      log,
		cfg:      cfg,
	}, nil
}

func (m *MetricsServer) Start(ctx context.Context, cancel context.CancelFunc, handler http.Handler) {
	m.echo.HideBanner = true
	m.echo.HidePort = true

	m.echo.Use(
		middleware.RecoverWithConfig(
			middleware.RecoverConfig{
				StackSize:         stackSize,
				DisablePrintStack: true,
				DisableStackAll:   true,
			},
		),
	)

	m.echo.GET(m.cfg.MetricsPath, echo.WrapHandler(handler))

	go func() {
		addr := fmt.Sprintf(":%d", m.cfg.MetricsPort)
		m.log.Debugf("Metrics is running on %s%s", addr, m.cfg.MetricsPath)
		if err := m.echo.Start(addr); err != nil && err != http.ErrServerClosed {
			m.log.Errorf("metricsServer.Start: %v", err)
			cancel()
		}
	}()
}

func (m *MetricsServer) Stop(ctx context.Context) error {
	if err := m.provider.Shutdown(ctx); err != nil {
		return errors.Wrap(err, "failed to shut down metrics provider")
	}
	if err := m.exporter.Shutdown(ctx); err != nil {
		return errors.Wrap(err, "failed to shut down metrics exporter")
	}
	if err := m.echo.Shutdown(ctx); err != nil {
		return errors.Wrap(err, "failed to shut down metrics server")
	}
	return nil
}
