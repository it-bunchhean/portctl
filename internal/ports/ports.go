/*
 Package ports finds listening TCP sockets and their owners using Linux /proc.
*/
package ports

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)


/*
 Listener is one process listening on a TCP port.
 PID is 0 when the owner is not visible to the current user.
*/
type Listener struct {
	Port    int
	PID     int
	Process string
	Dir     string
	Uptime  time.Duration
}

type socket struct {
	port  int
	inode string
}

const stateListen = "0A"

// clockTicks is USER_HZ, which is 100 on mainstream Linux architectures.
const clockTicks = 100

/*
 parseTable reads the format of /proc/net/tcp and /proc/net/tcp6.
*/
func parseTable(r io.Reader) ([]socket, error) {
	var out []socket
	sc := bufio.NewScanner(r)
	sc.Scan() // header
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 10 || f[3] != stateListen {
			continue
		}
		_, hexPort, ok := strings.Cut(f[1], ":")
		if !ok {
			continue
		}
		p, err := strconv.ParseUint(hexPort, 16, 16)
		if err != nil {
			return nil, fmt.Errorf("bad port %q: %w", hexPort, err)
		}
		out = append(out, socket{port: int(p), inode: f[9]})
	}
	return out, sc.Err()
}

/*
 startTicks extracts the process start time from /proc/<pid>/stat.
*/
func startTicks(stat string) (uint64, error) {
	// The process name may contain spaces or ")", so split after the last ")".
	i := strings.LastIndex(stat, ")")
	if i < 0 {
		return 0, errors.New("malformed stat")
	}
	f := strings.Fields(stat[i+1:])
	if len(f) < 20 {
		return 0, errors.New("short stat")
	}
	return strconv.ParseUint(f[19], 10, 64)
}

func systemUptime() time.Duration {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil || len(b) == 0 {
		return 0
	}
	secs, err := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
	if err != nil {
		return 0
	}
	return time.Duration(secs * float64(time.Second))
}

/*
 owners maps socket inodes to the PIDs holding them.
*/
func owners() map[string][]int {
	m := map[string][]int{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return m
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		fdDir := filepath.Join("/proc", e.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue // another user's process, or it exited
		}
		seen := map[string]bool{}
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") {
				continue
			}
			inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
			if !seen[inode] {
				seen[inode] = true
				m[inode] = append(m[inode], pid)
			}
		}
	}
	return m
}

func describe(port, pid int, up time.Duration) Listener {
	l := Listener{Port: port, PID: pid}
	base := filepath.Join("/proc", strconv.Itoa(pid))
	if b, err := os.ReadFile(filepath.Join(base, "comm")); err == nil {
		l.Process = strings.TrimSpace(string(b))
	}
	l.Dir, _ = os.Readlink(filepath.Join(base, "cwd"))
	if b, err := os.ReadFile(filepath.Join(base, "stat")); err == nil {
		if t, err := startTicks(string(b)); err == nil {
			l.Uptime = max(0, up-time.Duration(t)*time.Second/clockTicks)
		}
	}
	return l
}

/*
 List returns all listening TCP ports, sorted by port then PID.
*/
func List() ([]Listener, error) {
	var socks []socket
	found := false
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		f, err := os.Open(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		s, err := parseTable(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		found = true
		socks = append(socks, s...)
	}
	if !found {
		return nil, errors.New("cannot read /proc/net: portly supports Linux only")
	}

	own, up := owners(), systemUptime()
	seen := map[[2]int]bool{}
	var out []Listener
	add := func(l Listener) {
		k := [2]int{l.Port, l.PID}
		if !seen[k] {
			seen[k] = true
			out = append(out, l)
		}
	}
	for _, s := range socks {
		pids := own[s.inode]
		if len(pids) == 0 {
			add(Listener{Port: s.port})
		}
		for _, pid := range pids {
			add(describe(s.port, pid, up))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].PID < out[j].PID
	})
	return out, nil
}

/*
 OnPort returns the listeners on a single port.
*/
func OnPort(port int) ([]Listener, error) {
	all, err := List()
	if err != nil {
		return nil, err
	}
	var out []Listener
	for _, l := range all {
		if l.Port == port {
			out = append(out, l)
		}
	}
	return out, nil
}
