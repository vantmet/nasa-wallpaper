package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadLedger_MissingFileInitializesEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "ledger.json")

	ledger, err := loadLedger(path)
	if err != nil {
		t.Fatalf("load missing ledger: %v", err)
	}
	if ledger.Entries == nil {
		t.Fatal("missing ledger should initialize its entries map")
	}
	if len(ledger.Entries) != 0 {
		t.Fatalf("missing ledger contains %d entries, want 0", len(ledger.Entries))
	}
}

func TestLoadLedger_NilEntriesInitializesMap(t *testing.T) {
	for _, contents := range []string{`{}`, `{"entries":null}`} {
		t.Run(contents, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ledger.json")
			if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
				t.Fatalf("write fixture ledger: %v", err)
			}

			ledger, err := loadLedger(path)
			if err != nil {
				t.Fatalf("load ledger: %v", err)
			}
			if ledger.Entries == nil {
				t.Fatal("ledger should initialize its entries map")
			}
		})
	}
}

func TestSyncLedger_SaveAndLoadRoundTrip(t *testing.T) {
	variant := ScrapedVariant{
		MonthDrop:   "January",
		Wallpaper:   "A New Horizon",
		Variant:     "Desktop – Image Only",
		PublishDate: "Dec 4, 2026",
		SizeLabel:   "PNG (2.12 MB)",
		AltText:     "A capsule under a parachute.",
		URL:         "https://example.test/a-new-horizon-–-desktop-–-image-only.png",
	}
	syncedAt := time.Date(2026, time.December, 29, 14, 30, 0, 0, time.FixedZone("test", -7*60*60))
	ledger := SyncLedger{Entries: make(map[string]LedgerEntry)}

	if ledger.Has(variant.URL) {
		t.Fatal("new Variant URL should not be in the Sync Ledger")
	}
	ledger.Record(variant, "2027-01-a-new-horizon-desktop-image-only.png", syncedAt)
	if !ledger.Has(variant.URL) {
		t.Fatal("recorded Variant URL should be in the Sync Ledger")
	}
	if len(ledger.Entries) != 1 {
		t.Fatalf("Sync Ledger contains %d entries, want 1", len(ledger.Entries))
	}

	path := filepath.Join(t.TempDir(), "nested", "ledger.json")
	if err := saveLedger(path, ledger); err != nil {
		t.Fatalf("save Sync Ledger: %v", err)
	}
	loaded, err := loadLedger(path)
	if err != nil {
		t.Fatalf("reload Sync Ledger: %v", err)
	}

	want := LedgerEntry{
		MonthDrop:   variant.MonthDrop,
		Wallpaper:   variant.Wallpaper,
		Variant:     variant.Variant,
		PublishDate: variant.PublishDate,
		SizeLabel:   variant.SizeLabel,
		AltText:     variant.AltText,
		URL:         variant.URL,
		LocalFile:   "2027-01-a-new-horizon-desktop-image-only.png",
		SyncedAt:    syncedAt.UTC().Format(time.RFC3339),
	}
	if got := loaded.Entries[variant.URL]; got != want {
		t.Fatalf("unexpected reloaded entry:\ngot  %+v\nwant %+v", got, want)
	}
	if !loaded.Has(variant.URL) {
		t.Fatal("reloaded Sync Ledger should report the recorded URL")
	}
}
