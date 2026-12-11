package di

import (
	"time"

	"github.com/petretiandrea/beaesthetic-backend/core/app"
)

const httpShutdownTimeout = 10 * time.Second

// Register declares the processes of the customer service. App.Run calls it
// after telemetry has started.
func (d *DiContainer) Register(r app.Registry) error {
	httpServer, err := d.GetHttpServer()
	if err != nil {
		return err
	}
	r.Add(app.HTTPServer("http server", httpServer, httpShutdownTimeout))
	return nil
}
