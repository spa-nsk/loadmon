package controllers

import (
	"testing"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"

	"loadmon/models"
)

func TestITSystemLookupAndDisplayName(t *testing.T) {
	catalog := []models.ItSystemRecord{
		{ObjectKey: "CMDB-1", Key: "OLD-1", Label: "Система по Label"},
		{ObjectKey: "CMDB-2", Key: "OLD-2", FullName: "Система по FullName"},
		{ObjectKey: "CMDB-3", Key: "OLD-3", Name: "Система по Name"},
	}
	itByKey := itSystemLookupMap(catalog)

	cases := []struct {
		key      string
		wantName string
		wantOK   bool
	}{
		{"CMDB-1", "Система по Label", true},
		{" cmdb-1 ", "Система по Label", true},
		{"OLD-2", "Система по FullName", true},
		{"old-3", "Система по Name", true},
		{"CMDB-404", "", false},
	}
	for _, tc := range cases {
		it, ok := findITSystemRecord(itByKey, tc.key)
		if ok != tc.wantOK {
			t.Fatalf("findITSystemRecord(%q) ok=%v, ожидалось %v", tc.key, ok, tc.wantOK)
		}
		if !ok {
			continue
		}
		if got := itSystemDisplayName(it, tc.key); got != tc.wantName {
			t.Fatalf("itSystemDisplayName(%q)=%q, ожидалось %q", tc.key, got, tc.wantName)
		}
	}
	if got := itSystemDisplayName(models.ItSystemRecord{}, "CMDB-404"); got != "CMDB-404" {
		t.Fatalf("fallback name=%q, ожидался код", got)
	}
}

func TestLoadRelatedITSystemRowsResolvesNames(t *testing.T) {
	const alias = "relateditsystemnames"
	orm.RegisterModel(new(models.ServerITSystems))
	if err := orm.RegisterDataBase(alias, "sqlite3", "file:relateditsystemnames?mode=memory&cache=shared"); err != nil {
		t.Fatalf("RegisterDataBase: %v", err)
	}
	o := orm.NewOrmUsingDB(alias)
	if _, err := o.Raw("CREATE TABLE server_it_systems (id INTEGER PRIMARY KEY AUTOINCREMENT, server_id INTEGER, group_flag BOOLEAN, i_t_system_key TEXT)").Exec(); err != nil {
		t.Fatalf("CREATE TABLE: %v", err)
	}
	if _, err := o.Raw("INSERT INTO server_it_systems (server_id, group_flag, i_t_system_key) VALUES (1, 0, 'CMDB-1'), (1, 0, 'OLD-2'), (1, 0, 'CMDB-404'), (1, 1, 'GRP')").Exec(); err != nil {
		t.Fatalf("INSERT: %v", err)
	}
	itSystems := []models.ItSystemRecord{
		{ObjectKey: "CMDB-1", Label: "Система по Label"},
		{ObjectKey: "CMDB-2", Key: "OLD-2", FullName: "Система по FullName"},
	}
	groups := []models.ITSystemGroups{{ITSystemGroupKey: "GRP", GroupName: "Группа"}}
	rows, err := loadRelatedITSystemRows(o, 1, itSystems, groups)
	if err != nil {
		t.Fatalf("loadRelatedITSystemRows: %v", err)
	}
	got := map[string]relatedITSystemRow{}
	for _, row := range rows {
		got[row.ITSystemKey] = row
	}
	if got["CMDB-1"].Name != "Система по Label" {
		t.Fatalf("CMDB-1 name=%q", got["CMDB-1"].Name)
	}
	if got["OLD-2"].Name != "Система по FullName" {
		t.Fatalf("OLD-2 name=%q", got["OLD-2"].Name)
	}
	if got["CMDB-404"].Name != "CMDB-404" {
		t.Fatalf("неизвестный код должен показываться как есть, получено %q", got["CMDB-404"].Name)
	}
	if got["GRP"].Name != "Группа" {
		t.Fatalf("GRP name=%q", got["GRP"].Name)
	}
}
