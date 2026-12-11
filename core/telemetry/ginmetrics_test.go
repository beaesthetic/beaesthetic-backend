package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func newRouter(t *testing.T, ignored ...string) (*gin.Engine, *sdkmetric.ManualReader) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	r := gin.New()
	r.Use(GinMetrics(Options{MeterProvider: provider, IgnoredRoutes: ignored}))
	r.GET("/v1/items/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/v1/items", func(c *gin.Context) { c.Status(http.StatusCreated) })
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	return r, reader
}

func do(r http.Handler, method, target string) {
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, target, nil))
}

func durationPoints(t *testing.T, reader *sdkmetric.ManualReader) []metricdata.HistogramDataPoint[float64] {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatal(err)
	}
	for _, scope := range rm.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name == "http.server.request.duration" {
				return m.Data.(metricdata.Histogram[float64]).DataPoints
			}
		}
	}
	return nil
}

func attrs(p metricdata.HistogramDataPoint[float64]) map[string]string {
	out := map[string]string{}
	for _, kv := range p.Attributes.ToSlice() {
		out[string(kv.Key)] = kv.Value.Emit()
	}
	return out
}

func TestRecordsRouteTemplateMethodAndStatus(t *testing.T) {
	r, reader := newRouter(t)
	do(r, http.MethodGet, "/v1/items/aaa")
	do(r, http.MethodGet, "/v1/items/bbb")
	do(r, http.MethodPost, "/v1/items")

	points := durationPoints(t, reader)
	if len(points) != 2 {
		t.Fatalf("series = %d, want 2 (ids must not create series): %v", len(points), points)
	}
	byRoute := map[string]uint64{}
	for _, p := range points {
		a := attrs(p)
		byRoute[a["http.request.method"]+" "+a["http.route"]+" "+a["http.response.status_code"]] = p.Count
	}
	if byRoute["GET /v1/items/:id 200"] != 2 || byRoute["POST /v1/items 201"] != 1 {
		t.Fatalf("unexpected series: %v", byRoute)
	}
}

func TestUnmatchedRequestsShareOneRoute(t *testing.T) {
	r, reader := newRouter(t)
	do(r, http.MethodGet, "/wp-admin/one")
	do(r, http.MethodGet, "/wp-admin/two")

	points := durationPoints(t, reader)
	if len(points) != 1 {
		t.Fatalf("series = %d, want 1", len(points))
	}
	a := attrs(points[0])
	if a["http.route"] != unmatchedRoute || a["http.response.status_code"] != "404" || points[0].Count != 2 {
		t.Fatalf("unexpected unmatched series: %v count=%d", a, points[0].Count)
	}
}

func TestUnknownMethodIsBounded(t *testing.T) {
	r, reader := newRouter(t)
	do(r, "BREW", "/v1/items")
	points := durationPoints(t, reader)
	if len(points) != 1 || attrs(points[0])["http.request.method"] != "_OTHER" {
		t.Fatalf("unexpected: %v", points)
	}
}

func TestIgnoredRoutesAreNotMeasured(t *testing.T) {
	r, reader := newRouter(t, "/health")
	do(r, http.MethodGet, "/health")
	if points := durationPoints(t, reader); len(points) != 0 {
		t.Fatalf("health check was measured: %v", points)
	}
}
