package components

import (
	"fmt"
	"strconv"
)

// Count writes a number for a stat: 980, 1.2k, 34k, 1.5M.
func Count(n int) string {
	f := float64(n)
	switch {
	case n < 1000:
		return strconv.Itoa(n)
	case n < 10_000:
		return trimZero(fmt.Sprintf("%.1fk", f/1000))
	case n < 1_000_000:
		return fmt.Sprintf("%.0fk", f/1000)
	default:
		return trimZero(fmt.Sprintf("%.1fM", f/1_000_000))
	}
}

// Size writes bytes as a size: 512 B, 820 KB, 14.2 MB, 1.1 GB.
func Size(bytes int64) string {
	f := float64(bytes)
	switch {
	case bytes < 1<<10:
		return fmt.Sprintf("%d B", bytes)
	case bytes < 1<<20:
		return fmt.Sprintf("%.0f KB", f/(1<<10))
	case bytes < 1<<30:
		return trimZero(fmt.Sprintf("%.1f", f/(1<<20))) + " MB"
	default:
		return trimZero(fmt.Sprintf("%.1f", f/(1<<30))) + " GB"
	}
}

// trimZero drops a ".0" before the unit: 2.0k reads as 2k.
func trimZero(s string) string {
	for _, unit := range []string{"k", "M", ""} {
		if len(s) > 2+len(unit) && s[len(s)-2-len(unit):] == ".0"+unit {
			return s[:len(s)-2-len(unit)] + unit
		}
	}
	return s
}
