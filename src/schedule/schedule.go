package schedule

import (
	"math"
	"time"
)

const (
	Week    = 7 * 24 * time.Hour
	MaxWait = 24 * time.Hour
)

func Interval(weeklyItems int, minInterval time.Duration) time.Duration {
	maxSeconds := int64(MaxWait / time.Second)
	minSeconds := int64(minInterval / time.Second)
	if minSeconds < 1 {
		minSeconds = 1
	}
	seconds := maxSeconds
	if weeklyItems > 0 {
		seconds = int64(math.Ceil(float64(Week/time.Second) / float64(weeklyItems)))
	}
	if seconds < minSeconds {
		seconds = minSeconds
	}
	if seconds > maxSeconds {
		seconds = maxSeconds
	}
	return time.Duration(seconds) * time.Second
}
