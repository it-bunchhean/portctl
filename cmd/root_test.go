package cmd

import (
	"io"
	"strings"
	"testing"
)

func TestInvalidInput(t *testing.T) {
	for _, args := range [][]string{{"abc"}, {"70000"}, {"kill"}, {"kill", "0"}, {"80", "81"}} {
		if err := run(args, strings.NewReader(""), io.Discard); err == nil {
			t.Errorf("%v: expected an error", args)
		}
	}
}
