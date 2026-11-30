package domain

import (
	"testing"
	"time"
)

func TestLastSeasonStart(t *testing.T) {
	// 12:00 UTC+3 == 09:00 UTC
	tests := []struct {
		now  time.Time
		want time.Time
	}{
		{
			now:  time.Date(2026, 10, 1, 8, 58, 0, 0, time.UTC),
			want: time.Date(2026, 9, 15, 9, 0, 0, 0, time.UTC),
		},
		{
			now:  time.Date(2026, 10, 1, 9, 16, 0, 0, time.UTC),
			want: time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC),
		},
		{
			now:  time.Date(2026, 10, 2, 8, 0, 0, 0, time.UTC),
			want: time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC),
		},
		{
			now:  time.Date(2026, 10, 15, 9, 1, 0, 0, time.UTC),
			want: time.Date(2026, 10, 15, 9, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		if got := LastSeasonStart(tt.now); !got.Equal(tt.want) {
			t.Fatalf("LastSeasonStart(%s)=%s want %s", tt.now, got, tt.want)
		}
	}
}
