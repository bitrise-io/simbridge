# Android emulators removed from hard "out of scope"

**Date:** 2026-04-28

Android support is not in scope for v0, but the architecture should not preclude it. ADB is also a daemon, and simbridge's own daemon layer is the natural abstraction point for a future multi-platform "emulator bridge."

Keeping this door open costs nothing now.
