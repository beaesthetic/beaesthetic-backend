// Package app models a running service: its identity, its logger and
// telemetry, the resources it owns and the processes it runs, and the order in
// which all of that starts and stops.
package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/petretiandrea/beaesthetic-backend/core/lifecycle"
	"github.com/petretiandrea/beaesthetic-backend/core/telemetry"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// DefaultShutdownTimeout bounds the release of the resources.
const DefaultShutdownTimeout = 10 * time.Second

// Registry receives the processes of a service.
type Registry interface {
	Add(Process)
}

// Service is what a service implements to be run by an App.
type Service interface {
	// Register adds the service's processes. It is called by App.Run after
	// telemetry has started, so everything built here sees the service name.
	Register(r Registry) error
}

// App owns the lifecycle of a service.
//
// Run starts telemetry, asks the service for its processes, runs them until the
// context is canceled or a critical one stops, and then releases everything in
// reverse order: processes first, then the tracked resources (the most recently
// created first), then telemetry, and finally it syncs the log.
type App struct {
	name            string
	log             *zap.Logger
	resources       *lifecycle.Hooks
	processes       []Process
	shutdownTimeout time.Duration
}

// New returns an App named name, which becomes the OpenTelemetry service name
// unless OTEL_SERVICE_NAME overrides it.
func New(name string, log *zap.Logger) *App {
	if log == nil {
		log = zap.NewNop()
	}
	a := &App{name: name, log: log, shutdownTimeout: DefaultShutdownTimeout}
	a.resources = lifecycle.New(func(resource string, err error) {
		a.log.Error("shutdown failed", zap.String("resource", resource), zap.Error(err))
	})
	return a
}

// Add registers a process. It makes *App a Registry.
func (a *App) Add(p Process) {
	a.processes = append(a.processes, p)
}

// Track registers the cleanup of a resource from its Close or Shutdown method.
// Resources are released in reverse order of registration. It reports whether
// anything was registered. A nil App ignores the call.
func (a *App) Track(name string, resource any) bool {
	if a == nil {
		return false
	}
	return a.resources.Track(name, resource)
}

// Close releases the tracked resources and syncs the log. Run does it by
// itself; call Close for commands that never call Run, such as migrations.
func (a *App) Close() error {
	err := a.resources.Shutdown(a.shutdownTimeout)
	_ = a.log.Sync()
	return err
}

// Run executes the service until ctx is canceled or a critical process stops.
func (a *App) Run(ctx context.Context, svc Service) (err error) {
	defer func() { err = errors.Join(err, a.Close()) }()

	// Telemetry is registered first, so it is the last thing to stop and still
	// records what the other resources do while closing.
	shutdown, err := telemetry.Init(ctx, a.name)
	if err != nil {
		return fmt.Errorf("initialize OpenTelemetry: %w", err)
	}
	a.resources.Add("telemetry", shutdown)

	if err := svc.Register(a); err != nil {
		return err
	}
	return a.runProcesses(ctx)
}

func (a *App) runProcesses(ctx context.Context) error {
	group, groupCtx := errgroup.WithContext(ctx)
	for _, process := range a.processes {
		group.Go(func() error {
			a.log.Info("starting process", zap.String("name", process.Name()))
			err := process.Run(groupCtx)
			if err == nil {
				if groupCtx.Err() != nil {
					a.log.Info("stopped process", zap.String("name", process.Name()))
					return nil
				}
				err = errors.New("process stopped unexpectedly")
			}
			if errors.Is(err, context.Canceled) && groupCtx.Err() != nil {
				a.log.Info("stopped process", zap.String("name", process.Name()))
				return nil
			}
			if !process.Critical() {
				a.log.Error("optional process stopped", zap.String("name", process.Name()), zap.Error(err))
				return nil
			}
			return fmt.Errorf("run %s: %w", process.Name(), err)
		})
	}
	return group.Wait()
}
