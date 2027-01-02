package cmdb

import (
	"testing"
	"time"

	"github.com/beego/beego/v2/client/orm"
	oneview "github.com/spa-nsk/oneview2"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

func TestServerRecordIsESXi(t *testing.T) {
	if !serverRecordIsESXi(&models.ServerSprRecords{OS: "VMware ESXi 7.0.3"}, nil) {
		t.Fatal("ESXi в сохранённой ОС должен определяться как гипервизор")
	}
	if !serverRecordIsESXi(&models.ServerSprRecords{}, &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "VMware ESXi 7.0.3"}}) {
		t.Fatal("ESXi в ОС OneView должен определяться как гипервизор")
	}
	if !serverRecordIsESXi(&models.ServerSprRecords{}, &oneview.Server{Identity: oneview.ServerIdentity{HostOsType: "VMware ESXi"}}) {
		t.Fatal("ESXi в HostOsType OneView должен определяться как гипервизор")
	}
	if !serverRecordIsESXi(&models.ServerSprRecords{OS: "VMware ESXi 7.0.3"}, &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "Windows Server 2022"}}) {
		t.Fatal("сохранённая ОС VMware должна иметь приоритет над OneView")
	}
	if !serverRecordIsESXi(&models.ServerSprRecords{OS: "VMware ESXi 7.0.3"}, &oneview.Server{Identity: oneview.ServerIdentity{HostOsType: "12"}}) {
		t.Fatal("числовой код типа ОС OneView не должен перекрывать сохранённую ESXi")
	}
	if serverRecordIsESXi(&models.ServerSprRecords{OS: "Windows Server 2022"}, nil) {
		t.Fatal("обычная ОС не должна определяться как ESXi")
	}
}

func TestImportServerSprFromHWInfraKeepsESXiWithoutVSphereHost(t *testing.T) {
	rec := models.ServerSprRecords{Type: 0, Vcenter: "vc-old", Datacenter: "dc-old", Cluster: "cl-old"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "VMware ESXi 7.0.3"}}
	ImportServerSprFromHWInfra(&rec, srv, nil)
	if rec.Type != 2 {
		t.Fatalf("Type=%d, ожидалось 2 для ESXi из OneView без хоста vSphere", rec.Type)
	}
	if rec.Vcenter != "vc-old" || rec.Datacenter != "dc-old" || rec.Cluster != "cl-old" {
		t.Fatalf("размещение ESXi не должно очищаться: %q %q %q", rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
}

func TestImportServerSprFromHWInfraFindsHostByVirtualSerial(t *testing.T) {
	infra := &vsphere.VMInfrastructure{}
	infra.Init()
	host := &vsphere.HostInfo{
		Name: "esxi-perftest-04.global.bcs", SerialNumber: "virtual-sn",
		Vcenter: "vc-perf", Datacenter: "dc-perf", Cluster: "esxi-perftest-04", ClusterID: "cluster-id",
	}
	infra.HostBySNMapList.Set("virtual-sn", host)
	infra.HostMapList.Set("vc-perf/host-ref", host)

	rec := models.ServerSprRecords{Type: 0, OS: "VMware ESXi 7.0.3"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{
		SerialNumber: "real-sn", VirtualSerialNumber: "virtual-sn",
		OperatingSystem: "VMware ESXi 7.0.3",
	}}
	ImportServerSprFromHWInfra(&rec, srv, infra)
	if rec.Type != 2 {
		t.Fatalf("Type=%d, ожидалось 2", rec.Type)
	}
	if rec.Vcenter != "vc-perf" || rec.Datacenter != "dc-perf" || rec.Cluster != "esxi-perftest-04" || rec.ClusterId != "cluster-id" {
		t.Fatalf("размещение не заполнено из vSphere: %q %q %q %q", rec.Vcenter, rec.Datacenter, rec.Cluster, rec.ClusterId)
	}
}

func TestImportServerSprFromHWInfraFindsStandaloneHostByName(t *testing.T) {
	infra := &vsphere.VMInfrastructure{}
	infra.Init()
	host := &vsphere.HostInfo{
		Name: "esxi-perftest-04.global.bcs", SerialNumber: "vsphere-sn",
		Vcenter: "vc-perf", Datacenter: "dc-perf", Cluster: "esxi-perftest-04.global.bcs",
	}
	infra.HostBySNMapList.Set("vsphere-sn", host)
	infra.HostMapList.Set("vc-perf/host-ref", host)

	rec := models.ServerSprRecords{Type: 0, Name: "esxi-perftest-04", NameFQDN: "esxi-perftest-04.global.bcs"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{
		SerialNumber: "other-sn", OperatingSystem: "Not specified",
	}}
	host.ProductFullName = "VMware ESXi 8.0.3 build-test"
	ImportServerSprFromHWInfra(&rec, srv, infra)
	if rec.Type != 2 || rec.Vcenter != "vc-perf" || rec.Datacenter != "dc-perf" {
		t.Fatalf("хост не найден/не заполнен по имени: type=%d vc=%q dc=%q cluster=%q", rec.Type, rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
	if rec.OS != host.ProductFullName {
		t.Fatalf("ОС VMware должна иметь приоритет над OneView: got %q", rec.OS)
	}
}

func TestReconcileServerSprRecordSetsHypervisorFromOneViewOS(t *testing.T) {
	setupVMRenameDB(t)
	o := orm.NewOrm()
	rec := &models.ServerSprRecords{
		Name: "esxi-perftest-04", NameFQDN: "esxi-perftest-04.global.bcs",
		Type: 0, Stat: 1, Active: 1, OS: "VMware ESXi 7.0.3",
		Time_Mfy: time.Now(),
	}
	id, err := o.Insert(rec)
	if err != nil {
		t.Fatalf("вставка server_spr_records: %v", err)
	}
	rec.Id = id
	src := &serverStateSources{
		localVC: map[string]bool{}, syncedVC: map[string]bool{},
		vmSpr: map[int64]*models.VMSprRecord{}, hw: map[int64]*models.ServerHardware{},
		hostBySN: map[string]*vsphere.HostInfo{}, hostByName: map[string]*vsphere.HostInfo{},
		ovCertain: true,
		ovBySN:    map[string]*oneview.Server{},
		ovByVSN:   map[string]*oneview.Server{},
		ovByName:  map[string]*oneview.Server{},
		zabbixOn:  map[int64]bool{}, scomOn: map[int64]bool{},
	}
	ovSrv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "VMware ESXi 7.0.3"}}
	src.ovByName[shortLower(rec.Name)] = ovSrv
	if res := reconcileServerSprRecord(o, src, rec); res != reconcileUpdated {
		t.Fatalf("reconcile result=%v, ожидалось обновление", res)
	}
	got := models.ServerSprRecords{Id: rec.Id}
	if err := o.Read(&got, "Id"); err != nil {
		t.Fatalf("чтение server_spr_records: %v", err)
	}
	if got.Type != 2 {
		t.Fatalf("Type=%d, ожидалось 2 после reconcile ESXi из OneView", got.Type)
	}
}

func TestImportServerSprFromHWInfraKeepsType2WhenOneViewOSUnknown(t *testing.T) {
	rec := models.ServerSprRecords{Type: 2, OS: "VMware ESXi 8.0.3", Vcenter: "vc", Datacenter: "dc", Cluster: "cl"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "Not specified"}}
	ImportServerSprFromHWInfra(&rec, srv, nil)
	if rec.Type != 2 || rec.Vcenter != "vc" || rec.Datacenter != "dc" || rec.Cluster != "cl" || rec.OS != "VMware ESXi 8.0.3" {
		t.Fatalf("ESXi/его ОС не должны затираться неизвестной ОС OneView: type=%d vc=%q dc=%q cl=%q os=%q", rec.Type, rec.Vcenter, rec.Datacenter, rec.Cluster, rec.OS)
	}
}

func TestImportServerSprFromHWInfraDemotesWhenOSExplicitlyNonESXi(t *testing.T) {
	rec := models.ServerSprRecords{Type: 2, OS: "Windows Server 2022", Vcenter: "vc", Datacenter: "dc", Cluster: "cl"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "Windows Server 2022"}}
	ImportServerSprFromHWInfra(&rec, srv, nil)
	if rec.Type != 0 {
		t.Fatalf("Type=%d, ожидалось 0 при явной не-ESXi ОС OneView", rec.Type)
	}
	if rec.Vcenter != "" || rec.Datacenter != "" || rec.Cluster != "" {
		t.Fatalf("размещение должно очищаться при смене роли: %q %q %q", rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
}

func TestAppendPlacementFromHardwareSource(t *testing.T) {
	rec := models.ServerSprRecords{}
	fields := appendPlacementFromHardwareSource(&rec, &models.ServerHardware{
		SourceUpdate: "Vmware s-msk01-msvc01.global.bcs MSKM1-MS CL-MSK1-MS-PROD-01",
	}, nil)
	if rec.Vcenter != "s-msk01-msvc01.global.bcs" || rec.Datacenter != "MSKM1-MS" || rec.Cluster != "CL-MSK1-MS-PROD-01" {
		t.Fatalf("размещение не восстановлено: %q %q %q", rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
	if len(fields) != 3 {
		t.Fatalf("поля обновления=%v, ожидалось 3", fields)
	}
	// Поля с пробелами/заглушками не разбираем: лучше не заполнить, чем заполнить неверно.
	rec = models.ServerSprRecords{}
	appendPlacementFromHardwareSource(&rec, &models.ServerHardware{
		SourceUpdate: "Vmware vc (датацентр не определён) (кластер не определён)",
	}, nil)
	if rec.Vcenter != "" || rec.Datacenter != "" || rec.Cluster != "" {
		t.Fatalf("неоднозначный SourceUpdate не должен заполняться: %q %q %q", rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
}

func TestReconcileServerSprRecordRestoresESXiAndPlacementFromHardwareSource(t *testing.T) {
	setupVMRenameDB(t)
	o := orm.NewOrm()
	rec := &models.ServerSprRecords{
		Name: "esxi-m1ms-03", NameFQDN: "esxi-m1ms-03.global.bcs",
		Type: 0, Stat: 1, Active: 1, OS: "VMware ESXi 8.0.3", HWSprId: 777,
		Time_Mfy: time.Now(),
	}
	id, err := o.Insert(rec)
	if err != nil {
		t.Fatalf("вставка server_spr_records: %v", err)
	}
	rec.Id = id
	src := &serverStateSources{
		localVC: map[string]bool{}, syncedVC: map[string]bool{},
		vmSpr:    map[int64]*models.VMSprRecord{},
		hw:       map[int64]*models.ServerHardware{777: {Id: 777, PowerState: 2, Active: 1, SourceUpdate: "Vmware vc-msk dc-msk cl-msk"}},
		hostBySN: map[string]*vsphere.HostInfo{}, hostByName: map[string]*vsphere.HostInfo{},
		ovCertain: true,
		ovBySN:    map[string]*oneview.Server{}, ovByVSN: map[string]*oneview.Server{}, ovByName: map[string]*oneview.Server{},
		zabbixOn: map[int64]bool{}, scomOn: map[int64]bool{},
	}
	ovSrv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "VMware ESXi 8.0.3"}}
	src.ovByName[shortLower(rec.Name)] = ovSrv
	if res := reconcileServerSprRecord(o, src, rec); res != reconcileUpdated {
		t.Fatalf("reconcile result=%v, ожидалось обновление", res)
	}
	got := models.ServerSprRecords{Id: rec.Id}
	if err := o.Read(&got, "Id"); err != nil {
		t.Fatalf("чтение server_spr_records: %v", err)
	}
	if got.Type != 2 || got.Vcenter != "vc-msk" || got.Datacenter != "dc-msk" || got.Cluster != "cl-msk" {
		t.Fatalf("после reconcile ожидались Type=2 и размещение из SourceUpdate: type=%d %q %q %q", got.Type, got.Vcenter, got.Datacenter, got.Cluster)
	}
}

func TestImportServerSprFromHWInfraKeepsType2WhenBothOSUnknown(t *testing.T) {
	rec := models.ServerSprRecords{Type: 2, Vcenter: "vc", Datacenter: "dc", Cluster: "cl"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "не указано", HostOsType: "Unknown"}}
	ImportServerSprFromHWInfra(&rec, srv, nil)
	if rec.Type != 2 || rec.Vcenter != "vc" || rec.Datacenter != "dc" || rec.Cluster != "cl" {
		t.Fatalf("без явной не-ESXi ОС гипервизор нельзя демотировать: type=%d vc=%q dc=%q cl=%q", rec.Type, rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
}

func TestImportServerSprFromHWInfraOneViewNonESXiRoleChangeIsTwoStep(t *testing.T) {
	rec := models.ServerSprRecords{Type: 2, OS: "VMware ESXi 8.0.3", Vcenter: "vc", Datacenter: "dc", Cluster: "cl"}
	srv := &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "Windows Server 2022"}}
	// Первый проход: сохранённая ОС VMware ещё ESXi — приоритет у неё, Type/placement сохраняются,
	// но значимая ОС OneView обновляет сохранённую ОС.
	ImportServerSprFromHWInfra(&rec, srv, nil)
	if rec.Type != 2 || rec.OS != "Windows Server 2022" {
		t.Fatalf("первый проход: ожидались Type=2 и обновлённая ОС OneView, получено type=%d os=%q", rec.Type, rec.OS)
	}
	// Второй проход: сохранённая ОС уже явно не-ESXi — теперь допустима демоция.
	ImportServerSprFromHWInfra(&rec, srv, nil)
	if rec.Type != 0 || rec.Vcenter != "" || rec.Datacenter != "" || rec.Cluster != "" {
		t.Fatalf("второй проход: ожидалась демоция и очистка размещения, получено type=%d vc=%q dc=%q cl=%q", rec.Type, rec.Vcenter, rec.Datacenter, rec.Cluster)
	}
}
