# Repository instructions

## Language

Keep this repository entirely in English: all text, code, identifiers, comments, log messages, documentation, commit messages, branch names, pull request titles and descriptions, issues, and review comments. This applies even when the conversation with the user is in another language.

## Project

A small Go service that queries a DNS server for a list of domains at a fixed interval to keep them in its cache. It is shipped only as the container image `kwitsch/dnscacherefresh`. `README.md` describes the behavior and every setting.

| Path                   | Content                                                         |
| ---------------------- | --------------------------------------------------------------- |
| `cmd/dnscacherefresh/` | the service: wiring, signal handling, exit codes                |
| `internal/config/`     | reads and checks the `DCR.*` environment variables              |
| `internal/resolver/`   | resolver for the configured DNS server; waits for its host name |
| `internal/refresh/`    | the loop: query all domains, pause, start again                 |
| `internal/dnstest/`    | DNS server for the tests                                        |
| `.github/scripts/`     | smoke test of the container image, used by CI                   |

## Commands

```bash
go test ./...                                # unit tests
go test -race ./...                          # as in CI
golangci-lint run                            # linters and format check
golangci-lint fmt                            # format
go mod tidy -diff                            # go.mod is tidy
shellcheck .github/scripts/*.sh
actionlint                                   # workflows
hadolint Dockerfile
docker build -t dnscacherefresh . && .github/scripts/smoke-test.sh dnscacherefresh
```

The race detector needs a 48-bit address space on arm64. On a Raspberry Pi it fails with `unsupported VMA range`; run the tests without `-race` there and leave the race check to CI.

## Go

- The binary is static (`CGO_ENABLED=0`) and runs in a `scratch` image: no shell and no files.
- There is no dependency outside the standard library. A new one needs a reason; it also needs `go.sum` in `Dockerfile` and `.dockerignore`.
- Fix a linter finding instead of silencing it. A `//nolint` names its linter and gives the reason.
- Log with `log/slog`.

## Behavior to preserve

- Names of the environment variables, the exit codes, the path `/dnscacherefresh` in the image and the image tags are the public interface. Do not change them without need, and name a change in the pull request.
- A failed query never stops the service.
- The host name of the DNS server is looked up at Docker's DNS server `127.0.0.11`, not at the system resolver, and again for every connection: a recreated container can have another address.
- The service is process 1 of its container, so it has to handle `SIGTERM` itself.
- A new or changed setting is documented in the table in `README.md` in the same change.

## Tests

- Write the test before the logic wherever possible. A bug fix starts with a regression test that fails without the fix.
- Unit tests do not depend on an external network and do not wait for real intervals: `internal/dnstest` for DNS servers, `testing/synctest` for intervals.
- What only shows in the container (Docker's DNS server, user, signals) belongs in the smoke test.

## CI and releases

- `ci.yml` runs on every pull request: linters, tests with the race detector, smoke test of the image, build for all platforms. It needs no secrets.
- `publish.yml` runs the same checks and then pushes to Docker Hub: the branch `development` becomes `dev`, a tag such as `1.2.3` becomes `1.2.3` and `latest`. A push to `main` publishes nothing.
- Actions are pinned to a commit with the version as a comment; Dependabot updates them. The versions of `golangci-lint`, `actionlint` and `hadolint` in `ci.yml` and of CoreDNS in the smoke test are raised by hand.

## Commits and pull requests

- Do not commit to `main`. Work on a branch and open a pull request.
- Before the pull request, run the service the way a user does and state in the description what was tried and what it showed.
- Do not add a `Co-authored-by:` trailer or a `Generated with` footer.
