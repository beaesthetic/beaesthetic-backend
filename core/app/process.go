package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Process is a unit of work that runs for as long as the service does: a
// server, a consumer, a scheduler.
type Process interface {
	// Name identifies the process in logs and errors.
	Name() string
	// Critical reports whether the whole service must stop when the process
	// stops or fails. An optional process is only logged.
	Critical() bool
	// Run blocks until ctx is canceled or the process fails.
	Run(ctx context.Context) error
}

type process struct {
	name     string
	critical bool
	run      func(context.Context) error
}

func (p process) Name() string                  { return p.name }
func (p process) Critical() bool                { return p.critical }
func (p process) Run(ctx context.Context) error { return p.run(ctx) }

// Critical builds a process the service cannot live without.
func Critical(name string, run func(context.Context) error) Process {
	return process{name: name, critical: true, run: run}
}

// Optional builds a process whose failure is logged but does not stop the service.
func Optional(name string, run func(context.Context) error) Process {
	return process{name: name, run: run}
}

// ContextRunner is anything that runs until its context is canceled, such as a
// message consumer.
type ContextRunner interface {
	Run(context.Context) error
}

// Consumer adapts a ContextRunner to a critical Process.
func Consumer(name string, consumer ContextRunner) Process {
	return Critical(name, consumer.Run)
}

// Serve adapts a blocking server. serve runs in the background; when the
// service stops, shutdown is called with a deadline of shutdownTimeout. A
// serve that returns http.ErrServerClosed is not an error.
func Serve(name string, serve func() error, shutdown func(context.Context) error, shutdownTimeout time.Duration) Process {
	return Critical(name, func(ctx context.Context) error {
		serveErr := make(chan error, 1)
		go func() {
			if err := serve(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				serveErr <- err
				return
			}
			serveErr <- nil
		}()

		select {
		case err := <-serveErr:
			return err
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
			defer cancel()
			if err := shutdown(shutdownCtx); err != nil {
				return fmt.Errorf("shutdown %s: %w", name, err)
			}
			return <-serveErr
		}
	})
}

// HTTPServer adapts an *http.Server.
func HTTPServer(name string, server *http.Server, shutdownTimeout time.Duration) Process {
	return Serve(name, server.ListenAndServe, server.Shutdown, shutdownTimeout)
}

// StartStop adapts a component that starts in the background and is stopped on
// request, such as a job queue client.
func StartStop(name string, start func(context.Context) error, stop func(context.Context) error, shutdownTimeout time.Duration) Process {
	return Critical(name, func(ctx context.Context) error {
		if err := start(ctx); err != nil {
			return err
		}
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return stop(shutdownCtx)
	})
}
