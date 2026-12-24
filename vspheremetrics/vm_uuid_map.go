package vspheremetrics

import "strings"

// VMIdentityKey возвращает Instance UUID, если он заполнен, иначе BIOS UUID.
// Ключ должен использоваться вместе с Vcenter (Instance UUID не гарантирует
// глобальную уникальность между разными vCenter).
func (vm *VMPoint) VMIdentityKey() string {
	if vm == nil {
		return ""
	}
	if s := strings.TrimSpace(vm.InstanceUUID); s != "" {
		return s
	}
	return strings.TrimSpace(vm.UUID)
}

func vmUUIDMapKey(vcenter, id string) string {
	return vcenter + "/" + strings.TrimSpace(id)
}

func setVMUUIDMapKeys(infra *VMInfrastructure, vcenter string, vm *VMPoint) {
	if infra == nil || vm == nil {
		return
	}
	if vm.UUID != "" {
		infra.VMUUIDMapList.Set(vmUUIDMapKey(vcenter, vm.UUID), vm)
	}
	if vm.InstanceUUID != "" {
		infra.VMUUIDMapList.Set(vmUUIDMapKey(vcenter, vm.InstanceUUID), vm)
	}
}

func removeVMUUIDMapKeys(infra *VMInfrastructure, vcenter, bios, instance string, vm *VMPoint) {
	if infra == nil || vm == nil {
		return
	}
	for _, id := range []string{bios, instance} {
		if strings.TrimSpace(id) == "" {
			continue
		}
		key := vmUUIDMapKey(vcenter, id)
		if cur, ok := infra.VMUUIDMapList.Get(key); ok && cur == vm {
			infra.VMUUIDMapList.Remove(key)
		}
	}
}
