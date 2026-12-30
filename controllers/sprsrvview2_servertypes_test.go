package controllers

import (
	"strings"
	"testing"
)

func TestParseView2ServerTypes(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{"пусто", nil, ""},
		{"один", []string{"1"}, "1"},
		{"несколько с дублем", []string{"4", "0", "4", "1"}, "0,1,4"},
		{"все по отдельности", []string{"0", "1", "2", "3", "4"}, "0,1,2,3,4"},
		{"псевдо Все", []string{"999"}, "0,1,2,3,4"},
		{"неизвестные игнорируются", []string{"-1", "7", "2"}, "2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseView2ServerTypes(tc.in)
			parts := make([]string, 0, len(got))
			for _, v := range got {
				parts = append(parts, string(rune('0'+v)))
			}
			if strings.Join(parts, ",") != tc.want {
				t.Fatalf("parse(%v)=%v, ожидалось %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestView2ServerTypeData(t *testing.T) {
	options, allChecked, text, title := view2ServerTypeData([]int{0, 1, 2, 3, 4})
	if len(options) != 5 || !allChecked || text != "Все" || title != "Все типы серверов" {
		t.Fatalf("all: options=%d all=%v text=%q title=%q", len(options), allChecked, text, title)
	}
	for _, opt := range options {
		if !opt.Checked {
			t.Fatalf("option %d должен быть отмечен", opt.Value)
		}
	}

	options, allChecked, text, title = view2ServerTypeData([]int{1, 3})
	if allChecked || text != "Выбрано: 2" || !strings.Contains(title, "Виртуальная машина") || !strings.Contains(title, "Сервер во внешнем облаке") {
		t.Fatalf("partial: all=%v text=%q title=%q", allChecked, text, title)
	}
	for _, opt := range options {
		if opt.Checked != (opt.Value == 1 || opt.Value == 3) {
			t.Fatalf("option %d checked=%v", opt.Value, opt.Checked)
		}
	}

	_, allChecked, text, title = view2ServerTypeData(nil)
	if allChecked || text != "Не выбрано" || title != "Типы не выбраны" {
		t.Fatalf("empty: all=%v text=%q title=%q", allChecked, text, title)
	}
}
