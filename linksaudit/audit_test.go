package linksaudit

import (
	"bytes"
	"context"
	"fmt"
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
	auditDBOnce sync.Once
	auditDBErr  error
)

func setupAuditDB(t *testing.T) {
	t.Helper()
	auditDBOnce.Do(func() {
		auditDBErr = orm.RegisterDataBase("default", "sqlite3", "file:linksaudittest?mode=memory&cache=shared")
		if auditDBErr != nil {
			return
		}
		orm.RegisterModel(new(models.ServerSprRecords), new(models.ServerHardware), new(models.VMSprRecord))
		auditDBErr = orm.RunSyncdb("default", true, false)
	})
	if auditDBErr != nil {
		t.Fatalf("подготовка test DB: %v", auditDBErr)
	}
	o := orm.NewOrm()
	for _, table := range []string{"server_spr_records", "server_hardware", "vm_spr_record"} {
		if _, err := o.Raw("DELETE FROM " + table).Exec(); err != nil {
			t.Fatalf("очистка %s: %v", table, err)
		}
	}
}

func insertAuditVM(t *testing.T, o orm.Ormer, vm *models.VMSprRecord) {
	t.Helper()
	if _, err := o.Insert(vm); err != nil {
		t.Fatalf("вставка VMSprRecord: %v", err)
	}
}

func insertAuditHW(t *testing.T, o orm.Ormer, hw *models.ServerHardware) {
	t.Helper()
	if _, err := o.Insert(hw); err != nil {
		t.Fatalf("вставка ServerHardware: %v", err)
	}
}

func insertAuditServer(t *testing.T, o orm.Ormer, srv *models.ServerSprRecords) {
	t.Helper()
	if _, err := o.Insert(srv); err != nil {
		t.Fatalf("вставка ServerSprRecords: %v", err)
	}
}

// TestRunAuditFindsPlacementHistoryAndDuplicates проверяет ключевые правила:
// сравнение Vcenter/Datacenter/Cluster для ВМ, историческую VMSprRecord без
// InstanceUUID, дубли активных ВМ по InstanceUUID, дубли оборудования и серверов.
func TestRunAuditFindsPlacementHistoryAndDuplicates(t *testing.T) {
	setupAuditDB(t)
	o := orm.NewOrm()
	now := time.Now()

	vmActive := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-active", Vm_InstanceUuid: "inst-active", Vm_Uuid: "bios-active"}
	vmMismatch := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-mismatch", Vm_InstanceUuid: "inst-mismatch", Vm_Uuid: "bios-mismatch"}
	vmHistorical := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-old", Vm_InstanceUuid: "", Vm_Uuid: "bios-old"}
	vmDup1 := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-dup-1", Vm_InstanceUuid: "inst-dup", Vm_Uuid: "bios-dup-1"}
	vmDup2 := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-dup-2", Vm_InstanceUuid: "inst-dup", Vm_Uuid: "bios-dup-2"}
	for _, vm := range []*models.VMSprRecord{vmActive, vmMismatch, vmHistorical, vmDup1, vmDup2} {
		insertAuditVM(t, o, vm)
	}

	hwFine := &models.ServerHardware{SerialNum: "sn-hw", Time_Mfy: now}
	hwDup1 := &models.ServerHardware{SerialNum: "sn-dup", Time_Mfy: now}
	hwDup2 := &models.ServerHardware{SerialNum: "sn-dup", Time_Mfy: now}
	for _, hw := range []*models.ServerHardware{hwFine, hwDup1, hwDup2} {
		insertAuditHW(t, o, hw)
	}

	srvActive := &models.ServerSprRecords{Name: "vm-active", NameFQDN: "vm-active", Type: 1, Stat: 1,
		Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", VMSprId: vmActive.Id, Time_Mfy: now}
	srvMismatch := &models.ServerSprRecords{Name: "vm-mismatch", NameFQDN: "vm-mismatch", Type: 1, Stat: 1,
		Vcenter: "vc1", Datacenter: "DC2", Cluster: "CL1", VMSprId: vmMismatch.Id, Time_Mfy: now}
	srvHistorical := &models.ServerSprRecords{Name: "vm-old", NameFQDN: "vm-old", Type: 1, Stat: 1,
		Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", VMSprId: vmHistorical.Id, Time_Mfy: now}
	srvHyper := &models.ServerSprRecords{Name: "esxi-1", NameFQDN: "esxi-1", Type: 2, Stat: 1,
		SerialNumber: "sn-hw", HWSprId: hwFine.Id, Time_Mfy: now}
	srvDup1 := &models.ServerSprRecords{Name: "srv-dup-1", NameFQDN: "srv-dup-1", Type: 0, Stat: 1,
		SerialNumber: "sn-srv-dup", Time_Mfy: now}
	srvDup2 := &models.ServerSprRecords{Name: "srv-dup-2", NameFQDN: "srv-dup-2", Type: 0, Stat: 1,
		SerialNumber: "sn-srv-dup", Time_Mfy: now}
	for _, srv := range []*models.ServerSprRecords{srvActive, srvMismatch, srvHistorical, srvHyper, srvDup1, srvDup2} {
		insertAuditServer(t, o, srv)
	}
	if _, err := o.Raw("UPDATE server_hardware SET server_id = ? WHERE id = ?", srvHyper.Id, hwFine.Id).Exec(); err != nil {
		t.Fatalf("связывание hardware: %v", err)
	}
	for _, pair := range []struct {
		serverID int64
		vmID     int64
	}{
		{srvActive.Id, vmActive.Id},
		{srvMismatch.Id, vmMismatch.Id},
		{srvHistorical.Id, vmHistorical.Id},
	} {
		if _, err := o.Raw("UPDATE vm_spr_record SET server_id = ? WHERE id = ?", pair.serverID, pair.vmID).Exec(); err != nil {
			t.Fatalf("связывание VM: %v", err)
		}
	}

	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	report, err := Run(context.Background(), o, Options{Logger: logger, RunID: "test-run"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	out := buf.String()
	t.Logf("audit log:\n%s", out)

	if report.VMsHistorical != 1 {
		t.Fatalf("VMsHistorical=%d, ожидалось 1", report.VMsHistorical)
	}
	if report.VMsActive != 4 {
		t.Fatalf("VMsActive=%d, ожидалось 4", report.VMsActive)
	}
	if report.DuplicateGroups < 3 {
		t.Fatalf("DuplicateGroups=%d, ожидалось не меньше 3", report.DuplicateGroups)
	}
	checks := []string{
		`reason="placement_field_mismatch"`,
		`field="datacenter"`,
		`reason="placement_field_missing"`,
		`reason="vm_link_to_historical_record"`,
		`op=duplicate_vm_instance_uuid severity=ERROR`,
		`op=duplicate_hardware_serial severity=ERROR`,
		`op=duplicate_server_serial severity=ERROR`,
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("в логе нет %q", want)
		}
	}
	if report.Errors < 3 {
		t.Fatalf("Errors=%d, ожидалось не меньше 3", report.Errors)
	}
}

// TestRunAuditCurrentDecommissionedAndPlacementDedup проверяет разделение
// действующих и выведенных карточек, а также отсутствие двойного логирования
// placement для ВМ.
func TestRunAuditCurrentDecommissionedAndPlacementDedup(t *testing.T) {
	setupAuditDB(t)
	o := orm.NewOrm()
	now := time.Now()

	vmCurrent := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-current", Vm_InstanceUuid: "inst-current", Vm_Uuid: "bios-current"}
	vmOld := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-old", Vm_Uuid: "bios-old"}
	insertAuditVM(t, o, vmCurrent)
	insertAuditVM(t, o, vmOld)

	srvCurrent := &models.ServerSprRecords{Name: "vm-current", NameFQDN: "vm-current", Type: 1, Stat: 1, Active: 1,
		VMSprId: vmCurrent.Id, Time_Mfy: now}
	srvActiveHist := &models.ServerSprRecords{Name: "vm-old-active", NameFQDN: "vm-old-active", Type: 1, Stat: 1, Active: 1,
		VMSprId: vmOld.Id, Time_Mfy: now}
	srvDecomm := &models.ServerSprRecords{Name: "vm-old-decomm", NameFQDN: "vm-old-decomm", Type: 1, Stat: 1, Active: 2,
		VMSprId: vmOld.Id, Time_Mfy: now}
	for _, srv := range []*models.ServerSprRecords{srvCurrent, srvActiveHist, srvDecomm} {
		insertAuditServer(t, o, srv)
	}
	if _, err := o.Raw("UPDATE vm_spr_record SET server_id = ? WHERE id = ?", srvCurrent.Id, vmCurrent.Id).Exec(); err != nil {
		t.Fatalf("связывание vmCurrent: %v", err)
	}
	if _, err := o.Raw("UPDATE vm_spr_record SET server_id = ? WHERE id = ?", srvActiveHist.Id, vmOld.Id).Exec(); err != nil {
		t.Fatalf("связывание vmOld: %v", err)
	}

	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	report, err := Run(context.Background(), o, Options{Logger: logger, RunID: "test-v2"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	out := buf.String()
	t.Logf("audit log:\n%s", out)

	if report.ServersActive != 2 || report.ServersDecommissioned != 1 {
		t.Fatalf("ServersActive=%d ServersDecommissioned=%d, ожидалось 2/1", report.ServersActive, report.ServersDecommissioned)
	}
	if !strings.Contains(out, "server_current=2 server_decommissioned=1") {
		t.Errorf("в load_summary нет server_current=2 server_decommissioned=1")
	}

	// Активная карточка с активной ВМ: placement проверяется только через
	// check_vm_placement, без дублирования в check_server_placement.
	vmPlacement := 0
	serverPlacement := 0
	activeHistWarn := false
	decommInfo := false
	dupInfo := false
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, fmt.Sprintf("source_id=%d", srvCurrent.Id)) {
			if strings.Contains(line, "op=check_vm_placement") && strings.Contains(line, `reason="placement_field_missing"`) {
				vmPlacement++
			}
			if strings.Contains(line, "op=check_server_placement") {
				serverPlacement++
			}
		}
		if strings.Contains(line, fmt.Sprintf("source_id=%d", srvActiveHist.Id)) && strings.Contains(line, `reason="vm_link_to_historical_record"`) {
			if strings.Contains(line, "severity=WARN") {
				activeHistWarn = true
			}
			if strings.Contains(line, "op=check_vm_placement") || strings.Contains(line, "op=check_server_placement") {
				t.Errorf("для исторической ВМ не должно быть placement-строк: %s", line)
			}
		}
		if strings.Contains(line, fmt.Sprintf("source_id=%d", srvDecomm.Id)) && strings.Contains(line, `reason="vm_link_to_historical_record"`) {
			if strings.Contains(line, "severity=INFO") && strings.Contains(line, `state="decommissioned"`) && strings.Contains(line, "active=2") {
				decommInfo = true
			}
		}
		if strings.Contains(line, "op=duplicate_server_vm_link severity=INFO") {
			dupInfo = true
		}
	}
	if vmPlacement != 3 || serverPlacement != 0 {
		t.Errorf("placement: check_vm_placement=%d (ожидалось 3), check_server_placement=%d (ожидалось 0)", vmPlacement, serverPlacement)
	}
	if !activeHistWarn {
		t.Errorf("активная карточка с исторической ВМ должна получить WARN с state=active")
	}
	if !decommInfo {
		t.Errorf("выведенная карточка не получила INFO с state=decommissioned/active=2")
	}
	if !dupInfo {
		t.Errorf("группа дубля с одной действующей и одной выведенной карточкой должна быть INFO")
	}
}

// TestRunAuditVMNameUsesVMNameNotGuestFQDN проверяет, что дубли карточек ВМ
// не определяются по гостевому NameFQDN: у разных ВМ он может совпадать.
func TestRunAuditVMNameUsesVMNameNotGuestFQDN(t *testing.T) {
	setupAuditDB(t)
	o := orm.NewOrm()
	now := time.Now()

	vm1 := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-a", Vm_InstanceUuid: "inst-a", Vm_Uuid: "bios-a"}
	vm2 := &models.VMSprRecord{Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", Vm_Name: "vm-b", Vm_InstanceUuid: "inst-b", Vm_Uuid: "bios-b"}
	insertAuditVM(t, o, vm1)
	insertAuditVM(t, o, vm2)

	srvA := &models.ServerSprRecords{Name: "vm-a", NameFQDN: "shared-guest-name", Type: 1, Stat: 1, Active: 1,
		Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", VMSprId: vm1.Id, Time_Mfy: now}
	srvB := &models.ServerSprRecords{Name: "vm-b", NameFQDN: "shared-guest-name", Type: 1, Stat: 1, Active: 1,
		Vcenter: "vc1", Datacenter: "DC1", Cluster: "CL1", VMSprId: vm2.Id, Time_Mfy: now}
	insertAuditServer(t, o, srvA)
	insertAuditServer(t, o, srvB)

	var buf bytes.Buffer
	report, err := Run(context.Background(), o, Options{Logger: log.New(&buf, "", 0), RunID: "test-v3"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	out := buf.String()
	if report.Errors != 0 {
		t.Fatalf("Errors=%d, ожидалось 0; лог:\n%s", report.Errors, out)
	}
	if strings.Contains(out, "op=duplicate_server_vm_name severity=") {
		t.Fatalf("разные ВМ с одинаковым гостевым FQDN ошибочно попали в дубли:\n%s", out)
	}
}

func TestRunAuditExternalCloudType3HasNoRequiredLinks(t *testing.T) {
	setupAuditDB(t)
	o := orm.NewOrm()
	srv := &models.ServerSprRecords{Name: "external-cloud-01", Type: 3, Stat: 1, Active: 1, Time_Mfy: time.Now().Local()}
	if _, err := o.Insert(srv); err != nil {
		t.Fatalf("вставка Type=3: %v", err)
	}

	var buf bytes.Buffer
	report, err := Run(context.Background(), o, Options{Logger: log.New(&buf, "", 0), RunID: "type3"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Errors != 0 || report.Warnings != 0 {
		t.Fatalf("Type=3 не должен требовать HWSprId/VMSprId/Serial/placement: report=%+v; log:\n%s", report, buf.String())
	}
}
