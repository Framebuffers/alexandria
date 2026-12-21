package main

import (
	laravel "go.laravel.com"

	"github.com/framebuffers/alexandria/cmd/alexandria/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
