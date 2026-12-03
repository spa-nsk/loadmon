package serverlinks

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"
)

var (
	dbOnce    sync.Once
	dbOnceErr error
)

// setupDB поднимает in-memory sqlite под алиасом default, регистрирует модели
// карточки сервера и журнала изменений и пересоздаёт таблицы. RunSyncdb(force)
// выполняется ОДИН раз: повторный вызов на sqlite падает на уже существующем
// индексе server_spr_event_log_time, поэтому между тестами таблицы просто
// очищаются.
func setupDB(t *testing.T) orm.Ormer {
	t.Helper()
	dbOnce.Do(func() {
		orm.RegisterModel(new(models.ServerSprRecords), new(models.ServerSprEventLog), new(models.AuthUser))
		if err := orm.RegisterDataBase("default", "sqlite3", "file:serverlinkstest?mode=memory&cache=shared"); err != nil {
			dbOnceErr = err
			return
		}
		// sqlite в beego создаёт индексы модели ServerSprEventLog (orm:"index")
		// повторно и возвращает "index ... already exists" - таблицы при этом
		// уже созданы, для теста индексы не важны, поэтому эту ошибку игнорируем.
		if err := orm.RunSyncdb("default", true, false); err != nil && !strings.Contains(err.Error(), "already exists") {
			dbOnceErr = err
		}
	})
	if dbOnceErr != nil {
		t.Fatalf("инициализация тестовой БД: %v", dbOnceErr)
	}

	o := orm.NewOrm()
	// auth_user в тестовой БД не создаётся (RunSyncdb спотыкается об индексы
	// своих моделей) - это не мешает: ResolveUserDisplayName на ошибке чтения
	// возвращает "Id=N", а проверяем мы только сам факт записи в журнал.
	for _, table := range []string{"server_spr_records", "server_spr_event_log"} {
		if _, err := o.Raw("DELETE FROM " + table).Exec(); err != nil {
			t.Fatalf("очистка %s: %v", table, err)
		}
	}
	return o
}

// seedServer вставляет карточку сервера с именем/NameFQDN и Stat=1.
func seedServer(t *testing.T, o orm.Ormer, name, nameFQDN string) int64 {
	t.Helper()
	rec := &models.ServerSprRecords{
		Name:     name,
		NameFQDN: nameFQDN,
		Stat:     models.ServerSprStatUsed,
		Active:   1,
		Time_Mfy: time.Now().Local(),
	}
	id, err := o.Insert(rec)
	if err != nil {
		t.Fatalf("Insert ServerSprRecords: %v", err)
	}
	return id
}

func getServer(t *testing.T, o orm.Ormer, id int64) models.ServerSprRecords {
	t.Helper()
	var rec models.ServerSprRecords
	if err := o.QueryTable(new(models.ServerSprRecords)).Filter("Id", id).One(&rec); err != nil {
		t.Fatalf("чтение сервера %d: %v", id, err)
	}
	return rec
}

// TestImportFileApply проверяет основной сценарий: сопоставление по Name и
// NameFQDN, запись ITSystemKey, пометку строк с отсутствующим сервером и
// журналирование изменения в server_spr_event_log.
func TestImportFileApply(t *testing.T) {
	o := setupDB(t)
	idName := seedServer(t, o, "proxy-01", "proxy-01.corp.local")
	idFQDN := seedServer(t, o, "px00006", "px00006.corp.local")

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Key", "Object Type", "Label", "Application", "CMDB ID", "Status list"},
		{"CMDB-1", "Host", "proxy-01", "Внешний публикатор", "CMDB-2281933", "В эксплуатации"},
		{"CMDB-2", "Host", "px00006.corp.local", "Внутренний публикатор", "CMDB-2281935", "В эксплуатации"},
		{"CMDB-3", "Host", "no-such-server", "Нет сервера", "CMDB-2281999", ""},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 42, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if !snap.Done {
		t.Fatal("задание не помечено завершённым")
	}
	if snap.Updated != 2 || snap.Skipped != 1 || snap.Unchanged != 0 {
		t.Fatalf("неожиданная статистика: %+v", snap)
	}

	rec := getServer(t, o, idName)
	if rec.ITSystemKey != "CMDB-2281933" {
		t.Errorf("ITSystemKey по Name = %q, ожидался CMDB-2281933", rec.ITSystemKey)
	}
	if rec.Id_User != 42 {
		t.Errorf("Id_User = %d, ожидался 42", rec.Id_User)
	}

	recFQDN := getServer(t, o, idFQDN)
	if recFQDN.ITSystemKey != "CMDB-2281935" {
		t.Errorf("ITSystemKey по NameFQDN = %q, ожидался CMDB-2281935", recFQDN.ITSystemKey)
	}

	// журнал изменений карточки: по одной записи на каждое изменённое поле
	var logs []models.ServerSprEventLog
	if _, err := o.QueryTable(new(models.ServerSprEventLog)).Filter("ServerId", idName).All(&logs); err != nil {
		t.Fatalf("чтение журнала: %v", err)
	}
	if len(logs) == 0 {
		t.Fatal("в server_spr_event_log нет записей об изменении карточки")
	}
	found := false
	for _, l := range logs {
		if l.FieldName == "ITSystemKey" && l.NewValue == "CMDB-2281933" {
			found = true
		}
	}
	if !found {
		t.Errorf("в журнале нет изменения ITSystemKey: %+v", logs)
	}

	// в отчёте строка про отсутствующий сервер объясняет причину
	var skipped *RowResult
	for i := range snap.Rows {
		if snap.Rows[i].Label == "no-such-server" {
			skipped = &snap.Rows[i]
		}
	}
	if skipped == nil || skipped.Status != StatusSkipped || skipped.Message == "" {
		t.Fatalf("нет строки отчёта о пропуске: %+v", snap.Rows)
	}
}

// TestImportFileIdempotent: повторный запуск того же файла ничего не меняет.
func TestImportFileIdempotent(t *testing.T) {
	o := setupDB(t)
	id := seedServer(t, o, "srv-idem", "")

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-idem", "CMDB-777"},
	})

	p1 := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p1); err != nil {
		t.Fatalf("первый ImportFile: %v", err)
	}
	if p1.Snapshot().Updated != 1 {
		t.Fatalf("первый запуск не обновил запись: %+v", p1.Snapshot())
	}

	p2 := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p2); err != nil {
		t.Fatalf("второй ImportFile: %v", err)
	}
	if got := p2.Snapshot(); got.Unchanged != 1 || got.Updated != 0 {
		t.Fatalf("повторный запуск должен быть без изменений: %+v", got)
	}
	if rec := getServer(t, o, id); rec.ITSystemKey != "CMDB-777" {
		t.Fatalf("ITSystemKey после повтора = %q", rec.ITSystemKey)
	}
}

// TestImportFileDryRun: в режиме проверки изменения показаны, но в БД не пишутся.
func TestImportFileDryRun(t *testing.T) {
	o := setupDB(t)
	id := seedServer(t, o, "srv-dry", "")

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-dry", "CMDB-888"},
	})

	p := &Progress{apply: false}
	if err := ImportFile(path, false, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if snap.Preview != 1 || snap.Updated != 0 {
		t.Fatalf("неожиданная статистика проверки: %+v", snap)
	}
	if rec := getServer(t, o, id); rec.ITSystemKey != "" {
		t.Fatalf("в режиме проверки ITSystemKey записан: %q", rec.ITSystemKey)
	}
}

// TestImportFileAmbiguous: две карточки с одинаковым именем - строка
// пропускается как неоднозначная, данные не меняются.
func TestImportFileAmbiguous(t *testing.T) {
	o := setupDB(t)
	seedServer(t, o, "dup-name", "")
	seedServer(t, o, "dup-name", "")

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"dup-name", "CMDB-999"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if snap.Skipped != 1 || snap.Updated != 0 {
		t.Fatalf("неоднозначное имя должно пропускаться: %+v", snap)
	}
	if len(snap.Rows) != 1 || snap.Rows[0].Message == "" {
		t.Fatalf("нет пояснения причины пропуска: %+v", snap.Rows)
	}
}

// TestChangedFields: сравнение полей для колонки "Изменённые поля".
func TestChangedFields(t *testing.T) {
	before := &models.ServerSprRecords{ITSystemKey: "CMDB-1", CriticalLevel: 3, Monitoring: 2}
	after := &models.ServerSprRecords{ITSystemKey: "CMDB-2", CriticalLevel: 1, Monitoring: 2}
	got := changedFields(before, after)
	if len(got) != 2 || got[0] != "ИТ система" || got[1] != "Критичность" {
		t.Fatalf("changedFields = %v", got)
	}
}

// TestStartImport: асинхронное задание регистрируется и доходит до завершения.
func TestStartImport(t *testing.T) {
	setupDB(t)

	// ImportFile внутри StartImport читает importDir+"/"+jobId, поэтому кладём
	// тестовый файл именно в ./import (как это делает HTTP-хендлер).
	if err := os.MkdirAll(importDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	jobId := "test_async_links.xlsx"
	src := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"nobody", "CMDB-1"},
	})
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	dst := filepath.Join(importDir, jobId)
	if err := os.WriteFile(dst, data, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	defer os.Remove(dst)

	StartImport(jobId, false, 0)
	job, ok := GetJob(jobId)
	if !ok {
		t.Fatal("задание не зарегистрировано")
	}
	for i := 0; i < 200; i++ {
		if job.Snapshot().Done {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("задание не завершилось: %+v", job.Snapshot())
}
