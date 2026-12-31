package ports

import (
	"net"
	"os"
	"strings"
	"testing"
)

func TestParseTable(t *testing.T) {
	in := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 12345 1
   1: 0100007F:A1B2 0100007F:1F90 01 00000000:00000000 00:00000000 00000000  1000        0 999 1
`
	got, err := parseTable(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].port != 8080 || got[0].inode != "12345" {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestStartTicksWithOddName(t *testing.T) {
	stat := "42 (a ) b) S 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 5000 21"
	got, err := startTicks(stat)
	if err != nil || got != 5000 {
		t.Fatalf("got %d, %v", got, err)
	}
}

func TestOnPortFindsOwnListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got, err := OnPort(ln.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].PID != os.Getpid() {
		t.Fatalf("unexpected result: %+v", got)
	}
}
