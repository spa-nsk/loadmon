package vspheremetrics

import (
	"fmt"
	"hash/fnv"
	"log"
	"net/url"
	"strings"
	"sync/atomic"

	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/property"
	"github.com/vmware/govmomi/vapi/rest"
	"github.com/vmware/govmomi/vapi/tags"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"

	"time"

	"golang.org/x/net/context"
)

// clusterRuntimeID стабильный ненулевой идентификатор кластера для UI/списка:
// Cluster.ID раньше нигде не заполнялся и был 0 у всех кластеров.
func clusterRuntimeID(clusterID string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(clusterID))
	id := int64(h.Sum64() & 0x7fffffffffffffff)
	if id == 0 {
		id = 1
	}
	return id
}

// applyClusterSummary переносит готовые данные vSphere
// ComputeResourceSummary/ClusterComputeResourceSummary (в т.ч.
// UsageSummary) в Cluster: общую/эффективную ёмкость, demand/reservation/
// entitlement, эффективное число хостов, powered-off ВМ и DRS/HA-состояние.
// Поля конвертируются в удобные единицы: CPU — MHz, память — МБ.
func applyClusterSummary(cl *Cluster, summary types.BaseComputeResourceSummary) {
	if cl == nil || summary == nil {
		return
	}
	var base *types.ComputeResourceSummary
	switch s := summary.(type) {
	case *types.ClusterComputeResourceSummary:
		if s == nil {
			return
		}
		base = &s.ComputeResourceSummary
		cl.CurrentFailoverLevel = int64(s.CurrentFailoverLevel)
		cl.DrsScore = int64(s.DrsScore)
		cl.CurrentBalance = int64(s.CurrentBalance)
		cl.TargetBalance = int64(s.TargetBalance)
		cl.NumVmotions = int64(s.NumVmotions)
		cl.ClusterMaintenanceModeStatus = s.ClusterMaintenanceModeStatus
		if us := s.UsageSummary; us != nil {
			if us.TotalCpuCapacityMhz > 0 {
				cl.TotalCpuMhz = int64(us.TotalCpuCapacityMhz)
			}
			if us.TotalMemCapacityMB > 0 {
				cl.TotalMemoryMB = int64(us.TotalMemCapacityMB)
			}
			cl.CpuDemandMhz = int64(us.CpuDemandMhz)
			cl.MemDemandMB = int64(us.MemDemandMB)
			cl.CpuReservationMhz = int64(us.CpuReservationMhz)
			cl.MemReservationMB = int64(us.MemReservationMB)
			cl.CpuEntitledMhz = int64(us.CpuEntitledMhz)
			cl.MemEntitledMB = int64(us.MemEntitledMB)
			cl.PoweredOffVmCount = int64(us.PoweredOffVmCount)
		}
	case *types.ComputeResourceSummary:
		base = s
	}
	if base == nil {
		return
	}
	if cl.TotalCpuMhz == 0 {
		cl.TotalCpuMhz = int64(base.TotalCpu)
	}
	if cl.TotalMemoryMB == 0 {
		cl.TotalMemoryMB = base.TotalMemory / (1024 * 1024)
	}
	cl.EffectiveCpuMhz = int64(base.EffectiveCpu)
	// vSphere API документирует EffectiveMemory в МБ, но vcsim (и некоторые
	// версии/источники) отдают байты. Нормализуем: значение, заведомо больше
	// TotalMemory/1024 (TotalMemory — байты), считаем байтами.
	effMemory := base.EffectiveMemory
	if base.TotalMemory > 0 && effMemory > base.TotalMemory/1024 {
		effMemory /= 1024 * 1024
	}
	cl.EffectiveMemoryMB = effMemory
	cl.EffectiveHostCount = int64(base.NumEffectiveHosts)
	cl.OverallStatus = string(base.OverallStatus)
}

// UpdateClusterInfo находит или создаёт запись Cluster в глобальной инфраструктуре
// по данным ComputeResource из govmomi и обновляет её основные параметры.
func (infra *VMInfrastructure) UpdateClusterInfo(ctx context.Context, vc VCenter, c *govmomi.Client, pComputeResource *mo.ComputeResource, dcname, clname string, typeWork int, hostFlag bool) *Cluster {

	pc := property.DefaultCollector(c.Client)

	clKey := fmt.Sprintf("%s/%s/%s", vc.Hostname, dcname, clname)
	cl, ok := infra.ClusterMapList.Get(clKey)

	newCluster := false
	clusterID := fmt.Sprintf("%s:%s", vc.Hostname, pComputeResource.Reference().Value)
	if !ok {
		cl = &Cluster{Date: time.Now().Local(), Vcenter: vc.Hostname, Datacenter: dcname, Name: clname, TypeWork: typeWork, ClusterID: clusterID, ID: clusterRuntimeID(clusterID)}
		newCluster = true
	} else {
		if cl.ID == 0 {
			cl.ID = clusterRuntimeID(clusterID)
		}
		cl.LockObject()
		cl.TypeWork = typeWork
		cl.ClusterID = clusterID
		cl.Stale = false // кластер снова найден в vCenter
	}
	cl.Storage = make([]*Datastore, 0)
	// Суммы по хранилищам пересобираются с нуля: cl.Storage сбрасывается
	// выше, и без обнуления AllCapacityGb/AllFreeSpaceGb/StorageCount
	// каждый цикл инвентаризации добавлял ёмкость датасторов ПОВЕРХ уже
	// накопленной (на /sprsrv/listclusterview значение росло до миллионов GB).
	cl.AllCapacityGb = 0
	cl.AllFreeSpaceGb = 0
	cl.AllPercentUsed = 0
	cl.StorageCount = 0
	dsList := make([]mo.Datastore, 0)
	err := pc.Retrieve(ctx, pComputeResource.Datastore, nil, &dsList)

	if err == nil {
		ids := 0
		for _, ds := range dsList {
			uid := ""

			m, ok := ds.Info.(*types.VmfsDatastoreInfo)
			if ok {
				if m.Vmfs != nil {
					if len(m.Vmfs.Extent) > 0 {
						diskName := m.Vmfs.Extent[0].DiskName
						sliceName := strings.Split(strings.ToUpper(diskName), ".")
						if sliceName[0] == "NAA" {
							uid = VmfsStrLunToUID(sliceName[1])
						} else {
							//fmt.Println(ds.Summary.Name, "diskName:", diskName)
						}
					}
				}
			} else {
				//
				nfs, ok2 := ds.Info.(*types.NasDatastoreInfo)
				if ok2 {
					if nfs.Nas != nil {
						uid = fmt.Sprintf("%s%s;%s", nfs.Nas.RemoteHost, nfs.Nas.RemotePath, nfs.Url)
					} else {
						uid = nfs.Url
					}
				}
				local, ok3 := ds.Info.(*types.LocalDatastoreInfo)
				_ = local
				_ = ok3

				mem, ok4 := ds.Info.(*types.PMemDatastoreInfo)
				_ = mem
				_ = ok4

				vs, ok5 := ds.Info.(*types.VsanDatastoreInfo)
				_ = vs
				_ = ok5

				vvol, ok6 := ds.Info.(*types.VvolDatastoreInfo)
				_ = vvol
				_ = ok6
			}

			lun := Datastore{ID: int64(ids), Type: ds.Summary.Type, UID: uid, StorageName: ds.Summary.Name,
				CapacityGb:  float64(ds.Summary.Capacity) / 1e9,
				FreeSpaceGb: float64(ds.Summary.FreeSpace) / 1e9,
				PercentUsed: 100.0 * (float64(ds.Summary.Capacity) - float64(ds.Summary.FreeSpace)) / float64(ds.Summary.Capacity)}
			for _, vmd := range ds.Vm {
				vmdNew := vmd
				lun.vmnames = append(lun.vmnames, vmdNew)
			}
			ref := ds.Reference()
			// lun2/ok - актуальное значение lun.datastore в ГЛОБАЛЬНОЙ карте
			// infra.DataStoreMapList (один и тот же datastore может быть
			// смонтирован хостам сразу нескольких кластеров - карта общая для
			// всех кластеров, а не только для текущего cl). Раньше ok==true
			// трактовалось как "datastore уже известен ЭТОМУ кластеру" -
			// из-за этого в cl.AllCapacityGb/AllFreeSpaceGb суммировалась
			// ёмкость shared-datastore для КАЖДОГО кластера, куда он
			// примонтирован, даже если в собственном cl.Storage этого
			// кластера записи о нём ещё не было (foundInCluster ниже отличает
			// эти два случая).
			lun2, ok := infra.DataStoreMapList.Get(cl.Vcenter + "/" + ref.Value)
			if ok && lun2 != nil {
				// Инвентаризация пересоздаёт объект Datastore. Сохраняем
				// последние собранные метрики, иначе в окне между
				// UpdateListCluster и LoadDatastoreMetricN (особенно на
				// больших vCenter, где обход VM занимает десятки секунд)
				// IOPS/МБ/с на страницах то появляются, то исчезают.
				lun.ReadIops = lun2.ReadIops
				lun.WriteIops = lun2.WriteIops
				lun.ReadMBps = lun2.ReadMBps
				lun.WriteMBps = lun2.WriteMBps
				lun.ReadLatencyMs = lun2.ReadLatencyMs
				lun.WriteLatencyMs = lun2.WriteLatencyMs
				lun.HasPerf = lun2.HasPerf
				lun.PerfAt = lun2.PerfAt
			}
			foundInCluster := false
			if ok {
				for ind, lunTmp := range cl.Storage {
					if lunTmp.UID == lun.UID {
						cl.Storage[ind] = &lun
						foundInCluster = true
					}
				}
			}
			infra.DataStoreMapList.Set(cl.Vcenter+"/"+ref.Value, &lun)
			if foundInCluster {
				cl.AllCapacityGb = cl.AllCapacityGb - lun2.CapacityGb + lun.CapacityGb
				// было lun2.FreeSpaceGb (то же старое значение ещё раз) -
				// разница всегда давала 0, и AllFreeSpaceGb переставал
				// обновляться после первого обнаружения datastore.
				cl.AllFreeSpaceGb = cl.AllFreeSpaceGb - lun2.FreeSpaceGb + lun.FreeSpaceGb
			} else {
				cl.Storage = append(cl.Storage, &lun)
				cl.StorageCount++
				ids++
				cl.AllCapacityGb = cl.AllCapacityGb + lun.CapacityGb
				cl.AllFreeSpaceGb = cl.AllFreeSpaceGb + lun.FreeSpaceGb
			}
			// AllPercentUsed раньше нигде не вычислялся (только копировался
			// между сообщениями) и всегда оставался нулевым - пересчитываем
			// его от актуальных суммарных значений при каждом обновлении.
			if cl.AllCapacityGb > 0 {
				cl.AllPercentUsed = 100.0 * (cl.AllCapacityGb - cl.AllFreeSpaceGb) / cl.AllCapacityGb
			}
		}
	}
	applyClusterSummary(cl, pComputeResource.Summary)
	cl.HostFlag = hostFlag
	//infra.ClusterList = append(infra.ClusterList, cl)
	if !hostFlag { //не вносим в кластеры одиночные хосты 17.10.2025
		if newCluster {
			infra.ClusterMapList.Set(clKey, cl)
		}
	}
	if !newCluster {
		cl.UnLockObject()
	}
	// ВАЖНО: cl.Hosts заполняется в UpdateHosts только для НОВЫХ хостов.
	// Если кластер был пересоздан (например, после prune/повторного
	// обнаружения), а хосты уже лежат в HostMapList, они в cl.Hosts не
	// попадут, и CalcPerfomance вернёт нулевые CPU/RAM (при этом Storage
	// уже заполнен из datastore). Пересобираем состав хостов кластера из
	// HostMapList на каждом обновлении.
	infra.refreshClusterHosts(cl)
	return cl
}

// refreshClusterHosts пересобирает cl.Hosts по текущему HostMapList для
// кластера (vcenter/datacenter/name). Нужен, чтобы CPU/RAM кластера не
// оставались нулевыми после пересоздания объекта Cluster, когда хосты уже
// известны и UpdateHosts их повторно не обрабатывает.
func (infra *VMInfrastructure) refreshClusterHosts(cl *Cluster) {
	if infra == nil || cl == nil {
		return
	}
	hosts := make([]*HostInfo, 0, cl.HostCount)
	for _, key := range infra.HostMapList.Keys() {
		hi, ok := infra.HostMapList.Get(key)
		if !ok || hi == nil {
			continue
		}
		if hi.Vcenter == cl.Vcenter && hi.Datacenter == cl.Datacenter && hi.Cluster == cl.Name {
			hosts = append(hosts, hi)
		}
	}
	cl.LockObject()
	cl.Hosts = hosts
	cl.HostCount = int64(len(hosts))
	cl.UnLockObject()
}

// активно используемая функция
// UpdateHosts обновляет данные хостов ESXi (список hostRefs) в глобальной
// инфраструктуре: аппаратные характеристики, состояние, LUN и привязку к кластеру.
func (infra *VMInfrastructure) UpdateHosts(ctx context.Context, c *govmomi.Client, hostRefs []types.ManagedObjectReference, vc VCenter, flEnd *int32) {
	defer atomic.StoreInt32(flEnd, 1) //устанавливаем флаг завершения функции при выходе

	hostref := make([]types.ManagedObjectReference, 0)
	//hostref := make([]types.ManagedObjectReference, 500)
	for _, ref := range hostRefs {
		known, ok := infra.HostMapList.Get(vc.Hostname + "/" + ref.Value)
		// новый хост - в обработку; известный, но без определённого
		// датацентра/кластера (2026-10-02) - тоже, чтобы размещение
		// дозаполнилось, как только vCenter его отдаст.
		if !ok || known == nil || known.Datacenter == NoDatacenter || known.Cluster == NoCluster {
			hostref = append(hostref, ref)
		}
	}
	//блок для обработки тэгов
	cc := rest.NewClient(c.Client)
	errl := cc.Login(ctx, url.UserPassword(vc.Username, vc.Password))

	if errl != nil {
		fmt.Println("Ошибка Login:", vc.Hostname, errl)
		return
	}
	defer cc.Logout(ctx)

	t := tags.NewManager(cc)
	//--------

	pc := property.DefaultCollector(c.Client)

	//	err = pc.Retrieve(ctx, refs, []string{"name", "config", "summary","hardware","network", "datastore", "storage","guest", "guest.ipAddress", "config.extraConfig", "..."}
	var hst []mo.HostSystem
	err := pc.Retrieve(ctx, hostref, nil, &hst) //получаем данные по по всем хостам
	if err != nil && len(hostref) > 0 {
		log.Printf("UpdateHosts(%s): ошибка чтения %d хостов: %v - в этом цикле они не обработаны", vc.Hostname, len(hostref), err)
	}
	hostTagInfos, hostTagErr := fetchHostTagInfos(ctx, t, hostRefs)
	if hostTagErr != nil {
		log.Printf("UpdateHosts(%s): не удалось получить теги хостов: %v", vc.Hostname, hostTagErr)
	}
	if err == nil {
		for _, hs := range hst {

			// Размещение хоста (2026-10-02, "мне важно собрать весь список
			// гипервизоров"): раньше хост, для которого не удалось подняться
			// по папкам до датацентра или прочитать родителя, молча
			// пропускался (continue) и не попадал ни в пул, ни в справочники.
			// Теперь:
			//   - датацентр - из полного списка предков хоста одним запросом
			//     (hostDatacenter / mo.Ancestors), без ручного обхода папок;
			//   - любая неудача только логируется, хост всё равно попадает в
			//     пул: датацентр/кластер подставляются NoDatacenter/NoCluster
			//     (в справочники пишутся пустыми - см. PlacementValue).
			datacenter := NoDatacenter
			cluster := NoCluster
			hostFlag := false
			typeWork := 0
			phi, ok := infra.HostMapList.Get(vc.Hostname + "/" + hs.Reference().Value)
			hostFound := false
			if ok && phi != nil { //если хост уже есть
				hostFound = true
			}
			hostName := strings.TrimSpace(hs.Name)
			if hostName == "" {
				log.Printf("UpdateHosts(%s): хост %s без имени - пропущен", vc.Hostname, hs.Reference().Value)
				continue
			}

			dcName, dcRef, dcErr := hostDatacenter(ctx, c, hs.Reference())
			if dcErr != nil {
				log.Printf("UpdateHosts(%s): хост %s: датацентр не определён (%v) - хост учитывается без датацентра", vc.Hostname, hostName, dcErr)
			} else {
				datacenter = dcName
			}

			// Родитель хоста: кластер или одиночный ComputeResource (хост вне
			// кластера - в том числе горячий резерв).
			pComputeResource := (*mo.ComputeResource)(nil)
			if hs.Parent == nil {
				log.Printf("UpdateHosts(%s): хост %s: у объекта нет родителя (кластер/ComputeResource) - хост учитывается без кластера", vc.Hostname, hostName)
			} else {
				refs := []types.ManagedObjectReference{*hs.Parent}
				var perr error
				if hs.Parent.Type == "ClusterComputeResource" {
					clList := make([]mo.ClusterComputeResource, 0)
					if perr = pc.Retrieve(ctx, refs, nil, &clList); perr == nil && len(clList) > 0 {
						pComputeResource = (*mo.ComputeResource)(&clList[0].ComputeResource)
						cluster = clList[0].Name //Имя кластера
					}
				} else {
					hostFlag = true
					crList := make([]mo.ComputeResource, 0)
					if perr = pc.Retrieve(ctx, refs, nil, &crList); perr == nil && len(crList) > 0 {
						pComputeResource = (*mo.ComputeResource)(&crList[0])
						cluster = crList[0].Name //Имя одиночного хоста (ComputeResource)
					}
				}
				if pComputeResource == nil {
					log.Printf("UpdateHosts(%s): хост %s: не удалось прочитать родителя %s (%v) - хост учитывается без кластера", vc.Hostname, hostName, hs.Parent.Value, perr)
				}
			}

			// Признак среды (тег BCS_ENV у датацентра).
			if dcRef != nil {
				if tagIDs, errt := t.ListAttachedTags(ctx, *dcRef); errt == nil {
					for _, idTag := range tagIDs {
						tag, errt := t.GetTag(ctx, idTag)
						if errt != nil {
							continue
						}
						cat, errc := t.GetCategory(ctx, tag.CategoryID)
						if errc == nil && cat.Name == "BCS_ENV" {
							switch tag.Name {
							case "PROD":
								typeWork = 1
							case "INTTEST":
								typeWork = 2
							case "EXTTEST":
								typeWork = 3
							default:
								typeWork = 0
							}
						}
					}
				}
			}

			var cl *Cluster
			if pComputeResource != nil {
				cl = infra.UpdateClusterInfo(ctx, vc, c, pComputeResource, datacenter, cluster, typeWork, hostFlag)
			} else {
				// Родитель неизвестен - временный объект кластера только для
				// заполнения HostInfo (в ClusterMapList не регистрируется,
				// как и одиночные хосты).
				cl = &Cluster{Date: time.Now().Local(), Vcenter: vc.Hostname, Datacenter: datacenter, Name: cluster, TypeWork: typeWork, HostFlag: true, ID: clusterRuntimeID(vc.Hostname + ":" + datacenter + "/" + cluster)}
			}

			if hs.Hardware != nil {
				p := hs.Summary.Config.Product
				_ = p
				/* убрал пропуск выключенных гипервизоров и в режиме обслуживания
				if hs.Runtime.PowerState != "poweredOn" || hs.Runtime.InMaintenanceMode { //пропускаем выключенные и находящиеся в обслуживании
					continue
				}
				*/
				serialNumber := ""
				for _, info := range hs.Hardware.SystemInfo.OtherIdentifyingInfo {
					keyTag := info.IdentifierType.GetElementDescription().Key
					if keyTag == "SerialNumberTag" {
						serialNumber = info.IdentifierValue
					}
				}
				if hs.Hardware.SystemInfo.SerialNumber == "" && serialNumber == "" {
					//убираем пропуск при отсутствии серийного номера дальше будет заблокирована запись в базу без серийного номера
					//continue
				}
			} else { //если нет данных по оборудованию не обрабатываем
				//убираем отключение обработки если не указано оборудование так то видимо выключен
				//continue
			}

			if hostFound {
				phi.LockObject()
				phi.ImportData(hs)
				phi.Datacenter = datacenter
				phi.Cluster = cluster
				phi.ClusterID = cl.ClusterID
				if hostTagErr == nil {
					phi.Tags = hostTagInfos[hs.Reference().Value]
					phi.TagsLoaded = true
					phi.TagName, phi.TagDescription = firstTagFields(phi.Tags)
				}
				phi.UnLockObject()
			} else {
				idHS := cl.HostCount //проверить и продумать альтернативу

				hi := &HostInfo{ID: idHS, Vcenter: vc.Hostname, Datacenter: datacenter, Cluster: cluster, ClusterID: cl.ClusterID}

				hi.HSClearPerfomance()
				hi.ImportData(hs)
				if hostTagErr == nil {
					hi.Tags = hostTagInfos[hs.Reference().Value]
					hi.TagsLoaded = true
					hi.TagName, hi.TagDescription = firstTagFields(hi.Tags)
				}
				infra.appendScsiLun(vc.Hostname, datacenter, cluster, hs)

				hi.HostMaxVirtualDiskCapacity = cl.AllCapacityGb
				hi.KeyName = fmt.Sprintf("%s/%s", vc.Hostname, hs.Reference().Value) // = Summary.Host, но без паники у отключённого хоста с пустым Summary.Host
				infra.HostMapList.Set(hi.KeyName, hi)
				infra.HostBySNMapList.Set(hi.SerialNumber, hi)

				cl.LockObject()
				cl.Hosts = append(cl.Hosts, hi)
				cl.HostCount++
				cl.UnLockObject()

				fmt.Println("Добавлен host: ", vc.Hostname, datacenter, cluster, hi.Name)
			}
		}
	}
	// Теги уже известных хостов тоже обновляем: выше в hostref попадают
	// только новые/неполные хосты, поэтому без этого шага теги существующих
	// хостов не менялись бы после первого опроса.
	if hostTagErr == nil {
		for _, ref := range hostRefs {
			hi, ok := infra.HostMapList.Get(vc.Hostname + "/" + ref.Value)
			if !ok || hi == nil {
				continue
			}
			infos := hostTagInfos[ref.Value]
			hi.LockObject()
			hi.Tags = infos
			hi.TagsLoaded = true
			hi.TagName, hi.TagDescription = firstTagFields(infos)
			hi.UnLockObject()
		}
	}
}

// обновление информации по кластерам для vcenter
// UpdateListCluster подключается к vCenter vc, обходит все датацентры и кластеры
// (ComputeResource) и обновляет их представление (Cluster) и входящие хосты в
// глобальной инфраструктуре.
func (infra *VMInfrastructure) UpdateListCluster(ctx context.Context, vc VCenter) error {
	if infra.IsLockGetMetric() {
		return nil
	}
	c, err := vc.Connect()
	if err != nil {
		log.Printf("Ошибка подключения: %s %s\n", err.Error(), vc.Hostname)
		return err
	}
	defer c.Logout(ctx)
	m2 := view.NewManager(c.Client)

	v2, err := m2.CreateContainerView(ctx, c.Client.ServiceContent.RootFolder, nil, true)
	if err != nil {
		fmt.Println("CreateContainerView:", err, vc.Hostname)
		return err
	}

	defer v2.Destroy(ctx)
	f := find.NewFinder(c.Client, true)

	dclist, err := f.DatacenterList(ctx, "*")
	if err != nil {
		fmt.Println("Список датацентров", err)
		return err
	}
	//блок для обработки тэгов
	cc := rest.NewClient(c.Client)
	errl := cc.Login(ctx, url.UserPassword(vc.Username, vc.Password))

	if errl != nil {
		fmt.Println("Ошибка Login:", vc.Hostname, errl)
		return errl
	}
	defer cc.Logout(ctx)

	t := tags.NewManager(cc)
	//--------

	for _, dc := range dclist {

		dcname, err := dc.ObjectName(ctx)
		if err != nil {
			fmt.Println("Запрос имени датацентра", err)
			return err
		}

		f.SetDatacenter(dc)

		clusterList, err := f.ClusterComputeResourceList(ctx, "*")
		if err != nil {
			log.Println("Список кластеров", err)
			continue
			//return err
		}

		typeWork := 0

		ref := dc.Reference()
		tagIDs, errt := t.ListAttachedTags(ctx, ref)
		if errt == nil {
			for _, idTag := range tagIDs {
				tag, errt := t.GetTag(ctx, idTag)
				if errt != nil {
					continue
				}
				cat, errc := t.GetCategory(ctx, tag.CategoryID)
				if errc == nil {
					if cat.Name == "BCS_ENV" {
						switch tag.Name {
						case "PROD":
							typeWork = 1
						case "INTTEST":
							typeWork = 2
						case "EXTTEST":
							typeWork = 3
						default:
							typeWork = 0
						}
					}
				}
			}
		}

		//object.ClusterComputeResource
		for _, cluster := range clusterList {
			clname, err := cluster.ObjectName(ctx)
			if err != nil {
				log.Println("Запрос имени кластера", err)
				return err
			}
			clObj := mo.ClusterComputeResource{}
			clRef := cluster.Reference()
			err = c.RetrieveOne(ctx, clRef, nil, &clObj)

			if err == nil {
				infra.UpdateClusterInfo(ctx, vc, c, &clObj.ComputeResource, dcname, clname, typeWork, false)
			}
		}
	}
	return nil
}

// активно используемая функция
// LoadHostMetricN подключается к vCenter vc, запрашивает метрики производительности
// всех хостов ESXi и обновляет их снимки (HSPerf) и агрегированные показатели в глобальной инфраструктуре.
