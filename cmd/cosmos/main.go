package main

import (
	"os"

	"github.com/cosmos-cli/cosmos-cli/internal/cmd"
)

func main() {
	if err := cmd.NewRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
