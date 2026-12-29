# TODO

Implementation plan derived from [GLOSSARY.md](./GLOSSARY.md) and the decisions in [docs/decisions/](./docs/decisions/).

## Phase 1: v1 Sync CLI

- [x] **Initialize Go module & project layout**
  - Set up the `nasa-wallpapers` Go module with `golang.org/x/net/html`.
  - Place the CLI in `cmd/nasa-wallpapers` and Sync implementation in `internal/app`.

- [x] **Implement NASA HTML parser (`internal/app`)**
  - Parse `https://www.nasa.gov/international-space-station/desktop-and-mobile-wallpapers/` using `golang.org/x/net/html`.
  - Extract **Month Drops**, **Wallpapers**, and desktop **Variants** (`Desktop – Image Only`, `Desktop – Month Only`, `Desktop – Month + Calendar`) across both `Mar–Dec` (separate wallpaper heading + variant rows) and `Jan–Feb` (combined `Title – Desktop – Variant` row headings) HTML layouts.
  - Capture full metadata per **Variant**: `month_drop`, `wallpaper`, `variant`, `publish_date`, `size_label`, `alt_text`, and download `url`.
- [ ] Add an offline HTML fixture regression test covering all 12 months, variant filtering, en-dash URLs, and layout differences.

- [x] **Implement filename normalization & year inference**
  - Normalize filenames to ASCII `YYYY-MM-<wallpaper>-<variant>.png`.
  - Infer `YYYY` from `publish_date` (with Dec→Jan `+1` rollover and current-year fallback) and `MM` from **Month Drop**.
  - Handle duplicate normalized names within the same run/folder via `-2`, `-3`, … suffixes.
  - Add unit tests for en-dashes, punctuation, Jan/Feb vs Dec layouts, Dec→Jan rollover, and collision suffixes.

- [x] **Implement external global Sync Ledger (`internal/app`)**
  - Resolve default path `$XDG_STATE_HOME/nasa-wallpapers/ledger.json` (fallback `~/.local/state/nasa-wallpapers/ledger.json`), overridable via `--state-file`.
  - Load/save JSON atomically (temp file + rename), creating parent directories as needed.
  - Deduplicate by `url` in v1 while persisting full metadata (`month_drop`, `wallpaper`, `variant`, `publish_date`, `size_label`, `alt_text`, `url`, `local_file`, `synced_at`).
- [ ] Add focused Sync Ledger unit tests for URL deduplication and empty/missing ledger initialization.

- [x] **Implement concurrent downloader & sync engine (`internal/app`)**
  - Filter eligible **Variants** via `--variant` (`image-only`, `month-only`, `month-calendar`, `all`) and skip any **Variant** already in the **Sync Ledger**.
  - Support `--dry-run` (plan and report without writing files or modifying the **Sync Ledger**).
  - Download pending **Variants** with 4 concurrent workers using atomic temp-file writes into the target directory.
  - Record each **Variant** in the **Sync Ledger** only after its file is safely written; persist ledger progress even if some downloads fail.
  - Continue on per-image errors and return a non-zero exit status if any download failed.
  - Add tests using `httptest.Server` covering dry-run, partial failure + retry, non-redownload on second run, and deleted-file skipping.

- [x] **Implement CLI entrypoint & output**
  - Support `nasa-wallpapers [flags] [target-dir]` with `<target-dir>` defaulting to `~/.config/nasa-wallpapers`.
  - Wire flags: `--variant`, `--state-file`, `--dry-run`, `--verbose`, `--quiet`.
  - Print a clear summary (found, skipped, downloaded, failed) and appropriate exit codes.

- [x] Run automated checks: `go test ./...` and `go vet ./...`.
- [ ] Run a `--dry-run` and a live verification against NASA's page (with user approval for network access if needed).

## Phase 2: Future Enhancements (Deferred)

- [ ] **Metadata-hash deduplication**: Switch **Sync Ledger** matching from `url` to a deterministic hash of **Wallpaper**/**Variant** metadata so URL changes don't trigger re-downloads.
- [ ] **Reconcile tool**: Separate command/mode to compare the **Sync Ledger** against files on disk and optionally restore missing files or prune stale ledger entries.
