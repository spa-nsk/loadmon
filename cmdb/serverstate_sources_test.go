package cmdb

import (
	"testing"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

func TestResolveLocalVMInstanceUUIDPriority(t *testing.T) {
	vm := &vsphere.VMPoint{
		Vcenter: "vc", Datacenter: "dc", Cluster: "cl", Name: "vm",
		UUID: "bios-1", InstanceUUID: "inst-1",
	}
	s := &serverStateSources{
		vmByKey: map[string]*vsphere.VMPoint{
			"vc/dc/cl/vm": vm,
		},
		vmByVcUUID: map[string]*vsphere.VMPoint{
			"vc/bios-1": vm,
		},
		vmByVcInstanceUUID: map[string]*vsphere.VMPoint{
			"vc/inst-1": vm,
		},
		vmByVcName: map[string]*vsphere.VMPoint{
			"vc/vm": vm,
		},
	}
	rec := &models.VMSprRecord{Vcenter: "vc", Datacenter: "dc", Cluster: "cl", Vm_Name: "vm", Vm_Uuid: "bios-1", Vm_InstanceUuid: "inst-1"}
	if got, _ := s.resolveLocalVM(rec); got != vm {
		t.Fatal("ВМ с совпадающим Instance UUID должна находиться")
	}
	clone := *rec
	clone.Vm_InstanceUuid = "inst-2"
	if got, _ := s.resolveLocalVM(&clone); got != nil {
		t.Fatal("запись с другим Instance UUID не должна склеиваться по BIOS UUID")
	}
	hist := *rec
	hist.Vm_InstanceUuid = ""
	if got, _ := s.resolveLocalVM(&hist); got != vm {
		t.Fatal("историческая запись без Instance UUID должна находиться по BIOS UUID")
	}
	// Переименование/перенос: имя и cluster в записи уже не совпадают с
	// текущими, но Instance UUID тот же - запись должна найтись по нему.
	renamed := *rec
	renamed.Vm_Name = "vm-renamed"
	renamed.Cluster = "other-cluster"
	if got, _ := s.resolveLocalVM(&renamed); got != vm {
		t.Fatal("ВМ должна находиться по Instance UUID после переименования/переноса")
	}
	// Удаление: в локальном пуле ВМ нет.
	empty := &serverStateSources{
		vmByKey: map[string]*vsphere.VMPoint{}, vmByVcUUID: map[string]*vsphere.VMPoint{},
		vmByVcInstanceUUID: map[string]*vsphere.VMPoint{}, vmByVcName: map[string]*vsphere.VMPoint{},
	}
	if got, _ := empty.resolveLocalVM(rec); got != nil {
		t.Fatal("удалённая ВМ не должна находиться")
	}
	// Повторное появление с тем же BIOS, но новым Instance UUID не должно
	// подменять старую запись.
	reappeared := *rec
	reappeared.Vm_InstanceUuid = "inst-new"
	if got, _ := s.resolveLocalVM(&reappeared); got != nil {
		t.Fatal("новый Instance UUID при том же BIOS не должен сопоставляться старой записи")
	}
}
