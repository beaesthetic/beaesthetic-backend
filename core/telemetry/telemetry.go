// Package telemetry configures OpenTelemetry for the backend services and
// provides HTTP server instrumentation for gin.
package telemetry

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Init configures OpenTelemetry from the standard OTEL_* environment variables
// and returns a function that flushes and stops the providers.
//
// Nothing is exported unless OTEL_EXPORTER_OTLP_ENDPOINT is set. Metrics are
// exported when OTEL_METRICS_EXPORTER=otlp and traces when
// OTEL_TRACES_EXPORTER=otlp. Traces are opt in because the in-cluster
// collector only accepts metrics today, so exporting spans would only fail.
//
// The service name is appName, the application name from the service
// configuration, unless OTEL_SERVICE_NAME is set. Call Init before building
// the HTTP router so that GinMiddleware picks the same name up.
func Init(ctx context.Context, appName string) (func(context.Context) error, error) {
	serviceName := strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME"))
	if serviceName == "" {
		serviceName = strings.TrimSpace(appName)
	}
	if serviceName == "" {
		serviceName = unknownServiceName
	}
	setServiceName(serviceName)

	noop := func(context.Context) error { return nil }
	if strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) == "" {
		return noop, nil
	}

	resources, err := newResource(serviceName)
	if err != nil {
		return nil, err
	}

	var shutdowns []func(context.Context) error
	shutdownAll := func(ctx context.Context) error {
		errs := make([]error, 0, len(shutdowns))
		for _, shutdown := range shutdowns {
			errs = append(errs, shutdown(ctx))
		}
		return errors.Join(errs...)
	}

	if exporterEnabled("OTEL_TRACES_EXPORTER") {
		traceExporter, err := otlptracehttp.New(ctx)
		if err != nil {
			return nil, err
		}
		traceProvider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(traceExporter), sdktrace.WithResource(resources))
		otel.SetTracerProvider(traceProvider)
		shutdowns = append(shutdowns, traceProvider.Shutdown)
	}
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	if exporterEnabled("OTEL_METRICS_EXPORTER") {
		metricExporter, err := otlpmetrichttp.New(ctx)
		if err != nil {
			_ = shutdownAll(ctx)
			return nil, err
		}
		meterProvider := sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter)),
			sdkmetric.WithResource(resources),
		)
		otel.SetMeterProvider(meterProvider)
		shutdowns = append(shutdowns, meterProvider.Shutdown)
	}

	return shutdownAll, nil
}

// versionEnv carries the release version, set by Helm from the image tag. It is
// exported as the service.version resource attribute.
const versionEnv = "ENV_APP_VERSION"

const unknownServiceName = "unknown-service"

var currentServiceName atomic.Value

func setServiceName(name string) { currentServiceName.Store(name) }

// ServiceName returns the name resolved by Init, or "unknown-service" before it.
func ServiceName() string {
	if name, ok := currentServiceName.Load().(string); ok {
		return name
	}
	return unknownServiceName
}

func newResource(serviceName string) (*resource.Resource, error) {
	attrs := []attribute.KeyValue{attribute.String("service.name", serviceName)}
	if version := strings.TrimSpace(os.Getenv(versionEnv)); version != "" {
		attrs = append(attrs, attribute.String("service.version", version))
	}
	return resource.Merge(resource.Default(), resource.NewWithAttributes("", attrs...))
}

func exporterEnabled(name string) bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(name)), "otlp")
}
