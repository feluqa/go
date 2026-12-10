package main

import (
	"context"
	"fmt"
	"os"

	"go.feluqa.numerimondes.com/internal/commands"
)

func main() {
	if err := commands.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "feluqa-tools:", err)
		os.Exit(1)
	}
}
