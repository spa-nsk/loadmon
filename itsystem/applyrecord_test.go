package itsystem

import (
	"encoding/json"
	"errors"
	"testing"

	"loadmon/models"
)

func testItsystemAttrs(t *testing.T) []ObjAttr {
	t.Helper()
	raw := `[
		{"objectTypeAttribute":{"name":"Business-owner"},"objectAttributeValues":[{"displayValue":"Иван","referencedType":true,"searchValue":"OWNER-1"}]},
		{"objectTypeAttribute":{"name":"IT-owner"},"objectAttributeValues":[{"displayValue":"Пётр"}]},
		{"objectTypeAttribute":{"name":"Support"},"objectAttributeValues":[{"displayValue":"Служба поддержки"}]},
		{"objectTypeAttribute":{"name":"Support team"},"objectAttributeValues":[{"displayValue":"Team A"}]},
		{"objectTypeAttribute":{"name":"System type"},"objectAttributeValues":[{"displayValue":"Бизнес"}]}
	]`
	var attrs []ObjAttr
	if err := json.Unmarshal([]byte(raw), &attrs); err != nil {
		t.Fatalf("json attrs: %v", err)
	}
	return attrs
}

func TestGetAttributes(t *testing.T) {
	attrs := testItsystemAttrs(t)
	if got := GetAttributes(attrs, "Business-owner"); got != "Иван (OWNER-1);" {
		t.Fatalf("Business-owner=%q", got)
	}
	if got := GetAttributes(attrs, "IT-owner"); got != "Пётр" {
		t.Fatalf("IT-owner=%q", got)
	}
	if got := GetAttributes(attrs, "Support"); got != "Служба поддержки" {
		t.Fatalf("Support=%q", got)
	}
	if got := GetAttributes(attrs, "Нет такого"); got != "" {
		t.Fatalf("отсутствующий атрибут=%q", got)
	}
	if GetITOwner(attrs) != "" || GetStatus(attrs) != "" {
		t.Fatal("GetITOwner/GetStatus должны возвращать пустую строку")
	}
	if got := GetBusinessOwner(attrs); got != "Иван (OWNER-1);" {
		t.Fatalf("GetBusinessOwner=%q", got)
	}
	if got := GetSupport(attrs); got != "Служба поддержки" {
		t.Fatalf("GetSupport=%q", got)
	}
}

func TestApplyToServerSprRecord(t *testing.T) {
	attrs := testItsystemAttrs(t)
	record := models.ServerSprRecords{BusinessOwner: "старый", ITOwner: "старый"}
	sys := models.ItSystemRecord{
		LevelCriticality: "Критические для бизнеса (Critical)",
		IsMonitored:      true,
		IsBackuped:       false,
	}
	ApplyToServerSprRecord(&record, sys, attrs, nil)
	if record.CriticalLevel != 2 || record.Monitoring != 1 || record.Backuped != 2 {
		t.Fatalf("статусы перенесены неверно: %+v", record)
	}
	if record.BusinessOwner != "Иван (OWNER-1);" || record.ITOwner != "Пётр" || record.Owner != "Пётр" {
		t.Fatalf("владельцы перенесены неверно: %+v", record)
	}
	if record.Support != "Служба поддержки" || record.SupportTeam != "Team A" || record.SystemType != "Бизнес" {
		t.Fatalf("атрибуты перенесены неверно: %+v", record)
	}
}

func TestApplyToServerSprRecordKeepsOwnersOnJiraError(t *testing.T) {
	record := models.ServerSprRecords{BusinessOwner: "сохранено", ITOwner: "сохранено"}
	sys := models.ItSystemRecord{LevelCriticality: "Критически важные (Vital)", IsMonitored: true, IsBackuped: true}
	ApplyToServerSprRecord(&record, sys, nil, errors.New("Jira недоступна"))
	if record.BusinessOwner != "сохранено" || record.ITOwner != "сохранено" {
		t.Fatalf("при ошибке Jira владельцы не должны затираться: %+v", record)
	}
	if record.CriticalLevel != 1 || record.Monitoring != 1 || record.Backuped != 1 {
		t.Fatalf("поля ИТ-системы должны примениться: %+v", record)
	}
	ApplyToServerSprRecord(nil, sys, nil, nil)
}
