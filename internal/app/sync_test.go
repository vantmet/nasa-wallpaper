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
