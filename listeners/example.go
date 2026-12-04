// Package listeners handles application domain events.
package listeners

import (
	"context"
	"log/slog"

	"app/events"
)

// HandleExample logs the starter example event.
func HandleExample(ctx context.Context, e events.ExampleEvent) error {
	slog.InfoContext(ctx, "Example event received", "id", e.ID)

	return nil
}
