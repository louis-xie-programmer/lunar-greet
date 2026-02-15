package main

import (
	"os"

	"github.com/louis-xie-programmer/lunar-greet/internal/application"
)

func main() {
	app := application.New()
	if err := app.Run(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}