package models

import (
	"context"
	"testing"
)

// TestUpsertRowsValidation проверяет проверки аргументов UpsertRows, не
// требующие БД (4.3): пустой набор - no-op, несовпадение числа значений и
// колонок - ошибка, отсутствие ключа конфликта - ошибка.
func TestUpsertRowsValidation(t *testing.T) {
	if err := UpsertRows(context.Background(), nil, "t", []string{"a"}, []string{"a"}, []string{"a"}, nil); err != nil {
		t.Errorf("пустой набор должен быть no-op: %v", err)
	}
	if err := UpsertRows(context.Background(), nil, "t", []string{"a"}, nil, nil, [][]any{{1}}); err == nil {
		t.Error("без ключа конфликта ожидалась ошибка")
	}
	if err := UpsertRows(context.Background(), nil, "t", []string{"a"}, []string{"a"}, []string{"a"}, [][]any{{1, 2}}); err == nil {
		t.Error("несовпадение числа значений ожидалась ошибка")
	}
}
