package main

import (
	"os"

	"github.com/it-bunchhean/portix/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
