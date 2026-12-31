package cmd

import (
	"io"
	"os"
	"syscall"
	"unsafe"

	fatihcolor "github.com/fatih/color"
)

func style(enabled bool, value string, attrs ...fatihcolor.Attribute) string {
	c := fatihcolor.New(attrs...)
	if enabled {
		// EnableColor overrides fatih/color's stdout-based global default. This
		// lets stderr remain colored when stdout is redirected.
		c.EnableColor()
	} else {
		c.DisableColor()
	}
	return c.Sprint(value)
}

func colorAllowed(terminal, noColor bool, noColorEnv, term string) bool {
	return terminal && !noColor && noColorEnv == "" && term != "dumb"
}

func colorEnabled(w io.Writer, noColor bool) bool {
	term, _ := os.LookupEnv("TERM")
	noColorEnv, _ := os.LookupEnv("NO_COLOR")
	return colorAllowed(isTerminal(w), noColor, noColorEnv, term)
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TCGETS), uintptr(unsafe.Pointer(&termios)))
	return errno == 0
}

func withoutNoColor(args []string) ([]string, bool) {
	clean := make([]string, 0, len(args))
	noColor := false
	for _, arg := range args {
		if arg == "--no-color" {
			noColor = true
			continue
		}
		clean = append(clean, arg)
	}
	return clean, noColor
}
