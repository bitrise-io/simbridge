# simctl as the preferred backend for everything outside UI interaction

**Date:** 2026-04-28

`idb_companion` has no equivalent for simulator lifecycle and status operations, so `xcrun simctl` is the natural fit there. Both tools have reliability quirks; simctl changes with every Xcode version while idb_companion can be pinned, but idb_companion has no coverage for lifecycle operations anyway.

The split is driven by capability, not stability: use simctl for what it owns (lifecycle, status, recording), idb_companion for what only it can do (UI inspection, element-based interaction).
