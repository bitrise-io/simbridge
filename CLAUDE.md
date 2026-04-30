# simbridge

A CLI tool for iOS simulator interactions, exposing UI automation, screen recording, and status queries. Backed by Meta's `idb_companion` (gRPC) and Apple's `xcrun simctl`.

## Development setup

Toolchain managed by mise (`mise.toml`).

Key tasks:
- `go test ./...` — run all tests
- `mise run lint` — run golangci-lint
- `mise run proto` — regenerate gRPC stubs from `proto/idb.proto` into `internal/idb/idbpb/`

`idb_companion` must be in PATH (available as a standalone Homebrew formula, no Python dependency). The Python `idb` CLI is not used.

## CLI command surface

```
simbridge status [--all]
simbridge screenshot <output.png>
simbridge record [output.mp4]
simbridge ui describe-screen [--json] [--unfiltered]
simbridge ui tap <index-or-label>
simbridge ui tap-at <x> <y>
simbridge ui type --target <index-or-label> --text <text>
simbridge ui home
```

All commands accept `--udid <UDID>` to target a specific simulator.

## Backends

**`idb_companion` (gRPC)** handles all UI operations: `describe-screen`, `tap`, `tap-at`, `type`, `home`. simbridge talks to it directly as a gRPC client — the Python `idb` CLI adds no value since we manage companion lifecycle ourselves.

**`xcrun simctl`** handles everything else: listing simulators, screen recording (`simctl io recordVideo`), screenshots (`simctl io screenshot`).

The split is capability-driven: simctl owns lifecycle; idb_companion is the only tool that can extract the accessibility tree.


## Architecture decisions

Read [docs/decisions](docs/decisions) for detailed design decisions.

## Future plans

See [PLAN.md](PLAN.md) for detailed roadmap and next steps.
