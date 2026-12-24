package storagepower

import (
	"context"
	"math"
	"testing"
	"time"

	"loadmon/models"
)

func TestSupported(t *testing.T) {
	if !Supported(apiUnity) || !Supported(apiDorado) || !Supported(apiOceanStor) {
		t.Fatal("Unity/Dorado/OceanStor должны поддерживаться")
	}
	if Supported(1) || Supported(0) {
		t.Fatal("неизвестный ApiType не должен поддерживаться")
	}
}

func TestDayStart(t *testing.T) {
	loc := time.FixedZone("T", 3*3600)
	in := time.Date(2026, 12, 24, 15, 42, 10, 123, loc)
	got := dayStart(in)
	want := time.Date(2026, 12, 24, 0, 0, 0, 0, loc)
	if !got.Equal(want) || got.Location() != loc {
		t.Fatalf("dayStart=%v, ожидали %v", got, want)
	}
}

func TestAggregate(t *testing.T) {
	day := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	t1 := day.Add(10 * time.Minute)
	t2 := day.Add(20 * time.Minute)
	rec := aggregate(7, day, []*models.StoragePowerMetric{
		{StorageSystemsId: 7, CollectedAt: t1, Watts: 600},
		{StorageSystemsId: 7, CollectedAt: t2, Watts: 1200},
	})
	if rec.StorageSystemsId != 7 || rec.PerfCount != 2 || !rec.Date.Equal(day) {
		t.Fatalf("метаданные записи: %+v", rec)
	}
	if rec.WattsMax != 1200 || rec.WattsMin != 600 || rec.WattsAvg != 900 {
		t.Fatalf("max/min/avg=%v/%v/%v", rec.WattsMax, rec.WattsMin, rec.WattsAvg)
	}
	if !rec.WattsMaxTime.Equal(t2) || !rec.WattsMinTime.Equal(t1) {
		t.Fatalf("время минимума/максимума: %v / %v", rec.WattsMinTime, rec.WattsMaxTime)
	}
	if math.Abs(rec.EnergyKWh-0.03) > 1e-12 {
		t.Fatalf("EnergyKWh=%v, ожидали 0.03", rec.EnergyKWh)
	}
}

func TestCollectOneErrors(t *testing.T) {
	if _, err := CollectOne(context.Background(), nil); err == nil {
		t.Fatal("nil СХД должна возвращать ошибку")
	}
	if _, err := CollectOne(context.Background(), &models.StorageSystems{ApiType: 999}); err == nil {
		t.Fatal("неподдерживаемый ApiType должен возвращать ошибку")
	}
	if _, err := safeWatts(context.Background(), nil); err == nil {
		t.Fatal("паника при nil СХД должна перехватываться safeWatts")
	}
}
