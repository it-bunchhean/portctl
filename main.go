package main

import (
	"os"

	"github.com/it-bunchhean/portly/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
