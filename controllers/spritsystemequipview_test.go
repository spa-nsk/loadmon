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

// TestITSystemFormatGb: объёмы в интерфейсе - ГБ до 1024, дальше ТБ.
func TestITSystemFormatGb(t *testing.T) {
	cases := map[float64]string{
		0:    "—",
		500:  "500 ГБ",
		1024: "1.0 ТБ",
		1536: "1.5 ТБ",
	}
	for gb, want := range cases {
		if got := itSysFormatGb(gb); got != want {
			t.Errorf("itSysFormatGb(%v) = %q, ожидалось %q", gb, got, want)
		}
	}
}

// TestITSystemStorageTotals: один LUN не суммируется дважды (ВМ + кластер),
// берётся максимальный известный размер.
func TestITSystemStorageTotals(t *testing.T) {
	n, total := itSysStorageTotals([]stBinding{
		{Kind: "vm", Who: "vm-1", LUN: "LUN-A", Gb: 500},
		{Kind: "cluster", Who: "cl-1", LUN: "lun-a", Gb: 500}, // тот же LUN, другой регистр
		{Kind: "cluster", Who: "cl-2", LUN: "LUN-B", Gb: 1536},
		{Kind: "server", Who: "srv-1", LUN: "LUN-A", Gb: 400}, // меньший размер не должен уменьшить
	})
	if n != 2 {
		t.Fatalf("уникальных LUN: %d, ожидалось 2", n)
	}
	if total != 2036 {
		t.Fatalf("суммарный размер: %v, ожидалось 2036", total)
	}
}

// TestBuildITSystemListBlocksOrder проверяет новый порядок уровней:
// 1) ВМ ИТ-системы; 2) кластеры с её ВМ; 3) кластеры с её гипервизорами и LUN;
// 4) оборудование (гипервизоры, аппаратные серверы, СХД).
func TestBuildITSystemListBlocksOrder(t *testing.T) {
	list := []itSysEquipListItem{
		{Key: "vm:2", Kind: "vm", InSys: true, Name: "vm-1"},
		{Key: "server:1", Kind: "host", InSys: true, Name: "esx-1"},
		{Key: "server:3", Kind: "server", InSys: true, Name: "srv-1"},
		{Key: "storage:10", Kind: "storage", Name: "st-1"},
	}
	hosts := map[int64]*itHost{
		1: {spr: models.ServerSprRecords{Id: 1, Type: 2, Cluster: "K1", Name: "esx-1"}, inSys: true, cluster: "K1"},
	}
	vmRefs := []vmRef{{spr: models.ServerSprRecords{Id: 2, Type: 1, Name: "vm-1", VMSprId: 77}, key: "vm:2"}}
	vmRec := map[string]models.VMSprRecord{"vm:2": {Cluster: "K1"}}
	clLun := map[string][]rackViewKV{"K1": {{K: "LUN", V: "LUN-01 — st-1 (500 ГБ)"}}}
	clTot := map[string]float64{"K1": 500}

	blocks := buildITSystemListBlocks(list, hosts, nil, vmRefs, vmRec, clLun, clTot)
	if len(blocks) != 4 {
		t.Fatalf("блоков %d, ожидалось 4", len(blocks))
	}
	wantTitles := []string{
		"1. Виртуальные серверы ИТ-системы",
		"2. Кластеры с виртуальными машинами ИТ-системы",
		"3. Кластеры с гипервизорами ИТ-системы",
		"4. Оборудование ИТ-системы",
	}
	for i, want := range wantTitles {
		if blocks[i].Title != want {
			t.Errorf("блок %d: %q, ожидалось %q", i, blocks[i].Title, want)
		}
	}
	if len(blocks[0].Keys) != 1 || blocks[0].Keys[0] != "vm:2" {
		t.Errorf("уровень 1 (ВМ): %+v", blocks[0].Keys)
	}
	// уровень 2: кластер с ВМ
	if len(blocks[1].Children) != 1 || blocks[1].Children[0].Title != "Кластер K1" {
		t.Fatalf("уровень 2: %+v", blocks[1].Children)
	}
	// уровень 3: кластер с гипервизором + строки LUN
	if len(blocks[2].Children) != 1 {
		t.Fatalf("уровень 3: %+v", blocks[2].Children)
	}
	c3 := blocks[2].Children[0]
	if len(c3.Keys) != 1 || c3.Keys[0] != "server:1" {
		t.Errorf("уровень 3, ключи гипервизоров: %+v", c3.Keys)
	}
	if len(c3.Rows) != 1 || c3.Rows[0].V != "LUN-01 — st-1 (500 ГБ)" {
		t.Errorf("уровень 3, строки LUN: %+v", c3.Rows)
	}
	if c3.Hint != "LUN: 1 · 500 ГБ" {
		t.Errorf("уровень 3, итог: %q", c3.Hint)
	}
	// уровень 4: гипервизор, аппаратный сервер, СХД
	var names []string
	for _, c := range blocks[3].Children {
		names = append(names, c.Title)
	}
	want4 := []string{"Гипервизоры ИТ-системы", "Аппаратные серверы", "СХД (LUN кластеров, ВМ, RDM и серверов)"}
	if len(names) != len(want4) {
		t.Fatalf("уровень 4: %+v", names)
	}
	for i := range want4 {
		if names[i] != want4[i] {
			t.Errorf("уровень 4, блок %d: %q, ожидалось %q", i, names[i], want4[i])
		}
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
