package sensor

import (
	"strconv"
	"strings"
)

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// parseSizeGB reads Docker's human sizes ("1.498GB", "0B", "512.3MB (45%)").
// Returns GB. Unparseable input yields 0 rather than an error: one odd row must
// not lose the whole reading.
func parseSizeGB(s string) float64 {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "("); i > 0 {
		s = strings.TrimSpace(s[:i])
	}
	mult := 1.0
	switch {
	case strings.HasSuffix(s, "TB"):
		mult, s = 1024, strings.TrimSuffix(s, "TB")
	case strings.HasSuffix(s, "GB"):
		mult, s = 1, strings.TrimSuffix(s, "GB")
	case strings.HasSuffix(s, "MB"):
		mult, s = 1.0/1024, strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "kB"), strings.HasSuffix(s, "KB"):
		mult, s = 1.0/(1024*1024), s[:len(s)-2]
	case strings.HasSuffix(s, "B"):
		mult, s = 1.0/(1024*1024*1024), strings.TrimSuffix(s, "B")
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return round1(f * mult)
}
