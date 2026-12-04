// Package services defines application-wide dependency injection.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds application-wide dependencies built at boot.
type Services struct{}

// New constructs the application Services container.
func New(_ *config.Env, _ *laravel.App) Services {
	return Services{}
}

// From retrieves the Services container from ctx.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
