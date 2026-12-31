package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"time"

	fatihcolor "github.com/fatih/color"
	"github.com/it-bunchhean/portctl/internal/ports"
)

func kill(args []string, in io.Reader, out io.Writer) error {
	return killColor(args, in, out, false)
}

func killColor(args []string, in io.Reader, out io.Writer, color bool) error {
	var assumeYes, force bool
	var targets []string
	for _, a := range args {
		switch a {
		case "-y", "--yes":
			assumeYes = true
		case "-f", "--force":
			force = true
		default:
			targets = append(targets, a)
		}
	}
	if len(targets) != 1 {
		return errors.New("usage: portctl kill <port> [-y] [-f]")
	}
	port, err := parsePort(targets[0])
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
	if err := printTableColor(out, list, color); err != nil {
		return err
	}
	// Check every target before signalling any of them.
	for _, l := range list {
		switch {
		case l.PID == 0:
			return errors.New("owner is hidden; run again with sudo")
		case l.PID == 1 || l.PID == os.Getpid():
			return fmt.Errorf("refusing to kill PID %d", l.PID)
		case l.Process == "docker-proxy":
			return errors.New("this port belongs to a Docker container; use `docker ps` and `docker stop`")
		}
	}

	sig, name := syscall.SIGTERM, "SIGTERM"
	if force {
		sig, name = syscall.SIGKILL, "SIGKILL"
	}
	if !assumeYes {
		fmt.Fprint(out, "\n", style(color, fmt.Sprintf("Send %s to %d process(es)? [y/N] ", name, len(list)), fatihcolor.FgYellow))
		answer, _ := bufio.NewReader(in).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
			fmt.Fprintln(out, style(color, "Cancelled.", fatihcolor.FgYellow))
			return nil
		}
	}

	// The owner may have changed while waiting for the answer.
	current, err := ports.OnPort(port)
	if err != nil {
		return err
	}
	approved := map[int]bool{}
	for _, l := range list {
		approved[l.PID] = true
	}
	for _, l := range current {
		if !approved[l.PID] {
			return errors.New("the port's owner changed; run the command again")
		}
	}
	for _, l := range current {
		if err := syscall.Kill(l.PID, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
			return fmt.Errorf("kill PID %d: %w", l.PID, err)
		}
	}

	for i := 0; i < 30; i++ {
		left, err := ports.OnPort(port)
		if err != nil {
			return err
		}
		if len(left) == 0 {
			fmt.Fprintln(out, style(color, fmt.Sprintf("Port %d is now free.", port), fatihcolor.FgGreen))
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("port %d is still in use; try --force, or check for a supervisor that restarts it", port)
}
