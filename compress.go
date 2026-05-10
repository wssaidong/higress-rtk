package main

import (
	"fmt"
	"strings"
)

type Stats struct {
	BytesBefore int
	BytesAfter  int
	Hits        []Hit
}

type Hit struct {
	Shape  string
	Filter string
	Saved  int
}

type detectedFilter struct {
	fn   func(string) string
	name string
}

func compressText(text string, cfg *RTKConfig, stats *Stats, shape string) string {
	bytesIn := len(text)
	stats.BytesBefore += bytesIn

	if bytesIn < cfg.MinCompressSize || bytesIn > cfg.RawCap {
		stats.BytesAfter += bytesIn
		return text
	}

	df := autoDetectFilter(text)
	if df == nil {
		stats.BytesAfter += bytesIn
		return text
	}

	var out string
	func() {
		defer func() {
			if r := recover(); r != nil {
				out = text
			}
		}()
		out = df.fn(text)
	}()

	if len(out) == 0 || len(out) >= bytesIn {
		stats.BytesAfter += bytesIn
		return text
	}

	stats.BytesAfter += len(out)
	stats.Hits = append(stats.Hits, Hit{
		Shape:  shape,
		Filter: df.name,
		Saved:  bytesIn - len(out),
	})
	return out
}

func formatRtkLog(stats *Stats) string {
	if stats == nil || len(stats.Hits) == 0 {
		return ""
	}
	saved := stats.BytesBefore - stats.BytesAfter
	pct := float64(0)
	if stats.BytesBefore > 0 {
		pct = float64(saved) / float64(stats.BytesBefore) * 100
	}

	seen := make(map[string]bool)
	var filterNames []string
	for _, h := range stats.Hits {
		if !seen[h.Filter] {
			seen[h.Filter] = true
			filterNames = append(filterNames, h.Filter)
		}
	}

	return fmt.Sprintf("[RTK] saved %dB / %dB (%.1f%%) via [%s] hits=%d",
		saved, stats.BytesBefore, pct,
		strings.Join(filterNames, ","),
		len(stats.Hits))
}
