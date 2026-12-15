package commands

import laravel "go.laravel.com"

var All = []laravel.Command{&Stats{}, &AdminLink{}, &AdminClear{}}
