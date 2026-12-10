package main

import (
	"context"
	"os"

	"go.feluqa.numerimondes.com/internal/commands"
)

func main() {
	if err := commands.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		commands.WriteError(os.Stderr, err)
		os.Exit(1)
	}
}
