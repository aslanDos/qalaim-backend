package main

import (
	"context"
	"fmt"
	"os"

	"qalaim-backend/internal/app"
)

func main() {
	if err := app.RunAPI(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "api error: %v\n", err)
		os.Exit(1)
	}
}
