package controllers

import (
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

const view2EmptyFilterValue = "Не заполнено"

// view2ITSystemEmptyValue — прежнее имя специального значения для фильтра
// «ИТ система»; оставлено для совместимости шаблонов/кода.
const view2ITSystemEmptyValue = view2EmptyFilterValue

func view2IsEmptyFilterValue(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), view2EmptyFilterValue)
}

// view2EmptyFieldCondition — поле считается незаполненным как для пустой
// строки, так и для NULL (часть текстовых полей сервера nullable).
func view2EmptyFieldCondition(field string) *orm.Condition {
	return orm.NewCondition().
		Or(field+"__isnull", true).
		Or(field+"__eq", "")
}

// applyView2EmptyableTextFilter — фильтр по одному текстовому полю.
// Пустое значение — без фильтра, «Не заполнено» — пустые/ NULL значения,
// иначе — поиск подстроки без учёта регистра средствами СУБД.
func applyView2EmptyableTextFilter(cond *orm.Condition, field, value string) *orm.Condition {
	value = strings.TrimSpace(value)
	if value == "" {
		return cond
	}
	if view2IsEmptyFilterValue(value) {
		return cond.AndCond(view2EmptyFieldCondition(field))
	}
	return cond.And(field+"__icontains", value)
}

// applyView2EmptyableMultiTextFilter — фильтр по списку значений через ';'
// (OR по вхождениям), как у «Ответственный». Специальное значение
// «Не заполнено» ищет пустые поля.
func applyView2EmptyableMultiTextFilter(cond *orm.Condition, field, value string) *orm.Condition {
	value = strings.TrimSpace(value)
	if value == "" {
		return cond
	}
	if view2IsEmptyFilterValue(value) {
		return cond.AndCond(view2EmptyFieldCondition(field))
	}
	parts := make([]string, 0)
	for _, raw := range strings.Split(value, ";") {
		if s := strings.TrimSpace(raw); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return cond
	}
	sub := orm.NewCondition()
	for _, s := range parts {
		sub = sub.Or(field+"__icontains", s)
	}
	return cond.AndCond(sub)
}

// applyView2EmptyableOSFilter сохраняет прежнее поведение ОС: фрагменты
// через ';' объединяются по AND; «Не заполнено», «не указано» и «-» ищут
// пустую ОС.
func applyView2EmptyableOSFilter(cond *orm.Condition, value string) *orm.Condition {
	value = strings.TrimSpace(value)
	if value == "" {
		return cond
	}
	if view2IsEmptyFilterValue(value) || strings.EqualFold(value, "не указано") || value == "-" {
		return cond.AndCond(view2EmptyFieldCondition("OS"))
	}
	parts := make([]string, 0)
	for _, raw := range strings.Split(value, ";") {
		if s := strings.TrimSpace(raw); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return cond
	}
	sub := orm.NewCondition()
	for _, s := range parts {
		sub = sub.And("OS__icontains", s)
	}
	return cond.AndCond(sub)
}
