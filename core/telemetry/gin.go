package telemetry

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// healthPath is polled by Kubernetes probes and is not worth measuring.
const healthPath = "/health"

// GinMiddleware instruments incoming gin requests with the official
// OpenTelemetry gin instrumentation (otelgin): it records the standard HTTP
// server metrics (http.server.request.duration and the request and response
// body sizes, labelled with the method, the route template and the status
// code) and, when a tracer provider is configured, one span per request.
// The service name is the one resolved by Init. The health check is skipped.
func GinMiddleware() gin.HandlerFunc {
	return otelgin.Middleware(ServiceName(), otelgin.WithGinFilter(func(c *gin.Context) bool {
		return c.Request.URL.Path != healthPath
	}))
}
