package main

import (
	"context"
	"os"
	"os/signal"
	"review-service/internal/application"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	app, err := application.New(ctx)
	if err != nil {

		panic(err)
	}

	if err := app.Run(ctx); err != nil {

		os.Exit(1)
	}
}
