// Package commands defines console commands and scheduled tasks.
package commands

import laravel "go.laravel.com"

// All lists all registered console commands.
var All = []laravel.Command{
	&Inspire{},
	&WeatherRefresh{},
}
