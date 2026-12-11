package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/petretiandrea/beaesthetic-backend/appointment/cmd/di"
	appruntime "github.com/petretiandrea/beaesthetic-backend/core-contracts/runtime"
	"github.com/petretiandrea/beaesthetic-backend/core/lifecycle"
	"github.com/petretiandrea/beaesthetic-backend/core/telemetry"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// shutdownTimeout bounds the cleanup done after the service stops.
const shutdownTimeout = 10 * time.Second

func NewRootCommand() *cobra.Command {
	var envFile string
	root := &cobra.Command{Use: "appointment", Short: "Appointment service", SilenceUsage: true}
	root.PersistentFlags().StringVar(&envFile, "env-file", "", "optional dotenv file")
	root.AddCommand(appCommand(&envFile), migrateCommand(&envFile))
	return root
}

func appCommand(envFile *string) *cobra.Command {
	return &cobra.Command{Use: "app", Short: "Start HTTP API", RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		go func() {
			<-ctx.Done()
			// Restore the default signal behavior after the first signal so a
			// second SIGINT/SIGTERM can force termination if shutdown is stuck.
			stop()
		}()

		c, err := di.NewDiContainer(ctx, *envFile)
		if err != nil {
			return err
		}
		// Hooks run in reverse order: telemetry is flushed first, then the
		// database is closed and the log is synced last.
		hooks := lifecycle.New(func(name string, err error) {
			c.Log.Error("shutdown hook failed", zap.String("hook", name), zap.Error(err))
		})
		defer hooks.Shutdown(shutdownTimeout)
		hooks.AddFunc("sync log", func() error { _ = c.Log.Sync(); return nil })
		hooks.AddFunc("close postgres", func() error { c.GetPostgresDatabase().Close(); return nil })

		shutdownTelemetry, err := telemetry.Init(ctx, c.Config.App.Name)
		if err != nil {
			return fmt.Errorf("initialize OpenTelemetry: %w", err)
		}
		hooks.Add("flush telemetry", shutdownTelemetry)

		httpServer, err := c.GetHttpServer()
		if err != nil {
			return err
		}

		runner := appruntime.NewRunner(c.Log)
		riverClient := c.GetRiverClient()
		runner.Add(appruntime.StartStop("river reminder scheduler", riverClient.Start, riverClient.Stop, 10*time.Second))
		runner.Add(appruntime.HTTPServer("http server", httpServer, 10*time.Second))
		runner.Add(appruntime.Consumer("appointment lifecycle consumer", c.GetAppointmentLifecycleConsumer()))
		runner.Add(appruntime.Consumer("notification outcomes consumer", c.GetNotificationOutcomeQueueConsumer()))

		return runner.Run(ctx)
	}}
}

func migrateCommand(envFile *string) *cobra.Command {
	return &cobra.Command{Use: "migrate [up|down|version]", Short: "Run Postgres migrations", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		c, err := di.NewDiContainer(cmd.Context(), *envFile)
		if err != nil {
			return err
		}
		m := c.GetMigrator()
		defer m.Close()
		switch args[0] {
		case "up":
			if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return err
			}
			if err := c.MigrateRiver(cmd.Context()); err != nil {
				return fmt.Errorf("run river migrations: %w", err)
			}
		case "down":
			if err := m.Steps(-1); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return err
			}
		case "version":
			v, d, err := m.Version()
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "version=%d dirty=%v\n", v, d)
		default:
			return fmt.Errorf("unsupported migration command %q", args[0])
		}
		return nil
	}}
}
