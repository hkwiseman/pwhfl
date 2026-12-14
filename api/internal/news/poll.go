// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package news

import (
	"context"
	"log/slog"
	"time"
)

// Poll runs FetchAll right away and then every interval until ctx is
// cancelled. Errors are logged, never fatal: the API keeps serving if a
// feed or the database has a bad moment. Only enabled sources are read,
// so with every source switched off it makes no outside requests.
func Poll(ctx context.Context, st Store, f Fetcher, interval time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		sum, err := FetchAll(ctx, st, f, logger)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			logger.Error("news poll failed", "error", err)
		case sum.Sources > 0:
			logger.Info("news poll done", "sources", sum.Sources, "failed", sum.Failed, "added", sum.Added)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
