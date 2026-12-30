package controllers

import "testing"

func TestView2IsEmptyFilterValue(t *testing.T) {
	for _, v := range []string{"Не заполнено", " не заполнено ", "НЕ ЗАПОЛНЕНО"} {
		if !view2IsEmptyFilterValue(v) {
			t.Fatalf("значение %q должно считаться пустым фильтром", v)
		}
	}
	for _, v := range []string{"", "не заполнено полностью", "Иванов"} {
		if view2IsEmptyFilterValue(v) {
			t.Fatalf("значение %q не должно считаться пустым фильтром", v)
		}
	}
}
