# NASA ISS Wallpapers Sync

Downloads NASA International Space Station desktop wallpapers to a local collection without duplicating previously fetched items.

## Language

**Month Drop**:
A monthly collection published on the NASA wallpapers page, grouping one or more **Wallpapers** under a month heading.
_Avoid_: Release, issue, batch

**Wallpaper**:
A named visual artwork featured in a **Month Drop** (such as *A Glowing Launch*), offered in one or more **Variants**.
_Avoid_: Photo, design, image, file

**Variant**:
A specific downloadable rendition of a **Wallpaper** for a target form factor and overlay style (such as `Desktop – Image Only` or `Desktop – Month + Calendar`).
_Avoid_: Format, resolution, size, asset

**Sync**:
An additive run that inspects published **Month Drops** and downloads eligible **Variants** not yet recorded in the **Sync Ledger**, preserving previously synced files even if NASA later removes them from the page.
_Avoid_: Mirror, backup, scrape

**Sync Ledger**:
The persistent, global record of which **Variants** have already been fetched, used as the single source of truth to skip previously synced items even if a local file was deleted.
_Avoid_: Cache, manifest, database, index
