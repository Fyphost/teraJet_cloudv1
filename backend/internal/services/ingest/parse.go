package ingest

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseHumanSize converts strings like "6.23 MB", "1.5GB", "1024 KB" into
// bytes. Returns 0 on any parse failure — callers should treat 0 as
// "unknown".
//
// We accept (case-insensitive):
//   B, KB, KIB, MB, MIB, GB, GIB, TB, TIB.
//
// We use 1024-based multipliers throughout because the extractor reports
// "MB" but its values are clearly binary (e.g. a 6,533,939 B file shows
// as "6.23 MB" -> 6.23 * 1024^2 ≈ 6,531,440).
func ParseHumanSize(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	// Split number and unit.
	i := 0
	for i < len(s) {
		c := s[i]
		if (c >= '0' && c <= '9') || c == '.' || c == ',' || c == '-' || c == '+' {
			i++
			continue
		}
		break
	}
	numStr := strings.TrimSpace(strings.ReplaceAll(s[:i], ",", ""))
	unitStr := strings.TrimSpace(strings.ToUpper(s[i:]))

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil || num < 0 {
		return 0
	}

	var mul float64
	switch unitStr {
	case "", "B":
		mul = 1
	case "K", "KB", "KIB":
		mul = 1 << 10
	case "M", "MB", "MIB":
		mul = 1 << 20
	case "G", "GB", "GIB":
		mul = 1 << 30
	case "T", "TB", "TIB":
		mul = 1 << 40
	default:
		return 0
	}
	return int64(num * mul)
}

// HumanSize is the inverse: bytes -> "6.23 MB".
func HumanSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %sB", float64(b)/float64(div), "KMGTPE"[exp:exp+1])
}
