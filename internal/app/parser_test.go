package app

import (
	"os"
	"strings"
	"testing"
)

func TestParseVariants_TwelveMonthFixture(t *testing.T) {
	fixture, err := os.Open("testdata/wallpapers_12_months.html")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer fixture.Close()

	variants, err := parseVariants(fixture)
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	wantMonthCounts := map[string]int{
		"January":   2,
		"February":  6,
		"March":     6,
		"April":     6,
		"May":       6,
		"June":      6,
		"July":      6,
		"August":    6,
		"September": 6,
		"October":   6,
		"November":  6,
		"December":  6,
	}
	gotMonthCounts := make(map[string]int)
	foundRawEndash := false
	for _, variant := range variants {
		if variant.MonthDrop == "" || variant.Wallpaper == "" || variant.Variant == "" || variant.URL == "" {
			t.Errorf("incomplete parsed Variant: %+v", variant)
		}
		if _, ok := wantMonthCounts[variant.MonthDrop]; !ok {
			t.Errorf("unexpected Month Drop %q", variant.MonthDrop)
		}
		gotMonthCounts[variant.MonthDrop]++
		foundRawEndash = foundRawEndash || strings.Contains(variant.URL, "–")
	}
	if len(gotMonthCounts) != len(wantMonthCounts) {
		t.Fatalf("parsed %d Month Drops, want all 12: %v", len(gotMonthCounts), gotMonthCounts)
	}
	for month, wantCount := range wantMonthCounts {
		if got := gotMonthCounts[month]; got != wantCount {
			t.Errorf("%s: parsed %d Variants, want %d", month, got, wantCount)
		}
	}

	for _, want := range []struct {
		month     string
		wallpaper string
		variant   string
	}{
		{month: "February", wallpaper: "Go for Launch", variant: "Mobile – Image Only"},
		{month: "January", wallpaper: "A New Horizon", variant: "Mobile – Image Only"},
	} {
		found := false
		for _, variant := range variants {
			if variant.MonthDrop == want.month && variant.Wallpaper == want.wallpaper && variant.Variant == want.variant {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing combined-heading Variant: %s / %s / %s", want.month, want.wallpaper, want.variant)
		}
	}
	if !foundRawEndash {
		t.Error("fixture should preserve raw en-dash characters in download URLs")
	}
}
