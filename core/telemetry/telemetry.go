// Package telemetry configures OpenTelemetry for the backend services and
// provides HTTP server instrumentation for gin.
package telemetry

import (
	"context"
	"errors"
	"os"
	"strings"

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
// OTEL_SERVICE_NAME overrides defaultServiceName.
func Init(ctx context.Context, defaultServiceName string) (func(context.Context) error, error) {
	noop := func(context.Context) error { return nil }
	if strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) == "" {
		return noop, nil
	}

	serviceName := strings.TrimSpace(os.Getenv("OTEL_SERVICE_NAME"))
	if serviceName == "" {
		serviceName = strings.TrimSpace(defaultServiceName)
	}
	if serviceName == "" {
		serviceName = "unknown-service"
	}

	resources, err := resource.Merge(resource.Default(),
		resource.NewWithAttributes("", attribute.String("service.name", serviceName)))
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

func exporterEnabled(name string) bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(name)), "otlp")
}
