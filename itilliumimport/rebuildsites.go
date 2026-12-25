package itilliumimport

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"loadmon/config"
	"loadmon/locality"
	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

// Пересоздание справочника площадок/шкафов: резервная копия -> очистка ->
// (свежий импорт четырёх выгрузок Итиллиум) -> возврат ручных атрибутов.
// См. tools/siterebuild.

type backupSite struct {
	Key          string `json:"key"`
	OldId        int64  `json:"oldId"`
	IsDatacenter bool   `json:"isDatacenter"`
	CodeJira     string `json:"codeJira,omitempty"`
	Width        int64  `json:"width,omitempty"`
	Height       int64  `json:"height,omitempty"`
}

type backupCabinet struct {
	SiteKey      string `json:"siteKey"`
	Name         string `json:"name"` // чистое наименование шкафа
	OldId        int64  `json:"oldId"`
	Model        string `json:"model,omitempty"`
	SerialNumber string `json:"serialNumber,omitempty"`
	Width        int64  `json:"width,omitempty"`
	Depth        int64  `json:"depth,omitempty"`
	Height       int64  `json:"height,omitempty"`
	UHeight      int64  `json:"uHeight,omitempty"`
	Annotation   string `json:"annotation,omitempty"`
}

type backupSwitch struct {
	Id          int64  `json:"id"`
	SiteKey     string `json:"siteKey,omitempty"`
	RackSiteKey string `json:"rackSiteKey,omitempty"`
	RackName    string `json:"rackName,omitempty"`
}

// SitesBackup - содержимое файла резервной копии: полные копии строк
// справочников (для аварийного восстановления вручную) и ключи для возврата
// ручных атрибутов после повторного импорта.
type SitesBackup struct {
	Created  time.Time               `json:"created"`
	Sites    []models.DatacenterSite `json:"sites"`
	Cabinets []models.RackCabinet    `json:"cabinets"`

	ManualSites    []backupSite    `json:"manualSites"`
	ManualCabinets []backupCabinet `json:"manualCabinets"`
	Switches       []backupSwitch  `json:"switches"`
}

// siteKeyOf - ключ площадки, не зависящий от Id и старого/нового формата
// наименования: "код|адрес|этаж|комната|описание". Для записей, заведённых
// прежним импортом, ключ восстанавливается из аннотации (как в MigrateSites);
// для прочих - по полному наименованию.
func siteKeyOf(s models.DatacenterSite, rs *locality.Resolver) string {
	mk := func(code, address, floor, room, alt string) string {
		return strings.Join([]string{code, address, floor, room, alt}, "|")
	}
	if s.LocalityCode != "" {
		return mk(s.LocalityCode, strings.TrimSpace(s.Address), strings.TrimSpace(s.Floor), strings.TrimSpace(s.Room), strings.TrimSpace(s.AltName))
	}
	if m := legacySiteAnnotationRe.FindStringSubmatch(s.Annotation); m != nil {
		addr, floor, room := strings.TrimSpace(m[1]), strings.TrimSpace(m[2]), strings.TrimSpace(m[3])
		if strings.TrimSpace(s.Name) == strings.TrimSpace(addr+" "+room) {
			var loc *locality.Location
			switch {
			case floor != "" && room != "":
				loc = locality.ParseLocation(addr+" | "+floor+" | "+room, rs.IsLocality)
			case floor != "":
				loc = locality.ParseLocation(addr+" | "+floor, rs.IsLocality)
			default:
				loc = locality.ParseLocation(addr, rs.IsLocality)
				if room != "" {
					loc.Room = room
				}
			}
			if !loc.Service {
				_, alt, address, code := siteFields(loc, rs)
				if code != "" {
					return mk(code, address, loc.Floor, loc.Room, alt)
				}
			}
		}
	}
	return "name:" + strings.TrimSpace(s.Name)
}

// BackupSites сохраняет в файл path копию справочников площадок и шкафов,
// ручные атрибуты и ручные привязки коммутаторов.
func BackupSites(path string) (*SitesBackup, error) {
	o := orm.NewOrm()
	rs := locality.NewResolver()
	b := &SitesBackup{Created: time.Now().Local()}

	if _, err := o.QueryTable(new(models.DatacenterSite)).Limit(-1).All(&b.Sites); err != nil {
		return nil, err
	}
	if _, err := o.QueryTable(new(models.RackCabinet)).Limit(-1).All(&b.Cabinets); err != nil {
		return nil, err
	}
	siteKey := map[int64]string{}
	for _, s := range b.Sites {
		k := siteKeyOf(s, rs)
		siteKey[s.Id] = k
		b.ManualSites = append(b.ManualSites, backupSite{Key: k, OldId: s.Id, IsDatacenter: s.IsDatacenter,
			CodeJira: s.CodeJira, Width: s.Width, Height: s.Height})
	}
	type rackRef struct{ siteKey, name string }
	rackOf := map[int64]rackRef{}
	for _, c := range b.Cabinets {
		_, code := splitColocationCabinetName(c.Name)
		if code == "" {
			code = strings.TrimSpace(c.Name)
		}
		sk := siteKey[c.DatacenterSiteId]
		rackOf[c.Id] = rackRef{sk, code}
		b.ManualCabinets = append(b.ManualCabinets, backupCabinet{SiteKey: sk, Name: code, OldId: c.Id,
			Model: c.Model, SerialNumber: c.SerialNumber, Width: c.Width, Depth: c.Depth, Height: c.Height,
			UHeight: c.UHeight, Annotation: c.Annotation})
	}
	var sws []models.SwitchSprRecords
	if _, err := o.QueryTable(new(models.SwitchSprRecords)).Limit(-1).All(&sws); err != nil {
		return nil, err
	}
	for _, sw := range sws {
		if sw.DatacenterSiteId == 0 && sw.RackCabinetId == 0 {
			continue
		}
		bs := backupSwitch{Id: sw.Id, SiteKey: siteKey[sw.DatacenterSiteId]}
		if r, ok := rackOf[sw.RackCabinetId]; ok {
			bs.RackSiteKey, bs.RackName = r.siteKey, r.name
		}
		b.Switches = append(b.Switches, bs)
	}

	data, err := json.MarshalIndent(b, "", " ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return nil, err
	}
	return b, nil
}

// ClearReport - сколько записей затронуто ClearSites.
type ClearReport struct {
	ServersUnlinked, BladesUnlinked, TapeLibrariesUnlinked, SwitchesUnlinked int64
	StoragePlacements                                                        int64
	Cabinets, Sites                                                          int64
	RackPower, SitePower                                                     int64
}

// ClearSites обнуляет привязки оборудования к шкафам/площадкам (серверы,
// блейд-корзины, ленточные библиотеки, коммутаторы/сетевое оборудование),
// включая позиции в юнитах (StartUnitPos/EndUnitPos/SizeUnit), удаляет
// размещения СХД, шкафы, площадки и историю мощности шкафов/площадок
// (rack_power_record, site_power_record).
// Всё в одной транзакции; при dryRun только считает записи.
func ClearSites(dryRun bool) (*ClearReport, error) {
	o := orm.NewOrm()
	tx, err := o.Begin()
	if err != nil {
		return nil, err
	}
	rep := &ClearReport{}
	fail := func(err error) (*ClearReport, error) {
		tx.Rollback()
		return rep, err
	}
	// Убрать и физически оставшиеся в БД колонки старой схемы размещения:
	// RunSyncdb их не удаляет, а config.migrateStorageSystemsPlacement при
	// следующем старте может перенести storage_systems.rack_cabinet_id
	// обратно в storage_system_placement. При dryRun изменения откатятся
	// вместе со всей транзакцией.
	if err := clearLegacyPlacementColumns(tx); err != nil {
		return fail(fmt.Errorf("старые колонки размещения: %w", err))
	}
	steps := []struct {
		dst    *int64
		model  any
		what   string
		update orm.Params // nil - удалить записи
		fields []string   // OR-условие: хотя бы одно поле > 0
	}{
		{
			&rep.ServersUnlinked, new(models.ServerHardware), "серверы",
			orm.Params{"RackCabinetId": 0, "StartUnitPos": 0, "SizeUnit": 0},
			[]string{"RackCabinetId", "StartUnitPos", "SizeUnit"},
		},
		{
			&rep.BladesUnlinked, new(models.BladeSystems), "блейд-корзины",
			orm.Params{"RackCabinetId": 0, "StartUnitPos": 0, "EndUnitPos": 0, "SizeUnit": 0},
			[]string{"RackCabinetId", "StartUnitPos", "EndUnitPos", "SizeUnit"},
		},
		{
			&rep.TapeLibrariesUnlinked, new(models.TapeLibrary), "ленточные библиотеки",
			orm.Params{"RackCabinetId": 0, "StartUnitPos": 0, "SizeUnit": 0},
			[]string{"RackCabinetId", "StartUnitPos", "SizeUnit"},
		},
		{
			&rep.SwitchesUnlinked, new(models.SwitchSprRecords), "коммутаторы/сетевое оборудование",
			orm.Params{"DatacenterSiteId": 0, "RackCabinetId": 0, "StartUnitPos": 0, "SizeUnit": 0},
			[]string{"DatacenterSiteId", "RackCabinetId", "StartUnitPos", "SizeUnit"},
		},
		{&rep.StoragePlacements, new(models.StorageSystemPlacement), "размещения СХД", nil, nil},
		{&rep.RackPower, new(models.RackPowerRecord), "история мощности шкафов", nil, nil},
		{&rep.SitePower, new(models.SitePowerRecord), "история мощности площадок", nil, nil},
		{&rep.Cabinets, new(models.RackCabinet), "шкафы", nil, nil},
		{&rep.Sites, new(models.DatacenterSite), "площадки", nil, nil},
	}
	for _, st := range steps {
		qs := tx.QueryTable(st.model)
		if len(st.fields) > 0 {
			cond := orm.NewCondition()
			for _, f := range st.fields {
				cond = cond.Or(f+"__gt", 0)
			}
			qs = qs.SetCond(cond)
		} else if st.update == nil {
			// QuerySeter.Delete не выполняет удаление без условия.
			qs = qs.Filter("Id__gt", 0)
		}
		var n int64
		if dryRun {
			n, err = qs.Count()
		} else if st.update != nil {
			n, err = qs.Update(st.update)
		} else {
			n, err = qs.Delete()
		}
		if err != nil {
			return fail(fmt.Errorf("%s: %w", st.what, err))
		}
		if st.dst != nil {
			*st.dst = n
		}
	}
	if dryRun {
		tx.Rollback()
		return rep, nil
	}
	return rep, tx.Commit()
}

// clearLegacyPlacementColumns обнуляет колонки размещения, которые были
// удалены из моделей, но могли физически остаться в БД после RunSyncdb
// (ServerHardware/BladeSystems/StorageSystems до перехода на RackCabinetId).
// Тип колонки определяется по метаданным БД (text/char -> пустая строка, иначе 0),
// поэтому один и тот же код работает и с PostgreSQL, и с SQLite. Отсутствие
// колонок - штатная ситуация для свежей базы.
func clearLegacyPlacementColumns(qe orm.QueryExecutor) error {
	legacy := map[string][]string{
		"server_hardware": {"datacenter_room", "datacenter_name", "rack_name", "rack_num", "start_unit"},
		"blade_systems":   {"datacenter_room", "rack_num", "start_unit"},
		"storage_systems": {"rack_cabinet_id", "start_unit_pos", "end_unit_pos", "size_unit", "city", "datacenter_room", "rack_num", "start_unit"},
	}
	for table, columns := range legacy {
		types := tableColumnTypes(qe, table)
		for _, column := range columns {
			dataType, exists := types[column]
			if !exists {
				continue
			}
			var sql string
			if isTextColumnType(dataType) {
				sql = fmt.Sprintf("UPDATE %s SET %s = '' WHERE coalesce(%s, '') <> ''", table, column, column)
			} else {
				sql = fmt.Sprintf("UPDATE %s SET %s = 0 WHERE coalesce(%s, 0) <> 0", table, column, column)
			}
			if _, err := qe.Raw(sql).Exec(); err != nil {
				return fmt.Errorf("%s.%s: %w", table, column, err)
			}
		}
	}
	return nil
}

// tableColumnTypes возвращает map "имя колонки (lowercase)" -> "тип (lowercase)"
// для таблицы. Для PostgreSQL читает information_schema, для SQLite - PRAGMA.
func tableColumnTypes(qe orm.QueryExecutor, table string) map[string]string {
	types := map[string]string{}
	var rows []orm.Params
	if config.ConfigData.DriverName == "sqlite3" {
		if _, err := qe.Raw("pragma table_info(" + table + ")").Values(&rows); err != nil {
			return types
		}
		for _, r := range rows {
			types[strings.ToLower(fmt.Sprint(r["name"]))] = strings.ToLower(fmt.Sprint(r["type"]))
		}
		return types
	}
	if _, err := qe.Raw(`SELECT column_name AS name, data_type AS coltype
		FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = ?`, table).Values(&rows); err != nil {
		return types
	}
	for _, r := range rows {
		types[strings.ToLower(fmt.Sprint(r["name"]))] = strings.ToLower(fmt.Sprint(r["coltype"]))
	}
	return types
}

// isTextColumnType грубо определяет строковый тип по имени типа из БД.
func isTextColumnType(dataType string) bool {
	return strings.Contains(dataType, "char") || strings.Contains(dataType, "text") ||
		strings.Contains(dataType, "clob")
}

// RestoreReport - итог RestoreManual.
type RestoreReport struct {
	SitesRestored, CabinetsRestored, SwitchesRelinked int
	SitesNotFound, CabinetsNotFound                   int
	Lines                                             []string
}

// RestoreManual возвращает после повторного импорта ручные атрибуты
// площадок (признак ЦОД, код Jira, размеры), шкафов (модель, серийный номер,
// размеры, ручное описание) и привязки коммутаторов - по ключам из файла
// резервной копии, который создал BackupSites. Уже заполненные в новых
// записях значения не затираются. При dryRun БД не меняется.
func RestoreManual(path string, dryRun bool) (*RestoreReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var b SitesBackup
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	rep := &RestoreReport{}
	rs := locality.NewResolver()
	o := orm.NewOrm()
	tx, err := o.Begin()
	if err != nil {
		return nil, err
	}
	finish := func(err error) (*RestoreReport, error) {
		if err != nil || dryRun {
			tx.Rollback()
			return rep, err
		}
		return rep, tx.Commit()
	}

	var sites []models.DatacenterSite
	if _, err := tx.QueryTable(new(models.DatacenterSite)).Limit(-1).All(&sites); err != nil {
		return finish(err)
	}
	newSiteByKey := map[string]*models.DatacenterSite{}
	for i := range sites {
		newSiteByKey[siteKeyOf(sites[i], rs)] = &sites[i]
	}

	for _, bs := range b.ManualSites {
		s := newSiteByKey[bs.Key]
		if s == nil {
			rep.SitesNotFound++
			if bs.IsDatacenter || bs.CodeJira != "" {
				rep.Lines = append(rep.Lines, fmt.Sprintf("площадка %q (код Jira %q, ЦОД=%v) не найдена после импорта", bs.Key, bs.CodeJira, bs.IsDatacenter))
			}
			continue
		}
		var cols []string
		if bs.IsDatacenter && !s.IsDatacenter {
			s.IsDatacenter = true
			cols = append(cols, "IsDatacenter")
		}
		if bs.CodeJira != "" && s.CodeJira == "" {
			s.CodeJira = bs.CodeJira
			cols = append(cols, "CodeJira")
		}
		if bs.Width != 0 && s.Width == 0 {
			s.Width = bs.Width
			cols = append(cols, "Width")
		}
		if bs.Height != 0 && s.Height == 0 {
			s.Height = bs.Height
			cols = append(cols, "Height")
		}
		if len(cols) == 0 {
			continue
		}
		if _, err := tx.Update(s, cols...); err != nil {
			return finish(err)
		}
		rep.SitesRestored++
	}

	var racks []models.RackCabinet
	if _, err := tx.QueryTable(new(models.RackCabinet)).Limit(-1).All(&racks); err != nil {
		return finish(err)
	}
	siteKeyByNewId := map[int64]string{}
	for k, s := range newSiteByKey {
		siteKeyByNewId[s.Id] = k
	}
	rackByKey := map[string]*models.RackCabinet{}
	for i := range racks {
		rackByKey[siteKeyByNewId[racks[i].DatacenterSiteId]+"\x00"+racks[i].Name] = &racks[i]
	}
	for _, bc := range b.ManualCabinets {
		rc := rackByKey[bc.SiteKey+"\x00"+bc.Name]
		if rc == nil {
			rep.CabinetsNotFound++
			continue
		}
		var cols []string
		setStr := func(col string, cur *string, val string) {
			if val != "" && strings.TrimSpace(*cur) == "" {
				*cur = val
				cols = append(cols, col)
			}
		}
		setInt := func(col string, cur *int64, val int64) {
			if val != 0 && *cur == 0 {
				*cur = val
				cols = append(cols, col)
			}
		}
		setStr("Model", &rc.Model, bc.Model)
		setStr("SerialNumber", &rc.SerialNumber, bc.SerialNumber)
		setInt("Width", &rc.Width, bc.Width)
		setInt("Depth", &rc.Depth, bc.Depth)
		setInt("Height", &rc.Height, bc.Height)
		setInt("UHeight", &rc.UHeight, bc.UHeight)
		// описание, созданное импортом ("Шкаф по ..."), не переносим - только ручное
		if !strings.HasPrefix(bc.Annotation, "Шкаф по") && !strings.HasPrefix(bc.Annotation, "Шкаф на colocation") {
			if bc.Annotation != "" && strings.HasPrefix(rc.Annotation, "Шкаф по") {
				rc.Annotation = bc.Annotation
				cols = append(cols, "Annotation")
			}
		}
		if len(cols) == 0 {
			continue
		}
		if _, err := tx.Update(rc, cols...); err != nil {
			return finish(err)
		}
		rep.CabinetsRestored++
	}

	for _, sw := range b.Switches {
		cur := models.SwitchSprRecords{Id: sw.Id}
		if err := tx.Read(&cur); err != nil {
			continue
		}
		var cols []string
		if s := newSiteByKey[sw.SiteKey]; s != nil && sw.SiteKey != "" {
			cur.DatacenterSiteId = s.Id
			cols = append(cols, "DatacenterSiteId")
		}
		if rc := rackByKey[sw.RackSiteKey+"\x00"+sw.RackName]; rc != nil && sw.RackName != "" {
			cur.RackCabinetId = rc.Id
			cols = append(cols, "RackCabinetId")
		}
		if len(cols) == 0 {
			continue
		}
		if _, err := tx.Update(&cur, cols...); err != nil {
			return finish(err)
		}
		rep.SwitchesRelinked++
	}
	return finish(nil)
}
