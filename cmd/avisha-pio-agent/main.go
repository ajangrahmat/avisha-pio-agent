package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/ajangrahmat/avisha-pio-agent/internal/app"
)

const (
	appName = "AViSha PIO Agent"
	version = "0.2.0-dev"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("%s %s\n", appName, version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Printf("%s %s\n", appName, version)
	if err := app.New().Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "AViSha PIO Agent: %v\n", err)
		os.Exit(1)
	}
}
