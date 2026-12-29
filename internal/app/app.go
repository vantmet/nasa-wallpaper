package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const DefaultPageURL = "https://www.nasa.gov/international-space-station/desktop-and-mobile-wallpapers/"
const downloadWorkerCount = 4

type downloadTask struct {
	variant  ScrapedVariant
	filename string
}

type downloadResult struct {
	task downloadTask
	err  error
}

// Options configures external dependencies and environment overrides for Run.
type Options struct {
	PageURL    string
	HTTPClient *http.Client
	HomeDir    string
	Now        func() time.Time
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
	variantFlag := fs.String("variant", "image-only", "desktop Variant to Sync: image-only, month-only, month-calendar, or all")
	dryRunFlag := fs.Bool("dry-run", false, "show planned downloads without writing files or the Sync Ledger")
	verboseFlag := fs.Bool("verbose", false, "show details for each Variant")
	quietFlag := fs.Bool("quiet", false, "suppress normal output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !validVariantFilter(*variantFlag) {
		return fmt.Errorf("invalid --variant %q (must be image-only, month-only, month-calendar, or all)", *variantFlag)
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("expected at most one positional target directory, got %d", fs.NArg())
	}

	targetDir := filepath.Join(opts.HomeDir, ".config", "nasa-wallpapers")
	if fs.NArg() == 1 {
		targetDir = expandHome(fs.Arg(0), opts.HomeDir)
	}

	stateFile := resolveStateFile(*stateFileFlag, opts.HomeDir)

	variants, err := fetchVariants(ctx, opts.HTTPClient, opts.PageURL)
	if err != nil {
		return err
	}

	ledger, err := loadLedger(stateFile)
	if err != nil {
		return err
	}

	downloaded := 0
	skipped := 0
	found := 0
	failed := 0
	wouldDownload := 0
	now := time.Now()
	if opts.Now != nil {
		now = opts.Now()
	}
	usedFilenames := make(map[string]bool)
	pending := make([]downloadTask, 0)

	for _, v := range variants {
		if !matchesVariantFilter(v.Variant, *variantFlag) {
			continue
		}
		found++
		if ledger.Has(v.URL) {
			skipped++
			if *verboseFlag && !*quietFlag {
				fmt.Fprintf(stdout, "skipped=%s reason=recorded\n", ledger.Entries[v.URL].LocalFile)
			}
			continue
		}

		filename := buildFilename(v, now)
		filename, err = uniqueFilename(targetDir, filename, usedFilenames)
		if err != nil {
			return err
		}
		usedFilenames[filename] = true
		if *dryRunFlag {
			wouldDownload++
			if !*quietFlag {
				fmt.Fprintf(stdout, "would_download=%s\n", filename)
			}
			if *verboseFlag && !*quietFlag {
				fmt.Fprintf(stdout, "  url=%s variant=%s\n", v.URL, v.Variant)
			}
			continue
		}
		pending = append(pending, downloadTask{variant: v, filename: filename})
	}

	if !*dryRunFlag && len(pending) > 0 {
		downloaded, failed, err = downloadPending(ctx, opts.HTTPClient, pending, targetDir, stateFile, &ledger, now, stdout, stderr, *verboseFlag, *quietFlag)
	}

	if !*quietFlag {
		if *dryRunFlag {
			fmt.Fprintf(stdout, "found=%d skipped=%d downloaded=%d failed=%d would_download=%d\n", found, skipped, downloaded, failed, wouldDownload)
		} else {
			fmt.Fprintf(stdout, "found=%d skipped=%d downloaded=%d failed=%d\n", found, skipped, downloaded, failed)
		}
	}
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d Variant download(s) failed", failed)
	}
	return nil
}

func downloadPending(ctx context.Context, client *http.Client, pending []downloadTask, targetDir, stateFile string, ledger *SyncLedger, syncedAt time.Time, stdout, stderr io.Writer, verbose, quiet bool) (downloaded, failed int, err error) {
	workerCount := downloadWorkerCount
	if len(pending) < workerCount {
		workerCount = len(pending)
	}
	jobs := make(chan downloadTask)
	results := make(chan downloadResult, len(pending))

	var workers sync.WaitGroup
	workers.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer workers.Done()
			for task := range jobs {
				destPath := filepath.Join(targetDir, task.filename)
				results <- downloadResult{task: task, err: downloadFile(ctx, client, task.variant.URL, destPath)}
			}
		}()
	}
	go func() {
		for _, task := range pending {
			jobs <- task
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()

	for result := range results {
		if result.err != nil {
			failed++
			fmt.Fprintf(stderr, "failed=%s error=%v\n", result.task.filename, result.err)
			continue
		}
		ledger.Record(result.task.variant, result.task.filename, syncedAt)
		downloaded++
		if verbose && !quiet {
			fmt.Fprintf(stdout, "downloaded=%s\n", result.task.filename)
		}
	}
	if downloaded > 0 {
		if err := saveLedger(stateFile, *ledger); err != nil {
			return downloaded, failed, err
		}
	}
	return downloaded, failed, nil
}

func uniqueFilename(targetDir, filename string, used map[string]bool) (string, error) {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	candidate := filename
	for n := 2; ; n++ {
		if !used[candidate] {
			_, err := os.Stat(filepath.Join(targetDir, candidate))
			if errors.Is(err, os.ErrNotExist) {
				return candidate, nil
			}
			if err != nil {
				return "", fmt.Errorf("check filename %s: %w", candidate, err)
			}
		}
		candidate = fmt.Sprintf("%s-%d%s", base, n, ext)
	}
}

func validVariantFilter(filter string) bool {
	switch filter {
	case "image-only", "month-only", "month-calendar", "all":
		return true
	default:
		return false
	}
}

func matchesVariantFilter(variant, filter string) bool {
	lower := strings.ToLower(variant)
	if !strings.Contains(lower, "desktop") || strings.Contains(lower, "mobile") {
		return false
	}
	switch filter {
	case "image-only":
		return strings.Contains(lower, "image only")
	case "month-only":
		return strings.Contains(lower, "month only")
	case "month-calendar":
		return strings.Contains(lower, "month") && strings.Contains(lower, "calendar")
	case "all":
		return true
	default:
		return false
	}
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
	return opts, nil
}

func resolveStateFile(flagVal, homeDir string) string {
	if flagVal != "" {
		return expandHome(flagVal, homeDir)
	}
	stateBase := os.Getenv("XDG_STATE_HOME")
	if stateBase == "" {
		stateBase = filepath.Join(homeDir, ".local", "state")
	}
	return filepath.Join(stateBase, "nasa-wallpapers", "ledger.json")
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

func httpGet(ctx context.Context, client *http.Client, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request for %s: %w", rawURL, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", rawURL, err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("request %s: unexpected status %s", rawURL, resp.Status)
	}
	return resp, nil
}

func downloadFile(ctx context.Context, client *http.Client, rawURL, destPath string) error {
	resp, err := httpGet(ctx, client, rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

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
