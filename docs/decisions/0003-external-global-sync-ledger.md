# External Global Sync Ledger Over Disk Presence

To avoid redownloading images while keeping the wallpaper folder purely `.png` files, we store a single global **Sync Ledger** outside the target folder at `$XDG_STATE_HOME/nasa-wallpapers/ledger.json` (defaulting to `~/.local/state/nasa-wallpapers/ledger.json`, overridable with `--state-file`) and treat it as the authoritative source of truth—skipping any recorded **Variant** even if its local file was deleted. In v1, entries are keyed by download URL while storing full scraped metadata (`month_drop`, `wallpaper`, `variant`, `publish_date`, `size_label`, `alt_text`, `url`, `local_file`, `synced_at`) so a future release can switch to metadata-hash matching without losing history for existing wallpapers.

## Considered Options

- **Disk file-existence check only**: Requires no state file, but silently re-downloads any **Wallpaper** the user manually deleted from their folder.
- **Hidden manifest inside `<target-dir>`**: Travels with the folder, but mixes state metadata into a directory consumed by OS slideshow pickers.
- **Per-target-dir ledger partitioning**: Prevents cross-folder interference, rejected in favor of a single global source of truth to keep state management simple.

## Consequences

- Running against a test directory without passing `--state-file` records those **Variants** in the global **Sync Ledger** and skips them on later runs to `~/.config/nasa-wallpapers`.
- Restoring manually deleted files requires a separate future reconcile tool or clearing entries from the **Sync Ledger**.
