# portly

See what is using your ports, and free them. Linux only.

## Install

Needs Go 1.22 or newer.

    go install .

This puts `portly` in `$(go env GOPATH)/bin`; make sure that is on your `PATH`.

## Usage

    portly                 # list all listening TCP ports
    portly 8080            # what is on port 8080?
    portly kill 8080       # stop it (asks first, sends SIGTERM)
    portly kill 8080 -f    # SIGKILL
    portly kill 8080 -y    # no prompt

## How it works

`/proc/net/tcp{,6}` lists listening sockets with their inode numbers. Each
`/proc/<pid>/fd` is then scanned to find which process holds each inode.

## Limits

- Other users' processes are hidden unless you use `sudo`.
- TCP only.
- Docker-published ports are not killed; stop the container instead.

## Test

    go test ./...

## Ideas for next versions

- Show container names for Docker ports
- `--json` output
- macOS support
