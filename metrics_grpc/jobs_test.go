package main

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestNextDailyRun: ближайшее наступление ежедневной задачи строго после now,
// с сохранением локального времени.
func TestNextDailyRun(t *testing.T) {
	loc := time.Local
	at := 23*time.Hour + 59*time.Minute + 59*time.Second

	now := time.Date(2026, 12, 6, 10, 0, 0, 0, loc)
	got := nextDailyRun(now, at)
	want := time.Date(2026, 12, 6, 23, 59, 59, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("nextDailyRun(%v) = %v, ожидалось %v", now, got, want)
	}

	// Ровно в момент наступления - следующий день (строго после now).
	now = want
	got = nextDailyRun(now, at)
	if want := time.Date(2026, 12, 7, 23, 59, 59, 0, loc); !got.Equal(want) {
		t.Fatalf("nextDailyRun(ровно в момент) = %v, ожидалось %v", got, want)
	}

	// После наступления - следующий день.
	now = time.Date(2026, 12, 6, 23, 59, 59, 1, loc)
	got = nextDailyRun(now, at)
	if want := time.Date(2026, 12, 7, 23, 59, 59, 0, loc); !got.Equal(want) {
		t.Fatalf("nextDailyRun(после) = %v, ожидалось %v", got, want)
	}
}

// TestPeriodicJobSingleFlight: второй запуск той же задачи, пока первый не
// закончился, пропускается и считается в skips.
func TestPeriodicJobSingleFlight(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once

	j := newPeriodicJob("test", time.Hour, 0, false, func(context.Context) {
		once.Do(func() { close(started) })
		<-release
	})

	done := make(chan struct{})
	go func() {
		j.runOnce(context.Background(), j.name, j.fn)
		close(done)
	}()
	<-started

	// Второй запуск должен быть пропущен, не дожидаясь release.
	finished := make(chan struct{})
	go func() {
		j.runOnce(context.Background(), j.name, j.fn)
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("второй запуск не был пропущен (single-flight не работает)")
	}
	if got := j.skips.Load(); got != 1 {
		t.Fatalf("skips = %d, ожидалось 1", got)
	}
	if got := j.runs.Load(); got != 1 {
		t.Fatalf("runs = %d, ожидалось 1", got)
	}

	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("первый запуск не завершился")
	}

	// После завершения задача снова запускается.
	j.runOnce(context.Background(), j.name, j.fn)
	if got := j.runs.Load(); got != 2 {
		t.Fatalf("runs после завершения = %d, ожидалось 2", got)
	}
}
