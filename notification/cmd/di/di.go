package di

import (
	"context"
	"fmt"
	"sync"

	"github.com/petretiandrea/beaesthetic-backend/core/telemetry"
	"github.com/petretiandrea/beaesthetic-backend/notification/internal/config"
	"go.uber.org/zap"
)

type DiContainer struct {
	Config config.Config
	Log    *zap.Logger
	deps   *sync.Map

	telemetryShutdown func(context.Context) error
}

func NewDiContainer(ctx context.Context, envFile string) (*DiContainer, error) {
	cfg, err := config.Load(envFile)
	if err != nil {
		return nil, err
	}
	log, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}
	return &DiContainer{Config: cfg, Log: log, deps: &sync.Map{}}, nil
}

// InitTelemetry starts OpenTelemetry. Call it right after creating the container and before building the HTTP server,
// so that the Gin middleware takes the service name from here. Nothing is exported unless OTEL_EXPORTER_OTLP_ENDPOINT
// is set (see core/telemetry).
func (d *DiContainer) InitTelemetry(ctx context.Context) error {
	shutdown, err := telemetry.Init(ctx, d.Config.App.Name)
	if err != nil {
		return fmt.Errorf("initialize OpenTelemetry: %w", err)
	}
	d.telemetryShutdown = shutdown
	return nil
}

// ShutdownTelemetry flushes and stops the OpenTelemetry providers. It is safe to call when InitTelemetry did not run.
func (d *DiContainer) ShutdownTelemetry(ctx context.Context) error {
	if d.telemetryShutdown == nil {
		return nil
	}
	return d.telemetryShutdown(ctx)
}

func singleton[T any](container *DiContainer, key string, factory func() T) T {
	if dep, ok := container.deps.Load(key); ok {
		return dep.(T)
	}

	instance := factory()
	container.deps.Store(key, instance)

	return instance
}

func singletonWithError[T any](container *DiContainer, key string, factory func() (T, error)) T {
	if dep, ok := container.deps.Load(key); ok {
		return dep.(T)
	}
	instance, err := factory()
	if err != nil {
		// log the error and exit
		container.Log.Error("failed to create singleton instance", zap.String("key", key), zap.Error(err))
		panic(err)
	}
	container.deps.Store(key, instance)

	return instance
}
