package telemetry

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/attribute"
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

func TestResourceCarriesServiceNameAndVersion(t *testing.T) {
	t.Setenv("ENV_APP_VERSION", "1.19.9")
	res, err := newResource("appointment-service-v2")
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := res.Set().Value(attribute.Key("service.name")); v.AsString() != "appointment-service-v2" {
		t.Fatalf("service.name = %q", v.AsString())
	}
	if v, _ := res.Set().Value(attribute.Key("service.version")); v.AsString() != "1.19.9" {
		t.Fatalf("service.version = %q", v.AsString())
	}
}

func TestResourceOmitsVersionWhenUnset(t *testing.T) {
	t.Setenv("ENV_APP_VERSION", "")
	res, err := newResource("svc")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Set().Value(attribute.Key("service.version")); ok {
		t.Fatal("service.version must not be set without ENV_APP_VERSION")
	}
}
