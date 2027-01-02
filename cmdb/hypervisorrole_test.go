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
	if serverRecordIsESXi(&models.ServerSprRecords{OS: "VMware ESXi 7.0.3"}, &oneview.Server{Identity: oneview.ServerIdentity{OperatingSystem: "Windows Server 2022"}}) {
		t.Fatal("актуальная ОС OneView не ESXi должна иметь приоритет над старой ОС записи")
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
		SerialNumber: "other-sn", OperatingSystem: "VMware ESXi 7.0.3",
	}}
	ImportServerSprFromHWInfra(&rec, srv, infra)
	if rec.Type != 2 || rec.Vcenter != "vc-perf" || rec.Datacenter != "dc-perf" {
		t.Fatalf("хост не найден/не заполнен по имени: type=%d vc=%q dc=%q cluster=%q", rec.Type, rec.Vcenter, rec.Datacenter, rec.Cluster)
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
