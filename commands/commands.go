package commands

import laravel "go.laravel.com"

// All lists all registered console commands.
var All = []laravel.Command{
	&Inspire{},
}
