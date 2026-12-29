package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/messaging"
)

func runCleanerCmd(ctx context.Context, app *workerApp, args []string) error {
	fs := flag.NewFlagSet("cleaner", flag.ContinueOnError)
	target := fs.String("target", config.String("CLEANER_TARGET", ""), "cleanup target: inbox or outbox")
	interval := fs.Duration("interval", config.Duration("CLEANER_INTERVAL", time.Hour), "cleanup run interval")
	retention := fs.Duration("retention", config.Duration("CLEANER_RETENTION", 7*24*time.Hour), "retention period for processed/published rows")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var deleteBefore func(context.Context, time.Time) (int64, error)
	switch *target {
	case "inbox":
		deleteBefore = messaging.NewInboxCleaner(app.pool).DeleteProcessedBefore
	case "outbox":
		deleteBefore = messaging.NewOutboxCleaner(app.pool).DeletePublishedBefore
	default:
		return fmt.Errorf("cleaner: invalid --target %q (expected inbox or outbox)", *target)
	}

	app.log.Info("starting cleaner worker",
		"target", *target,
		"interval", interval.String(),
		"retention", retention.String(),
	)

	return app.run(ctx, func(runCtx context.Context) error {
		runOnce := func() {
			cutoff := time.Now().UTC().Add(-*retention)
			deleted, err := deleteBefore(runCtx, cutoff)
			if err != nil {
				app.log.Error("cleaner run failed", "target", *target, "cutoff", cutoff, "err", err)
				return
			}
			app.log.Info("cleaner run completed", "target", *target, "deleted", deleted, "cutoff", cutoff)
		}

		runOnce()

		ticker := time.NewTicker(*interval)
		defer ticker.Stop()

		for {
			select {
			case <-runCtx.Done():
				return nil
			case <-ticker.C:
				runOnce()
			}
		}
	})
}
