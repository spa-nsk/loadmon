package serverlinks

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"loadmon/itsystem"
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
	// В тестах справочник ИТ-систем пуст - не ждём его загрузки 10 секунд.
	catalogWaitTimeout = 0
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
	return seedServerActive(t, o, name, nameFQDN, 1)
}

// seedServerActive - то же, но с явным ServerSprRecords.Active (1 - активен,
// 2 - выведен из эксплуатации).
func seedServerActive(t *testing.T, o orm.Ormer, name, nameFQDN string, active int) int64 {
	t.Helper()
	rec := &models.ServerSprRecords{
		Name:     name,
		NameFQDN: nameFQDN,
		Stat:     models.ServerSprStatUsed,
		Active:   active,
		Time_Mfy: time.Now().Local(),
	}
	id, err := o.Insert(rec)
	if err != nil {
		t.Fatalf("Insert ServerSprRecords: %v", err)
	}
	return id
}

// seedVM вставляет карточку виртуальной машины (Type=1) с размещением
// (Vcenter/Datacenter/Cluster) и заданным статусом Stat.
func seedVM(t *testing.T, o orm.Ormer, name, vcenter, datacenter, cluster string, active int) int64 {
	t.Helper()
	return seedVMStat(t, o, name, vcenter, datacenter, cluster, active, models.ServerSprStatUsed)
}

// seedVMStat - то же, но с явным Stat (1 - актуальная, 0 - историческая).
func seedVMStat(t *testing.T, o orm.Ormer, name, vcenter, datacenter, cluster string, active, stat int) int64 {
	t.Helper()
	rec := &models.ServerSprRecords{
		Name:       name,
		Type:       1,
		Vcenter:    vcenter,
		Datacenter: datacenter,
		Cluster:    cluster,
		Stat:       stat,
		Active:     active,
		Time_Mfy:   time.Now().Local(),
	}
	id, err := o.Insert(rec)
	if err != nil {
		t.Fatalf("Insert ServerSprRecords (VM): %v", err)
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
	// «обработано» должно в точности равняться сумме счётчиков по статусам
	if sum := snap.Updated + snap.Preview + snap.Unchanged + snap.Skipped; sum != snap.Processed {
		t.Fatalf("processed=%d не равен сумме статусов %d: %+v", snap.Processed, sum, snap)
	}
	if snap.Processed != 3 {
		t.Fatalf("processed = %d, ожидалось 3", snap.Processed)
	}
	if snap.Percent != 100 {
		t.Fatalf("percent = %v, ожидалось 100", snap.Percent)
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

// TestImportSkipsDeactivated: карточки с Active=2 (выведены из эксплуатации)
// импорт не трогает и объясняет причину пропуска.
func TestImportSkipsDeactivated(t *testing.T) {
	o := setupDB(t)
	id := seedServerActive(t, o, "srv-off", "srv-off.corp.local", 2)

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-off", "CMDB-700"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if snap.Skipped != 1 || snap.Updated != 0 {
		t.Fatalf("Active=2 должна пропускаться: %+v", snap)
	}
	if len(snap.Rows) != 1 || !strings.Contains(snap.Rows[0].Message, "Active=2") {
		t.Fatalf("в отчёте нет пояснения про Active=2: %+v", snap.Rows)
	}
	if rec := getServer(t, o, id); rec.ITSystemKey != "" {
		t.Fatalf("ITSystemKey у Active=2 изменён: %q", rec.ITSystemKey)
	}
}

// TestImportTakesActiveNotDeactivated: если по имени есть и активная, и
// выведенная из эксплуатации карточка, обновляется только активная.
func TestImportTakesActiveNotDeactivated(t *testing.T) {
	o := setupDB(t)
	idActive := seedServerActive(t, o, "srv-both", "", 1)
	idOff := seedServerActive(t, o, "srv-both", "", 2)

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-both", "CMDB-701"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if got := p.Snapshot(); got.Updated != 1 || got.Skipped != 0 {
		t.Fatalf("ожидалось обновление одной карточки: %+v", got)
	}
	if rec := getServer(t, o, idActive); rec.ITSystemKey != "CMDB-701" {
		t.Errorf("активная карточка не обновлена: %q", rec.ITSystemKey)
	}
	if rec := getServer(t, o, idOff); rec.ITSystemKey != "" {
		t.Errorf("выведенная из эксплуатации карточка обновлена: %q", rec.ITSystemKey)
	}
}

// TestImportTakesActiveZero: Active=0 ("не указано") не равен 2 - карточка
// участвует в импорте.
func TestImportTakesActiveZero(t *testing.T) {
	o := setupDB(t)
	id := seedServerActive(t, o, "srv-unknown-active", "", 0)

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-unknown-active", "CMDB-702"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if got := p.Snapshot(); got.Updated != 1 {
		t.Fatalf("Active=0 должна обрабатываться: %+v", got)
	}
	if rec := getServer(t, o, id); rec.ITSystemKey != "CMDB-702" {
		t.Fatalf("ITSystemKey = %q", rec.ITSystemKey)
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

// TestImportVMSameNameDifferentPlacement: для ВМ (Type=1) одинаковое имя в
// разных vCenter/Datacenter/Cluster - это РАЗНЫЕ карточки (уникальность по
// имени+размещению), обе обновляются одной строкой файла.
func TestImportVMSameNameDifferentPlacement(t *testing.T) {
	o := setupDB(t)
	id1 := seedVM(t, o, "vm-app01", "vc1", "dc1", "cl1", 1)
	id2 := seedVM(t, o, "vm-app01", "vc2", "dc2", "cl2", 1)

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"vm-app01", "CMDB-900"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if snap.Updated != 1 || snap.Skipped != 0 {
		t.Fatalf("ожидалось обновление строки: %+v", snap)
	}
	if len(snap.Rows) != 1 || snap.Rows[0].ServerCount != 2 {
		t.Fatalf("в отчёте должно быть 2 карточки: %+v", snap.Rows)
	}
	for _, id := range []int64{id1, id2} {
		if rec := getServer(t, o, id); rec.ITSystemKey != "CMDB-900" {
			t.Errorf("карточка Id=%d не обновлена: %q", id, rec.ITSystemKey)
		}
	}

	var logs int64
	if err := o.Raw("SELECT COUNT(*) FROM server_spr_event_log WHERE field_name = 'ITSystemKey'").QueryRow(&logs); err != nil {
		t.Fatalf("чтение журнала: %v", err)
	}
	if logs != 2 {
		t.Fatalf("записей журнала %d, ожидалось 2", logs)
	}
}

// TestImportVMSameNameSamePlacement: одинаковое имя И одинаковое размещение -
// настоящий дубль, строка пропускается как неоднозначная.
func TestImportVMSameNameSamePlacement(t *testing.T) {
	o := setupDB(t)
	id1 := seedVM(t, o, "vm-dup", "vc1", "dc1", "cl1", 1)
	id2 := seedVM(t, o, "vm-dup", "vc1", "dc1", "cl1", 1)

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"vm-dup", "CMDB-901"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if snap.Skipped != 1 || snap.Updated != 0 {
		t.Fatalf("дубль должен пропускаться: %+v", snap)
	}
	if len(snap.Rows) != 1 || !strings.Contains(snap.Rows[0].Message, "одинаковым именем и размещением") {
		t.Fatalf("нет пояснения про дубль: %+v", snap.Rows)
	}
	for _, id := range []int64{id1, id2} {
		if rec := getServer(t, o, id); rec.ITSystemKey != "" {
			t.Errorf("карточка Id=%d изменена: %q", id, rec.ITSystemKey)
		}
	}
}

// TestImportVMStatPreference: при одинаковой идентичности предпочитается
// актуальная запись Stat=1, историческая Stat=0 остаётся нетронутой.
func TestImportVMStatPreference(t *testing.T) {
	o := setupDB(t)
	idHist := seedVMStat(t, o, "vm-hist", "vc1", "dc1", "cl1", 1, models.ServerSprStatHistory)
	idUsed := seedVMStat(t, o, "vm-hist", "vc1", "dc1", "cl1", 1, models.ServerSprStatUsed)

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"vm-hist", "CMDB-902"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if got := p.Snapshot(); got.Updated != 1 || got.Skipped != 0 {
		t.Fatalf("ожидалось обновление актуальной записи: %+v", got)
	}
	if rec := getServer(t, o, idUsed); rec.ITSystemKey != "CMDB-902" {
		t.Errorf("актуальная запись не обновлена: %q", rec.ITSystemKey)
	}
	if rec := getServer(t, o, idHist); rec.ITSystemKey != "" {
		t.Errorf("историческая запись обновлена: %q", rec.ITSystemKey)
	}
}

// TestIdentityKey: для Type=1 идентичность включает размещение, для остальных
// типов - только имя (в нижнем регистре).
func TestIdentityKey(t *testing.T) {
	vm1 := models.ServerSprRecords{Name: "App01", Type: 1, Vcenter: "vc1", Datacenter: "DC1", Cluster: "cl1"}
	vm2 := models.ServerSprRecords{Name: "app01", Type: 1, Vcenter: "VC1", Datacenter: "dc1", Cluster: "CL1"}
	vm3 := models.ServerSprRecords{Name: "app01", Type: 1, Vcenter: "vc2", Datacenter: "dc1", Cluster: "cl1"}
	phys1 := models.ServerSprRecords{Name: "App01", Type: 0}
	phys2 := models.ServerSprRecords{Name: "app01", Type: 0, Vcenter: "vc1"}

	if identityKey(vm1, "Name") != identityKey(vm2, "Name") {
		t.Fatalf("регистр размещения не должен влиять: %q != %q", identityKey(vm1, "Name"), identityKey(vm2, "Name"))
	}
	if identityKey(vm1, "Name") == identityKey(vm3, "Name") {
		t.Fatalf("разные кластеры должны давать разную идентичность")
	}
	if identityKey(phys1, "Name") != "app01" {
		t.Fatalf("для не-ВМ идентичность - только имя: %q", identityKey(phys1, "Name"))
	}
	if identityKey(phys1, "Name") != identityKey(phys2, "Name") {
		t.Fatalf("размещение не должно влиять на не-ВМ")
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

// TestImportNameBeatsFQDN: если подпись совпадает с Name одной карточки и с
// NameFQDN другой, приоритет у Name (как было до перехода на индекс).
func TestImportNameBeatsFQDN(t *testing.T) {
	o := setupDB(t)
	idByName := seedServer(t, o, "srv-prec", "by-name.local")
	idByFQDN := seedServer(t, o, "other-name", "srv-prec")

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-prec", "CMDB-500"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if p.Snapshot().Updated != 1 {
		t.Fatalf("ожидалось 1 обновление: %+v", p.Snapshot())
	}
	if rec := getServer(t, o, idByName); rec.ITSystemKey != "CMDB-500" {
		t.Errorf("карточка, найденная по Name, не обновлена: %q", rec.ITSystemKey)
	}
	if rec := getServer(t, o, idByFQDN); rec.ITSystemKey != "" {
		t.Errorf("карточка, найденная по NameFQDN, не должна была обновиться: %q", rec.ITSystemKey)
	}
}

// TestImportSkipsDestroyed: записи с Stat=666 не сопоставляются и не меняются.
func TestImportSkipsDestroyed(t *testing.T) {
	o := setupDB(t)
	rec := &models.ServerSprRecords{
		Name:     "srv-destroyed",
		Stat:     models.ServerSprStatDestroy,
		Time_Mfy: time.Now().Local(),
	}
	if _, err := o.Insert(rec); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	path := makeWorkbook(t, "1+1", [][]interface{}{
		{"Label", "CMDB ID"},
		{"srv-destroyed", "CMDB-666"},
	})

	p := &Progress{apply: true}
	if err := ImportFile(path, true, 1, p); err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	snap := p.Snapshot()
	if snap.Skipped != 1 || snap.Updated != 0 {
		t.Fatalf("запись с Stat=666 должна пропускаться: %+v", snap)
	}
	if got := getServer(t, o, rec.Id); got.ITSystemKey != "" {
		t.Fatalf("ITSystemKey у Stat=666 изменён: %q", got.ITSystemKey)
	}
}

// TestIsNetworkError: сетевая ошибка Jira (таймаут/отказ соединения/DNS)
// отличается от обычной ошибки, чтобы отключать запросы атрибутов только в
// первом случае.
func TestIsNetworkError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"обычная ошибка", errors.New("HTTP 404"), false},
		{"таймаут", &net.DNSError{IsTimeout: true, Err: "timeout"}, true},
		{"отказ соединения", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, true},
	}
	for _, c := range cases {
		if got := isNetworkError(c.err); got != c.want {
			t.Errorf("%s: isNetworkError = %v, ожидалось %v", c.name, got, c.want)
		}
	}
}

// stubAttrs подменяет fetchAttrs на время теста.
func stubAttrs(t *testing.T, fn func(ctx context.Context, key string) ([]itsystem.ObjAttr, error)) {
	t.Helper()
	old := fetchAttrs
	fetchAttrs = fn
	t.Cleanup(func() { fetchAttrs = old })
}

// TestSnapshotSkipsFirst: в отчёте при превышении лимита в первую очередь
// показываются проблемные строки (чтобы разбирать пропуски на больших файлах).
func TestSnapshotSkipsFirst(t *testing.T) {
	p := &Progress{apply: true}
	for i := 0; i < SnapshotRowLimit+5; i++ {
		status := StatusUpdated
		if i%300 == 0 {
			status = StatusSkipped
		}
		p.addRow(RowResult{Row: i + 2, Status: status, Label: fmt.Sprintf("srv-%d", i)})
	}
	p.finish("")
	snap := p.Snapshot()
	if !snap.Truncated {
		t.Fatal("ожидался признак обрезки отчёта")
	}
	if len(snap.Rows) != SnapshotRowLimit {
		t.Fatalf("строк в отчёте %d, ожидалось %d", len(snap.Rows), SnapshotRowLimit)
	}
	for i, r := range snap.Rows {
		if i < 4 && r.Status != StatusSkipped {
			t.Fatalf("строка %d отчёта не пропуск: %+v", i, r)
		}
		if i >= 4 && r.Status == StatusSkipped {
			t.Fatalf("пропуск оказался после успешных строк: %+v", r)
		}
	}
}

// TestPrefetchAttributes: атрибуты грузятся параллельно, кэш заполняется,
// фаза предзагрузки попадает в прогресс.
func TestPrefetchAttributes(t *testing.T) {
	var calls int32
	stubAttrs(t, func(ctx context.Context, key string) ([]itsystem.ObjAttr, error) {
		atomic.AddInt32(&calls, 1)
		return []itsystem.ObjAttr{{}}, nil
	})

	p := &Progress{}
	run := &runState{attrs: map[string]attrResult{}}
	keys := []string{"k1", "k2", "k3", "k4", "k5"}
	prefetchAttributes(p, run, keys)

	if got := atomic.LoadInt32(&calls); got != int32(len(keys)) {
		t.Fatalf("запросов к Jira: %d, ожидалось %d", got, len(keys))
	}
	if len(run.attrs) != len(keys) {
		t.Fatalf("в кэше %d записей, ожидалось %d", len(run.attrs), len(keys))
	}
	snap := p.Snapshot()
	if snap.AttrsDone != len(keys) || snap.AttrsTotal != len(keys) {
		t.Fatalf("прогресс фазы атрибутов: %+v", snap)
	}
	if snap.Percent != 100 {
		t.Fatalf("percent = %v, ожидалось 100 (обработаны только атрибуты)", snap.Percent)
	}
}

// TestPrefetchAttributesJiraDown: при сетевой ошибке предзагрузка
// останавливается, ставится флаг jira_off, и функция не зависает.
func TestPrefetchAttributesJiraDown(t *testing.T) {
	var calls int32
	stubAttrs(t, func(ctx context.Context, key string) ([]itsystem.ObjAttr, error) {
		atomic.AddInt32(&calls, 1)
		return nil, &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	})

	keys := make([]string, 50)
	for i := range keys {
		keys[i] = fmt.Sprintf("k%d", i)
	}

	p := &Progress{}
	run := &runState{attrs: map[string]attrResult{}}

	done := make(chan struct{})
	go func() {
		prefetchAttributes(p, run, keys)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("prefetchAttributes не завершился (зависание)")
	}

	if !run.jiraOff {
		t.Fatal("jiraOff не выставлен при сетевой ошибке")
	}
	if got := atomic.LoadInt32(&calls); got >= int32(len(keys)) {
		t.Fatalf("предохранитель не сработал: запросов %d из %d", got, len(keys))
	}
	if !p.Snapshot().JiraOff {
		t.Fatal("в прогрессе нет флага JiraOff")
	}
}
