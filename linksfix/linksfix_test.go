package linksfix

import (
	"bytes"
	"context"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/mattn/go-sqlite3"

	"loadmon/models"
)

var (
	fixDBOnce sync.Once
	fixDBErr  error
)

func setupFixDB(t *testing.T) {
	t.Helper()
	fixDBOnce.Do(func() {
		fixDBErr = orm.RegisterDataBase("default", "sqlite3", "file:linksfixtest?mode=memory&cache=shared")
		if fixDBErr != nil {
			return
		}
		orm.RegisterModel(new(models.ServerSprRecords), new(models.ServerHardware), new(models.VMSprRecord))
		fixDBErr = orm.RunSyncdb("default", true, false)
	})
	if fixDBErr != nil {
		t.Fatalf("подготовка test DB: %v", fixDBErr)
	}
	o := orm.NewOrm()
	for _, table := range []string{"server_spr_records", "server_hardware", "vm_spr_record"} {
		if _, err := o.Raw("DELETE FROM " + table).Exec(); err != nil {
			t.Fatalf("очистка %s: %v", table, err)
		}
	}
}

func insertFixServer(t *testing.T, o orm.Ormer, s *models.ServerSprRecords) {
	t.Helper()
	if _, err := o.Insert(s); err != nil {
		t.Fatalf("вставка server_spr_records: %v", err)
	}
}

func insertFixHW(t *testing.T, o orm.Ormer, h *models.ServerHardware) {
	t.Helper()
	if _, err := o.Insert(h); err != nil {
		t.Fatalf("вставка server_hardware: %v", err)
	}
}

func getServer(t *testing.T, o orm.Ormer, id int64) *models.ServerSprRecords {
	t.Helper()
	s := &models.ServerSprRecords{Id: id}
	if err := o.Read(s, "Id"); err != nil {
		t.Fatalf("чтение server_spr_records id=%d: %v", id, err)
	}
	return s
}

func getHW(t *testing.T, o orm.Ormer, id int64) *models.ServerHardware {
	t.Helper()
	h := &models.ServerHardware{Id: id}
	if err := o.Read(h, "Id"); err != nil {
		t.Fatalf("чтение server_hardware id=%d: %v", id, err)
	}
	return h
}

func TestRunDryRunThenApply(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	vmOld := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-old", Vm_Uuid: "bios-old"}
	if _, err := o.Insert(vmOld); err != nil {
		t.Fatalf("вставка vm_spr_record: %v", err)
	}

	srvDestroyed := &models.ServerSprRecords{Name: "destroyed", NameFQDN: "destroyed", Type: 0, Stat: 666, Active: 2, Time_Mfy: now}
	srvHyper := &models.ServerSprRecords{Name: "hyper", NameFQDN: "hyper", Type: 2, Stat: 1, Active: 1,
		SerialNumber: "sn-relink", Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Time_Mfy: now}
	srvPhys := &models.ServerSprRecords{Name: "phys", NameFQDN: "phys", Type: 0, Stat: 1, Active: 1,
		SerialNumber: "sn-extra-2", Time_Mfy: now}
	srvOther := &models.ServerSprRecords{Name: "other", NameFQDN: "other", Type: 0, Stat: 1, Active: 1,
		SerialNumber: "sn-backlink", Time_Mfy: now}
	srvHistVM := &models.ServerSprRecords{Name: "vm-old", NameFQDN: "vm-old", Type: 1, Stat: 1, Active: 1,
		VMSprId: vmOld.Id, PowerState: 1, SourceUpdateType: models.SourceUpdateVMware, Time_Mfy: now}

	hwDestroyed := &models.ServerHardware{SerialNum: "sn-destroyed", Active: 1, PowerState: 1, SourceUpdateType: models.SourceUpdateVMware, Time_Mfy: now}
	hwRelink := &models.ServerHardware{SerialNum: "sn-relink", Active: 1, PowerState: 1, SourceUpdateType: models.SourceUpdateVMware, Time_Mfy: now}
	hwBacklink := &models.ServerHardware{SerialNum: "sn-backlink", Active: 1, PowerState: 1, SourceUpdateType: models.SourceUpdateVMware, Time_Mfy: now}
	hwExtra1 := &models.ServerHardware{SerialNum: "sn-extra-1", Active: 1, PowerState: 1, SourceUpdateType: 0, Time_Mfy: now}
	hwExtra2 := &models.ServerHardware{SerialNum: "sn-extra-2", Active: 1, PowerState: 1, SourceUpdateType: models.SourceUpdateVMware, Time_Mfy: now}

	for _, s := range []*models.ServerSprRecords{srvDestroyed, srvHyper, srvPhys, srvOther, srvHistVM} {
		insertFixServer(t, o, s)
	}
	for _, h := range []*models.ServerHardware{hwDestroyed, hwRelink, hwBacklink, hwExtra1, hwExtra2} {
		insertFixHW(t, o, h)
	}

	// Связи: destroyed target без действующего кандидата -> очистка;
	// missing target с действующим сервером -> перепривязка; ServerId=0 с
	// действующим сервером -> заполнение; два hardware у одного сервера ->
	// отвязка лишнего.
	if _, err := o.Raw("UPDATE server_hardware SET server_id = ? WHERE id = ?", srvDestroyed.Id, hwDestroyed.Id).Exec(); err != nil {
		t.Fatalf("hwDestroyed: %v", err)
	}
	if _, err := o.Raw("UPDATE server_hardware SET server_id = 999999 WHERE id = ?", hwRelink.Id).Exec(); err != nil {
		t.Fatalf("hwRelink: %v", err)
	}
	if _, err := o.Raw("UPDATE server_hardware SET server_id = ? WHERE id = ?", srvPhys.Id, hwExtra1.Id).Exec(); err != nil {
		t.Fatalf("hwExtra1: %v", err)
	}
	if _, err := o.Raw("UPDATE server_hardware SET server_id = ? WHERE id = ?", srvPhys.Id, hwExtra2.Id).Exec(); err != nil {
		t.Fatalf("hwExtra2: %v", err)
	}
	for _, pair := range []struct {
		hwID     int64
		serverID int64
	}{
		{hwRelink.Id, srvHyper.Id},
		{hwBacklink.Id, srvOther.Id},
		{hwExtra2.Id, srvPhys.Id},
	} {
		if _, err := o.Raw("UPDATE server_spr_records SET h_w_spr_id = ? WHERE id = ?", pair.hwID, pair.serverID).Exec(); err != nil {
			t.Fatalf("server %d -> hw %d: %v", pair.serverID, pair.hwID, err)
		}
	}

	// ----- dry-run: ничего не меняется -----
	var dryBuf bytes.Buffer
	dryReport, err := Run(context.Background(), o, Options{Apply: false, Logger: log.New(&dryBuf, "", 0), RunID: "dry"})
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	dryOut := dryBuf.String()
	if dryReport.Applied != 0 {
		t.Fatalf("dry-run Applied=%d, ожидалось 0", dryReport.Applied)
	}
	if dryReport.DeactivatedHistoricalVM != 1 || dryReport.HardwareRelinked != 1 ||
		dryReport.HardwareTargetCleared != 1 || dryReport.HardwareBacklinkFilled != 1 ||
		dryReport.ExtraHardwareUnlinked != 1 || dryReport.Planned != 5 {
		t.Fatalf("dry-run report=%+v", dryReport)
	}
	if !strings.Contains(dryOut, "action=deactivate_historical_vm_card state=planned") ||
		!strings.Contains(dryOut, "server_id_before=999999") ||
		!strings.Contains(dryOut, "server_id_after=0") {
		t.Fatalf("dry-run лог не содержит ожидаемых before/after:\n%s", dryOut)
	}
	if s := getServer(t, o, srvHistVM.Id); s.Active != 1 || s.PowerState != 1 || s.Stat != 1 {
		t.Fatalf("dry-run изменил ServerSprRecords: %+v", s)
	}
	if h := getHW(t, o, hwRelink.Id); h.ServerId != 999999 {
		t.Fatalf("dry-run изменил hardware server_id: %d", h.ServerId)
	}

	// ----- apply: изменения применяются -----
	var applyBuf bytes.Buffer
	applyReport, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&applyBuf, "", 0), RunID: "apply"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if applyReport.Applied != 5 {
		t.Fatalf("apply Applied=%d, ожидалось 5; report=%+v; log:\n%s", applyReport.Applied, applyReport, applyBuf.String())
	}
	if s := getServer(t, o, srvHistVM.Id); s.Active != 2 || s.PowerState != 2 || s.Stat != 1 {
		t.Fatalf("apply ServerSprRecords=%+v, ожидалось Active=2 PowerState=2 Stat=1", s)
	}
	if s := getServer(t, o, srvHistVM.Id); s.TimeDeActiveState.IsZero() || s.DeActivatorUser != models.UserSourceManual {
		t.Fatalf("apply не заполнил аудит деактивации: time=%v user=%d", s.TimeDeActiveState, s.DeActivatorUser)
	}
	if h := getHW(t, o, hwDestroyed.Id); h.ServerId != 0 || h.Active != 1 || h.PowerState != 1 {
		t.Fatalf("hwDestroyed=%+v", h)
	}
	if h := getHW(t, o, hwRelink.Id); h.ServerId != srvHyper.Id || h.Active != 1 {
		t.Fatalf("hwRelink=%+v", h)
	}
	if h := getHW(t, o, hwBacklink.Id); h.ServerId != srvOther.Id {
		t.Fatalf("hwBacklink=%+v", h)
	}
	if h := getHW(t, o, hwExtra1.Id); h.ServerId != 0 {
		t.Fatalf("hwExtra1=%+v", h)
	}
	if h := getHW(t, o, hwExtra2.Id); h.ServerId != srvPhys.Id {
		t.Fatalf("hwExtra2=%+v", h)
	}
}

func TestRunDeduplicateServerCardsByHardwareBacklink(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	hw := &models.ServerHardware{SerialNum: "sn-dup-server", Active: 1, PowerState: 1, Time_Mfy: now}
	insertFixHW(t, o, hw)
	keeper := &models.ServerSprRecords{Name: "srv-keeper", NameFQDN: "srv-keeper", Type: 2, Stat: 1, Active: 1,
		SerialNumber: "sn-dup-server", HWSprId: hw.Id, Time_Mfy: now}
	dup := &models.ServerSprRecords{Name: "srv-dup", NameFQDN: "srv-dup", Type: 2, Stat: 1, Active: 1,
		SerialNumber: "sn-dup-server", HWSprId: hw.Id, Time_Mfy: now}
	insertFixServer(t, o, keeper)
	insertFixServer(t, o, dup)
	if _, err := o.Raw("UPDATE server_hardware SET server_id = ? WHERE id = ?", keeper.Id, hw.Id).Exec(); err != nil {
		t.Fatalf("привязка hardware.ServerId: %v", err)
	}

	var dryBuf bytes.Buffer
	dryReport, err := Run(context.Background(), o, Options{Apply: false, Logger: log.New(&dryBuf, "", 0), RunID: "dry-server-dup"})
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if dryReport.ServerCardGroups != 1 || dryReport.ServerCardsDemoted != 1 || dryReport.Applied != 0 {
		t.Fatalf("dry-run report=%+v; log:\n%s", dryReport, dryBuf.String())
	}
	if s := getServer(t, o, dup.Id); s.Stat != 1 {
		t.Fatalf("dry-run изменил Stat=%d", s.Stat)
	}

	var applyBuf bytes.Buffer
	applyReport, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&applyBuf, "", 0), RunID: "apply-server-dup"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if applyReport.ServerCardGroups != 1 || applyReport.ServerCardsDemoted != 1 || applyReport.Applied != 1 {
		t.Fatalf("apply report=%+v; log:\n%s", applyReport, applyBuf.String())
	}
	if s := getServer(t, o, keeper.Id); s.Stat != 1 {
		t.Fatalf("keeper Stat=%d, ожидалось 1", s.Stat)
	}
	if s := getServer(t, o, dup.Id); s.Stat != models.ServerSprStatDestroy {
		t.Fatalf("dup Stat=%d, ожидалось 666", s.Stat)
	}
	if h := getHW(t, o, hw.Id); h.ServerId != keeper.Id {
		t.Fatalf("hardware.ServerId=%d, ожидалось %d", h.ServerId, keeper.Id)
	}
}

func TestRunDuplicateServerCardsWithoutHardwareServerIDIsManual(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	hw := &models.ServerHardware{SerialNum: "sn-ambiguous", Active: 1, PowerState: 1, Time_Mfy: now}
	insertFixHW(t, o, hw)
	s1 := &models.ServerSprRecords{Name: "srv-a", NameFQDN: "srv-a", Type: 0, Stat: 1, Active: 1,
		SerialNumber: "sn-ambiguous", HWSprId: hw.Id, Time_Mfy: now}
	s2 := &models.ServerSprRecords{Name: "srv-b", NameFQDN: "srv-b", Type: 0, Stat: 1, Active: 1,
		SerialNumber: "sn-ambiguous", HWSprId: hw.Id, Time_Mfy: now}
	insertFixServer(t, o, s1)
	insertFixServer(t, o, s2)

	var buf bytes.Buffer
	report, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&buf, "", 0), RunID: "manual-server-dup"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.ServerCardsDemoted != 0 {
		t.Fatalf("ServerCardsDemoted=%d, ожидалось 0: без ServerId дубли серверов трогать нельзя; log:\n%s", report.ServerCardsDemoted, buf.String())
	}
	if report.Manual == 0 {
		t.Fatalf("Manual=0, ожидалась ручная находка по неоднозначной обратной ссылке")
	}
	if s := getServer(t, o, s1.Id); s.Stat != 1 {
		t.Fatalf("s1 Stat=%d", s.Stat)
	}
	if s := getServer(t, o, s2.Id); s.Stat != 1 {
		t.Fatalf("s2 Stat=%d", s.Stat)
	}
}

func TestRunClearsVMSprIDOnNonVMWithHistoricalVM(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	vmOld := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-old", Vm_Uuid: "bios-old"}
	vmActive := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-active", Vm_InstanceUuid: "inst-active", Vm_Uuid: "bios-active"}
	if _, err := o.Insert(vmOld); err != nil {
		t.Fatalf("вставка vmOld: %v", err)
	}
	if _, err := o.Insert(vmActive); err != nil {
		t.Fatalf("вставка vmActive: %v", err)
	}

	srvType0 := &models.ServerSprRecords{Name: "physical-old-vm", NameFQDN: "physical-old-vm", Type: 0, Stat: 1, Active: 1, VMSprId: vmOld.Id, Time_Mfy: now}
	srvType2 := &models.ServerSprRecords{Name: "hyper-old-vm", NameFQDN: "hyper-old-vm", Type: 2, Stat: 1, Active: 1,
		Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", VMSprId: vmOld.Id, Time_Mfy: now}
	srvKeep := &models.ServerSprRecords{Name: "physical-active-vm", NameFQDN: "physical-active-vm", Type: 0, Stat: 1, Active: 1, VMSprId: vmActive.Id, Time_Mfy: now}
	for _, s := range []*models.ServerSprRecords{srvType0, srvType2, srvKeep} {
		insertFixServer(t, o, s)
	}

	var dryBuf bytes.Buffer
	dryReport, err := Run(context.Background(), o, Options{Apply: false, Logger: log.New(&dryBuf, "", 0), RunID: "dry-nonvm"})
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if dryReport.NonVMVMSprCleared != 3 || dryReport.Applied != 0 {
		t.Fatalf("dry-run report=%+v; log:\n%s", dryReport, dryBuf.String())
	}
	if s := getServer(t, o, srvType0.Id); s.VMSprId != vmOld.Id {
		t.Fatalf("dry-run изменил VMSprId=%d", s.VMSprId)
	}

	var applyBuf bytes.Buffer
	applyReport, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&applyBuf, "", 0), RunID: "apply-nonvm"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if applyReport.NonVMVMSprCleared != 3 || applyReport.Applied != 3 {
		t.Fatalf("apply report=%+v; log:\n%s", applyReport, applyBuf.String())
	}
	if s := getServer(t, o, srvType0.Id); s.VMSprId != 0 {
		t.Fatalf("srvType0 VMSprId=%d, ожидалось 0", s.VMSprId)
	}
	if s := getServer(t, o, srvType2.Id); s.VMSprId != 0 {
		t.Fatalf("srvType2 VMSprId=%d, ожидалось 0", s.VMSprId)
	}
	if s := getServer(t, o, srvKeep.Id); s.VMSprId != 0 {
		t.Fatalf("srvKeep VMSprId=%d, ожидалось 0: у Type 0/2 ссылки на ВМ не должно быть", s.VMSprId)
	}
}

func TestRunFillsMissingTypeLinksAndClearsVMHardwareLink(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	vmFill := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-fill", Vm_InstanceUuid: "inst-fill", Vm_Uuid: "bios-fill"}
	vmWithHW := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-with-hw", Vm_InstanceUuid: "inst-with-hw", Vm_Uuid: "bios-with-hw"}
	if _, err := o.Insert(vmFill); err != nil {
		t.Fatalf("вставка vmFill: %v", err)
	}
	if _, err := o.Insert(vmWithHW); err != nil {
		t.Fatalf("вставка vmWithHW: %v", err)
	}

	hwFill := &models.ServerHardware{SerialNum: "sn-fill-link", Active: 1, PowerState: 1, Time_Mfy: now}
	hwUnexpected := &models.ServerHardware{SerialNum: "sn-unexpected", Active: 1, PowerState: 1, Time_Mfy: now}
	insertFixHW(t, o, hwFill)
	insertFixHW(t, o, hwUnexpected)

	srvVM := &models.ServerSprRecords{Name: "vm-fill", NameFQDN: "vm-fill", Type: 1, Stat: 1, Active: 1, Time_Mfy: now}
	srvHW := &models.ServerSprRecords{Name: "physical-fill", NameFQDN: "physical-fill", Type: 0, Stat: 1, Active: 1,
		SerialNumber: "sn-fill-link", Time_Mfy: now}
	srvVMHW := &models.ServerSprRecords{Name: "vm-with-hw", NameFQDN: "vm-with-hw", Type: 1, Stat: 1, Active: 1,
		VMSprId: vmWithHW.Id, HWSprId: hwUnexpected.Id, Time_Mfy: now}
	for _, s := range []*models.ServerSprRecords{srvVM, srvHW, srvVMHW} {
		insertFixServer(t, o, s)
	}
	if _, err := o.Raw("UPDATE vm_spr_record SET server_id = ? WHERE id = ?", srvVM.Id, vmFill.Id).Exec(); err != nil {
		t.Fatalf("связывание vmFill: %v", err)
	}

	var buf bytes.Buffer
	report, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&buf, "", 0), RunID: "apply-fill"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.ServerVMLinksFilled != 1 || report.ServerHWLlinksFilled != 1 || report.HardwareBacklinkFilled != 1 || report.VmHWLinksCleared != 1 || report.VMPlacementFilled != 2 {
		t.Fatalf("report=%+v; log:\n%s", report, buf.String())
	}
	if s := getServer(t, o, srvVM.Id); s.VMSprId != vmFill.Id {
		t.Fatalf("srvVM VMSprId=%d, ожидалось %d", s.VMSprId, vmFill.Id)
	}
	if s := getServer(t, o, srvHW.Id); s.HWSprId != hwFill.Id {
		t.Fatalf("srvHW HWSprId=%d, ожидалось %d", s.HWSprId, hwFill.Id)
	}
	if h := getHW(t, o, hwFill.Id); h.ServerId != srvHW.Id {
		t.Fatalf("hwFill ServerId=%d, ожидалось %d", h.ServerId, srvHW.Id)
	}
	if s := getServer(t, o, srvVMHW.Id); s.HWSprId != 0 {
		t.Fatalf("srvVMHW HWSprId=%d, ожидалось 0: у Type=1 не должно быть HWSprId", s.HWSprId)
	}
}

func TestRunFillsServerSerialFromHardware(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	hw := &models.ServerHardware{SerialNum: "sn-serial", Active: 1, PowerState: 1, Time_Mfy: now}
	insertFixHW(t, o, hw)
	srv := &models.ServerSprRecords{Name: "srv-serial", NameFQDN: "srv-serial", Type: 0, Stat: 1, Active: 1,
		HWSprId: hw.Id, Time_Mfy: now}
	insertFixServer(t, o, srv)
	if _, err := o.Raw("UPDATE server_hardware SET server_id = ? WHERE id = ?", srv.Id, hw.Id).Exec(); err != nil {
		t.Fatalf("привязка hardware.ServerId: %v", err)
	}

	var buf bytes.Buffer
	report, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&buf, "", 0), RunID: "apply-serial"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.ServerSerialsFilled != 1 {
		t.Fatalf("ServerSerialsFilled=%d, ожидалось 1; report=%+v; log:\n%s", report.ServerSerialsFilled, report, buf.String())
	}
	if s := getServer(t, o, srv.Id); s.SerialNumber != "sn-serial" {
		t.Fatalf("SerialNumber=%q, ожидалось sn-serial", s.SerialNumber)
	}
}

func TestRunExternalCloudType3HasNoVMOrHardwareLinks(t *testing.T) {
	setupFixDB(t)
	o := orm.NewOrm()
	now := time.Now().Local()

	vm := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-cloud", Vm_InstanceUuid: "inst-cloud", Vm_Uuid: "bios-cloud"}
	if _, err := o.Insert(vm); err != nil {
		t.Fatalf("вставка vm: %v", err)
	}
	hw := &models.ServerHardware{SerialNum: "sn-cloud", Active: 1, PowerState: 1, Time_Mfy: now}
	insertFixHW(t, o, hw)
	srv := &models.ServerSprRecords{Name: "external-cloud-01", NameFQDN: "external-cloud-01", Type: 3, Stat: 1, Active: 1,
		VMSprId: vm.Id, HWSprId: hw.Id, Time_Mfy: now}
	insertFixServer(t, o, srv)

	var buf bytes.Buffer
	report, err := Run(context.Background(), o, Options{Apply: true, Logger: log.New(&buf, "", 0), RunID: "apply-type3"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.NonVMVMSprCleared != 1 || report.VmHWLinksCleared != 1 || report.DeactivatedHistoricalVM != 0 {
		t.Fatalf("report=%+v; log:\n%s", report, buf.String())
	}
	s := getServer(t, o, srv.Id)
	if s.VMSprId != 0 || s.HWSprId != 0 {
		t.Fatalf("Type=3 links: VMSprId=%d HWSprId=%d, ожидалось 0/0", s.VMSprId, s.HWSprId)
	}
	if s.Stat != 1 || s.Active != 1 {
		t.Fatalf("Type=3 state изменилось: Stat=%d Active=%d", s.Stat, s.Active)
	}
}
