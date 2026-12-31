# portctl

`portctl` - (port controller) lists processes listening on TCP ports on Linux and can stop one with
confirmation. It reads Linux `/proc` data and supports IPv4 and IPv6 listeners.

## Install

### Prebuilt binary

Linux amd64:

```sh
curl -fsSLO https://github.com/it-bunchhean/portctl/releases/latest/download/portctl_linux_amd64.tar.gz
curl -fsSLO https://github.com/it-bunchhean/portctl/releases/latest/download/checksums.txt
grep 'portctl_linux_amd64.tar.gz$' checksums.txt | sha256sum -c -
tar -xzf portctl_linux_amd64.tar.gz
sudo install -m 0755 portctl /usr/local/bin/portctl
```

Linux arm64:

```sh
curl -fsSLO https://github.com/it-bunchhean/portctl/releases/latest/download/portctl_linux_arm64.tar.gz
curl -fsSLO https://github.com/it-bunchhean/portctl/releases/latest/download/checksums.txt
grep 'portctl_linux_arm64.tar.gz$' checksums.txt | sha256sum -c -
tar -xzf portctl_linux_arm64.tar.gz
sudo install -m 0755 portctl /usr/local/bin/portctl
```

Verify `sha256sum -c checksums.txt` reports `OK` before installation. You may
need to download the release assets directly if the above "latest" URLs have
not been published yet.

### Go

Requires Go 1.22 or newer:

```sh
go install github.com/it-bunchhean/portctl@v0.1.0
```

Ensure `$(go env GOPATH)/bin` is on your `PATH`.

### Build from source

```sh
git clone https://github.com/it-bunchhean/portctl.git
cd portctl
CGO_ENABLED=0 go build -o portctl .
sudo install -m 0755 portctl /usr/local/bin/portctl
```

## Usage

Real output looks like this (process and port details vary):

```text
$ portctl
PORT    PID    PROCESS          DIRECTORY             UPTIME
53      -      -                -                     -
5433    -      -                -                     -
9443    -      -                -                     -
39741   4405   jetbrains-toolb  ~                     4h 33m
41379   90331  code             ~/Workspace/portctl   3m
52829   4405   jetbrains-toolb  ~                     4h 33m

Some owners are hidden. Run with sudo to see them.

$ portctl 39741
PORT   PID   PROCESS          DIRECTORY  UPTIME
39741  4405  jetbrains-toolb  ~          4h 33m

$ portctl 9999
Port 9999 is free.

$ portctl kill 9999
Port 9999 is free.

$ portctl version
portctl v0.1.0
```

## Commands and flags

| Command | Description |
| --- | --- |
| `portctl` | List listening TCP ports. |
| `portctl <port>` | Show listeners on one port or report that it is free. |
| `portctl kill <port>` | Ask before sending SIGTERM to the listener. |
| `portctl kill <port> -y` | Send SIGTERM without prompting. |
| `portctl kill <port> -f` | Ask before sending SIGKILL. |
| `portctl kill <port> -y -f` | Send SIGKILL without prompting. |
| `portctl version` | Print the version. |
| `portctl --help` | Print usage. |

`--no-color` disables ANSI colors. Color is also disabled for non-terminal
output, `NO_COLOR` set, and `TERM=dumb`.

## Permissions and Docker

Processes owned by another user may appear as hidden. Run `portctl` with
`sudo` to inspect those owners, or use `sudo portctl kill <port>`.

`portctl` refuses to stop PID 1, itself, hidden owners, and processes named
`docker-proxy`. For containers, use `docker ps` and `docker stop <container>`.

## Uninstall

Remove a system installation:

```sh
sudo rm -f /usr/local/bin/portctl
```

For a Go installation, remove `$(go env GOPATH)/bin/portctl`.

## Developement

```sh
gofmt -w .
go vet ./...
go test ./...
./scripts/release.sh
```
