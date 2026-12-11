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
