package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nasa-wallpapers/internal/app"
)

func TestSync_DownloadsDesktopImageOnlyAndRecordsLedger(t *testing.T) {
	pngPayload := []byte("\x89PNG\r\n\x1a\nfake-image-only-payload")

	var mux http.ServeMux
	var srv *httptest.Server
	srv = httptest.NewServer(&mux)
	defer srv.Close()

	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html>
<html><body>
  <h2 class="wp-block-heading">December Wallpapers</h2>
  <div class="hds-file-list">
    <div class="grid-row">
      <div class="grid-col-12">
        <h2 class="heading-22"><strong>&#160;A Glowing Launch</strong>: Desktop and Mobile Wallpapers<br><em>Click the links below to download</em></h2>
      </div>
    </div>
    <div class="hds-list-row hds-file-list-row">
      <div class="hds-list-thumbnail hds-file-list-thumbnail">
        <img src="%[1]s/thumb.png" alt="Glowing plasma trail over the Southern Pacific." />
      </div>
      <div class="hds-list-details">
        <div class="hds-list-name hds-file-list-name"><h2 class="heading-22">Desktop &#8211; Month + Calendar</h2></div>
        <div class="hds-list-meta">
          <div class="hds-list-meta-item hds-list-date hds-file-list-date"><p class="p-sm">Dec 4, 2026</p></div>
          <div class="hds-list-meta-item hds-file-list-filetype"><p class="p-sm">PNG (2.22 MB)</p></div>
        </div>
      </div>
      <div class="hds-list-cta hds-file-list-download">
        <a href="%[1]s/wp-content/uploads/2026/03/a-glowing-launch-desktop-month-calendar.png" download>Download</a>
      </div>
    </div>
    <div class="hds-list-row hds-file-list-row">
      <div class="hds-list-thumbnail hds-file-list-thumbnail">
        <img src="%[1]s/thumb.png" alt="Glowing plasma trail over the Southern Pacific." />
      </div>
      <div class="hds-list-details">
        <div class="hds-list-name hds-file-list-name"><h2 class="heading-22">Desktop &#8211; Month Only</h2></div>
        <div class="hds-list-meta">
          <div class="hds-list-meta-item hds-list-date hds-file-list-date"><p class="p-sm">Dec 4, 2026</p></div>
          <div class="hds-list-meta-item hds-file-list-filetype"><p class="p-sm">PNG (2.19 MB)</p></div>
        </div>
      </div>
      <div class="hds-list-cta hds-file-list-download">
        <a href="%[1]s/wp-content/uploads/2026/03/a-glowing-launch-desktop-month-only.png" download>Download</a>
      </div>
    </div>
    <div class="hds-list-row hds-file-list-row">
      <div class="hds-list-thumbnail hds-file-list-thumbnail">
        <img src="%[1]s/thumb.png" alt="Glowing plasma trail over the Southern Pacific." />
      </div>
      <div class="hds-list-details">
        <div class="hds-list-name hds-file-list-name"><h2 class="heading-22">Desktop &#8211; Image Only</h2></div>
        <div class="hds-list-meta">
          <div class="hds-list-meta-item hds-list-date hds-file-list-date"><p class="p-sm">Dec 4, 2026</p></div>
          <div class="hds-list-meta-item hds-file-list-filetype"><p class="p-sm">PNG (2.15 MB)</p></div>
        </div>
      </div>
      <div class="hds-list-cta hds-file-list-download">
        <a href="%[1]s/wp-content/uploads/2026/03/a-glowing-launch-desktop-image-only.png" download>Download</a>
      </div>
    </div>
    <div class="hds-list-row hds-file-list-row">
      <div class="hds-list-thumbnail hds-file-list-thumbnail">
        <img src="%[1]s/thumb.png" alt="Glowing plasma trail over the Southern Pacific." />
      </div>
      <div class="hds-list-details">
        <div class="hds-list-name hds-file-list-name"><h2 class="heading-22">Mobile &#8211; Image Only</h2></div>
        <div class="hds-list-meta">
          <div class="hds-list-meta-item hds-list-date hds-file-list-date"><p class="p-sm">Dec 4, 2026</p></div>
          <div class="hds-list-meta-item hds-file-list-filetype"><p class="p-sm">PNG (1.10 MB)</p></div>
        </div>
      </div>
      <div class="hds-list-cta hds-file-list-download">
        <a href="%[1]s/wp-content/uploads/2026/03/a-glowing-launch-mobile-image-only.png">Download</a>
      </div>
    </div>
  </div>
  <h2 class="wp-block-heading">January Wallpapers</h2>
  <div class="hds-file-list">
    <h2 class="heading-22">January Desktop and Mobile Wallpapers</h2>
    <div class="hds-list-row hds-file-list-row">
      <div class="hds-list-thumbnail hds-file-list-thumbnail"><img alt="Capsule parachute." /></div>
      <div class="hds-list-details">
        <div class="hds-list-name hds-file-list-name"><h2 class="heading-22">A New Horizon &#8211; Desktop &#8211; Image Only</h2></div>
        <div class="hds-list-meta">
          <div class="hds-file-list-date"><p>Mar 3, 2026</p></div>
          <div class="hds-file-list-filetype"><p>PNG (2.12 MB)</p></div>
        </div>
      </div>
      <div class="hds-file-list-download">
        <a href="%[1]s/wp-content/uploads/2026/03/a-new-horizon-desktop-image-only.png">Download</a>
      </div>
    </div>
  </div>
</body></html>`, srv.URL)
	})

	mux.HandleFunc("/wp-content/uploads/2026/03/a-glowing-launch-desktop-image-only.png", func(w http.ResponseWriter, r *http.Request) {
		w.Write(pngPayload)
	})
	mux.HandleFunc("/wp-content/uploads/2026/03/a-new-horizon-desktop-image-only.png", func(w http.ResponseWriter, r *http.Request) {
		w.Write(pngPayload)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unexpected variant requested: "+r.URL.Path, http.StatusNotFound)
	})

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	stateFile := filepath.Join(t.TempDir(), "state", "ledger.json")
	var stdout, stderr bytes.Buffer

	err := app.Run(context.Background(), []string{"--state-file", stateFile, targetDir}, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("app.Run failed: %v\nstderr: %s", err, stderr.String())
	}

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatalf("ReadDir targetDir: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("unexpected files in targetDir: %v", entries)
	}
	gotBytes, err := os.ReadFile(filepath.Join(targetDir, "2026-12-a-glowing-launch-desktop-image-only.png"))
	if err != nil {
		t.Fatalf("ReadFile downloaded png: %v", err)
	}
	if !bytes.Equal(gotBytes, pngPayload) {
		t.Fatalf("downloaded bytes mismatch: got %q, want %q", gotBytes, pngPayload)
	}

	ledgerRaw, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatalf("ReadFile stateFile: %v", err)
	}
	var ledger struct {
		Entries map[string]struct {
			MonthDrop   string `json:"month_drop"`
			Wallpaper   string `json:"wallpaper"`
			Variant     string `json:"variant"`
			PublishDate string `json:"publish_date"`
			SizeLabel   string `json:"size_label"`
			AltText     string `json:"alt_text"`
			URL         string `json:"url"`
			LocalFile   string `json:"local_file"`
			SyncedAt    string `json:"synced_at"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(ledgerRaw, &ledger); err != nil {
		t.Fatalf("unmarshal ledger: %v\nraw: %s", err, ledgerRaw)
	}
	wantURL := srv.URL + "/wp-content/uploads/2026/03/a-glowing-launch-desktop-image-only.png"
	rec, ok := ledger.Entries[wantURL]
	if !ok {
		t.Fatalf("ledger missing key %q; keys=%v", wantURL, ledger.Entries)
	}
	if rec.MonthDrop != "December" || rec.Wallpaper != "A Glowing Launch" || rec.Variant != "Desktop – Image Only" ||
		rec.PublishDate != "Dec 4, 2026" || rec.SizeLabel != "PNG (2.15 MB)" ||
		rec.AltText != "Glowing plasma trail over the Southern Pacific." ||
		rec.URL != wantURL || rec.LocalFile != "2026-12-a-glowing-launch-desktop-image-only.png" || rec.SyncedAt == "" {
		t.Fatalf("unexpected ledger record: %+v", rec)
	}
}

func TestSync_DefaultsToConfigDirAndXDGStateLedger(t *testing.T) {
	pngPayload := []byte("\x89PNG\r\n\x1a\ndefault-paths-payload")
	srv := newTestWallpapersServer(t, pngPayload, nil)
	defer srv.Close()

	homeDir := t.TempDir()
	xdgState := filepath.Join(t.TempDir(), "xdg-state")
	t.Setenv("XDG_STATE_HOME", xdgState)

	var stdout, stderr bytes.Buffer
	err := app.Run(context.Background(), nil, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
		HomeDir:    homeDir,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("app.Run with XDG_STATE_HOME failed: %v", err)
	}

	wantTarget := filepath.Join(homeDir, ".config", "nasa-wallpapers", "2026-12-a-glowing-launch-desktop-image-only.png")
	if _, err := os.Stat(wantTarget); err != nil {
		t.Fatalf("expected downloaded file at default target %s: %v", wantTarget, err)
	}
	wantLedger := filepath.Join(xdgState, "nasa-wallpapers", "ledger.json")
	if _, err := os.Stat(wantLedger); err != nil {
		t.Fatalf("expected ledger at XDG_STATE_HOME %s: %v", wantLedger, err)
	}

	// Fallback when XDG_STATE_HOME is unset.
	homeDir2 := t.TempDir()
	t.Setenv("XDG_STATE_HOME", "")
	stdout.Reset()
	stderr.Reset()
	err = app.Run(context.Background(), nil, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
		HomeDir:    homeDir2,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("app.Run without XDG_STATE_HOME failed: %v", err)
	}

	wantFallbackLedger := filepath.Join(homeDir2, ".local", "state", "nasa-wallpapers", "ledger.json")
	if _, err := os.Stat(wantFallbackLedger); err != nil {
		t.Fatalf("expected fallback ledger at %s: %v", wantFallbackLedger, err)
	}
}

func TestSync_SkipsRecordedVariantsEvenWhenDeletedFromDisk(t *testing.T) {
	pngPayload := []byte("\x89PNG\r\n\x1a\nskip-deleted-payload")
	downloads := 0
	srv := newTestWallpapersServer(t, pngPayload, &downloads)
	defer srv.Close()

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	stateFile := filepath.Join(t.TempDir(), "state", "ledger.json")
	opts := app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
	}

	var stdout, stderr bytes.Buffer
	if err := app.Run(context.Background(), []string{"--state-file", stateFile, targetDir}, opts, &stdout, &stderr); err != nil {
		t.Fatalf("first sync failed: %v", err)
	}
	if downloads != 1 {
		t.Fatalf("expected 1 download on first sync, got %d", downloads)
	}

	// Simulate user deleting the downloaded PNG from the target folder.
	downloadedPath := filepath.Join(targetDir, "2026-12-a-glowing-launch-desktop-image-only.png")
	if err := os.Remove(downloadedPath); err != nil {
		t.Fatalf("remove local file: %v", err)
	}

	stdout.Reset()
	stderr.Reset()
	if err := app.Run(context.Background(), []string{"--state-file", stateFile, targetDir}, opts, &stdout, &stderr); err != nil {
		t.Fatalf("second sync failed: %v", err)
	}
	if downloads != 1 {
		t.Fatalf("expected no additional downloads on second sync, got %d", downloads)
	}
	if _, err := os.Stat(downloadedPath); !os.IsNotExist(err) {
		t.Fatalf("deleted file should stay deleted, stat err=%v", err)
	}
}

func TestSync_CombinedLayoutRolloverAndUnicodeURL(t *testing.T) {
	pngPayload := []byte("\x89PNG\r\n\x1a\ncombined-layout-payload")
	var srv *httptest.Server
	var mux http.ServeMux
	srv = httptest.NewServer(&mux)
	defer srv.Close()

	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><html><body>
<h2>January Wallpapers</h2>
<div class="hds-file-list">
  <div class="hds-list-row hds-file-list-row">
    <div class="hds-list-name hds-file-list-name"><h2>A New – Desktop – Image Only</h2></div>
    <div class="hds-file-list-date"><p>Dec 4, 2026</p></div>
    <div class="hds-file-list-download"><a href="%[1]s/wp-content/uploads/2026/03/a-new-–-desktop-–-image-only.png">Download</a></div>
  </div>
</div>
</body></html>`, srv.URL)
	})
	mux.HandleFunc("/wp-content/uploads/2026/03/", func(w http.ResponseWriter, r *http.Request) {
		w.Write(pngPayload)
	})

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	stateFile := filepath.Join(t.TempDir(), "ledger.json")
	var stdout, stderr bytes.Buffer
	err := app.Run(context.Background(), []string{"--state-file", stateFile, targetDir}, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
		Now:        func() time.Time { return time.Date(2035, time.June, 1, 0, 0, 0, 0, time.UTC) },
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("app.Run failed: %v\nstderr: %s", err, stderr.String())
	}

	want := filepath.Join(targetDir, "2027-01-a-new-desktop-image-only.png")
	if got, err := os.ReadFile(want); err != nil || !bytes.Equal(got, pngPayload) {
		t.Fatalf("expected rollover filename %s with payload, got err=%v bytes=%q", want, err, got)
	}
}

func TestSync_FullYearFixtureThroughHTTPAndTargetDirectory(t *testing.T) {
	fixture, err := os.ReadFile("testdata/wallpapers_12_months.html")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	var mux http.ServeMux
	var srv *httptest.Server
	srv = httptest.NewServer(&mux)
	defer srv.Close()

	var downloads atomic.Int64
	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(strings.ReplaceAll(string(fixture), "{{BASE_URL}}", srv.URL)))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("\x89PNG\r\n\x1a\nfull-year-fixture-payload"))
	})

	tempDir := t.TempDir()
	targetDir := filepath.Join(tempDir, "wallpapers")
	stateFile := filepath.Join(tempDir, "state", "ledger.json")
	var stdout, stderr bytes.Buffer
	err = app.Run(context.Background(), []string{"--state-file", stateFile, targetDir}, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("app.Run failed: %v\nstderr: %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "found=14 skipped=0 downloaded=14 failed=0") {
		t.Fatalf("unexpected full-year summary: %s", stdout.String())
	}
	if got := downloads.Load(); got != 14 {
		t.Fatalf("downloaded %d files, want 14 desktop Image-Only Variants", got)
	}

	files, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatalf("read target directory: %v", err)
	}
	if len(files) != 14 {
		t.Fatalf("target directory contains %d files, want 14", len(files))
	}

	ledgerRaw, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatalf("read Sync Ledger: %v", err)
	}
	var ledger struct {
		Entries map[string]struct {
			MonthDrop string `json:"month_drop"`
			URL       string `json:"url"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(ledgerRaw, &ledger); err != nil {
		t.Fatalf("unmarshal Sync Ledger: %v", err)
	}
	months := make(map[string]bool)
	foundRawEndash := false
	for key, entry := range ledger.Entries {
		if key != entry.URL {
			t.Errorf("Sync Ledger key %q does not match stored URL %q", key, entry.URL)
		}
		months[entry.MonthDrop] = true
		foundRawEndash = foundRawEndash || strings.Contains(key, "–")
	}
	if len(ledger.Entries) != 14 {
		t.Errorf("Sync Ledger contains %d entries, want 14", len(ledger.Entries))
	}
	if len(months) != 12 {
		t.Errorf("Sync Ledger contains entries for %d Month Drops, want 12: %v", len(months), months)
	}
	if !foundRawEndash {
		t.Error("Sync Ledger did not preserve a raw en-dash URL from the fixture")
	}
}

func TestSync_CollisionSuffixesAndMissingPublishDate(t *testing.T) {
	pngPayload := []byte("\x89PNG\r\n\x1a\ncollision-payload")
	var srv *httptest.Server
	var mux http.ServeMux
	srv = httptest.NewServer(&mux)
	defer srv.Close()

	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<h2>February Wallpapers</h2>
<div class="hds-file-list">
  <div class="hds-list-row hds-file-list-row">
    <div class="hds-list-name hds-file-list-name"><h2>A/B &#8211; Desktop &#8211; Image Only</h2></div>
    <div class="hds-file-list-download"><a href="`+srv.URL+`/first.png">Download</a></div>
  </div>
  <div class="hds-list-row hds-file-list-row">
    <div class="hds-list-name hds-file-list-name"><h2>A B &#8211; Desktop &#8211; Image Only</h2></div>
    <div class="hds-file-list-download"><a href="`+srv.URL+`/second.png">Download</a></div>
  </div>
</div>
</body></html>`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write(pngPayload)
	})

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	baseName := "2032-02-a-b-desktop-image-only.png"
	if err := os.WriteFile(filepath.Join(targetDir, baseName), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	err := app.Run(context.Background(), []string{"--state-file", filepath.Join(t.TempDir(), "ledger.json"), targetDir}, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
		Now:        func() time.Time { return time.Date(2032, time.March, 1, 0, 0, 0, 0, time.UTC) },
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("app.Run failed: %v\nstderr: %s", err, stderr.String())
	}

	if _, err := os.Stat(filepath.Join(targetDir, "2032-02-a-b-desktop-image-only-2.png")); err != nil {
		t.Fatalf("expected first available collision suffix: %v", err)
	}
	if _, err := os.Stat(filepath.Join(targetDir, "2032-02-a-b-desktop-image-only-3.png")); err != nil {
		t.Fatalf("expected second collision suffix: %v", err)
	}
}

func TestSync_VariantFilterAndSwitchToAll(t *testing.T) {
	requests := make(map[string]int)
	srv := newVariantSelectionServer(t, requests, nil)
	defer srv.Close()

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	stateFile := filepath.Join(t.TempDir(), "ledger.json")
	opts := app.Options{PageURL: srv.URL + "/wallpapers/", HTTPClient: srv.Client()}
	var stdout, stderr bytes.Buffer

	if err := app.Run(context.Background(), []string{"--state-file", stateFile, targetDir}, opts, &stdout, &stderr); err != nil {
		t.Fatalf("image-only Sync failed: %v", err)
	}
	if requests["/image.png"] != 1 || requests["/month.png"] != 0 || requests["/calendar.png"] != 0 || requests["/mobile.png"] != 0 {
		t.Fatalf("default filter requested unexpected Variants: %v", requests)
	}
	if !strings.Contains(stdout.String(), "found=1 skipped=0 downloaded=1 failed=0") {
		t.Fatalf("unexpected default summary: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if err := app.Run(context.Background(), []string{"--variant=all", "--state-file", stateFile, targetDir}, opts, &stdout, &stderr); err != nil {
		t.Fatalf("all-variants Sync failed: %v", err)
	}
	if requests["/image.png"] != 1 || requests["/month.png"] != 1 || requests["/calendar.png"] != 1 || requests["/mobile.png"] != 0 {
		t.Fatalf("all filter did not download only new desktop Variants: %v", requests)
	}
	if !strings.Contains(stdout.String(), "found=3 skipped=1 downloaded=2 failed=0") {
		t.Fatalf("unexpected all-variants summary: %s", stdout.String())
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatalf("ReadDir targetDir: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 desktop files, got %v", entries)
	}
}

func TestSync_DryRunShowsPlanWithoutMutatingTargetOrLedger(t *testing.T) {
	requests := make(map[string]int)
	srv := newVariantSelectionServer(t, requests, nil)
	defer srv.Close()

	tempDir := t.TempDir()
	targetDir := filepath.Join(tempDir, "wallpapers")
	stateFile := filepath.Join(tempDir, "state", "ledger.json")
	var stdout, stderr bytes.Buffer
	err := app.Run(context.Background(), []string{"--variant=all", "--dry-run", "--state-file", stateFile, targetDir}, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("dry-run failed: %v\nstderr: %s", err, stderr.String())
	}

	for _, path := range []string{targetDir, stateFile} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("dry-run should leave %s absent, stat error=%v", path, err)
		}
	}
	if requests["/image.png"] != 0 || requests["/month.png"] != 0 || requests["/calendar.png"] != 0 || requests["/mobile.png"] != 0 {
		t.Fatalf("dry-run made download requests: %v", requests)
	}
	for _, filename := range []string{
		"2026-12-one-artwork-desktop-image-only.png",
		"2026-12-one-artwork-desktop-month-only.png",
		"2026-12-one-artwork-desktop-month-calendar.png",
	} {
		if !strings.Contains(stdout.String(), "would_download="+filename) {
			t.Errorf("dry-run output missing planned filename %s: %s", filename, stdout.String())
		}
	}
	if !strings.Contains(stdout.String(), "found=3 skipped=0 downloaded=0 failed=0 would_download=3") {
		t.Fatalf("unexpected dry-run summary: %s", stdout.String())
	}
}

func TestSync_VerboseQuietAndInvalidVariant(t *testing.T) {
	t.Run("verbose", func(t *testing.T) {
		requests := make(map[string]int)
		srv := newVariantSelectionServer(t, requests, nil)
		defer srv.Close()

		var stdout, stderr bytes.Buffer
		err := app.Run(context.Background(), []string{"--verbose", "--state-file", filepath.Join(t.TempDir(), "ledger.json"), filepath.Join(t.TempDir(), "wallpapers")}, app.Options{
			PageURL:    srv.URL + "/wallpapers/",
			HTTPClient: srv.Client(),
		}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("verbose Sync failed: %v", err)
		}
		if !strings.Contains(stdout.String(), "downloaded=2026-12-one-artwork-desktop-image-only.png") ||
			!strings.Contains(stdout.String(), "found=1 skipped=0 downloaded=1 failed=0") {
			t.Fatalf("verbose output missing detail or summary: %s", stdout.String())
		}
	})

	t.Run("quiet", func(t *testing.T) {
		requests := make(map[string]int)
		srv := newVariantSelectionServer(t, requests, nil)
		defer srv.Close()

		var stdout, stderr bytes.Buffer
		err := app.Run(context.Background(), []string{"--quiet", "--state-file", filepath.Join(t.TempDir(), "ledger.json"), filepath.Join(t.TempDir(), "wallpapers")}, app.Options{
			PageURL:    srv.URL + "/wallpapers/",
			HTTPClient: srv.Client(),
		}, &stdout, &stderr)
		if err != nil {
			t.Fatalf("quiet Sync failed: %v", err)
		}
		if stdout.Len() != 0 {
			t.Fatalf("quiet Sync wrote to stdout: %s", stdout.String())
		}
		if requests["/image.png"] != 1 {
			t.Fatalf("quiet Sync should still download: %v", requests)
		}
	})

	t.Run("invalid variant", func(t *testing.T) {
		requests := make(map[string]int)
		srv := newVariantSelectionServer(t, requests, nil)
		defer srv.Close()

		var stdout, stderr bytes.Buffer
		err := app.Run(context.Background(), []string{"--variant=bad-value"}, app.Options{
			PageURL:    srv.URL + "/wallpapers/",
			HTTPClient: srv.Client(),
		}, &stdout, &stderr)
		if err == nil || !strings.Contains(err.Error(), "invalid --variant") {
			t.Fatalf("expected a clean invalid-variant error, got %v", err)
		}
		if requests["/image.png"] != 0 {
			t.Fatalf("invalid value should fail before downloads: %v", requests)
		}
	})
}

func TestSync_ReportsFailuresAndContinues(t *testing.T) {
	requests := make(map[string]int)
	srv := newVariantSelectionServer(t, requests, map[string]int{"/month.png": 1})
	defer srv.Close()

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	var stdout, stderr bytes.Buffer
	err := app.Run(context.Background(), []string{"--variant=all", "--state-file", filepath.Join(t.TempDir(), "ledger.json"), targetDir}, app.Options{
		PageURL:    srv.URL + "/wallpapers/",
		HTTPClient: srv.Client(),
	}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected a non-zero result when a download fails")
	}
	if requests["/image.png"] != 1 || requests["/month.png"] != 1 || requests["/calendar.png"] != 1 || requests["/mobile.png"] != 0 {
		t.Fatalf("Sync did not continue after a failed download: %v", requests)
	}
	if !strings.Contains(stdout.String(), "found=3 skipped=0 downloaded=2 failed=1") {
		t.Fatalf("unexpected failure summary: %s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed=2026-12-one-artwork-desktop-month-only.png") {
		t.Fatalf("failure detail missing from stderr: %s", stderr.String())
	}
}

func TestSync_ConcurrentDownloadsPersistSuccessesAndRetryFailures(t *testing.T) {
	const variantCount = 8
	requests := make(map[string]int)
	var active, maxActive int64
	srv := newConcurrentVariantServer(t, variantCount, requests, &active, &maxActive)
	defer srv.Close()

	targetDir := filepath.Join(t.TempDir(), "wallpapers")
	stateFile := filepath.Join(t.TempDir(), "ledger.json")
	opts := app.Options{PageURL: srv.URL + "/wallpapers/", HTTPClient: srv.Client()}
	args := []string{"--state-file", stateFile, targetDir}
	var stdout, stderr bytes.Buffer

	err := app.Run(context.Background(), args, opts, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected the first Sync to report the failed Variant")
	}
	if got := atomic.LoadInt64(&maxActive); got != 4 {
		t.Fatalf("expected 4 concurrent download workers, observed %d", got)
	}
	if !strings.Contains(stdout.String(), "found=8 skipped=0 downloaded=7 failed=1") {
		t.Fatalf("unexpected first-run summary: %s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed=2026-12-artwork-3-desktop-image-only.png") {
		t.Fatalf("failed Variant detail missing: %s", stderr.String())
	}
	assertLedgerEntryCount(t, stateFile, 7)
	files, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatalf("ReadDir after first Sync: %v", err)
	}
	if len(files) != 7 {
		t.Fatalf("expected 7 successfully downloaded files, got %d", len(files))
	}

	stdout.Reset()
	stderr.Reset()
	if err := app.Run(context.Background(), args, opts, &stdout, &stderr); err != nil {
		t.Fatalf("retry Sync failed: %v\nstderr: %s", err, stderr.String())
	}
	for i := 0; i < variantCount; i++ {
		path := fmt.Sprintf("/item-%d.png", i)
		want := 1
		if i == 2 {
			want = 2
		}
		if requests[path] != want {
			t.Errorf("request count for %s = %d, want %d", path, requests[path], want)
		}
	}
	if !strings.Contains(stdout.String(), "found=8 skipped=7 downloaded=1 failed=0") {
		t.Fatalf("unexpected retry summary: %s", stdout.String())
	}
	assertLedgerEntryCount(t, stateFile, 8)
}

func assertLedgerEntryCount(t *testing.T, path string, want int) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile ledger: %v", err)
	}
	var ledger struct {
		Entries map[string]json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal(data, &ledger); err != nil {
		t.Fatalf("unmarshal Sync Ledger: %v", err)
	}
	if len(ledger.Entries) != want {
		t.Fatalf("Sync Ledger contains %d entries, want %d", len(ledger.Entries), want)
	}
}

func newVariantSelectionServer(t *testing.T, requests map[string]int, failures map[string]int) *httptest.Server {
	t.Helper()
	var mux http.ServeMux
	var srv *httptest.Server
	srv = httptest.NewServer(&mux)
	var requestsMu sync.Mutex
	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var page strings.Builder
		fmt.Fprint(&page, `<html><body><h2>December Wallpapers</h2><h2>One Artwork: Desktop and Mobile Wallpapers</h2><div class="hds-file-list">`)
		for _, variant := range []struct {
			label string
			path  string
		}{
			{label: "Desktop – Image Only", path: "/image.png"},
			{label: "Desktop – Month Only", path: "/month.png"},
			{label: "Desktop – Month + Calendar", path: "/calendar.png"},
			{label: "Mobile – Image Only", path: "/mobile.png"},
		} {
			fmt.Fprintf(&page, `<div class="hds-list-row hds-file-list-row"><div class="hds-list-name hds-file-list-name"><h2>%s</h2></div><div class="hds-file-list-date"><p>Dec 4, 2026</p></div><div class="hds-file-list-download"><a href="%s%s">Download</a></div></div>`, variant.label, srv.URL, variant.path)
		}
		fmt.Fprint(&page, `</div></body></html>`)
		_, _ = w.Write([]byte(page.String()))
	})
	for _, path := range []string{"/image.png", "/month.png", "/calendar.png", "/mobile.png"} {
		path := path
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			requestsMu.Lock()
			requests[path]++
			attempt := requests[path]
			requestsMu.Unlock()
			if attempt <= failures[path] {
				http.Error(w, "download failed", http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\nvariant-test-payload"))
		})
	}
	return srv
}

func newConcurrentVariantServer(t *testing.T, variantCount int, requests map[string]int, active, maxActive *int64) *httptest.Server {
	t.Helper()
	var mux http.ServeMux
	var srv *httptest.Server
	srv = httptest.NewServer(&mux)
	var requestsMu sync.Mutex
	var started int64
	var release sync.Once
	firstFour := make(chan struct{})

	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var page strings.Builder
		fmt.Fprint(&page, `<html><body><h2>December Wallpapers</h2>`)
		for i := 0; i < variantCount; i++ {
			fmt.Fprintf(&page, `<h2>Artwork %d: Desktop and Mobile Wallpapers</h2><div class="hds-file-list-row"><div class="hds-file-list-name"><h2>Desktop – Image Only</h2></div><div class="hds-file-list-date"><p>Dec 4, 2026</p></div><div class="hds-file-list-download"><a href="%s/item-%d.png">Download</a></div></div>`, i+1, srv.URL, i)
		}
		fmt.Fprint(&page, `</body></html>`)
		_, _ = w.Write([]byte(page.String()))
	})
	for i := 0; i < variantCount; i++ {
		path := fmt.Sprintf("/item-%d.png", i)
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			current := atomic.AddInt64(active, 1)
			defer atomic.AddInt64(active, -1)
			for {
				maximum := atomic.LoadInt64(maxActive)
				if current <= maximum || atomic.CompareAndSwapInt64(maxActive, maximum, current) {
					break
				}
			}

			requestsMu.Lock()
			requests[path]++
			attempt := requests[path]
			requestsMu.Unlock()
			if atomic.AddInt64(&started, 1) >= 4 {
				release.Do(func() { close(firstFour) })
			}
			select {
			case <-firstFour:
			case <-time.After(5 * time.Second):
				http.Error(w, "timed out waiting for concurrent workers", http.StatusGatewayTimeout)
				return
			}
			if path == "/item-2.png" && attempt == 1 {
				http.Error(w, "temporary failure", http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\nconcurrent-test-payload"))
		})
	}
	return srv
}

func newTestWallpapersServer(t *testing.T, pngPayload []byte, downloadCount *int) *httptest.Server {
	t.Helper()
	var mux http.ServeMux
	var srv *httptest.Server
	srv = httptest.NewServer(&mux)
	mux.HandleFunc("/wallpapers/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html>
<html><body>
  <h2 class="wp-block-heading">December Wallpapers</h2>
  <div class="hds-file-list">
    <h2 class="heading-22"><strong>&#160;A Glowing Launch</strong>: Desktop and Mobile Wallpapers</h2>
    <div class="hds-list-row hds-file-list-row">
      <div class="hds-list-thumbnail hds-file-list-thumbnail"><img alt="Plasma trail." /></div>
      <div class="hds-list-details">
        <div class="hds-list-name hds-file-list-name"><h2 class="heading-22">Desktop &#8211; Image Only</h2></div>
        <div class="hds-list-meta">
          <div class="hds-file-list-date"><p>Dec 4, 2026</p></div>
          <div class="hds-file-list-filetype"><p>PNG (2.15 MB)</p></div>
        </div>
      </div>
      <div class="hds-file-list-download">
        <a href="%s/wp-content/uploads/2026/03/a-glowing-launch-desktop-image-only.png">Download</a>
      </div>
    </div>
  </div>
</body></html>`, srv.URL)
	})
	mux.HandleFunc("/wp-content/uploads/2026/03/a-glowing-launch-desktop-image-only.png", func(w http.ResponseWriter, r *http.Request) {
		if downloadCount != nil {
			*downloadCount++
		}
		w.Write(pngPayload)
	})
	return srv
}
