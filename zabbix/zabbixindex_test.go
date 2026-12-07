package zabbix

import (
	"strings"
	"testing"

	"loadmon/models"
)

// TestZabbixServerIndexMatch: точное совпадение FQDN/имени/короткого имени,
// дедупликация и нечёткий fallback (4.4, 2026-12-06).
func TestZabbixServerIndexMatch(t *testing.T) {
	srv := func(id int64, name, fqdn string, active int) *models.ServerSprRecords {
		return &models.ServerSprRecords{Id: id, Name: name, NameFQDN: fqdn, Active: active}
	}
	idx := &zabbixServerIndex{
		all: []*models.ServerSprRecords{
			srv(1, "srv-01", "srv-01.example.local", 1),
			srv(2, "db-01", "db-01.other.local", 0),
			srv(3, "web-01", "web-01.example.local", 1),
		},
		byName: map[string][]*models.ServerSprRecords{},
		byFQDN: map[string][]*models.ServerSprRecords{},
	}

	// Строим индексы так же, как buildZabbixServerIndex (без БД).
	for _, r := range idx.all {
		if k := zabbixNormKey(r.Name); k != "" {
			idx.byName[k] = append(idx.byName[k], r)
			if s := zabbixNormKey(r.Name); s != "" {
				short := s
				if i := strings.IndexByte(s, '.'); i >= 0 {
					short = s[:i]
				}
				if idx.byShort == nil {
					idx.byShort = map[string][]*models.ServerSprRecords{}
				}
				idx.byShort[short] = append(idx.byShort[short], r)
			}
		}
		if k := zabbixNormKey(r.NameFQDN); k != "" {
			idx.byFQDN[k] = append(idx.byFQDN[k], r)
		}
	}

	if got := idx.match(Host{Host: "srv-01.example.local", Name: "srv-01"}); len(got) != 1 || got[0].Id != 1 {
		t.Fatalf("точное FQDN: %v", got)
	}
	if got := idx.match(Host{Host: "SRV-01", Name: "SRV-01"}); len(got) != 1 || got[0].Id != 1 {
		t.Fatalf("по короткому имени (регистр): %v", got)
	}
	// Дубликат (Name и NameFQDN указывают на один сервер) не должен двоиться.
	dup := &zabbixServerIndex{
		all:     idx.all,
		byName:  idx.byName,
		byFQDN:  idx.byFQDN,
		byShort: idx.byShort,
	}
	if got := dup.match(Host{Host: "web-01.example.local", Name: "web-01"}); len(got) != 1 || got[0].Id != 3 {
		t.Fatalf("дедупликация: %v", got)
	}
	// Нечёткий fallback: короткое имя хоста содержится в имени сервера
	// (аналог прежнего Name__icontains).
	if got := idx.match(Host{Host: "srv", Name: "srv"}); len(got) != 1 || got[0].Id != 1 {
		t.Fatalf("нечёткий поиск: %v", got)
	}
}
