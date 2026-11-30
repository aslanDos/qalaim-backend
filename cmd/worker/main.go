package main

import (
	"context"
	"fmt"
	"os"

	"qalaim-backend/internal/app"
)

func main() {
	if err := app.RunWorker(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "worker error: %v\n", err)
		os.Exit(1)
	}
}
