package config

import (
	"testing"
	"time"
)

// TestEffectiveStorageMetricSettings: периоды и число воркеров опроса СХД
// берутся из app2.json (JsonConfig), без переменных окружения; значения по
// умолчанию — 60 с / 300 с / 2 воркера (2026-12-06).
func TestEffectiveStorageMetricSettings(t *testing.T) {
	cfg := &JsonConfig{}
	if got := cfg.EffectiveStorageMetricInterval(); got != 60*time.Second {
		t.Errorf("StorageMetricInterval по умолчанию: %s, ожидалось 60s", got)
	}
	if got := cfg.EffectiveStorageKpiInterval(); got != 300*time.Second {
		t.Errorf("StorageKpiInterval по умолчанию: %s, ожидалось 300s", got)
	}
	if got := cfg.EffectiveStorageMetricWorkers(); got != 2 {
		t.Errorf("StorageMetricWorkers по умолчанию: %d, ожидалось 2", got)
	}

	cfg = &JsonConfig{
		StorageMetricIntervalSec:    30,
		StorageMetricKpiIntervalSec: 900,
		StorageMetricWorkers:        3,
	}
	if got := cfg.EffectiveStorageMetricInterval(); got != 30*time.Second {
		t.Errorf("StorageMetricInterval: %s, ожидалось 30s", got)
	}
	if got := cfg.EffectiveStorageKpiInterval(); got != 15*time.Minute {
		t.Errorf("StorageKpiInterval: %s, ожидалось 15m", got)
	}
	if got := cfg.EffectiveStorageMetricWorkers(); got != 3 {
		t.Errorf("StorageMetricWorkers: %d, ожидалось 3", got)
	}

	// Верхняя граница воркеров - 8 (защита от случайного большого значения).
	cfg = &JsonConfig{StorageMetricWorkers: 100}
	if got := cfg.EffectiveStorageMetricWorkers(); got != 8 {
		t.Errorf("StorageMetricWorkers должен ограничиваться 8: %d", got)
	}
}

// TestEffectiveNightlyAndBatch: воркеры ночного сохранения и размер
// батча OneView (4.3, 2026-12-06; партиционирование откатано).
func TestEffectiveNightlyAndBatch(t *testing.T) {
	cfg := &JsonConfig{}
	if got := cfg.EffectiveNightlySaveWorkers(); got != 4 {
		t.Errorf("NightlySaveWorkers по умолчанию: %d, ожидалось 4", got)
	}

	cfg = &JsonConfig{NightlySaveWorkers: 1}
	if got := cfg.EffectiveNightlySaveWorkers(); got != 2 {
		t.Errorf("NightlySaveWorkers минимум 2: %d", got)
	}

	cfg = &JsonConfig{NightlySaveWorkers: 6}
	if got := cfg.EffectiveNightlySaveWorkers(); got != 6 {
		t.Errorf("NightlySaveWorkers: %d, ожидалось 6", got)
	}

	cfg = &JsonConfig{NightlySaveWorkers: 40}
	if got := cfg.EffectiveNightlySaveWorkers(); got != 32 {
		t.Errorf("NightlySaveWorkers должен ограничиваться 32: %d", got)
	}

	if got := (&JsonConfig{}).EffectiveOneViewCommitBatch(); got != 20 {
		t.Errorf("OneViewCommitBatch по умолчанию: %d, ожидалось 20", got)
	}
	if got := (&JsonConfig{OneViewCommitBatch: 500}).EffectiveOneViewCommitBatch(); got != 100 {
		t.Errorf("OneViewCommitBatch максимум 100: %d", got)
	}
	if got := (&JsonConfig{OneViewCommitBatch: 5}).EffectiveOneViewCommitBatch(); got != 5 {
		t.Errorf("OneViewCommitBatch: %d, ожидалось 5", got)
	}
}

// TestEffectiveStorageMetricStagger: пауза между СХД в воркере (4.4).
func TestEffectiveStorageMetricStagger(t *testing.T) {
	if got := (&JsonConfig{}).EffectiveStorageMetricStagger(); got != 2*time.Second {
		t.Errorf("по умолчанию: %s, ожидалось 2s", got)
	}
	if got := (&JsonConfig{StorageMetricStaggerSec: 5}).EffectiveStorageMetricStagger(); got != 5*time.Second {
		t.Errorf("5: %s, ожидалось 5s", got)
	}
	if got := (&JsonConfig{StorageMetricStaggerSec: 500}).EffectiveStorageMetricStagger(); got != 60*time.Second {
		t.Errorf("максимум: %s, ожидалось 60s", got)
	}
}

// TestNormalizeVCenterHostKey: сравнение конфигурации vCenter без схемы и
// хвостовых слэшей (4.4).
func TestNormalizeVCenterHostKey(t *testing.T) {
	cases := map[string]string{
		"https://vc.example.local/": "vc.example.local",
		"http://vc.example.local":   "vc.example.local",
		"vc.example.local/sdk":      "vc.example.local",
		" vc.example.local ":        "vc.example.local",
	}
	for in, want := range cases {
		if got := normalizeVCenterHostKey(in); got != want {
			t.Errorf("normalizeVCenterHostKey(%q) = %q, ожидалось %q", in, got, want)
		}
	}
}
