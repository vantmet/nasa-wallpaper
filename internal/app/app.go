package app

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const DefaultPageURL = "https://www.nasa.gov/international-space-station/desktop-and-mobile-wallpapers/"

// Options configures external dependencies and environment overrides for Run.
type Options struct {
	PageURL      string
	HTTPClient   *http.Client
	HomeDir      string
	XDGStateHome string
	Now          func() time.Time
}

// Run executes a single-shot wallpaper Sync using CLI args and external options.
func Run(ctx context.Context, args []string, opts Options, stdout, stderr io.Writer) error {
	opts, err := normalizeOptions(opts)
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet("nasa-wallpapers", flag.ContinueOnError)
	fs.SetOutput(stderr)
	stateFileFlag := fs.String("state-file", "", "path to global Sync Ledger JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("expected at most one positional target directory, got %d", fs.NArg())
	}

	targetDir := filepath.Join(opts.HomeDir, ".config", "nasa-wallpapers")
	if fs.NArg() == 1 {
		targetDir = expandHome(fs.Arg(0), opts.HomeDir)
	}

	stateFile := *stateFileFlag
	if stateFile == "" {
		stateBase := opts.XDGStateHome
		if stateBase == "" {
			stateBase = filepath.Join(opts.HomeDir, ".local", "state")
		}
		stateFile = filepath.Join(stateBase, "nasa-wallpapers", "ledger.json")
	} else {
		stateFile = expandHome(stateFile, opts.HomeDir)
	}

	variants, err := fetchVariants(ctx, opts.HTTPClient, opts.PageURL)
	if err != nil {
		return err
	}

	ledger, err := loadLedger(stateFile)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return fmt.Errorf("create target directory: %w", err)
	}

	downloaded := 0
	skipped := 0
	found := 0

	for _, v := range variants {
		if !isDesktopImageOnly(v.Variant) {
			continue
		}
		found++
		if _, ok := ledger.Entries[v.URL]; ok {
			skipped++
			continue
		}

		filename := buildFilename(v, opts.Now())
		destPath := filepath.Join(targetDir, filename)
		if err := downloadFile(ctx, opts.HTTPClient, v.URL, destPath); err != nil {
			return err
		}

		ledger.Entries[v.URL] = LedgerEntry{
			MonthDrop:   v.MonthDrop,
			Wallpaper:   v.Wallpaper,
			Variant:     v.Variant,
			PublishDate: v.PublishDate,
			SizeLabel:   v.SizeLabel,
			AltText:     v.AltText,
			URL:         v.URL,
			LocalFile:   filename,
			SyncedAt:    opts.Now().UTC().Format(time.RFC3339),
		}
		if err := saveLedger(stateFile, ledger); err != nil {
			return err
		}
		downloaded++
	}

	fmt.Fprintf(stdout, "found=%d skipped=%d downloaded=%d failed=0\n", found, skipped, downloaded)
	return nil
}

func normalizeOptions(opts Options) (Options, error) {
	if opts.PageURL == "" {
		opts.PageURL = DefaultPageURL
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	if opts.HomeDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return opts, fmt.Errorf("resolve home directory: %w", err)
		}
		opts.HomeDir = home
	}
	if opts.XDGStateHome == "" {
		opts.XDGStateHome = os.Getenv("XDG_STATE_HOME")
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return opts, nil
}

func expandHome(path, homeDir string) string {
	if path == "~" {
		return homeDir
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(homeDir, path[2:])
	}
	return path
}

func isDesktopImageOnly(variant string) bool {
	lower := strings.ToLower(variant)
	return strings.Contains(lower, "desktop") && strings.Contains(lower, "image only")
}

func downloadFile(ctx context.Context, client *http.Client, rawURL, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("build download request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", rawURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: unexpected status %s", rawURL, resp.Status)
	}

	if err := writeAtomic(destPath, ".nasa-wallpapers-*.tmp", resp.Body); err != nil {
		return fmt.Errorf("write %s: %w", destPath, err)
	}
	return nil
}

func writeAtomic(destPath, pattern string, r io.Reader) error {
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, r); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	cleanup = false
	return nil
}
