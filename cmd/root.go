// Package cmd defines the portly command line.
package cmd

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/it-bunchhean/portly/internal/ports"
)

var version = "0.1.0"

const usage = `portly: see what is using your ports, and free them

Usage:
  portly                        list all listening TCP ports
  portly <port>                 show what is on a port
  portly kill <port> [-y] [-f]  stop it (asks first; -f sends SIGKILL)
  portly version
`

// Execute runs the command line and reports any error to stderr.
func Execute() error {
	err := run(os.Args[1:], os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "portly:", err)
	}
	return err
}

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		list, err := ports.List()
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintln(out, "No listening TCP ports.")
			return nil
		}
		return printTable(out, list)
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(out, usage)
		return nil
	case "--version", "version":
		fmt.Fprintln(out, "portly", version)
		return nil
	case "kill":
		return kill(args[1:], in, out)
	}
	if len(args) > 1 {
		return fmt.Errorf("too many arguments (see portly --help)")
	}
	port, err := parsePort(args[0])
	if err != nil {
		return err
	}
	list, err := ports.OnPort(port)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintf(out, "Port %d is free.\n", port)
		return nil
	}
	return printTable(out, list)
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q (use 1-65535)", s)
	}
	return p, nil
}

func printTable(w io.Writer, list []ports.Listener) error {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "PORT\tPID\tPROCESS\tDIRECTORY\tUPTIME")
	hidden := false
	for _, l := range list {
		if l.PID == 0 {
			hidden = true
			fmt.Fprintf(tw, "%d\t-\t-\t-\t-\n", l.Port)
			continue
		}
		fmt.Fprintf(tw, "%d\t%d\t%s\t%s\t%s\n", l.Port, l.PID,
			orDash(clean(l.Process)), orDash(clean(shortDir(l.Dir))), formatUptime(l.Uptime))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if hidden {
		fmt.Fprintln(w, "\nSome owners are hidden. Run with sudo to see them.")
	}
	return nil
}

// clean strips control characters so a process cannot inject terminal escapes.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || (r >= 127 && r < 160) {
			return '?'
		}
		return r
	}, s)
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func shortDir(dir string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || home == "/" {
		return dir
	}
	if dir == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(dir, home+"/"); ok {
		return "~/" + rest
	}
	return dir
}

func formatUptime(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	}
}
