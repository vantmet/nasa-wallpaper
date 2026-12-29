package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// SyncLedger records every Variant already downloaded across runs.
type SyncLedger struct {
	Entries map[string]LedgerEntry `json:"entries"`
}

// Has reports whether a Variant URL is already recorded in the Sync Ledger.
func (l SyncLedger) Has(url string) bool {
	_, ok := l.Entries[url]
	return ok
}

// Record stores a downloaded Variant and its scraped metadata in the Sync Ledger.
func (l *SyncLedger) Record(v ScrapedVariant, localFile string, syncedAt time.Time) {
	l.Entries[v.URL] = LedgerEntry{
		MonthDrop:   v.MonthDrop,
		Wallpaper:   v.Wallpaper,
		Variant:     v.Variant,
		PublishDate: v.PublishDate,
		SizeLabel:   v.SizeLabel,
		AltText:     v.AltText,
		URL:         v.URL,
		LocalFile:   localFile,
		SyncedAt:    syncedAt.UTC().Format(time.RFC3339),
	}
}

// LedgerEntry stores a synced Variant's URL key and scraped metadata.
type LedgerEntry struct {
	MonthDrop   string `json:"month_drop"`
	Wallpaper   string `json:"wallpaper"`
	Variant     string `json:"variant"`
	PublishDate string `json:"publish_date"`
	SizeLabel   string `json:"size_label"`
	AltText     string `json:"alt_text"`
	URL         string `json:"url"`
	LocalFile   string `json:"local_file"`
	SyncedAt    string `json:"synced_at"`
}

func loadLedger(path string) (SyncLedger, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return SyncLedger{Entries: make(map[string]LedgerEntry)}, nil
		}
		return SyncLedger{}, fmt.Errorf("read ledger: %w", err)
	}
	var ledger SyncLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return SyncLedger{}, fmt.Errorf("parse ledger: %w", err)
	}
	if ledger.Entries == nil {
		ledger.Entries = make(map[string]LedgerEntry)
	}
	return ledger, nil
}

func saveLedger(path string, ledger SyncLedger) error {
	data, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal ledger: %w", err)
	}
	data = append(data, '\n')

	if err := writeAtomic(path, ".ledger-*.tmp", bytes.NewReader(data)); err != nil {
		return fmt.Errorf("save ledger: %w", err)
	}
	return nil
}
