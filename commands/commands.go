// Package commands holds what the app can do from a terminal.
package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Start{},
	&Health{},
	&Metric{},
	&ResetPassword{},
}
