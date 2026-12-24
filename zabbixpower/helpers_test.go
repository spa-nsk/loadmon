package zabbixpower

import (
	"math"
	"testing"
	"time"

	"loadmon/models"
)

func TestFirstLabelAndStripIlo(t *testing.T) {
	if got := firstLabel("ILO-Node.Example.COM"); got != "ilo-node" {
		t.Fatalf("firstLabel=%q", got)
	}
	if got := firstLabel("10.0.0.1"); got != "10.0.0.1" {
		t.Fatalf("IP должен оставаться как есть: %q", got)
	}
	if got := firstLabel("  Host  "); got != "host" {
		t.Fatalf("firstLabel=%q", got)
	}
	if got := stripIlo("ilo-db01"); got != "db01" {
		t.Fatalf("stripIlo(prefix)=%q", got)
	}
	if got := stripIlo("db01-ilo"); got != "db01" {
		t.Fatalf("stripIlo(suffix)=%q", got)
	}
}

func TestMatcher(t *testing.T) {
	m := &matcher{
		byMp: map[string]int64{"ilo-node": 5},
		byName: map[string][]sprRef{
			"db01": {
				{id: 2, stat: 0, typ: 0, hwLinked: false},
				{id: 1, stat: models.ServerSprStatUsed, typ: 1, hwLinked: true},
				{id: 3, stat: models.ServerSprStatUsed, typ: 0, hwLinked: false},
			},
		},
	}
	if id, ok := m.match("ILO-Node.Example.COM", ""); !ok || id != 5 {
		t.Fatalf("совпадение по MpHostName: id=%d ok=%v", id, ok)
	}
	if id, ok := m.match("ILO-DB01.global.bcs", ""); !ok || id != 3 {
		t.Fatalf("совпадение по имени после stripIlo: id=%d ok=%v", id, ok)
	}
	if _, ok := m.match("unknown.example", ""); ok {
		t.Fatal("неизвестный хост не должен находиться")
	}
}

func TestAggregateAndDayStart(t *testing.T) {
	loc := time.FixedZone("T", 3*3600)
	day := time.Date(2026, 12, 24, 0, 0, 0, 0, loc)
	t1 := day.Add(5 * time.Minute)
	t2 := day.Add(6 * time.Minute)
	rec := aggregate(9, day, []*models.ServerPowerMetric{
		{ServerId: 9, CollectedAt: t1, Watts: 300},
		{ServerId: 9, CollectedAt: t2, Watts: 500},
	})
	if rec.ServerId != 9 || rec.PerfCount != 2 || rec.WattsAvg != 400 || rec.WattsMax != 500 || rec.WattsMin != 300 {
		t.Fatalf("агрегация мощности: %+v", rec)
	}
	if math.Abs(rec.EnergyKWh-0.013333333333333334) > 1e-12 {
		t.Fatalf("EnergyKWh=%v", rec.EnergyKWh)
	}
	if got := dayStart(day.Add(17 * time.Hour)); !got.Equal(day) || got.Location() != loc {
		t.Fatalf("dayStart=%v, ожидали %v", got, day)
	}
}
