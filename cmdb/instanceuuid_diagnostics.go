package cmdb

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"
)

func vmInstanceUUIDKey(vcenter, biosUUID string) string {
	return strings.ToLower(strings.TrimSpace(vcenter)) + "/" + strings.ToLower(strings.TrimSpace(biosUUID))
}

// InstanceUUIDDiagnostics возвращает замечания по расхождению BIOS UUID и
// Instance UUID: несколько текущих экземпляров vSphere с одним BIOS UUID
// (клон/restore) и записи vm_spr_record, у которых Instance UUID отличается
// от текущего vSphere при том же BIOS UUID. Записи без Instance UUID
// (исторические) не проверяются и не перезаписываются.
func InstanceUUIDDiagnostics(vms []*models.VMSprRecord, local []*vsphere.VMPoint) []string {
	byBios := make(map[string][]*vsphere.VMPoint)
	for _, vm := range local {
		if vm == nil || strings.TrimSpace(vm.UUID) == "" || strings.TrimSpace(vm.InstanceUUID) == "" {
			continue
		}
		key := vmInstanceUUIDKey(vm.Vcenter, vm.UUID)
		byBios[key] = append(byBios[key], vm)
	}
	var out []string
	for key, list := range byBios {
		instances := make(map[string]struct{}, len(list))
		for _, vm := range list {
			instances[strings.ToLower(strings.TrimSpace(vm.InstanceUUID))] = struct{}{}
		}
		if len(instances) <= 1 {
			continue
		}
		ids := make([]string, 0, len(instances))
		for id := range instances {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		out = append(out, fmt.Sprintf("BIOS UUID %s: несколько Instance UUID (%s) в текущем vSphere — возможен clone/restore или дубликат", key, strings.Join(ids, ", ")))
	}
	for _, rec := range vms {
		if rec == nil || strings.TrimSpace(rec.Vm_Uuid) == "" || strings.TrimSpace(rec.Vm_InstanceUuid) == "" {
			continue
		}
		key := vmInstanceUUIDKey(rec.Vcenter, rec.Vm_Uuid)
		list := byBios[key]
		if len(list) == 0 {
			continue
		}
		var mismatch []string
		for _, vm := range list {
			if !strings.EqualFold(strings.TrimSpace(vm.InstanceUUID), strings.TrimSpace(rec.Vm_InstanceUuid)) {
				mismatch = append(mismatch, strings.TrimSpace(vm.InstanceUUID))
			}
		}
		if len(mismatch) == 0 {
			continue
		}
		sort.Strings(mismatch)
		out = append(out, fmt.Sprintf("ВМ %s (BIOS UUID %s): Instance UUID изменился по сравнению с vm_spr_record: в БД %s, в vSphere %s — возможен clone/restore, требуется проверка", rec.Vm_Name, key, rec.Vm_InstanceUuid, strings.Join(mismatch, ", ")))
	}
	sort.Strings(out)
	return out
}

func logInstanceUUIDDiagnostics(vms []*models.VMSprRecord, local []*vsphere.VMPoint) int {
	issues := InstanceUUIDDiagnostics(vms, local)
	for _, issue := range issues {
		log.Printf("serverstate: Instance UUID: %s", issue)
	}
	if len(issues) > 0 {
		log.Printf("serverstate: Instance UUID: обнаружено расхождений: %d", len(issues))
	}
	return len(issues)
}
