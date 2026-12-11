package telemetry

import (
	"context"
	"testing"
)

func TestInitUsesTheAppNameAsServiceName(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_SERVICE_NAME", "")
	if _, err := Init(context.Background(), "beaesthetic-customers"); err != nil {
		t.Fatal(err)
	}
	if got := ServiceName(); got != "beaesthetic-customers" {
		t.Fatalf("service name = %q, want the app name", got)
	}
}

func TestOtelServiceNameEnvOverridesTheAppName(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_SERVICE_NAME", "custom")
	if _, err := Init(context.Background(), "app"); err != nil {
		t.Fatal(err)
	}
	if got := ServiceName(); got != "custom" {
		t.Fatalf("service name = %q, want custom", got)
	}
}

func TestEmptyAppNameFallsBackToUnknownService(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_SERVICE_NAME", "")
	if _, err := Init(context.Background(), "  "); err != nil {
		t.Fatal(err)
	}
	if got := ServiceName(); got != unknownServiceName {
		t.Fatalf("service name = %q, want %q", got, unknownServiceName)
	}
}
