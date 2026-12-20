package vspheremetrics

import "sort"

// clusterSizeKey - ключ группировки хостов и ВМ по кластеру.
func clusterSizeKey(vcenter, datacenter, cluster string) string {
	return vcenter + "\x00" + datacenter + "\x00" + cluster
}

// ListClustersSortedBySize возвращает краткий список кластеров,
// отфильтрованный как GetCluster ("all" — без фильтра), по убыванию
// числа хостов, затем числа ВМ, затем объёма метрик всего кластера.
// MetricCount — точки Perf самого кластера плюс Perf его хостов и ВМ:
// это объём данных, который ночная запись сохраняет по кластеру.
// Счётчики считаются по текущим HostMapList/VMMapList, а не по
// полям Cluster.HostCount/VMCount, которые могут отставать.
func (infra *VMInfrastructure) ListClustersSortedBySize(vcenter, datacenter string) []*ClusterShort {
	out := make([]*ClusterShort, 0)
	if infra == nil {
		return out
	}

	type agg struct {
		hosts, vms, metrics int64
	}
	byCluster := make(map[string]*agg)

	add := func(vc, dc, name string) *agg {
		key := clusterSizeKey(vc, dc, name)
		a := byCluster[key]
		if a == nil {
			a = &agg{}
			byCluster[key] = a
		}
		return a
	}

	for _, key := range infra.HostMapList.Keys() {
		hs, ok := infra.HostMapList.Get(key)
		if !ok || hs == nil {
			continue
		}
		a := add(hs.Vcenter, hs.Datacenter, hs.Cluster)
		a.hosts++
		a.metrics += int64(len(hs.Perf))
	}
	for _, key := range infra.VMMapList.Keys() {
		vm, ok := infra.VMMapList.Get(key)
		if !ok || vm == nil {
			continue
		}
		a := add(vm.Vcenter, vm.Datacenter, vm.Cluster)
		a.vms++
		a.metrics += int64(len(vm.Perf))
	}

	for _, key := range infra.ClusterMapList.Keys() {
		cl, ok := infra.ClusterMapList.Get(key)
		if !ok || cl == nil {
			continue
		}
		if vcenter != "all" && cl.Vcenter != vcenter {
			continue
		}
		if datacenter != "all" && cl.Datacenter != datacenter {
			continue
		}
		item := &ClusterShort{Vcenter: cl.Vcenter, Datacenter: cl.Datacenter, Name: cl.Name}
		if a := byCluster[clusterSizeKey(cl.Vcenter, cl.Datacenter, cl.Name)]; a != nil {
			item.HostCount = a.hosts
			item.VMCount = a.vms
			item.MetricCount = a.metrics
		}
		item.MetricCount += int64(len(cl.Perf))
		out = append(out, item)
	}

	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.HostCount != b.HostCount {
			return a.HostCount > b.HostCount
		}
		if a.VMCount != b.VMCount {
			return a.VMCount > b.VMCount
		}
		if a.MetricCount != b.MetricCount {
			return a.MetricCount > b.MetricCount
		}
		if a.Vcenter != b.Vcenter {
			return a.Vcenter < b.Vcenter
		}
		if a.Datacenter != b.Datacenter {
			return a.Datacenter < b.Datacenter
		}
		return a.Name < b.Name
	})
	return out
}

// SortClusterShortBySize сортирует уже собранный краткий список тем же
// порядком, что ListClustersSortedBySize. Нужна при склейке ответов
// нескольких обработчиков GRPCSwitch.
func SortClusterShortBySize(list []*ClusterShort) {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a == nil || b == nil {
			return b == nil && a != nil
		}
		if a.HostCount != b.HostCount {
			return a.HostCount > b.HostCount
		}
		if a.VMCount != b.VMCount {
			return a.VMCount > b.VMCount
		}
		if a.MetricCount != b.MetricCount {
			return a.MetricCount > b.MetricCount
		}
		if a.Vcenter != b.Vcenter {
			return a.Vcenter < b.Vcenter
		}
		if a.Datacenter != b.Datacenter {
			return a.Datacenter < b.Datacenter
		}
		return a.Name < b.Name
	})
}
