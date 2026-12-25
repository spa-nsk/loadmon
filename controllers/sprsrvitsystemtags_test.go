package controllers

import (
	"strings"
	"testing"

	vsphere "loadmon/vspheremetrics"
)

func TestFilterITSystemTagRows(t *testing.T) {
	rows := []ITSystemTagRow{
		{Key: "ITSM-0001", Name: "Система продаж", Tags: []ITSystemTagInfo{{Name: "PROD", CategoryName: "Среда"}}, ObjectCount: 2},
		{Key: "ITSM-0002", Name: "Система HR", Tags: []ITSystemTagInfo{{Name: "TEST", CategoryName: "Среда"}}},
		{Key: "ITSM-0003", Name: "Без тегов"},
	}
	cases := []struct {
		name string
		f    ITSystemTagFilter
		want []string
	}{
		{"все", ITSystemTagFilter{}, []string{"ITSM-0001", "ITSM-0002", "ITSM-0003"}},
		{"код", ITSystemTagFilter{Code: "0002"}, []string{"ITSM-0002"}},
		{"наименование", ITSystemTagFilter{Name: "продаж"}, []string{"ITSM-0001"}},
		{"тег", ITSystemTagFilter{Tag: "prod"}, []string{"ITSM-0001"}},
		{"категория", ITSystemTagFilter{Category: "среда"}, []string{"ITSM-0001", "ITSM-0002"}},
		{"тег и категория на одном теге", ITSystemTagFilter{Tag: "prod", Category: "среда"}, []string{"ITSM-0001"}},
		{"тег и категория не совпадают", ITSystemTagFilter{Tag: "prod", Category: "нет"}, nil},
		{"без тегов", ITSystemTagFilter{WithoutTags: true}, []string{"ITSM-0003"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := filterITSystemTagRows(rows, tc.f)
			keys := make([]string, 0, len(got))
			for i := range got {
				keys = append(keys, got[i].Key)
			}
			if strings.Join(keys, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("keys=%v want %v", keys, tc.want)
			}
		})
	}
}

func TestITSystemTagExportTable(t *testing.T) {
	rows := []ITSystemTagRow{
		{Key: "ITSM-0001", Name: "Система", TagsText: "PROD, TEST", ObjectCount: 3},
		{Key: "ITSM-0002", Name: "Без тегов", ObjectCount: 0},
	}
	header, data := itSystemTagExportTable(rows)
	if got := strings.Join(header, "|"); got != "Код ИТ системы|Наименование ИТ системы|Набор тегов|Объектов с тегами" {
		t.Fatalf("header=%q", got)
	}
	if len(data) != 2 || len(data[0]) != 4 || data[0][2] != "PROD, TEST" || data[1][2] != "—" {
		t.Fatalf("unexpected data: %#v", data)
	}
}

func TestAddITSystemTagObjectDedupAndSort(t *testing.T) {
	acc := map[string]*itSystemTagAccum{
		"ITSM-0001": {
			row:     &ITSystemTagRow{Key: "ITSM-0001", Name: "Система"},
			tags:    map[string]ITSystemTagInfo{},
			objects: map[string]bool{},
		},
	}
	systems := map[string]bool{"ITSM-0001": true}
	addITSystemTagObject(acc, itSystemTaggedObject{
		Kind: "vm", Key: "vc/dc/cl/vm1", Name: "vm1", System: systems,
		Tags: []vsphere.TagInfo{
			{ID: "t1", Name: "PROD", CategoryName: "Среда"},
			{ID: "t2", Name: "A", CategoryName: "Среда"},
			{ID: "t1", Name: "PROD", CategoryName: "Среда"},
		},
	})
	addITSystemTagObject(acc, itSystemTaggedObject{
		Kind: "host", Key: "vc/host1", Name: "host1", System: systems,
		Tags: []vsphere.TagInfo{{ID: "t1", Name: "PROD", CategoryName: "Среда"}},
	})
	rows := sortedITSystemTagRows(acc)
	if len(rows) != 1 {
		t.Fatalf("rows=%d", len(rows))
	}
	if rows[0].TagsText != "A, PROD" {
		t.Fatalf("tags=%q", rows[0].TagsText)
	}
	if rows[0].ObjectCount != 2 {
		t.Fatalf("objects=%d want 2", rows[0].ObjectCount)
	}
}

func TestNormalizeITSystemTagKey(t *testing.T) {
	if got := normalizeITSystemTagKey(" VC01 ", "DC", "CL", "VM"); got != "vc01/dc/cl/vm" {
		t.Fatalf("got %q", got)
	}
}
