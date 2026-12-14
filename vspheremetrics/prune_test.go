package vspheremetrics

import (
	"testing"

	cmap "github.com/orcaman/concurrent-map/v2"
)

// TestPruneStaleClustersNow проверяет, что после ночного сохранения
// удаляются только помеченные Stale кластеры, а живые остаются.
func TestPruneStaleClustersNow(t *testing.T) {
	infra := &VMInfrastructure{ClusterMapList: cmap.New[*Cluster]()}
	infra.ClusterMapList.Set("stale", &Cluster{Name: "gone", Stale: true})
	infra.ClusterMapList.Set("live", &Cluster{Name: "live"})

	infra.PruneStaleClustersNow()

	if _, ok := infra.ClusterMapList.Get("stale"); ok {
		t.Fatal("Stale-кластер должен быть удалён после ночного сохранения")
	}
	if _, ok := infra.ClusterMapList.Get("live"); !ok {
		t.Fatal("живой кластер не должен удаляться")
	}
}
