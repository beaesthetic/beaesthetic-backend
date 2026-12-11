// Package lifecycle collects the cleanup work a service must do when it stops.
package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// A nil *Hooks is valid and ignores everything, so code that builds only part
// of a service, such as a test, does not need to create one.
//
// Hooks is an ordered list of shutdown hooks. Like defer statements, they run
// in reverse order of registration: register a resource right after creating
// it and everything that depends on it is released first.
type Hooks struct {
	mu      sync.Mutex
	hooks   []hook
	onError func(name string, err error)
}

type hook struct {
	name string
	run  func(context.Context) error
}

// New returns an empty registry. onError, when not nil, is called for every
// hook that fails, for example to log it; the remaining hooks still run.
func New(onError func(name string, err error)) *Hooks {
	return &Hooks{onError: onError}
}

// Add registers a hook that receives the shutdown deadline as its context.
func (h *Hooks) Add(name string, fn func(context.Context) error) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.hooks = append(h.hooks, hook{name: name, run: fn})
}

// AddFunc registers a hook that does not take a context, such as sql.DB.Close.
func (h *Hooks) AddFunc(name string, fn func() error) {
	h.Add(name, func(context.Context) error { return fn() })
}

// Track registers the cleanup of a resource from the method it already has:
// Close() error, Close() or Shutdown(context.Context) error. Resources without
// any of them are ignored, so it is safe to pass every created dependency. The
// name is only used when reporting a failure. It reports whether a hook was
// registered.
func (h *Hooks) Track(name string, resource any) bool {
	if h == nil {
		return false
	}
	switch r := resource.(type) {
	case interface{ Close() error }:
		h.AddFunc(name, r.Close)
	case interface{ Close() }:
		h.AddFunc(name, func() error { r.Close(); return nil })
	case interface{ Shutdown(context.Context) error }:
		h.Add(name, r.Shutdown)
	default:
		return false
	}
	return true
}

// Shutdown runs every hook once, last registered first, sharing a single
// deadline of timeout. A failing hook does not stop the others. It returns the
// failures joined together. Calling it again does nothing.
func (h *Hooks) Shutdown(timeout time.Duration) error {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	hooks := h.hooks
	h.hooks = nil
	h.mu.Unlock()

	// The caller's context is usually already canceled when shutting down, so
	// the hooks get a fresh one.
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var errs []error
	for i := len(hooks) - 1; i >= 0; i-- {
		if err := hooks[i].run(ctx); err != nil {
			if h.onError != nil {
				h.onError(hooks[i].name, err)
			}
			errs = append(errs, fmt.Errorf("%s: %w", hooks[i].name, err))
		}
	}
	return errors.Join(errs...)
}
