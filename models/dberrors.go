package models

import (
	"errors"
	"strings"
	"time"

	"github.com/lib/pq"
)

// IsTransientDBError сообщает, что ошибка БД временная и операцию имеет смысл
// повторить.
//
// Production работает на PostgreSQL, поэтому основные коды - 40001
// (serialization_failure), 40P01 (deadlock_detected) и 55P03
// (lock_not_available). Текстовые проверки "database is locked"/"busy"
// оставлены для sqlite-режима, который используется в тестах и локальной
// разработке (в проде их не бывает).
//
// 2026-12-06, п.4.1 анализа параллельного импорта: раньше ретраи срабатывали
// только по тексту sqlite ("database is locked"), то есть на PostgreSQL их
// фактически не было - deadlock/сериализация теряли строки в пакетных записях
// метрик и Zabbix.
func IsTransientDBError(err error) bool {
	if err == nil {
		return false
	}
	var pe *pq.Error
	if errors.As(err, &pe) {
		switch string(pe.Code) {
		case "40001", "40P01", "55P03":
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database is busy") ||
		strings.Contains(msg, "deadlock detected") ||
		strings.Contains(msg, "could not serialize access")
}

// RetryDB повторяет fn до attempts раз, если ошибка временная
// (IsTransientDBError), с линейно растущей паузой 100/200/300 мс.
// Возвращает последнюю ошибку, если попытки исчерпаны.
func RetryDB(attempts int, fn func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		err = fn()
		if err == nil || !IsTransientDBError(err) {
			return err
		}
		if attempt < attempts {
			time.Sleep(time.Duration(attempt) * 100 * time.Millisecond)
		}
	}
	return err
}
