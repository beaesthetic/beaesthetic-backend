package di

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/petretiandrea/beaesthetic-backend/appointment/internal/config"
	"github.com/petretiandrea/beaesthetic-backend/core/auth"
	"github.com/petretiandrea/beaesthetic-backend/core/lifecycle"
	"github.com/petretiandrea/beaesthetic-backend/core/telemetry"
	"go.uber.org/zap"
)

// shutdownTimeout bounds the cleanup done when the service stops.
const shutdownTimeout = 10 * time.Second

type DiContainer struct {
	Config config.Config
	Log    *zap.Logger
	deps   *sync.Map
	hooks  *lifecycle.Hooks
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
	c := &DiContainer{Config: cfg, Log: log, deps: &sync.Map{}}
	c.hooks = lifecycle.New(func(name string, err error) {
		c.Log.Error("shutdown failed", zap.String("resource", name), zap.Error(err))
	})
	return c, nil
}

// InitTelemetry starts OpenTelemetry. Call it right after creating the
// container, before anything else is built: it is registered first, so it is
// also the last thing to be stopped and flushes what the other resources
// recorded while closing.
func (d *DiContainer) InitTelemetry(ctx context.Context) error {
	shutdown, err := telemetry.Init(ctx, d.Config.App.Name)
	if err != nil {
		return fmt.Errorf("initialize OpenTelemetry: %w", err)
	}
	d.hooks.Add("telemetry", shutdown)
	return nil
}

// Close releases every resource the container created, in reverse order of
// creation, and then syncs the log.
func (d *DiContainer) Close() error {
	err := d.hooks.Shutdown(shutdownTimeout)
	_ = d.Log.Sync()
	return err
}

func singleton[T any](container *DiContainer, key string, factory func() T) T {
	if dep, ok := container.deps.Load(key); ok {
		return dep.(T)
	}
	instance := factory()
	container.deps.Store(key, instance)
	container.hooks.Track(key, instance)
	return instance
}

func singletonWithError[T any](container *DiContainer, key string, factory func() (T, error)) T {
	if dep, ok := container.deps.Load(key); ok {
		return dep.(T)
	}
	instance, err := factory()
	if err != nil {
		container.Log.Error("failed to create singleton instance", zap.String("key", key), zap.Error(err))
		panic(err)
	}
	container.deps.Store(key, instance)
	container.hooks.Track(key, instance)
	return instance
}

func singletonWithErrorResult[T any](container *DiContainer, key string, factory func() (T, error)) (T, error) {
	if dep, ok := container.deps.Load(key); ok {
		return dep.(T), nil
	}
	instance, err := factory()
	if err != nil {
		var zero T
		return zero, err
	}
	actual, loaded := container.deps.LoadOrStore(key, instance)
	if !loaded {
		container.hooks.Track(key, instance)
	}
	return actual.(T), nil
}

func (d *DiContainer) GetAuthVerifier() (*auth.Verifier, error) {
	return singletonWithErrorResult(d, "authVerifier", func() (*auth.Verifier, error) {
		return auth.NewVerifier(d.Config.Auth)
	})
}
