package vspheremetrics

import (
	"testing"

	cmap "github.com/orcaman/concurrent-map/v2"
)

// TestRefreshClusterHostsRestoresCPU проверяет сценарий, из-за которого в
// cluster_record попадали нулевые CPU/RAM: кластер пересоздан, хосты уже
// есть в HostMapList, но cl.Hosts пуст (UpdateHosts известные хосты не
// обрабатывает). После refreshClusterHosts CalcPerfomance должен дать
// ненулевые агрегаты.
func TestRefreshClusterHostsRestoresCPU(t *testing.T) {
	infra := &VMInfrastructure{HostMapList: cmap.New[*HostInfo]()}
	infra.HostMapList.Set("vc/1", &HostInfo{
		Vcenter: "vc", Datacenter: "dc", Cluster: "cl",
		CPUMhz: 2400, NumCPUCores: 8, MemorySizeGB: 512,
	})
	infra.HostMapList.Set("vc/2", &HostInfo{
		Vcenter: "vc", Datacenter: "dc", Cluster: "cl",
		CPUMhz: 2400, NumCPUCores: 8, MemorySizeGB: 512,
	})
	infra.HostMapList.Set("vc/3", &HostInfo{
		Vcenter: "vc", Datacenter: "dc", Cluster: "other",
		CPUMhz: 9999, NumCPUCores: 64, MemorySizeGB: 4096,
	})

	cl := &Cluster{Vcenter: "vc", Datacenter: "dc", Name: "cl"}
	infra.refreshClusterHosts(cl)
	if len(cl.Hosts) != 2 {
		t.Fatalf("в кластер попало %d хостов, ожидалось 2", len(cl.Hosts))
	}

	cl.CalcPerfomance()
	if cl.AllNumCPUCores != 16 {
		t.Fatalf("AllNumCPUCores=%d, ожидалось 16", cl.AllNumCPUCores)
	}
	if cl.CPUMhzAvg != 2400 {
		t.Fatalf("CPUMhzAvg=%d, ожидалось 2400", cl.CPUMhzAvg)
	}
	if cl.AllMemorySizeGB != 1024 {
		t.Fatalf("AllMemorySizeGB=%v, ожидалось 1024", cl.AllMemorySizeGB)
	}
}
