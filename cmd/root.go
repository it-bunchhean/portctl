// Package cmd defines the portctl command line.
package cmd

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	fatihcolor "github.com/fatih/color"
	"github.com/it-bunchhean/portctl/internal/ports"
)

var version = "devel"

const usage = `portctl: see what is using your ports, and free them

Usage:
  portctl                       list all listening TCP ports
  portctl <port>                show what is on a port
  portctl kill <port> [-y] [-f] stop it (asks first; -f sends SIGKILL)
  portctl version
  --no-color                    disable colored output
`

// Execute runs the command line and reports any error to stderr.
func Execute() error {
	args, noColor := withoutNoColor(os.Args[1:])
	err := runColored(args, os.Stdin, os.Stdout, colorEnabled(os.Stdout, noColor))
	if err != nil {
		fmt.Fprintln(os.Stderr, style(colorEnabled(os.Stderr, noColor), "portctl:", fatihcolor.FgRed), err)
	}
	return err
}

func run(args []string, in io.Reader, out io.Writer) error {
	args, noColor := withoutNoColor(args)
	return runColored(args, in, out, colorEnabled(out, noColor))
}

func runColored(args []string, in io.Reader, out io.Writer, color bool) error {
	if len(args) == 0 {
		list, err := ports.List()
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintln(out, style(color, "No listening TCP ports.", fatihcolor.Faint))
			return nil
		}
		return printTableColor(out, list, color)
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(out, usage)
		return nil
	case "--version", "version":
		fmt.Fprintln(out, "portctl", effectiveVersion())
		return nil
	case "kill":
		return killColor(args[1:], in, out, color)
	}
	if len(args) > 1 {
		return fmt.Errorf("too many arguments (see portctl --help)")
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
		fmt.Fprintln(out, style(color, fmt.Sprintf("Port %d is free.", port), fatihcolor.FgGreen))
		return nil
	}
	return printTableColor(out, list, color)
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q (use 1-65535)", s)
	}
	return p, nil
}

func printTable(w io.Writer, list []ports.Listener) error {
	return printTableColor(w, list, false)
}

func printTableColor(w io.Writer, list []ports.Listener, color bool) error {
	var plain bytes.Buffer
	tw := tabwriter.NewWriter(&plain, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "PORT\tPID\tPROCESS\tDIRECTORY\tUPTIME")
	hidden := false
	rows := make([][]string, 0, len(list))
	for _, l := range list {
		if l.PID == 0 {
			hidden = true
			rows = append(rows, []string{strconv.Itoa(l.Port), "-", "-", "-", "-"})
			fmt.Fprintln(tw, strings.Join(rows[len(rows)-1], "\t"))
			continue
		}
		row := []string{strconv.Itoa(l.Port), strconv.Itoa(l.PID), orDash(clean(l.Process)), orDash(clean(shortDir(l.Dir))), formatUptime(l.Uptime)}
		rows = append(rows, row)
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSuffix(plain.String(), "\n"), "\n")
	if _, err := fmt.Fprintln(w, colorizeTableLine(lines[0], []string{"PORT"}, color)); err != nil {
		return err
	}
	for i, row := range rows {
		if _, err := fmt.Fprintln(w, colorizeTableLine(lines[i+1], row, color)); err != nil {
			return err
		}
	}
	if hidden {
		fmt.Fprintln(w, "\n"+style(color, "Some owners are hidden. Run with sudo to see them.", fatihcolor.FgYellow))
	}
	return nil
}

func colorizeTableLine(line string, cells []string, enabled bool) string {
	attrs := [][]fatihcolor.Attribute{{fatihcolor.FgCyan}, nil, nil, nil, nil}
	if len(cells) == 1 {
		attrs = [][]fatihcolor.Attribute{{fatihcolor.Bold, fatihcolor.FgCyan}}
	}
	var out strings.Builder
	cursor := 0
	for i, cell := range cells {
		idx := strings.Index(line[cursor:], cell)
		if idx < 0 {
			return line
		}
		idx += cursor
		out.WriteString(line[cursor:idx])
		if i > 0 && cell == "-" {
			attrs[i] = []fatihcolor.Attribute{fatihcolor.Faint}
		}
		out.WriteString(style(enabled, cell, attrs[i]...))
		cursor = idx + len(cell)
	}
	out.WriteString(line[cursor:])
	return out.String()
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

func effectiveVersion() string {
	info, ok := debug.ReadBuildInfo()
	return versionFromBuildInfo(info, ok)
}

func versionFromBuildInfo(info *debug.BuildInfo, ok bool) string {
	if version != "" && version != "devel" {
		return version
	}
	if ok && info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "devel"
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
