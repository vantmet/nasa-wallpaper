package app

import (
	"fmt"
	"strings"
	"time"
)

var monthNumbers = map[string]int{
	"january":   1,
	"february":  2,
	"march":     3,
	"april":     4,
	"may":       5,
	"june":      6,
	"july":      7,
	"august":    8,
	"september": 9,
	"october":   10,
	"november":  11,
	"december":  12,
}

func monthNumber(name string) (int, bool) {
	n, ok := monthNumbers[strings.ToLower(strings.TrimSpace(name))]
	return n, ok
}

func buildFilename(v ScrapedVariant, now time.Time) string {
	year := now.Year()
	if t, err := time.Parse("Jan 2, 2006", v.PublishDate); err == nil {
		year = t.Year()
		if t.Month() == time.December {
			if mm, ok := monthNumber(v.MonthDrop); ok && mm == int(time.January) {
				year++
			}
		}
	} else if t, err := time.Parse("January 2, 2006", v.PublishDate); err == nil {
		year = t.Year()
		if t.Month() == time.December {
			if mm, ok := monthNumber(v.MonthDrop); ok && mm == int(time.January) {
				year++
			}
		}
	}
	mm, ok := monthNumber(v.MonthDrop)
	if !ok {
		mm = int(now.Month())
	}
	return fmt.Sprintf("%04d-%02d-%s-%s.png", year, mm, slugify(v.Wallpaper), slugify(v.Variant))
}

func slugify(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}
