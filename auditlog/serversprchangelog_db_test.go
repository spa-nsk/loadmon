package auditlog

import (
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"
)

var (
	dbOnce    sync.Once
	dbOnceErr error
)

// setupDB поднимает in-memory sqlite с таблицей журнала. RunSyncdb на модели
// ServerSprEventLog в sqlite возвращает "index ... already exists" - таблицы
// при этом созданы, ошибку игнорируем (см. serverlinks/import_test.go).
func setupDB(t *testing.T) orm.Ormer {
	t.Helper()
	dbOnce.Do(func() {
		orm.RegisterModel(new(models.ServerSprEventLog), new(models.AuthUser))
		if err := orm.RegisterDataBase("default", "sqlite3", "file:auditlogtest?mode=memory&cache=shared"); err != nil {
			dbOnceErr = err
			return
		}
		if err := orm.RunSyncdb("default", true, false); err != nil && !strings.Contains(err.Error(), "already exists") {
			dbOnceErr = err
		}
	})
	if dbOnceErr != nil {
		t.Fatalf("инициализация тестовой БД: %v", dbOnceErr)
	}
	o := orm.NewOrm()
	if _, err := o.Raw("DELETE FROM server_spr_event_log").Exec(); err != nil {
		t.Fatalf("очистка: %v", err)
	}
	return o
}

// TestLogServerSprRecordChangeLongValues: длинные значения (например, Support
// со списком всех ответственных) не должны превышать размеры колонок журнала —
// PostgreSQL на varchar(512) возвращает "value too long for type character
// varying(512)" и запись истории не создаётся (2026-12-04).
func TestLogServerSprRecordChangeLongValues(t *testing.T) {
	o := setupDB(t)

	long := strings.Repeat("Касаев Евгений Иванович (CMDB-312224); ", 200) // ~7600 символов
	before := &models.ServerSprRecords{Id: 1, Name: "S-N5K1-1CBOR14"}
	after := &models.ServerSprRecords{
		Id:      1,
		Name:    "S-N5K1-1CBOR14",
		Support: long,
	}
	// Инициализируем отслеживаемые строковые поля одинаковыми значениями,
	// чтобы отличался только Support.
	after.IPAddress, after.OS, after.Role = before.IPAddress, before.OS, before.Role

	LogServerSprRecordChange(o, before, after)

	var entries []models.ServerSprEventLog
	if _, err := o.QueryTable(new(models.ServerSprEventLog)).All(&entries); err != nil {
		t.Fatalf("чтение журнала: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("ожидалась 1 запись журнала, получено %d: %+v", len(entries), entries)
	}
	e := entries[0]
	if e.FieldName != "Support" {
		t.Fatalf("поле %q, ожидалось Support", e.FieldName)
	}
	if utf8.RuneCountInString(e.NewValue) > serverSprEventLogValueMax {
		t.Fatalf("NewValue длиной %d рун превышает лимит %d", utf8.RuneCountInString(e.NewValue), serverSprEventLogValueMax)
	}
	if !strings.HasSuffix(e.NewValue, "…") {
		t.Fatalf("длинное значение должно быть обрезано с многоточием")
	}
	if utf8.RuneCountInString(e.Message) > serverSprEventLogMessageMax {
		t.Fatalf("Message длиной %d рун превышает лимит %d", utf8.RuneCountInString(e.Message), serverSprEventLogMessageMax)
	}
	if e.Key != "S-N5K1-1CBOR14" {
		t.Fatalf("Key = %q", e.Key)
	}
}
