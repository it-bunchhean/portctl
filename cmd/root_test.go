package cmd

import (
	"bytes"
	"io"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/it-bunchhean/portctl/internal/ports"
)

func TestInvalidInput(t *testing.T) {
	for _, args := range [][]string{{"abc"}, {"70000"}, {"kill"}, {"kill", "0"}, {"80", "81"}} {
		if err := run(args, strings.NewReader(""), io.Discard); err == nil {
			t.Errorf("%v: expected an error", args)
		}
	}
}

func TestColorAllowed(t *testing.T) {
	tests := []struct {
		name      string
		terminal  bool
		flag      bool
		noColor   string
		term      string
		wantColor bool
	}{
		{name: "terminal", terminal: true, wantColor: true},
		{name: "non-terminal", wantColor: false},
		{name: "flag", terminal: true, flag: true, wantColor: false},
		{name: "NO_COLOR set", terminal: true, noColor: "1", wantColor: false},
		{name: "NO_COLOR empty", terminal: true, noColor: "", wantColor: true},
		{name: "dumb terminal", terminal: true, term: "dumb", wantColor: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := colorAllowed(tt.terminal, tt.flag, tt.noColor, tt.term); got != tt.wantColor {
				t.Errorf("colorAllowed() = %v, want %v", got, tt.wantColor)
			}
		})
	}
}

func TestWithoutNoColor(t *testing.T) {
	args, disabled := withoutNoColor([]string{"kill", "8080", "--no-color", "-y"})
	if !disabled || strings.Join(args, " ") != "kill 8080 -y" {
		t.Fatalf("got args %v, disabled %v", args, disabled)
	}
}

func TestVersionFromBuildInfo(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "devel"
	if got := versionFromBuildInfo(&debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}, true); got != "v0.1.0" {
		t.Fatalf("got %q, want v0.1.0", got)
	}
	version = "v9.8.7"
	if got := versionFromBuildInfo(&debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}, true); got != "v9.8.7" {
		t.Fatalf("got %q, want ldflags version v9.8.7", got)
	}
}

func TestColoredTableKeepsColumnsAligned(t *testing.T) {
	var out bytes.Buffer
	list := []ports.Listener{
		{Port: 9, PID: 3, Process: "srv", Dir: "/tmp", Uptime: 2 * time.Second},
		{Port: 8080, PID: 456, Process: "longer", Dir: "/var/tmp", Uptime: time.Minute},
	}
	if err := printTableColor(&out, list, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatal("expected ANSI color sequences")
	}
	lines := strings.Split(stripANSI(out.String()), "\n")
	if len(lines) < 3 {
		t.Fatalf("unexpected table output: %q", out.String())
	}
	for _, field := range []string{"PID", "3", "456"} {
		lineIndex := 0
		if field == "3" {
			lineIndex = 1
		} else if field == "456" {
			lineIndex = 2
		}
		if got := strings.Index(lines[lineIndex], field); got != strings.Index(lines[0], "PID") {
			t.Errorf("%q starts at column %d, want PID column %d", field, got, strings.Index(lines[0], "PID"))
		}
	}
}

func stripANSI(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		out.WriteByte(s[i])
	}
	return out.String()
}
