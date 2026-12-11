package lifecycle

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestHooksRunInReverseOrderOfRegistration(t *testing.T) {
	var order []string
	h := New(nil)
	for _, name := range []string{"log", "database", "telemetry"} {
		h.AddFunc(name, func() error { order = append(order, name); return nil })
	}

	if err := h.Shutdown(time.Second); err != nil {
		t.Fatal(err)
	}
	if want := []string{"telemetry", "database", "log"}; !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestAFailingHookDoesNotStopTheOthersAndIsReported(t *testing.T) {
	var reported []string
	var ran []string
	h := New(func(name string, err error) { reported = append(reported, name) })
	boom := errors.New("boom")
	h.AddFunc("last to run", func() error { ran = append(ran, "last"); return nil })
	h.AddFunc("broken", func() error { return boom })
	h.AddFunc("first to run", func() error { ran = append(ran, "first"); return nil })

	err := h.Shutdown(time.Second)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap the hook error", err)
	}
	if !slices.Equal(ran, []string{"first", "last"}) {
		t.Fatalf("ran = %v", ran)
	}
	if !slices.Equal(reported, []string{"broken"}) {
		t.Fatalf("reported = %v", reported)
	}
}

func TestHooksShareOneDeadline(t *testing.T) {
	h := New(nil)
	var deadlines []time.Time
	for range 2 {
		h.Add("hook", func(ctx context.Context) error {
			d, ok := ctx.Deadline()
			if !ok {
				t.Error("hook context has no deadline")
			}
			deadlines = append(deadlines, d)
			return nil
		})
	}
	_ = h.Shutdown(time.Minute)
	if len(deadlines) != 2 || !deadlines[0].Equal(deadlines[1]) {
		t.Fatalf("deadlines differ: %v", deadlines)
	}
}

func TestShutdownRunsEachHookOnce(t *testing.T) {
	calls := 0
	h := New(nil)
	h.AddFunc("once", func() error { calls++; return nil })
	_ = h.Shutdown(time.Second)
	_ = h.Shutdown(time.Second)
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

type closeWithError struct{ closed *bool }

func (c closeWithError) Close() error { *c.closed = true; return nil }

type closeNoError struct{ closed *bool }

func (c closeNoError) Close() { *c.closed = true }

type shutdownWithContext struct{ stopped *bool }

func (s shutdownWithContext) Shutdown(context.Context) error { *s.stopped = true; return nil }

func TestTrackUsesTheCloseOrShutdownMethodOfAResource(t *testing.T) {
	var a, b, c bool
	h := New(nil)
	for _, resource := range []any{closeWithError{&a}, closeNoError{&b}, shutdownWithContext{&c}} {
		if !h.Track("resource", resource) {
			t.Fatalf("%T was not tracked", resource)
		}
	}
	if err := h.Shutdown(time.Second); err != nil {
		t.Fatal(err)
	}
	if !a || !b || !c {
		t.Fatalf("closed = %v %v %v, want all true", a, b, c)
	}
}

func TestTrackIgnoresResourcesWithNothingToClose(t *testing.T) {
	h := New(nil)
	if h.Track("plain", struct{}{}) || h.Track("nil", nil) {
		t.Fatal("a resource without Close or Shutdown must not be tracked")
	}
	if err := h.Shutdown(time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestNilHooksIgnoreEverything(t *testing.T) {
	var h *Hooks
	h.AddFunc("ignored", func() error { return errors.New("must not run") })
	if h.Track("ignored", closeNoError{new(bool)}) {
		t.Fatal("a nil registry must not track")
	}
	if err := h.Shutdown(time.Second); err != nil {
		t.Fatal(err)
	}
}
