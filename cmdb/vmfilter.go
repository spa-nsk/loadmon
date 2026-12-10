package cmdb

import "strings"

// IsVCLSVM сообщает, что имя виртуальной машины принадлежит служебной ВМ
// vSphere Cluster Services (vCLS-...). Такие ВМ создаёт сам vCenter для
// кластерных сервисов; в учёте Loadmon они не нужны и в БД не пишутся — ни
// ночным сохранением (SaveVMRecord), ни обновлением справочника (UpdateSprVM).
func IsVCLSVM(name string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(name)), "vcls-")
}
