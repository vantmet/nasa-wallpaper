# Additive Flat-Directory Sync and Normalized Filenames

NASA publishes 12 **Month Drops** on a single page and may overwrite older months in-place when a new year begins, while OS wallpaper slideshow pickers typically expect a single folder of images without recursion. Each **Sync** therefore runs additively—never deleting local files—and writes into a single flat directory (defaulting to `~/.config/nasa-wallpapers`) using normalized ASCII `YYYY-MM-<wallpaper>-<variant>.png` filenames, with `YYYY` derived from the publish date (rolling over `+1` when a December publish date drops a January collection) and `MM` from the **Month Drop**.

## Considered Options

- **Nested `YYYY/MM/` subdirectories**: Tidier for manual browsing, but breaks flat-folder desktop slideshow pickers.
- **Mirror sync (prune removed items)**: Keeps only what is currently on NASA's page, but loses previous years' collections when NASA rotates the page.
- **Exact remote URL filenames**: Avoids name normalization, but 63 of 94 current desktop URLs contain Unicode en-dashes (`–`), all upload paths say `2026/03/`, and future years could collide on generic slugs.

## Consequences

- If two **Wallpapers** in the same **Month Drop** and year ever normalize to the same slug, a `-2`, `-3`, … suffix is appended to prevent overwrites.
- Because `Sync` is additive, retiring unwanted images is left to manual deletion or a future reconcile workflow.
