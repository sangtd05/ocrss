package schedule

import (
	"testing"
	"time"
)

func TestInterval(t *testing.T) {
	min := 15 * time.Minute
	tests := []struct {
		weekly int
		want   time.Duration
	}{
		{0, 24 * time.Hour},
		{1, 24 * time.Hour},
		{11, 54982 * time.Second},
		{28, 6 * time.Hour},
		{1000, min},
	}
	for _, tc := range tests {
		if got := Interval(tc.weekly, min); got != tc.want {
			t.Errorf("Interval(%d) = %v, want %v", tc.weekly, got, tc.want)
		}
	}
	if got := Interval(1000, 2*time.Hour); got != 2*time.Hour {
		t.Errorf("minimum clamp: got %v, want 2h", got)
	}
	if got := Interval(1, 30*time.Hour); got != 24*time.Hour {
		t.Errorf("maximum clamp: got %v, want 24h", got)
	}
}
