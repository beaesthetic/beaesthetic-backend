package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
)

type service func(Registry) error

func (s service) Register(r Registry) error { return s(r) }

type events struct {
	mu  sync.Mutex
	log []string
}

func (e *events) add(s string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.log = append(e.log, s)
}

type closer struct {
	name string
	ev   *events
}

func (c closer) Close() error { c.ev.add("close " + c.name); return nil }

func TestRunCancelsProcessesWhenACriticalProcessFails(t *testing.T) {
	cancelled := make(chan struct{})
	err := New("test", nil).Run(context.Background(), service(func(r Registry) error {
		r.Add(Critical("failing", func(context.Context) error { return errors.New("boom") }))
		r.Add(Critical("waiting", func(ctx context.Context) error {
			<-ctx.Done()
			close(cancelled)
			return ctx.Err()
		}))
		return nil
	}))
	if err == nil || !strings.Contains(err.Error(), "run failing: boom") {
		t.Fatalf("Run() error = %v", err)
	}
	select {
	case <-cancelled:
	default:
		t.Fatal("critical failure did not cancel the other processes")
	}
}

func TestRunKeepsRunningWhenAnOptionalProcessFails(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	running := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- New("test", nil).Run(ctx, service(func(r Registry) error {
			r.Add(Optional("optional", func(context.Context) error { return errors.New("boom") }))
			r.Add(Critical("critical", func(ctx context.Context) error {
				close(running)
				<-ctx.Done()
				return ctx.Err()
			}))
			return nil
		}))
	}()

	<-running
	select {
	case err := <-done:
		t.Fatalf("Run() ended before the context was canceled: %v", err)
	default:
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestProcessesStopBeforeResourcesAreReleasedInReverseOrder(t *testing.T) {
	ev := &events{}
	a := New("test", nil)
	ctx, cancel := context.WithCancel(context.Background())

	err := a.Run(ctx, service(func(r Registry) error {
		a.Track("database", closer{"database", ev})
		a.Track("cache", closer{"cache", ev})
		r.Add(Critical("server", func(ctx context.Context) error {
			cancel()
			<-ctx.Done()
			ev.add("server stopped")
			return ctx.Err()
		}))
		return nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"server stopped", "close cache", "close database"}
	if !slices.Equal(ev.log, want) {
		t.Fatalf("events = %v, want %v", ev.log, want)
	}
}

func TestResourcesAreReleasedWhenRegisterFails(t *testing.T) {
	ev := &events{}
	a := New("test", nil)
	boom := errors.New("boom")

	err := a.Run(context.Background(), service(func(Registry) error {
		a.Track("database", closer{"database", ev})
		return boom
	}))
	if !errors.Is(err, boom) {
		t.Fatalf("Run() error = %v, want %v", err, boom)
	}
	if !slices.Equal(ev.log, []string{"close database"}) {
		t.Fatalf("events = %v", ev.log)
	}
}

func TestNilAppIgnoresTrack(t *testing.T) {
	var a *App
	if a.Track("x", closer{"x", &events{}}) {
		t.Fatal("a nil App must not track")
	}
}
