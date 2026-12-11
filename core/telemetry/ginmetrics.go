package telemetry

import (
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const instrumentationName = "github.com/petretiandrea/beaesthetic-backend/core/telemetry"

// unmatchedRoute labels requests that matched no route, so scanners hitting
// random URLs cannot create an unbounded number of series.
const unmatchedRoute = "UNMATCHED"

// Options configures GinMetrics.
type Options struct {
	// MeterProvider defaults to the global provider set by Init.
	MeterProvider metric.MeterProvider
	// IgnoredRoutes are route templates that are not measured, for example the
	// health check polled by Kubernetes.
	IgnoredRoutes []string
}

// GinMetrics returns a middleware that records the OpenTelemetry HTTP server
// semantic convention metrics:
//
//	http.server.request.duration  (s)  histogram
//	http.server.active_requests        up down counter
//
// The route attribute is the gin route template (for example
// /v1/calendar-events/:id), never the raw URL, so cardinality stays bounded.
func GinMetrics(options Options) gin.HandlerFunc {
	provider := options.MeterProvider
	if provider == nil {
		provider = otel.GetMeterProvider()
	}
	meter := provider.Meter(instrumentationName)

	duration, err := meter.Float64Histogram("http.server.request.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of HTTP server requests."),
		metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10))
	if err != nil {
		otel.Handle(err)
	}
	active, err := meter.Int64UpDownCounter("http.server.active_requests",
		metric.WithUnit("{request}"),
		metric.WithDescription("Number of in-flight HTTP server requests."))
	if err != nil {
		otel.Handle(err)
	}

	return func(c *gin.Context) {
		route := c.FullPath()
		if route != "" && slices.Contains(options.IgnoredRoutes, route) {
			c.Next()
			return
		}

		start := time.Now()
		method := attribute.String("http.request.method", normalizeMethod(c.Request.Method))
		activeAttrs := metric.WithAttributes(method)
		if active != nil {
			active.Add(c.Request.Context(), 1, activeAttrs)
		}

		c.Next()

		if active != nil {
			active.Add(c.Request.Context(), -1, activeAttrs)
		}
		if duration == nil {
			return
		}
		route = c.FullPath()
		if route == "" {
			route = unmatchedRoute
		}
		duration.Record(c.Request.Context(), time.Since(start).Seconds(), metric.WithAttributes(
			method,
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", c.Writer.Status()),
		))
	}
}

// normalizeMethod maps unknown methods to _OTHER, as the semantic conventions
// require, to keep the method attribute bounded.
func normalizeMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodConnect, http.MethodOptions, http.MethodTrace:
		return method
	default:
		return "_OTHER"
	}
}
