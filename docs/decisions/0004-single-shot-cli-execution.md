# Single-Shot Go CLI With Bounded Concurrent Downloads

The application is built as a single-shot Go CLI binary (`nasa-wallpapers [flags] [target-dir]`) using the Go standard library plus `golang.org/x/net/html`, rather than an embedded background daemon. Each **Sync** fetches the NASA page, downloads missing **Variants** using 4 concurrent workers with atomic temp-file writes, updates the **Sync Ledger** only after a file is safely written, and continues on per-image failures—exiting non-zero at the end so subsequent scheduled or manual runs retry failed items.

## Considered Options

- **Built-in daemon / scheduler**: Adds lifecycle and platform-service complexity when OS cron or systemd timers handle scheduling cleanly.
- **Fail-fast sequential downloads**: Slower on initial 34+ image backfills and aborts remaining valid downloads on a single transient error.

## Consequences

- Page parsing is verified offline against a saved NASA HTML fixture so `go test` runs deterministically without network access.
