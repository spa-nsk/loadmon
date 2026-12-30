package controllers

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

// view2ServerTypeDef — вариант фильтра «Тип сервера» на /sprsrv/view2.
// Значение 4 — псевдо-тип: аппаратный сервер (type=0) с ZabbixHostId > 0.
type view2ServerTypeDef struct {
	Value int
	Label string
}

var view2ServerTypeDefs = []view2ServerTypeDef{
	{Value: 0, Label: "Аппаратный сервер"},
	{Value: 1, Label: "Виртуальная машина"},
	{Value: 2, Label: "Гипервизор VMWARE"},
	{Value: 3, Label: "Сервер во внешнем облаке"},
	{Value: 4, Label: "Аппаратный сервер в Zabbix"},
}

// view2ServerTypeOption — строка выпадающего списка с признаком отметки.
type view2ServerTypeOption struct {
	Value   int
	Label   string
	Checked bool
}

func view2AllServerTypes() []int {
	out := make([]int, 0, len(view2ServerTypeDefs))
	for _, d := range view2ServerTypeDefs {
		out = append(out, d.Value)
	}
	return out
}

func view2ServerTypeValid(value int) bool {
	for _, d := range view2ServerTypeDefs {
		if d.Value == value {
			return true
		}
	}
	return false
}

// normalizeView2ServerTypes оставляет только известные значения, убирает
// дубликаты и сортирует по порядку вариантов формы. Пустой срез означает
// «ни один тип не выбран»; полный срез (все пять типов) — «Все».
func normalizeView2ServerTypes(values []int) []int {
	selected := make(map[int]bool, len(values))
	for _, v := range values {
		if view2ServerTypeValid(v) {
			selected[v] = true
		}
	}
	out := make([]int, 0, len(selected))
	for _, d := range view2ServerTypeDefs {
		if selected[d.Value] {
			out = append(out, d.Value)
		}
	}
	return out
}

func parseView2ServerTypes(values []string) []int {
	parsed := make([]int, 0, len(values))
	for _, raw := range values {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if raw == "999" {
			return view2AllServerTypes()
		}
		v, err := strconv.Atoi(raw)
		if err == nil {
			parsed = append(parsed, v)
		}
	}
	return normalizeView2ServerTypes(parsed)
}

// view2ServerTypeData формирует параметры шаблона и подпись поля для
// выбранного набора типов.
func view2ServerTypeData(selected []int) (options []view2ServerTypeOption, allChecked bool, fieldText, fieldTitle string) {
	selected = normalizeView2ServerTypes(selected)
	selectedSet := make(map[int]bool, len(selected))
	for _, v := range selected {
		selectedSet[v] = true
	}
	options = make([]view2ServerTypeOption, 0, len(view2ServerTypeDefs))
	labels := make([]string, 0, len(selected))
	for _, d := range view2ServerTypeDefs {
		checked := selectedSet[d.Value]
		options = append(options, view2ServerTypeOption{Value: d.Value, Label: d.Label, Checked: checked})
		if checked {
			labels = append(labels, d.Label)
		}
	}
	allChecked = len(selected) == len(view2ServerTypeDefs)
	switch {
	case allChecked:
		fieldText = "Все"
		fieldTitle = "Все типы серверов"
	case len(selected) == 0:
		fieldText = "Не выбрано"
		fieldTitle = "Типы не выбраны"
	default:
		fieldText = fmt.Sprintf("Выбрано: %d", len(selected))
		fieldTitle = strings.Join(labels, ", ")
	}
	return
}

// applyView2ServerTypeFilter добавляет к условию выбранные типы серверов.
// «Все» — фильтр не применяется; пустой выбор — заведомо пустая выборка.
// Тип 4 проверяется как type=0 AND ZabbixHostId>0.
func applyView2ServerTypeFilter(cond *orm.Condition, selected []int) *orm.Condition {
	selected = normalizeView2ServerTypes(selected)
	if len(selected) == 0 {
		return cond.And("Id", int64(-1))
	}
	if len(selected) == len(view2ServerTypeDefs) {
		return cond
	}
	// Детерминированный порядок условий.
	sort.Ints(selected)
	typeCond := orm.NewCondition()
	for _, v := range selected {
		var sub *orm.Condition
		if v == 4 {
			sub = orm.NewCondition().And("type", 0).And("ZabbixHostId__gt", 0)
		} else {
			sub = orm.NewCondition().And("type", v)
		}
		typeCond = typeCond.OrCond(sub)
	}
	return cond.AndCond(typeCond)
}
