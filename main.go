package main

import (
	"log"

	"github.com/tkalus-forks/selphy/cmd"
)

func main() {
	if err := cmd.RootCmd().Execute(); err != nil {
		log.Fatal(err)
	}
}
