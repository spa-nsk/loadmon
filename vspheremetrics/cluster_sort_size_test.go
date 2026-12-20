package vspheremetrics

import (
	"testing"

	cmap "github.com/orcaman/concurrent-map/v2"
)

func TestListClustersSortedBySize(t *testing.T) {
	infra := &VMInfrastructure{
		ClusterMapList: cmap.New[*Cluster](),
		HostMapList:    cmap.New[*HostInfo](),
		VMMapList:      cmap.New[*VMPoint](),
	}
	infra.ClusterMapList.Set("small", &Cluster{Vcenter: "vc", Datacenter: "dc", Name: "small", Perf: []*CLPerf{{}, {}}})
	infra.ClusterMapList.Set("big", &Cluster{Vcenter: "vc", Datacenter: "dc", Name: "big", Perf: []*CLPerf{{}}})
	infra.ClusterMapList.Set("mid", &Cluster{Vcenter: "vc", Datacenter: "dc", Name: "mid"})
	infra.ClusterMapList.Set("other", &Cluster{Vcenter: "vc2", Datacenter: "dc", Name: "other"})

	infra.HostMapList.Set("h1", &HostInfo{Vcenter: "vc", Datacenter: "dc", Cluster: "big", Perf: []*HSPerf{{}, {}, {}}})
	infra.HostMapList.Set("h2", &HostInfo{Vcenter: "vc", Datacenter: "dc", Cluster: "big"})
	infra.HostMapList.Set("h3", &HostInfo{Vcenter: "vc", Datacenter: "dc", Cluster: "mid", Perf: []*HSPerf{{}}})
	infra.HostMapList.Set("h4", &HostInfo{Vcenter: "vc", Datacenter: "dc", Cluster: "small"})

	infra.VMMapList.Set("v1", &VMPoint{Vcenter: "vc", Datacenter: "dc", Cluster: "mid", Perf: []*VMPerf{{}, {}, {}, {}}})
	infra.VMMapList.Set("v2", &VMPoint{Vcenter: "vc", Datacenter: "dc", Cluster: "small", Perf: []*VMPerf{{}}})

	got := infra.ListClustersSortedBySize("vc", "all")
	if len(got) != 3 {
		t.Fatalf("фильтр vcenter=vc: %d кластеров, ожидалось 3", len(got))
	}
	// big: 2 хоста; mid и small: по 1 хосту и 1 ВМ, у mid больше точек метрик.
	want := []string{"big", "mid", "small"}
	for i, name := range want {
		if got[i].Name != name {
			t.Fatalf("порядок[%d]=%s, ожидался %s (%v)", i, got[i].Name, name, namesOf(got))
		}
	}
	if got[0].HostCount != 2 || got[0].VMCount != 0 || got[0].MetricCount != 4 {
		t.Fatalf("big: hosts=%d vms=%d metrics=%d, ожидалось 2/0/4", got[0].HostCount, got[0].VMCount, got[0].MetricCount)
	}
	if got[1].HostCount != 1 || got[1].VMCount != 1 || got[1].MetricCount != 5 {
		t.Fatalf("mid: hosts=%d vms=%d metrics=%d, ожидалось 1/1/5", got[1].HostCount, got[1].VMCount, got[1].MetricCount)
	}
	if got[2].MetricCount != 3 {
		t.Fatalf("small metrics=%d, ожидалось 3", got[2].MetricCount)
	}
}

func namesOf(list []*ClusterShort) []string {
	out := make([]string, len(list))
	for i, cl := range list {
		out[i] = cl.Name
	}
	return out
}
