package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Muhammad-Romli/Kashe/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("fail getting working directory : %w", err)
	}

	// TODO: load config once the config package exists
	// appConfig, err := config.Load(workingDirectory)

	fmt.Println("working directory:", workingDirectory)

	<-ctx.Done()
	return nil
	appConfig, err := config.Load(workingDirectory)
}
