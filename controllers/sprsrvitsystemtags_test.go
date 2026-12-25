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

func TestFilterITSystemTagDetails(t *testing.T) {
	rows := []ITSystemTagDetailRow{
		{ITSystemKey: "ITSM-0001", ITSystemName: "Система", ObjectKind: "vm", ObjectKindLabel: "ВМ", ObjectKey: "vc/dc/cl/vm1", ObjectName: "vm1", TagName: "PROD", CategoryName: "Среда"},
		{ITSystemKey: "ITSM-0001", ITSystemName: "Система", ObjectKind: "host", ObjectKindLabel: "хост", ObjectKey: "vc/host1", ObjectName: "host1", TagName: "TEST", CategoryName: "Среда"},
	}
	cases := []struct {
		name string
		f    ITSystemTagFilter
		want int
	}{
		{"все", ITSystemTagFilter{}, 2},
		{"объект", ITSystemTagFilter{Object: "vm1"}, 1},
		{"тип", ITSystemTagFilter{ObjectKind: "host"}, 1},
		{"тег", ITSystemTagFilter{Tag: "prod"}, 1},
		{"категория", ITSystemTagFilter{Category: "среда"}, 2},
		{"тег и категория", ITSystemTagFilter{Tag: "test", Category: "среда"}, 1},
		{"без тегов недоступно", ITSystemTagFilter{WithoutTags: true}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := filterITSystemTagDetails(rows, tc.f); len(got) != tc.want {
				t.Fatalf("got %d want %d", len(got), tc.want)
			}
		})
	}
}

func TestBuildITSystemTagDetails(t *testing.T) {
	acc := map[string]*itSystemTagAccum{
		"ITSM-0001": {
			row:     &ITSystemTagRow{Key: "ITSM-0001", Name: "Система"},
			tags:    map[string]ITSystemTagInfo{},
			objects: map[string]bool{},
		},
	}
	objs := []itSystemTaggedObject{
		{
			Kind: "vm", Key: "vc/dc/cl/vm1", Name: "vm1", System: map[string]bool{"ITSM-0001": true},
			Tags: []vsphere.TagInfo{{ID: "t1", Name: "PROD", CategoryName: "Среда", Description: "Production"}},
		},
		{
			Kind: "host", Key: "vc/host1", Name: "host1", System: map[string]bool{"ITSM-0001": true},
			Tags: []vsphere.TagInfo{{ID: "t2", Name: "TEST", CategoryName: "Среда"}},
		},
	}
	got := buildITSystemTagDetails(objs, acc)
	if len(got) != 2 {
		t.Fatalf("rows=%d", len(got))
	}
	if got[0].ObjectKindLabel != "хост" || got[0].TagName != "TEST" {
		t.Fatalf("unexpected first row: %#v", got[0])
	}
	if got[1].ObjectKindLabel != "ВМ" || got[1].TagName != "PROD" || got[1].TagDescription != "Production" {
		t.Fatalf("unexpected second row: %#v", got[1])
	}
}

func TestITSystemTagDetailExportTable(t *testing.T) {
	rows := []ITSystemTagDetailRow{{
		ObjectName: "vm1", ObjectKindLabel: "ВМ", TagName: "PROD", CategoryName: "",
		TagDescription: "", ITSystemKey: "ITSM-0001", ITSystemName: "Система",
	}}
	header, data := itSystemTagDetailExportTable(rows)
	if len(header) != 7 || len(data) != 1 || data[0][3] != "—" || data[0][4] != "—" {
		t.Fatalf("header=%v data=%v", header, data)
	}
}
