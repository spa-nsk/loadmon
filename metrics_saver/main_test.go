package main

import (
	"testing"
	"time"
)

func TestNextDailyRun(t *testing.T) {
	loc := time.Local
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, loc)
	want := time.Date(2026, 12, 21, 23, 59, 59, 0, loc)
	if got := nextDailyRun(now); !got.Equal(want) {
		t.Fatalf("nextDailyRun=%s, ожидалось %s", got, want)
	}
	now = time.Date(2026, 12, 21, 23, 59, 59, 0, loc)
	want = time.Date(2026, 12, 22, 23, 59, 59, 0, loc)
	if got := nextDailyRun(now); !got.Equal(want) {
		t.Fatalf("nextDailyRun после времени запуска=%s, ожидалось %s", got, want)
	}
}
