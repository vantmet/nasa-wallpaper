package main

import (
	"context"
	"fmt"
	"os"

	"nasa-wallpapers/internal/app"
)

func main() {
	if err := app.Run(context.Background(), os.Args[1:], app.Options{}, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
