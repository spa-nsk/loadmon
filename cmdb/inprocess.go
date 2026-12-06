package cmdb

import (
	"fmt"

	"loadmon/models"
	vsphere "loadmon/vspheremetrics"

	"github.com/beego/beego/v2/client/orm"
)

// Прямой доступ к данным vSphere в памяти процесса metrics_grpc (2026-12-06,
// 4.3): ночное сохранение больше не должно ходить в собственный gRPC-сервер
// (self-gRPC) за ВМ/хостами/датасторами/кластерами - эти данные уже лежат в
// vspheremetrics. Функции ниже заменяют grpcclient.GetVM/GetVMListKey,
// LoadHostListKey/GetHostByKey, GetDSData, LoadClusterList/GetClusterMedium/
// LoadClusterMetrics.

// infraVMByKey возвращает копию ВМ по её ключу (KeyName).
func infraVMByKey(key string) (vsphere.VMPoint, error) {
	return vsphere.GetGlobalVMInfrastructure().GetVMKey(key)
}

// infraVMListByCluster возвращает ВМ кластера (эквивалент
// grpcclient.GetVMListKey(..., "all") без сетевого вызова).
func infraVMListByCluster(vcenter, datacenter, cluster string) ([]vsphere.VMPoint, error) {
	return vsphere.GetGlobalVMInfrastructure().GetVMListFilter(vcenter, datacenter, cluster, "all")
}

// infraHostsByCluster возвращает хосты кластера (эквивалент
// grpcclient.LoadHostListKey + GetHostByKey: сразу полные HostInfo).
func infraHostsByCluster(vcenter, datacenter, cluster string) ([]vsphere.HostInfo, error) {
	return vsphere.GetGlobalVMInfrastructure().GetHostListFilter(vcenter, datacenter, cluster, "all")
}

// infraDatastoreByKey возвращает датастор по ключу "vcenter/ref"
// (ключ DataStoreMapList, см. vspheremetrics/loadinventory.go).
func infraDatastoreByKey(key string) (*vsphere.Datastore, bool) {
	infra := vsphere.GetGlobalVMInfrastructure()
	if ds, ok := infra.DataStoreMapList.Get(key); ok && ds != nil {
		return ds, true
	}
	// Резервный поиск по суффиксу: ключ может прийти без имени vCenter.
	for _, k := range infra.DataStoreMapList.Keys() {
		ds, ok := infra.DataStoreMapList.Get(k)
		if ok && ds != nil && (k == key || len(k) > len(key) && k[len(k)-len(key)-1:] == "/"+key) {
			return ds, true
		}
	}
	return nil, false
}

// infraClusters возвращает все кластеры из памяти (без одиночных хостов -
// они в ClusterMapList не попадают, см. loadinventory.go).
func infraClusters() []*vsphere.Cluster {
	infra := vsphere.GetGlobalVMInfrastructure()
	keys := infra.ClusterMapList.Keys()
	out := make([]*vsphere.Cluster, 0, len(keys))
	for _, k := range keys {
		cl, ok := infra.ClusterMapList.Get(k)
		if !ok || cl == nil {
			continue
		}
		c := *cl
		out = append(out, &c)
	}
	return out
}

// infraCluster возвращает кластер по тройке vcenter/datacenter/name.
func infraCluster(vcenter, datacenter, cluster string) (*vsphere.Cluster, bool) {
	infra := vsphere.GetGlobalVMInfrastructure()
	key := fmt.Sprintf("%s/%s/%s", vcenter, datacenter, cluster)
	if cl, ok := infra.ClusterMapList.Get(key); ok && cl != nil {
		c := *cl
		return &c, true
	}
	for _, k := range infra.ClusterMapList.Keys() {
		cl, ok := infra.ClusterMapList.Get(k)
		if !ok || cl == nil {
			continue
		}
		if cl.Vcenter == vcenter && cl.Datacenter == datacenter && cl.Name == cluster {
			c := *cl
			return &c, true
		}
	}
	return nil, false
}

// infraClusterPerf возвращает снимок метрик производительности кластера
// (эквивалент grpcclient.LoadClusterMetrics без self-gRPC).
func infraClusterPerf(vcenter, datacenter, cluster string) []*vsphere.CLPerf {
	cl, ok := infraCluster(vcenter, datacenter, cluster)
	if !ok || cl == nil {
		return nil
	}
	return cl.Perf
}

// loadClusterSprDirect читает справочник кластеров из БД напрямую
// (эквивалент grpcclient.LoadClusterSpr("all","all","all")).
func loadClusterSprDirect() (map[string]*models.ClusterSprRecords, error) {
	var list []*models.ClusterSprRecords
	if _, err := orm.NewOrm().QueryTable(new(models.ClusterSprRecords)).All(&list); err != nil {
		return nil, err
	}
	out := make(map[string]*models.ClusterSprRecords, len(list))
	for _, r := range list {
		if r == nil {
			continue
		}
		out[fmt.Sprintf("%s/%s/%s", r.Vcenter, r.Datacenter, r.Name)] = r
	}
	return out, nil
}
