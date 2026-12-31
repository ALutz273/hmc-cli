# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Project Overview

Go-based CLI tool for managing IBM PowerVM HMC via REST API. Module: `github.com/ALutz273/hmc-cli`. Dependencies: Cobra (`spf13/cobra`), zerolog (`rs/zerolog`).

## Commands

```bash
make build          # builds ./hmc-cli with version ldflags
make test           # go test ./... -v -cover
make lint           # go vet ./... + gofmt check (fails if unformatted)
make fmt            # gofmt in-place
make cross-compile  # builds for linux (amd64, ppc64le, arm64), aix (ppc64), darwin (amd64, arm64), windows (amd64)
make demo           # smoke test via hmcs.json (requires .env)

# Run a single test:
go test ./cmd/ -run TestLparCommand_Success -v
go test ./client/ -run TestLogin_Success -v
```

## Critical Non-Obvious Facts

### Authentication
- Login uses `PUT` (not POST) to `/rest/api/web/Logon` with a custom XML body (`LogonRequest` namespace).
- Token is read from `X-API-Session` **response header**; XML body fallback parses raw bytes (not proper XML parsing).
- `NewClient()` auto-appends `:443/rest/api` only when no port is already present — pass a full `https://host:port` URL from `httptest.NewTLSServer` directly and it will not double-add the port.

### API URLs
- All data queries use `/uom/` prefix (Unit of Measurement): e.g. `/uom/LogicalPartition/quick/All`, `/uom/ManagedSystem/quick/All`, `/uom/VirtualIOServer/quick/All`.

### Command Pattern
- `hmc` and `token` are **package-level vars** in `cmd/` shared by all commands (set by root persistent flags).
- Commands validate missing params by building a `[]string{}` slice of missing names and returning a single error: `"error: missing required variables: ..."` — maintain this pattern.
- Error messages are in **English** and start with `error: `; keep new messages consistent with this.
- `-H` for HMC hostname (uppercase); `-h` is reserved by Cobra for help.
- `lpar-profiles -p` accepts either a UUID (length 36) or a profile name; name resolution triggers an extra API round-trip.

### Testing
- Tests in `cmd/` use `httptest.NewTLSServer` and pass `server.URL` (full `https://host:port`) directly as the HMC value.
- `vio_test.go` captures stdout via `os.Pipe()` (not `cmd.SetOut`) because `tabwriter` writes to `os.Stdout` directly — be aware of this inconsistency when adding new commands.
- Commands that share `rootCmd` in tests may have flag state pollution between subtests; "missing params" tests use `rootCmd.SetArgs` while success tests create a fresh `cobra.Command` that copies `RunE`.

### Code Style
- Imports: stdlib → blank line → external (`github.com/spf13/cobra`) → blank line → internal (`github.com/ALutz273/hmc-cli/client`). `vio.go` deviates (mixed order) — follow the canonical stdlib/external/internal grouping.
- All `RunE` functions return `fmt.Errorf("context: %w", err)` for wrapped errors.
- Tabular output always uses `text/tabwriter` with `(os.Stdout, 0, 0, 2, ' ', 0)` padding, then `w.Flush()`.
- Optional JSON fields use pointer types (`*string`) to distinguish absent vs empty.

## Environment Variables
`HMC`, `TOKEN`, `HMC_USER`, `PASS`, `HMC_FILE`, `LPARUUID`, `LPARPROFILE`

## Out of Scope
- Creating or modifying LPARs is not implemented; the tool is read-only.
- `old-api-examples/` and `ansible-power-hmc/` are reference/legacy — do not modify.
