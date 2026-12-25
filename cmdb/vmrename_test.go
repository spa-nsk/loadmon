package cmdb

import (
	"sync"
	"testing"
	"time"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"

	"loadmon/models"
)

var (
	vmRenameDBOnce sync.Once
	vmRenameDBErr  error
)

// setupVMRenameDB поднимает in-memory sqlite с таблицами, которые участвуют в
// обработке переименования ВМ (vm_spr_record, server_spr_records, vm_record,
// zabbix_host). Один раз на пакет: alias "default" повторно регистрировать нельзя.
func setupVMRenameDB(t *testing.T) {
	t.Helper()
	vmRenameDBOnce.Do(func() {
		vmRenameDBErr = orm.RegisterDataBase("default", "sqlite3", "file:vmrenametest?mode=memory&cache=shared")
		if vmRenameDBErr != nil {
			return
		}
		orm.RegisterModel(new(models.VMSprRecord), new(models.ServerSprRecords), new(models.VMwareTag),
			new(models.VMRecord), new(models.ZabbixHost),
			new(models.ServerSprEventLog), new(models.ServerPowerMetric), new(models.ServerPowerRecord),
			new(models.ServerPerfZabbix), new(models.ServerMetricRecord), new(models.SprDiskInfo),
			new(models.SprCFOAllocation), new(models.SprBusinesAllocation))
		vmRenameDBErr = orm.RunSyncdb("default", true, false)
	})
	if vmRenameDBErr != nil {
		t.Fatalf("подготовка БД: %v", vmRenameDBErr)
	}
	if _, err := orm.NewOrm().Raw("DELETE FROM server_spr_records").Exec(); err != nil {
		t.Fatalf("очистка server_spr_records: %v", err)
	}
	if _, err := orm.NewOrm().Raw("DELETE FROM vm_spr_record").Exec(); err != nil {
		t.Fatalf("очистка vm_spr_record: %v", err)
	}
	if _, err := orm.NewOrm().Raw("DELETE FROM vm_record").Exec(); err != nil {
		t.Fatalf("очистка vm_record: %v", err)
	}
	if _, err := orm.NewOrm().Raw("DELETE FROM zabbix_host").Exec(); err != nil {
		t.Fatalf("очистка zabbix_host: %v", err)
	}
}

// TestFindVMServerCardBySprID_RenameKeepsOneCard: после переименования ВМ
// карточка ищется по VMSprId (без имени) и переиспользуется; накопленные дубли
// помечаются Stat=666, а история vm_record и привязка zabbix_host переносятся
// на оставленную карточку. OldId не используется.
func TestFindVMServerCardBySprID_RenameKeepsOneCard(t *testing.T) {
	setupVMRenameDB(t)
	o := orm.NewOrm()

	vmSpr := &models.VMSprRecord{Vcenter: "vc", Datacenter: "dc", Cluster: "cl",
		Vm_Name: "RENAMED-VM", Vm_Uuid: "uuid-1"}
	if _, err := o.Insert(vmSpr); err != nil {
		t.Fatalf("vm_spr_record: %v", err)
	}

	// Три карточки одной ВМ: старая (с ИТ-системой), промежуточная и текущая.
	old := &models.ServerSprRecords{Name: "OLD-VM", Type: 1, Stat: 1, VMSprId: vmSpr.Id, ITSystemKey: "ITSM-1", Time_Mfy: time.Now()}
	mid := &models.ServerSprRecords{Name: "MID-VM", Type: 1, Stat: 1, VMSprId: vmSpr.Id, Time_Mfy: time.Now()}
	cur := &models.ServerSprRecords{Name: "CUR-VM", Type: 1, Stat: 1, VMSprId: vmSpr.Id, Time_Mfy: time.Now()}
	for _, c := range []*models.ServerSprRecords{old, mid, cur} {
		if _, err := o.Insert(c); err != nil {
			t.Fatalf("server_spr_records: %v", err)
		}
	}

	// История и Zabbix-хост висят на промежуточной карточке.
	if _, err := o.Insert(&models.VMRecord{ServerId: mid.Id, VMSprId: vmSpr.Id, Date: time.Now()}); err != nil {
		t.Fatalf("vm_record: %v", err)
	}
	if _, err := o.Insert(&models.ZabbixHost{ServerId: mid.Id, Host: "mid-vm", Name: "mid-vm", TimeMfy: time.Now()}); err != nil {
		t.Fatalf("zabbix_host: %v", err)
	}

	got, ok := findVMServerCardBySprID(o, vmSpr.Id, cur.Id)
	if !ok {
		t.Fatal("карточка не найдена по VMSprId")
	}
	if got.Id != old.Id {
		t.Fatalf("оставлена карточка Id=%d, ожидалась самая заполненная Id=%d", got.Id, old.Id)
	}

	var cards []*models.ServerSprRecords
	if _, err := o.QueryTable("server_spr_records").OrderBy("Id").All(&cards); err != nil {
		t.Fatalf("чтение карточек: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("карточек %d, ожидалось 3 (ничего не удаляется)", len(cards))
	}
	for _, c := range cards {
		want := models.ServerSprStatDestroy
		if c.Id == old.Id {
			want = models.ServerSprStatUsed
		}
		if c.Stat != want {
			t.Errorf("карточка Id=%d: Stat=%d, ожидался %d", c.Id, c.Stat, want)
		}
	}

	var recs []*models.VMRecord
	if _, err := o.QueryTable("vm_record").All(&recs); err != nil {
		t.Fatalf("чтение vm_record: %v", err)
	}
	for _, r := range recs {
		if r.ServerId != old.Id {
			t.Errorf("vm_record.Id=%d: ServerId=%d, ожидался %d (история перенесена)", r.Id, r.ServerId, old.Id)
		}
	}
	var hosts []*models.ZabbixHost
	if _, err := o.QueryTable("zabbix_host").All(&hosts); err != nil {
		t.Fatalf("чтение zabbix_host: %v", err)
	}
	for _, h := range hosts {
		if h.ServerId != old.Id {
			t.Errorf("zabbix_host.Id=%d: ServerId=%d, ожидался %d", h.Id, h.ServerId, old.Id)
		}
	}
}

// TestMergeVMServerCards_DryRunThenApply: предпросмотр не меняет БД, но
// показывает, что будет перенесено; -apply оставляет одну карточку, помечает
// дубли Stat=666 и переносит ссылки.
func TestMergeVMServerCards_DryRunThenApply(t *testing.T) {
	setupVMRenameDB(t)
	o := orm.NewOrm()

	vmSpr := &models.VMSprRecord{Vcenter: "vc", Datacenter: "dc", Cluster: "cl", Vm_Name: "VM-CURRENT", Vm_Uuid: "uuid-2"}
	if _, err := o.Insert(vmSpr); err != nil {
		t.Fatalf("vm_spr_record: %v", err)
	}
	keep := &models.ServerSprRecords{Name: "VM-CURRENT", Type: 1, Stat: 1, VMSprId: vmSpr.Id, Time_Mfy: time.Now()}
	dup := &models.ServerSprRecords{Name: "VM-OLD", Type: 1, Stat: 1, VMSprId: vmSpr.Id, Time_Mfy: time.Now()}
	for _, c := range []*models.ServerSprRecords{keep, dup} {
		if _, err := o.Insert(c); err != nil {
			t.Fatalf("server_spr_records: %v", err)
		}
	}
	vmSpr.ServerId = keep.Id
	if _, err := o.Update(vmSpr, "ServerId"); err != nil {
		t.Fatalf("vm_spr_record ServerId: %v", err)
	}
	if _, err := o.Insert(&models.VMRecord{ServerId: dup.Id, VMSprId: vmSpr.Id, Date: time.Now()}); err != nil {
		t.Fatalf("vm_record: %v", err)
	}

	res, err := MergeVMServerCards(o, vmSpr.Id, false)
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if res.KeepID != keep.Id || res.Migrated["vm_record"] != 1 {
		t.Fatalf("dry-run: keep=%d migrated=%v, ожидались keep=%d vm_record=1", res.KeepID, res.Migrated, keep.Id)
	}
	var dupAfter models.ServerSprRecords
	if err := o.QueryTable("server_spr_records").Filter("Id", dup.Id).One(&dupAfter); err != nil {
		t.Fatalf("чтение дубля: %v", err)
	}
	if dupAfter.Stat != models.ServerSprStatUsed {
		t.Fatalf("dry-run изменил БД: Stat=%d", dupAfter.Stat)
	}

	if _, err := MergeVMServerCards(o, vmSpr.Id, true); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := o.QueryTable("server_spr_records").Filter("Id", dup.Id).One(&dupAfter); err != nil {
		t.Fatalf("чтение дубля после apply: %v", err)
	}
	if dupAfter.Stat != models.ServerSprStatDestroy {
		t.Errorf("после apply дубль Stat=%d, ожидался %d", dupAfter.Stat, models.ServerSprStatDestroy)
	}
	var recs []*models.VMRecord
	if _, err := o.QueryTable("vm_record").All(&recs); err != nil {
		t.Fatalf("vm_record: %v", err)
	}
	for _, r := range recs {
		if r.ServerId != keep.Id {
			t.Errorf("vm_record Id=%d: ServerId=%d, ожидался %d", r.Id, r.ServerId, keep.Id)
		}
	}
}
