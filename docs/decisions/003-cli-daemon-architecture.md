# CLI + daemon from day one (architecture), stateless CLI first (implementation)

**Date:** 2026-04-28

The three target use-cases (event timeline, remote control, screen streaming) all require a persistent process. Designing the CLI as stateless now would force a breaking redesign later.

Instead: define the daemon's responsibilities upfront, structure CLI commands as thin daemon RPCs, but ship v0 as a stateless CLI that shells out directly. Add the real daemon when a concrete use-case requires it.

**Nuance:** "stateless CLI" doesn't mean every invocation is fully self-contained. `idb_companion` is a server process that takes ~1s to start; killing and restarting it on every command would be too slow. So the companion is started lazily on first use and left running — subsequent CLI calls connect to the already-running process. The CLI itself has no state, but it intentionally inherits a warm companion. The future simbridge daemon will take over companion lifecycle management explicitly; this lazy-reuse behaviour is the stepping stone between the two.
