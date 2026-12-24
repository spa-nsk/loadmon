package controllers

import (
	"testing"

	"loadmon/itilliumimport"
)

func TestFilterCULocationRows(t *testing.T) {
	rows := []itilliumimport.CULocationCheckRow{
		{CUClass: 145, ClassName: "IT_Серверы", Status: "В работе", Key: "IT-1", Name: "srv-1", Errors: []string{"ошибка"}},
		{CUClass: 145, ClassName: "IT_Серверы", Status: "На складе", Key: "IT-2", Name: "srv-2", Warnings: []string{"предупреждение"}},
		{CUClass: 158, ClassName: "IT_СХД", Status: "В работе", Key: "ST-1", Name: "storage-1"},
		{CUClass: 142, ClassName: "IT_Блейды", Status: "Списан", Key: "BL-1", Name: "blade-1", Skipped: true},
	}
	if got := filterCULocationRows(rows, "all", "problems", "", ""); len(got) != 2 {
		t.Fatalf("problems: %d, ожидали 2", len(got))
	}
	if got := filterCULocationRows(rows, "all", "errors", "", ""); len(got) != 1 || got[0].Key != "IT-1" {
		t.Fatalf("errors: %+v", got)
	}
	if got := filterCULocationRows(rows, "all", "warnings", "", ""); len(got) != 1 || got[0].Key != "IT-2" {
		t.Fatalf("warnings: %+v", got)
	}
	if got := filterCULocationRows(rows, "158", "all", "", ""); len(got) != 1 || got[0].Key != "ST-1" {
		t.Fatalf("class: %+v", got)
	}
	if got := filterCULocationRows(rows, "all", "skipped", "", ""); len(got) != 1 || got[0].Key != "BL-1" {
		t.Fatalf("skipped: %+v", got)
	}
	if got := filterCULocationRows(rows, "all", "all", "на складе", ""); len(got) != 1 || got[0].Key != "IT-2" {
		t.Fatalf("status: %+v", got)
	}
	if got := filterCULocationRows(rows, "all", "all", "", "storage-1"); len(got) != 1 || got[0].Key != "ST-1" {
		t.Fatalf("search: %+v", got)
	}
	if got := filterCULocationRows(rows, "all", "ok", "", ""); len(got) != 1 || got[0].Key != "ST-1" {
		t.Fatalf("ok: %+v", got)
	}
}

func TestCULocationResultLabel(t *testing.T) {
	cases := []struct {
		row  itilliumimport.CULocationCheckRow
		want string
	}{
		{itilliumimport.CULocationCheckRow{Skipped: true}, "Пропуск"},
		{itilliumimport.CULocationCheckRow{Errors: []string{"e"}}, "Ошибка"},
		{itilliumimport.CULocationCheckRow{Warnings: []string{"w"}}, "Предупреждение"},
		{itilliumimport.CULocationCheckRow{}, "OK"},
	}
	for _, tc := range cases {
		if got := cuLocationResultLabel(tc.row); got != tc.want {
			t.Errorf("label=%q, ожидали %q", got, tc.want)
		}
	}
}
