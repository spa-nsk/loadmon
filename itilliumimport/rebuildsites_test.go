package itilliumimport

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"loadmon/config"
	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"
)

var (
	clearTestDBOnce sync.Once
	clearTestDBErr  error
)

// setupClearTestDB поднимает in-memory sqlite с таблицами, которые трогает
// ClearSites, и физически оставшимися колонками старой схемы размещения.
func setupClearTestDB(t *testing.T) {
	t.Helper()
	oldDriver := config.ConfigData.DriverName
	config.ConfigData.DriverName = "sqlite3"
	t.Cleanup(func() { config.ConfigData.DriverName = oldDriver })

	clearTestDBOnce.Do(func() {
		clearTestDBErr = orm.RegisterDataBase("default", "sqlite3", "file:clearsitest?mode=memory&cache=shared")
		if clearTestDBErr != nil {
			return
		}
		orm.RegisterModel(
			new(models.ServerHardware),
			new(models.BladeSystems),
			new(models.TapeLibrary),
			new(models.SwitchSprRecords),
			new(models.StorageSystemPlacement),
			new(models.RackPowerRecord),
			new(models.SitePowerRecord),
			new(models.RackCabinet),
			new(models.DatacenterSite),
		)
		clearTestDBErr = orm.RunSyncdb("default", true, false)
	})
	if clearTestDBErr != nil {
		t.Fatalf("подготовка БД: %v", clearTestDBErr)
	}
}

func TestClearSitesUnlinksEquipmentAndLegacyColumns(t *testing.T) {
	setupClearTestDB(t)
	o := orm.NewOrm()

	// Физически оставшиеся колонки старой схемы размещения.
	for _, stmt := range []string{
		`ALTER TABLE server_hardware ADD COLUMN datacenter_room TEXT`,
		`ALTER TABLE server_hardware ADD COLUMN datacenter_name TEXT`,
		`ALTER TABLE server_hardware ADD COLUMN rack_name TEXT`,
		`ALTER TABLE server_hardware ADD COLUMN rack_num TEXT`,
		`ALTER TABLE server_hardware ADD COLUMN start_unit TEXT`,
		`ALTER TABLE blade_systems ADD COLUMN datacenter_room TEXT`,
		`ALTER TABLE blade_systems ADD COLUMN rack_num TEXT`,
		`ALTER TABLE blade_systems ADD COLUMN start_unit TEXT`,
	} {
		if _, err := o.Raw(stmt).Exec(); err != nil {
			t.Fatalf("старая колонка (%s): %v", stmt, err)
		}
	}

	site := &models.DatacenterSite{Name: "DC-TEST"}
	if _, err := o.Insert(site); err != nil {
		t.Fatalf("вставка площадки: %v", err)
	}
	cabinet := &models.RackCabinet{Name: "R01", DatacenterSiteId: site.Id}
	if _, err := o.Insert(cabinet); err != nil {
		t.Fatalf("вставка шкафа: %v", err)
	}

	// Сервер: новая ссылка + позиция + старые текстовые поля.
	server := &models.ServerHardware{
		RackCabinetId: cabinet.Id, StartUnitPos: 3, SizeUnit: 2, Time_Mfy: time.Now(),
	}
	if _, err := o.Insert(server); err != nil {
		t.Fatalf("вставка сервера: %v", err)
	}
	if _, err := o.Raw(`UPDATE server_hardware
		SET datacenter_room = 'room', datacenter_name = 'dc', rack_name = 'rack',
		    rack_num = '1', start_unit = '3' WHERE id = ?`, server.Id).Exec(); err != nil {
		t.Fatalf("заполнение старых полей сервера: %v", err)
	}

	blade := &models.BladeSystems{
		Name: "blade-1", RackCabinetId: cabinet.Id, StartUnitPos: 4, EndUnitPos: 6, SizeUnit: 3, Time_Mfy: time.Now(),
	}
	if _, err := o.Insert(blade); err != nil {
		t.Fatalf("вставка корзины: %v", err)
	}
	if _, err := o.Raw(`UPDATE blade_systems
		SET datacenter_room = 'room', rack_num = '1', start_unit = '4' WHERE id = ?`, blade.Id).Exec(); err != nil {
		t.Fatalf("заполнение старых полей корзины: %v", err)
	}

	tape := &models.TapeLibrary{Name: "tape-1", RackCabinetId: cabinet.Id, StartUnitPos: 7, SizeUnit: 4, Time_Mfy: time.Now()}
	if _, err := o.Insert(tape); err != nil {
		t.Fatalf("вставка библиотеки: %v", err)
	}
	sw := &models.SwitchSprRecords{
		Name: "sw-1", DatacenterSiteId: site.Id, RackCabinetId: cabinet.Id, StartUnitPos: 8, SizeUnit: 1, Time_Mfy: time.Now(),
	}
	if _, err := o.Insert(sw); err != nil {
		t.Fatalf("вставка коммутатора: %v", err)
	}
	if _, err := o.Insert(&models.StorageSystemPlacement{StorageSystemsId: 1, RackCabinetId: cabinet.Id, StartUnitPos: 1, EndUnitPos: 2, SizeUnit: 2, Time_Mfy: time.Now()}); err != nil {
		t.Fatalf("вставка размещения СХД: %v", err)
	}
	if _, err := o.Insert(&models.RackPowerRecord{RackCabinetId: cabinet.Id, Date: time.Now(), Time_Mfy: time.Now()}); err != nil {
		t.Fatalf("вставка истории шкафа: %v", err)
	}
	if _, err := o.Insert(&models.SitePowerRecord{DatacenterSiteId: site.Id, Date: time.Now(), Time_Mfy: time.Now()}); err != nil {
		t.Fatalf("вставка истории площадки: %v", err)
	}

	// Старая схема размещения СХД физически осталась в БД.
	if _, err := o.Raw(`CREATE TABLE storage_systems (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rack_cabinet_id INTEGER DEFAULT 0,
		start_unit_pos INTEGER DEFAULT 0,
		end_unit_pos INTEGER DEFAULT 0,
		size_unit INTEGER DEFAULT 0,
		city TEXT,
		datacenter_room TEXT,
		rack_num TEXT,
		start_unit TEXT
	)`).Exec(); err != nil {
		t.Fatalf("создание старой таблицы СХД: %v", err)
	}
	if _, err := o.Raw(`INSERT INTO storage_systems
		(rack_cabinet_id, start_unit_pos, end_unit_pos, size_unit, city, datacenter_room, rack_num, start_unit)
		VALUES (?, 1, 2, 2, 'city', 'room', '1', '1')`, cabinet.Id).Exec(); err != nil {
		t.Fatalf("заполнение старой таблицы СХД: %v", err)
	}

	// Пробный прогон ничего не меняет.
	if _, err := ClearSites(true); err != nil {
		t.Fatalf("пробный ClearSites: %v", err)
	}
	if n, err := o.QueryTable(new(models.ServerHardware)).Count(); err != nil || n != 1 {
		t.Fatalf("после пробного прогона серверов %d (err=%v), ожидалось 1", n, err)
	}
	if n, err := o.QueryTable(new(models.RackCabinet)).Count(); err != nil || n != 1 {
		t.Fatalf("после пробного прогона шкафов %d (err=%v), ожидалось 1", n, err)
	}

	rep, err := ClearSites(false)
	if err != nil {
		t.Fatalf("ClearSites: %v", err)
	}
	if rep.ServersUnlinked != 1 || rep.BladesUnlinked != 1 || rep.TapeLibrariesUnlinked != 1 ||
		rep.SwitchesUnlinked != 1 || rep.StoragePlacements != 1 || rep.RackPower != 1 ||
		rep.SitePower != 1 || rep.Cabinets != 1 || rep.Sites != 1 {
		t.Fatalf("отчёт ClearSites: %+v", rep)
	}

	checks := []struct {
		what  string
		model any
	}{
		{"шкафы", new(models.RackCabinet)},
		{"площадки", new(models.DatacenterSite)},
		{"размещения СХД", new(models.StorageSystemPlacement)},
		{"история мощности шкафов", new(models.RackPowerRecord)},
		{"история мощности площадок", new(models.SitePowerRecord)},
	}
	for _, c := range checks {
		if n, err := o.QueryTable(c.model).Count(); err != nil || n != 0 {
			t.Fatalf("%s после очистки: %d (err=%v), ожидалось 0", c.what, n, err)
		}
	}

	srv := &models.ServerHardware{Id: server.Id}
	if err := o.Read(srv); err != nil {
		t.Fatalf("чтение сервера: %v", err)
	}
	if srv.RackCabinetId != 0 || srv.StartUnitPos != 0 || srv.SizeUnit != 0 {
		t.Fatalf("сервер не отвязан: %+v", srv)
	}
	bl := &models.BladeSystems{Id: blade.Id}
	if err := o.Read(bl); err != nil {
		t.Fatalf("чтение корзины: %v", err)
	}
	if bl.RackCabinetId != 0 || bl.StartUnitPos != 0 || bl.EndUnitPos != 0 || bl.SizeUnit != 0 {
		t.Fatalf("корзина не отвязана: %+v", bl)
	}
	tp := &models.TapeLibrary{Id: tape.Id}
	if err := o.Read(tp); err != nil {
		t.Fatalf("чтение библиотеки: %v", err)
	}
	if tp.RackCabinetId != 0 || tp.StartUnitPos != 0 || tp.SizeUnit != 0 {
		t.Fatalf("библиотека не отвязана: %+v", tp)
	}
	swc := &models.SwitchSprRecords{Id: sw.Id}
	if err := o.Read(swc); err != nil {
		t.Fatalf("чтение коммутатора: %v", err)
	}
	if swc.DatacenterSiteId != 0 || swc.RackCabinetId != 0 || swc.StartUnitPos != 0 || swc.SizeUnit != 0 {
		t.Fatalf("коммутатор не отвязан: %+v", swc)
	}

	// Старые текстовые поля (оба типа таблиц) обнулены.
	var legacyServer []orm.Params
	if _, err := o.Raw(`SELECT datacenter_room, datacenter_name, rack_name, rack_num, start_unit
		FROM server_hardware WHERE id = ?`, server.Id).Values(&legacyServer); err != nil {
		t.Fatalf("чтение старых полей сервера: %v", err)
	}
	for _, col := range []string{"datacenter_room", "datacenter_name", "rack_name", "rack_num", "start_unit"} {
		if len(legacyServer) != 1 || fmt.Sprint(legacyServer[0][col]) != "" {
			t.Fatalf("старое поле сервера %s не очищено: %v", col, legacyServer)
		}
	}
	var legacyStorage []orm.Params
	if _, err := o.Raw(`SELECT rack_cabinet_id, start_unit_pos, end_unit_pos, size_unit,
		city, datacenter_room, rack_num, start_unit FROM storage_systems`).Values(&legacyStorage); err != nil {
		t.Fatalf("чтение старых полей СХД: %v", err)
	}
	if len(legacyStorage) != 1 {
		t.Fatalf("строк старой таблицы СХД: %d, ожидалось 1", len(legacyStorage))
	}
	for _, col := range []string{"city", "datacenter_room", "rack_num", "start_unit"} {
		if fmt.Sprint(legacyStorage[0][col]) != "" {
			t.Fatalf("старое поле СХД %s не очищено: %v", col, legacyStorage)
		}
	}
	for _, col := range []string{"rack_cabinet_id", "start_unit_pos", "end_unit_pos", "size_unit"} {
		if got := legacyStorage[0][col]; fmt.Sprint(got) != "0" {
			t.Fatalf("старое поле СХД %s не очищено: %v", col, got)
		}
	}
}
