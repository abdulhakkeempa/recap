package main

import (
	"fmt"
	"os"

	"github.com/abdulhakkeempa/recap/cli/commands"
	"github.com/abdulhakkeempa/recap/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := store.DefaultDir()
	if err != nil {
		return fmt.Errorf("resolving storage directory: %w", err)
	}

	s, err := store.New(dir)
	if err != nil {
		return fmt.Errorf("initialising store: %w", err)
	}

	return commands.Execute(s)
}
