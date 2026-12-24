package itilliumimport

import (
	"strings"
	"testing"

	"loadmon/itilium"
)

func locationCheckRow(code, status, where, placement string) itilium.CURow {
	return itilium.CURow{
		Code:      itilium.LabelValue{Value: code},
		Name:      itilium.LabelValue{Value: "Тестовое оборудование"},
		Status:    itilium.LabelValue{Label: status},
		Where:     itilium.LabelValue{Value: where},
		LinksUnit: itilium.LinksUnitField{{Value: placement}},
	}
}

func hasText(parts []string, substr string) bool {
	for _, p := range parts {
		if strings.Contains(p, substr) {
			return true
		}
	}
	return false
}

func TestAnalyzeCULocationValid(t *testing.T) {
	row := locationCheckRow("IT-1", "В работе (эксплуатации)",
		"Москва, ул. Тестовая, 1 | 1 | 101 | Шкаф R1 | Unit 10-12", "R1 | 10-12")
	out := analyzeCULocationRow(itilium.CUClassServers, row, nil)
	if out.Skipped || len(out.Errors) > 0 || len(out.Warnings) > 0 {
		t.Fatalf("корректная строка: skipped=%v errors=%v warnings=%v", out.Skipped, out.Errors, out.Warnings)
	}
}

func TestAnalyzeCULocationMismatch(t *testing.T) {
	row := locationCheckRow("IT-2", "В работе (эксплуатации)",
		"Москва, ул. Тестовая, 1 | 1 | 101 | Шкаф R1 | Unit 10-12", "R2 | 1-2")
	out := analyzeCULocationRow(itilium.CUClassServers, row, nil)
	if !hasText(out.Errors, "шкаф") || !hasText(out.Errors, "юниты") {
		t.Fatalf("ожидались ошибки несовпадения шкафа и юнитов: %v", out.Errors)
	}
}

func TestAnalyzeCULocationMissingFields(t *testing.T) {
	row := locationCheckRow("IT-3", "В работе (эксплуатации)", "", "R1 | 1-2")
	out := analyzeCULocationRow(itilium.CUClassServers, row, nil)
	if !hasText(out.Errors, "Местоположение") {
		t.Fatalf("ожидалась ошибка пустого Местоположения: %v", out.Errors)
	}
	row = locationCheckRow("IT-4", "В работе (эксплуатации)",
		"Москва, ул. Тестовая, 1 | 1 | 101 | Шкаф R1 | Unit 10-12", "")
	out = analyzeCULocationRow(itilium.CUClassServers, row, nil)
	if !hasText(out.Warnings, "Размещение") || len(out.Errors) > 0 {
		t.Fatalf("ожидалось предупреждение о пустом Размещении: errors=%v warnings=%v", out.Errors, out.Warnings)
	}
}

func TestAnalyzeCULocationSkippedForWrittenOff(t *testing.T) {
	row := locationCheckRow("IT-5", "Списан", "", "")
	out := analyzeCULocationRow(itilium.CUClassServers, row, nil)
	if !out.Skipped || len(out.Errors) > 0 || len(out.Warnings) > 0 {
		t.Fatalf("списанное оборудование должно пропускаться: %+v", out)
	}
}

func TestAnalyzeCULocationStorageMultipleSegments(t *testing.T) {
	row := locationCheckRow("ST-1", "В работе (эксплуатации)",
		"Москва, ул. Тестовая, 1 | 1 | 101 | Шкаф R1 | Unit 1-2", "R1 | 1-2, R2 | 3-4")
	out := analyzeCULocationRow(itilium.CUClassStorage, row, nil)
	if out.Skipped || len(out.Errors) > 0 {
		t.Fatalf("несколько шкафов СХД допустимы: skipped=%v errors=%v warnings=%v", out.Skipped, out.Errors, out.Warnings)
	}
}

func TestAnalyzeCULocationNonStorageMultipleSegments(t *testing.T) {
	row := locationCheckRow("IT-6", "В работе (эксплуатации)",
		"Москва, ул. Тестовая, 1 | 1 | 101", "R1 | 1-2, R2 | 3-4")
	out := analyzeCULocationRow(itilium.CUClassServers, row, nil)
	if !hasText(out.Errors, "несколько шкафов") {
		t.Fatalf("для не-СХД несколько шкафов должны быть ошибкой: %v", out.Errors)
	}
}
