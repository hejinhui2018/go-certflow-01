package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"example.com/certflow/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	instance, err := app.NewFromFlags(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	if err := instance.Start(ctx); err != nil {
		log.Fatal(err)
	}
}

