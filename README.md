# nasa-wallpapers

A single-shot Go CLI tool that syncs desktop wallpapers published on [NASA's ISS Desktop and Mobile Wallpapers page](https://www.nasa.gov/international-space-station/desktop-and-mobile-wallpapers/) into a local folder without redownloading previously fetched images.

> **Status:** Architecture, domain glossary, and ADRs are complete. Implementation is tracked in [TODO.md](./TODO.md) (Phase 1).

## Features

- **Additive flat-directory sync**: Downloads all **Month Drops** currently on NASA's page into a single flat folder (ideal for OS wallpaper slideshow pickers) and never deletes older local files when NASA rotates the page.
- **Desktop Image-Only by default**: Syncs `Desktop – Image Only` **Variants** by default so images stay usable year-round without outdated calendar overlays, with an option to include `Month Only`, `Month + Calendar`, or all desktop variants.
- **Normalized filenames**: Saves files as `YYYY-MM-<wallpaper>-<variant>.png` (ASCII-normalized, chronologically sortable, collision-safe).
- **Authoritative external Sync Ledger**: Tracks synced **Variants** in `$XDG_STATE_HOME/nasa-wallpapers/ledger.json` (defaulting to `~/.local/state/nasa-wallpapers/ledger.json`), keeping the wallpaper folder free of non-image files and respecting manually deleted wallpapers.
- **Resilient concurrent downloads**: Uses 4 concurrent workers, atomic temp-file writes, and continue-on-error semantics so transient failures are retried on the next run.

## Usage (Planned CLI)

```sh
nasa-wallpapers [flags] [target-dir]
```

If `target-dir` is omitted, wallpapers are saved to `~/.config/nasa-wallpapers`.

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--variant` | `image-only` | Desktop variant to sync: `image-only`, `month-only`, `month-calendar`, or `all` |
| `--state-file` | `$XDG_STATE_HOME/nasa-wallpapers/ledger.json` | Path to the global **Sync Ledger** JSON file (falls back to `~/.local/state/nasa-wallpapers/ledger.json`) |
| `--dry-run` | `false` | Show what would be downloaded without writing files or updating the **Sync Ledger** |
| `--verbose` | `false` | Print per-file progress and skip details |
| `--quiet` | `false` | Suppress non-error output |

### Examples

```sh
# Sync Desktop Image-Only wallpapers into ~/.config/nasa-wallpapers
nasa-wallpapers

# Preview what would be downloaded into a custom folder
nasa-wallpapers --dry-run ~/Pictures/NASA

# Sync all desktop variants (Image Only, Month Only, Month + Calendar)
nasa-wallpapers --variant all
```

## Documentation

- [GLOSSARY.md](./GLOSSARY.md) — Canonical domain vocabulary (**Month Drop**, **Wallpaper**, **Variant**, **Sync**, **Sync Ledger**)
- [docs/decisions/](./docs/decisions/) — Architecture Decision Records (ADRs)
- [TODO.md](./TODO.md) — Implementation checklist and roadmap
- [CONTRIBUTORS.md](./CONTRIBUTORS.md) — Project contributors and tooling credits
- [LICENSE](./LICENSE) — MIT License
