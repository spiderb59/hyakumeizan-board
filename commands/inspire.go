package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/inspiring"
)

// Inspire prints an inspiring quote.
type Inspire struct{}

// Name returns the console command name.
func (*Inspire) Name() string { return "inspire" }

// Description returns the console command description.
func (*Inspire) Description() string { return "Display an inspiring quote" }

// Run executes the inspire command.
func (*Inspire) Run(_ context.Context, c *console.Console) error {
	c.Line(inspiring.Quote())

	return nil
}
