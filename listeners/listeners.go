package listeners

import laravel "go.laravel.com"

// All lists all registered event listeners.
var All = []laravel.Listener{
	laravel.Listen(HandleExample),
}
