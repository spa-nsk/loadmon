package controllers

import (
	"testing"

	"loadmon/models"
)

// TestITSystemHypClusterLUNs проверяет привязку LUN к кластерам гипервизоров
// ИТ-системы: для системы из одних гипервизоров (без ВМ) это единственный
// способ показать её СХД (2026-12-04).
func TestITSystemHypClusterLUNs(t *testing.T) {
	clusters := map[hypClusterKey]string{
		{"vc1", "cluster-a"}: "Cluster-A",
		{"vc1", "cluster-b"}: "Cluster-B",
	}
	vols := []models.StorageVolumes{
		{StorageSystemsId: 10, Vcenter: "VC1", Cluster: "cluster-a", VirtualName: "LUN-01", CapacityGb: 500}, // регистр не важен
		{StorageSystemsId: 10, Vcenter: "vc1", Cluster: "Cluster-B", UID: "naa.6001"},                     // имя берётся из UID
		{StorageSystemsId: 11, Vcenter: "vc1", Cluster: "cluster-a", ShortName: "SHORT-01"},               // имя из ShortName
		{StorageSystemsId: 10, Vcenter: "vc1", Cluster: "cluster-c", VirtualName: "LUN-OTHER"},            // чужой кластер
		{StorageSystemsId: 0, Vcenter: "vc1", Cluster: "cluster-a", VirtualName: "LUN-NOSTOR"},            // без СХД
		{StorageSystemsId: 10, Vcenter: "vc1", Cluster: "cluster-a"},                                      // без имени LUN
	}

	got := itSysHypClusterLUNs(vols, clusters, nil)
	if len(got) != 3 {
		t.Fatalf("получено %d привязок, ожидалось 3: %+v", len(got), got)
	}
	// порядок соответствует порядку томов
	want := []struct {
		storage int64
		who     string
		lun     string
	}{
		{10, "Cluster-A", "LUN-01"},
		{10, "Cluster-B", "naa.6001"},
		{11, "Cluster-A", "SHORT-01"},
	}
	for i, w := range want {
		if got[i].StorageID != w.storage || got[i].Binding.Who != w.who || got[i].Binding.LUN != w.lun {
			t.Errorf("привязка %d = %+v, ожидалось %d/%s/%s", i, got[i], w.storage, w.who, w.lun)
		}
		if got[i].Binding.Kind != "cluster" {
			t.Errorf("Kind = %q, ожидалось cluster", got[i].Binding.Kind)
		}
	}
}

// TestITSystemHypClusterLUNsSkipsBound: LUN, уже показанный по ВМ/серверу, не
// дублируется строкой «Кластер → LUN»; один LUN в двух кластерах выводится дважды.
func TestITSystemHypClusterLUNsSkipsBound(t *testing.T) {
	clusters := map[hypClusterKey]string{
		{"vc1", "cluster-a"}: "Cluster-A",
		{"vc1", "cluster-b"}: "Cluster-B",
	}
	vols := []models.StorageVolumes{
		{StorageSystemsId: 10, Vcenter: "vc1", Cluster: "cluster-a", VirtualName: "LUN-VM"},
		{StorageSystemsId: 10, Vcenter: "vc1", Cluster: "cluster-a", VirtualName: "LUN-FREE"},
		{StorageSystemsId: 10, Vcenter: "vc1", Cluster: "cluster-b", VirtualName: "LUN-FREE"},
	}
	skip := map[int64]map[string]bool{10: {"lun-vm": true}}

	got := itSysHypClusterLUNs(vols, clusters, skip)
	if len(got) != 2 {
		t.Fatalf("получено %d привязок, ожидалось 2: %+v", len(got), got)
	}
	if got[0].Binding.Who != "Cluster-A" || got[0].Binding.LUN != "LUN-FREE" {
		t.Errorf("первая привязка = %+v", got[0])
	}
	if got[1].Binding.Who != "Cluster-B" || got[1].Binding.LUN != "LUN-FREE" {
		t.Errorf("вторая привязка = %+v", got[1])
	}
}

// TestITSystemHypClusterLUNsNoClusters: без кластеров гипервизоров привязок нет.
func TestITSystemHypClusterLUNsNoClusters(t *testing.T) {
	vols := []models.StorageVolumes{{StorageSystemsId: 1, Vcenter: "vc1", Cluster: "cl", VirtualName: "L"}}
	if got := itSysHypClusterLUNs(vols, nil, nil); len(got) != 0 {
		t.Fatalf("привязки без кластеров: %+v", got)
	}
}

// TestITSystemStorageBindingRowsCluster: строка «Кластер → LUN» попадает в
// карточку СХД и в правый список, вместе с ВМ и серверами.
func TestITSystemStorageBindingRowsCluster(t *testing.T) {
	rows := itSysStorageBindingRows([]stBinding{
		{Kind: "server", Who: "srv-01", LUN: "LUN-S", Gb: 100},
		{Kind: "cluster", Who: "Cluster-A", LUN: "LUN-C", Gb: 500},
		{Kind: "vm", Who: "vm-01", LUN: "LUN-V"},
	})
	labels := map[string]string{}
	for _, r := range rows {
		labels[r.K] = r.V
	}
	if labels["Кластер → LUN"] != "Cluster-A → LUN-C (500 ГБ)" {
		t.Errorf("строка кластера: %q", labels["Кластер → LUN"])
	}
	if labels["Сервер → LUN"] != "srv-01 → LUN-S (100 ГБ)" {
		t.Errorf("строка сервера: %q", labels["Сервер → LUN"])
	}
	if labels["ВМ → LUN"] != "vm-01 → LUN-V" {
		t.Errorf("строка ВМ: %q", labels["ВМ → LUN"])
	}
}
