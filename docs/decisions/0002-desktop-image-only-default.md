# Default to Desktop Image-Only Variants

For each **Wallpaper**, NASA publishes up to three desktop **Variants** (`Desktop – Image Only`, `Desktop – Month Only`, and `Desktop – Month + Calendar`) alongside mobile variants. The CLI syncs only `Desktop – Image Only` by default and exposes a `--variant` flag (`image-only`, `month-only`, `month-calendar`, or `all`) because clean photos remain usable year-round in rotating desktop slideshows without displaying outdated month or calendar overlays.

## Considered Options

- **Download all desktop variants by default**: Pulls three near-duplicate files per **Wallpaper**, cluttering slideshows with calendar overlays from past months.

## Consequences

- Users who want current or historical calendar overlays can opt in via `--variant`; because each **Variant** has its own URL and normalized filename suffix, switching `--variant` later will fetch newly selected variants without colliding with existing files.
