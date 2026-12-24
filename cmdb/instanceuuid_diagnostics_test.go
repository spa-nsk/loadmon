package cmdb

import (
	"strings"
	"testing"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

func TestInstanceUUIDDiagnostics(t *testing.T) {
	vms := []*models.VMSprRecord{
		{Vcenter: "vc", Vm_Name: "vm-old", Vm_Uuid: "BIOS-1", Vm_InstanceUuid: "inst-old"},
		{Vcenter: "vc", Vm_Name: "vm-history", Vm_Uuid: "BIOS-2", Vm_InstanceUuid: ""},
	}
	local := []*vsphere.VMPoint{
		{Vcenter: "vc", Name: "vm-old", UUID: "bios-1", InstanceUUID: "inst-new"},
		{Vcenter: "vc", Name: "vm-history", UUID: "bios-2", InstanceUUID: "inst-history-new"},
		{Vcenter: "vc", Name: "clone-a", UUID: "bios-3", InstanceUUID: "inst-a"},
		{Vcenter: "vc", Name: "clone-b", UUID: "bios-3", InstanceUUID: "inst-b"},
	}
	issues := InstanceUUIDDiagnostics(vms, local)
	if len(issues) != 2 {
		t.Fatalf("issues=%v", issues)
	}
	joined := strings.Join(issues, "\n")
	if !strings.Contains(joined, "BIOS UUID vc/bios-3") || !strings.Contains(joined, "vm-old") {
		t.Fatalf("unexpected issues: %s", joined)
	}
	if strings.Contains(joined, "vm-history") {
		t.Fatalf("запись без Instance UUID не должна считаться расхождением: %s", joined)
	}
}
