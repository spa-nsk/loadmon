package main

import (
	"context"
	"log"
	"math/rand"
	"sync/atomic"
	"time"
)

// Планировщик периодических задач metrics_grpc (2026-12-06, п.4.2 анализа
// параллельного импорта).
//
// Раньше все периоды жили в одном select-цикле, причём часть задач выполнялась
// прямо в нём (zabbix.Get10MinutesHistory, vspheremetrics.SetMetric): пока
// 10-минутный Zabbix не закончит, минутные задачи СХД/питания и остальные
// тикеры не обрабатывались, а после «паузы» источники стартовали пачкой.
// Плюс у большинства периодических задач не было защиты от наложения: если
// цикл длиннее периода, запускался второй экземпляр (две инвентаризации
// OneView, два ночных сохранения и т.п.).
//
// Здесь каждая задача живёт в собственной горутине, с защитой от наложения
// (single-flight), джиттером (не все стартуют в :00) и логом длительности.

// jobState - общее состояние задачи: защита от наложения и счётчики.
type jobState struct {
	running atomic.Bool
	runs    atomic.Int64
	skips   atomic.Int64
}

// runOnce выполняет fn, если предыдущий запуск этой же задачи ещё не
// закончился; иначе инкрементирует счётчик пропусков и пишет строку в лог.
func (s *jobState) runOnce(ctx context.Context, name string, fn func(context.Context)) {
	if !s.running.CompareAndSwap(false, true) {
		s.skips.Add(1)
		log.Printf("metrics_grpc: задача %q: предыдущий запуск ещё выполняется - пропуск", name)
		return
	}
	defer s.running.Store(false)
	s.runs.Add(1)
	started := time.Now()
	fn(ctx)
	log.Printf("metrics_grpc: задача %q: завершена за %s", name, time.Since(started).Round(time.Millisecond))
}

// periodicJob - задача с фиксированным периодом.
type periodicJob struct {
	jobState
	name      string
	interval  time.Duration
	jitter    time.Duration
	immediate bool
	fn        func(context.Context)
}

// newPeriodicJob создаёт задачу; jitter > 0 добавляет случайную задержку
// 0..jitter к каждому периоду (разводит задачи по времени).
func newPeriodicJob(name string, interval, jitter time.Duration, immediate bool, fn func(context.Context)) *periodicJob {
	return &periodicJob{name: name, interval: interval, jitter: jitter, immediate: immediate, fn: fn}
}

// start запускает задачу: при immediate=true первый прогон выполняется сразу,
// дальше - каждые interval (+ случайный jitter).
func (j *periodicJob) start(ctx context.Context) {
	if j.immediate {
		go j.jobState.runOnce(ctx, j.name, j.fn)
	}
	go func() {
		for {
			delay := j.interval
			if j.jitter > 0 {
				delay += time.Duration(rand.Int63n(int64(j.jitter))) //nolint:gosec // джиттер, не криптография
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			j.jobState.runOnce(ctx, j.name, j.fn)
		}
	}()
}

// dailyJob - задача, выполняемая раз в сутки в фиксированное локальное время
// (at - смещение от полуночи).
type dailyJob struct {
	jobState
	name string
	at   time.Duration
	fn   func(context.Context)
}

func newDailyJob(name string, at time.Duration, fn func(context.Context)) *dailyJob {
	return &dailyJob{name: name, at: at, fn: fn}
}

// start запускает ежедневную задачу: спит до ближайшего наступления at и
// выполняет fn; после выполнения снова вычисляет ближайшее наступление.
func (j *dailyJob) start(ctx context.Context) {
	go func() {
		for {
			next := nextDailyRun(time.Now(), j.at)
			delay := time.Until(next)
			if delay < 0 {
				delay = 0
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			j.jobState.runOnce(ctx, j.name, j.fn)
		}
	}()
}

// nextDailyRun возвращает ближайший момент с локальным временем now.Date()+at
// строго после now.
func nextDailyRun(now time.Time, at time.Duration) time.Time {
	y, m, d := now.Date()
	t := time.Date(y, m, d, 0, 0, 0, 0, now.Location()).Add(at)
	if !t.After(now) {
		t = t.Add(24 * time.Hour)
	}
	return t
}
