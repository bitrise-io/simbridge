# Use `idb_companion` directly over gRPC, not the Python CLI

**Date:** 2026-04-28

The `idb` Python CLI is a thin gRPC wrapper around `idb_companion`. Since simbridge's daemon manages companion lifecycle itself, the CLI adds no value — it's just a subprocess with output to parse. Instead:

- Require `idb-companion` (available as a standalone Homebrew formula, no Python dependency)
- Vendor idb's proto definitions and generate Go gRPC stubs
- simbridge daemon acts as the gRPC client, replacing the Python CLI

**Trade-off:** idb's gRPC interface has no stability guarantees. Given the frozen release cadence (last release: August 2022), the proto interface is unlikely to change, but breakage is possible on idb updates.
