# portctl

Portix shows which processes are listening on TCP ports and can stop a process
after confirmation. It runs on Linux.

## Install

Requires Go 1.22 or newer:

```sh
go install github.com/it-bunchhean/portix@latest
```

Ensure `$(go env GOPATH)/bin` is on your `PATH`.

## Usage

```text
$ portix
PORT   PID   PROCESS   DIRECTORY   UPTIME
8080   2417  server    ~/project   12m
```

| Command | Description |
| --- | --- |
| `portix` | List listening TCP ports. |
| `portix <port>` | Show the listener on a port, or report that it is free. |
| `portix kill <port>` | Show the listener and ask before sending SIGTERM. |
| `portix kill <port> -y` | Send SIGTERM without prompting. |
| `portix kill <port> -f` | Ask before sending SIGKILL. |
| `portix kill <port> -y -f` | Send SIGKILL without prompting. |
| `portix version` | Print the version. |

`--no-color` disables ANSI colors. Color is also disabled for non-terminal
output, when `NO_COLOR` is non-empty, or when `TERM=dumb`.

## How it works

Portix reads `/proc/net/tcp` and `/proc/net/tcp6` for listening socket inodes,
then scans `/proc/<pid>/fd` to find their process owners.

## Limitations

- Only Linux and TCP listeners are supported.
- Processes owned by other users may appear without owner details; run with
  sufficient permissions to inspect them.
- Portix refuses to stop PID 1, itself, hidden owners, and `docker-proxy`.
- A process can exit or change owners between inspection and termination.

## Development

```sh
gofmt -w .
go vet ./...
go test ./...
```
