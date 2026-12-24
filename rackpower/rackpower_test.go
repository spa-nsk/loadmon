package rackpower

import "testing"

func TestPowerGuards(t *testing.T) {
	if got := RackCabinetPowerVariantC(nil, 1); got.Avg24hW != 0 || got.Peak24hW != 0 || got.RatedMaxW != 0 {
		t.Fatalf("nil ORM/положительный id должен возвращать нулевую мощность: %+v", got)
	}
	if got := RackCabinetPowerVariantC(nil, 0); got.Avg24hW != 0 || got.Peak24hW != 0 || got.RatedMaxW != 0 {
		t.Fatalf("nil ORM/нулевой id должен возвращать нулевую мощность: %+v", got)
	}
	if got := RackCabinetPowerTotalsBatch(nil, nil); len(got) != 0 {
		t.Fatalf("пустой список шкафов: %+v", got)
	}
}
