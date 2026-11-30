package uplog

import (
	"fmt"
	"time"
)

func FormatDelay(ms *int64) string {
	if ms == nil {
		return "—"
	}
	v := *ms
	sign := "+"
	if v < 0 {
		sign = "−"
		v = -v
	}
	return sign + formatMillis(v)
}

func FormatDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	mins := d / time.Minute
	if days > 0 {
		if hours == 0 {
			return fmt.Sprintf("%dд", days)
		}
		return fmt.Sprintf("%dд %dч", days, hours)
	}
	if hours > 0 {
		if mins == 0 {
			return fmt.Sprintf("%dч", hours)
		}
		return fmt.Sprintf("%dч %dм", hours, mins)
	}
	if mins > 0 {
		return fmt.Sprintf("%dм", mins)
	}
	sec := d / time.Second
	if sec > 0 {
		return fmt.Sprintf("%dс", sec)
	}
	return "0с"
}

func formatMillis(v int64) string {
	if v < 1000 {
		return fmt.Sprintf("%dмс", v)
	}
	if v < 60_000 {
		return fmt.Sprintf("%.1fс", float64(v)/1000)
	}
	if v < 3_600_000 {
		m := v / 60_000
		s := (v % 60_000) / 1000
		if s == 0 {
			return fmt.Sprintf("%dм", m)
		}
		return fmt.Sprintf("%dм %dс", m, s)
	}
	h := v / 3_600_000
	m := (v % 3_600_000) / 60_000
	if m == 0 {
		return fmt.Sprintf("%dч", h)
	}
	return fmt.Sprintf("%dч %dм", h, m)
}

func StrengthLabel(s Strength) string {
	switch s {
	case StrengthInspect:
		return "разбирать"
	case StrengthWatch:
		return "смотреть"
	default:
		return "слабо"
	}
}

func ColorIndex(id string) int {
	h := 0
	for _, c := range id {
		h = 31*h + int(c)
	}
	if h < 0 {
		h = -h
	}
	return h % 8
}
