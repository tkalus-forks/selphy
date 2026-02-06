package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tkalus-forks/selphy/cmd"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root := cmd.RootCmd()
	root.SetContext(ctx)

	if err := root.Execute(); err != nil {
		log.Fatal(err)
	}
}
