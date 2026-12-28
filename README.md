# DNS Cache Refresh

Queries a DNS server for a list of domains at a fixed interval, so that the answers are already in its cache when a client asks for them.

- Finds the DNS server by its service name in a Docker network, or by its IP address.
- Follows the DNS server when it gets another address, for example after its container was recreated.
- Ships as a static binary in an empty container image for `amd64`, `arm64`, `arm/v7` and `arm/v6`.

## Quick start

```yaml
services:
  unbound:
    image: kwitsch/unbound:monthly
    restart: unless-stopped
    networks:
      - dns

  dnscacherefresh:
    image: kwitsch/dnscacherefresh
    restart: unless-stopped
    environment:
      - DCR.RESOLVER=unbound
      - DCR.START=10s
      - DCR.REFRESH=2h
      - DCR.DOMAINS[0]=github.com
      - DCR.DOMAINS[1]=hub.docker.com
    networks:
      - dns

networks:
  dns:
```

## Image tags

The image is `kwitsch/dnscacherefresh`.

| Tag         | Content                                   |
| ----------- | ----------------------------------------- |
| `latest`    | most recent release                       |
| `<version>` | release with the git tag of the same name |
| `dev`       | latest state of the branch `development`  |

## Configuration

The service is configured with environment variables. All variables except `DCR.VERBOSE` are required. If one is missing or invalid, the service stops at startup and names it.

| Variable         | Description                                                                           |
| ---------------- | ------------------------------------------------------------------------------------- |
| `DCR.RESOLVER`   | DNS server to query: IP address or host name, optionally with a port (default `53`)   |
| `DCR.START`      | time the host name of the DNS server has to become resolvable; `0s` means one attempt |
| `DCR.REFRESH`    | pause between two rounds of queries, more than zero                                   |
| `DCR.DOMAINS[n]` | domain to query; `n` is any number that is unique                                     |
| `DCR.VERBOSE`    | `true` logs every query with its result; default `false`                              |

An empty variable counts as unset. Durations need a unit, for example `90s` or `2h`. An IPv6 address with a port is written as `[2001:db8::1]:5353`.

## Behavior

- A host name in `DCR.RESOLVER` is looked up at `127.0.0.11`, the DNS server that Docker provides in user-defined networks. In the default bridge network or with `network_mode: host` it does not exist: use an IP address there.
- The first round of queries starts as soon as the DNS server is found, not after `DCR.START`. The service does not wait until the DNS server answers.
- In each round, the domains are queried one after another for their IPv4 and IPv6 addresses.
- A failed query is logged and tried again in the next round.
- The container runs as an unprivileged user (`65534`) and opens no port.

| Exit code | Meaning                                                           |
| --------- | ----------------------------------------------------------------- |
| `0`       | stopped by `SIGTERM` or `SIGINT`                                  |
| `2`       | the configuration is incomplete or invalid                        |
| `3`       | the host name of the DNS server was not resolvable within `START` |

## Development

Requires the Go version from `go.mod`.

```bash
go test ./...
golangci-lint run
env DCR.RESOLVER=1.1.1.1 DCR.START=0s DCR.REFRESH=1m DCR.VERBOSE=true 'DCR.DOMAINS[0]=github.com' go run ./cmd/dnscacherefresh
docker build -t dnscacherefresh .
.github/scripts/smoke-test.sh dnscacherefresh
```

[AGENTS.md](AGENTS.md) describes the structure and the rules of the repository.
