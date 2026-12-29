package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// ScrapedVariant represents a downloadable Variant extracted from NASA's page.
type ScrapedVariant struct {
	MonthDrop   string
	Wallpaper   string
	Variant     string
	PublishDate string
	SizeLabel   string
	AltText     string
	URL         string
}

func fetchVariants(ctx context.Context, client *http.Client, pageURL string) ([]ScrapedVariant, error) {
	resp, err := httpGet(ctx, client, pageURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	variants, err := parseVariants(resp.Body)
	if err != nil {
		return nil, err
	}
	for i := range variants {
		variants[i].URL = canonicalURL(pageURL, variants[i].URL)
	}
	return variants, nil
}

func parseVariants(r io.Reader) ([]ScrapedVariant, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	var out []ScrapedVariant
	var currentMonth string
	var currentWallpaper string

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "h2" {
				text := cleanText(nodeText(n))
				if month, ok := parseMonthHeading(text); ok {
					currentMonth = month
					currentWallpaper = ""
				} else if wp, ok := parseWallpaperHeading(text); ok {
					currentWallpaper = wp
				} else {
					currentWallpaper = ""
				}
			}
			if n.Data == "div" && hasClass(n, "hds-file-list-row") {
				if v, ok := parseRow(n, currentMonth, currentWallpaper); ok {
					out = append(out, v)
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out, nil
}

func parseRow(row *html.Node, monthDrop, wallpaper string) (ScrapedVariant, bool) {
	var v ScrapedVariant
	v.MonthDrop = monthDrop
	v.Wallpaper = wallpaper

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if n.Data == "img" && v.AltText == "" {
				v.AltText = cleanText(attr(n, "alt"))
			}
			if hasClass(n, "hds-file-list-name") {
				v.Variant = cleanText(nodeText(n))
			}
			if hasClass(n, "hds-file-list-date") {
				v.PublishDate = cleanText(nodeText(n))
			}
			if hasClass(n, "hds-file-list-filetype") {
				v.SizeLabel = cleanText(nodeText(n))
			}
			if hasClass(n, "hds-file-list-download") {
				if a := findDescendant(n, "a"); a != nil {
					v.URL = strings.TrimSpace(attr(a, "href"))
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(row)

	if v.Wallpaper == "" && v.Variant != "" {
		if title, variant, ok := parseCombinedVariant(v.Variant); ok {
			v.Wallpaper = title
			v.Variant = variant
		}
	}

	if v.MonthDrop == "" || v.Wallpaper == "" || v.URL == "" || v.Variant == "" {
		return ScrapedVariant{}, false
	}
	return v, true
}

func parseCombinedVariant(text string) (string, string, bool) {
	text = cleanText(text)
	text = cleanText(strings.NewReplacer("–", " – ", "—", " — ").Replace(text))
	dashes := []string{" – ", " — ", " - "}
	for _, separator := range dashes {
		parts := strings.Split(text, separator)
		if len(parts) >= 3 {
			title := cleanText(parts[0])
			device := ""
			switch strings.ToLower(cleanText(parts[1])) {
			case "desktop":
				device = "Desktop"
			case "mobile":
				device = "Mobile"
			}
			if device != "" {
				variant := device + " – " + cleanText(strings.Join(parts[2:], " – "))
				if title != "" {
					return title, variant, true
				}
			}
		}
	}
	return "", "", false
}

func parseMonthHeading(text string) (string, bool) {
	const suffix = " Wallpapers"
	if !strings.HasSuffix(text, suffix) {
		return "", false
	}
	month := strings.TrimSpace(strings.TrimSuffix(text, suffix))
	if _, ok := monthNumber(month); !ok {
		return "", false
	}
	return month, true
}

func parseWallpaperHeading(text string) (string, bool) {
	const marker = ": Desktop and Mobile Wallpapers"
	idx := strings.Index(text, marker)
	if idx == -1 {
		return "", false
	}
	title := cleanText(text[:idx])
	if title == "" {
		return "", false
	}
	return title, true
}

func canonicalURL(pageURL, rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return rawURL
	}
	ref, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	resolved := base.ResolveReference(ref)
	resolved.Fragment = ""
	// Preserve Unicode characters in the ledger key. net/http will encode
	// them appropriately for the actual HTTP request.
	if resolved.RawQuery != "" {
		return resolved.Scheme + "://" + resolved.Host + resolved.Path + "?" + resolved.RawQuery
	}
	return resolved.Scheme + "://" + resolved.Host + resolved.Path
}

func cleanText(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.Join(strings.Fields(s), " ")
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(cur *html.Node) {
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func hasClass(n *html.Node, className string) bool {
	for _, cls := range strings.Fields(attr(n, "class")) {
		if cls == className {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func findDescendant(n *html.Node, tag string) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == tag {
			return c
		}
		if found := findDescendant(c, tag); found != nil {
			return found
		}
	}
	return nil
}
