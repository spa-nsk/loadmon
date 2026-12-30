package cmdb

import (
	"context"
	"fmt"
	"loadmon/grpcclient"
	vsphere "loadmon/vspheremetrics"
	"strings"

	//"loadmon/itsystem"
	models "loadmon/models"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// vmPerfInsertBatch — размер чанка для пакетной вставки метрик VM.
// 500 строк × ~20 колонок оставляет большой запас до лимита PostgreSQL
// 65535 параметров, а память ограничена размером чанка, а не всем рядом Perf.
const vmPerfInsertBatch = 500

// vmLogContext возвращает единый контекст ВМ для диагностических сообщений
// суточного сохранения: имя, vcenter, датацентр, кластер и хост.
func vmLogContext(vm vsphere.VMPoint) string {
	return fmt.Sprintf("VM=%q vcenter=%q datacenter=%q cluster=%q host=%q",
		vm.Name, vm.Vcenter, vm.Datacenter, vm.Cluster, vm.HostName)
}

func SaveVMRecord(cl *vsphere.Cluster, clusterId int64, currentTime time.Time) {

	if cl == nil {
		return
	}
	vml, err := grpcclient.GetVMListKey(cl.Vcenter, cl.Datacenter, cl.Name, "all")
	if err != nil || vml == nil {
		saveLog.Println("\t\t\tОшибка получения ключей виртуальных машин кластера: ", cl.Name, err)
		return
	}
	o := orm.NewOrm()
	var storSys []*models.StorageSystems
	qs := o.QueryTable("storage_systems")
	qs = qs.OrderBy("Id")
	num, err := qs.All(&storSys)
	mapStorSys := make(map[string]*models.StorageSystems)
	mapStorSysWWN := make(map[string]*models.StorageSystems)

	if num > 0 && err == nil {
		for i, shd := range storSys {
			//if shd.Power != 1 {
			//    continue
			//} //пропускаем выключенные СХД
			mapStorSys[shd.ShortName] = storSys[i] //запоминаем в карте по краткому имени СХД
			for mask := range strings.SplitSeq(storSys[i].WWNMask, "\n") {
				wwn := GetWWNMaskKey(mask)
				mapStorSysWWN[wwn] = storSys[i]
			}
		}
	}

	saveLog.Printf("\t\t\tSaveVMRecord %s: clusterId=%d ключей VM=%d", cl.Name, clusterId, len(vml.KeyRecs))
	saved, skippedTemplate, skippedVCLS, skippedNoData, skippedNoMetrics := 0, 0, 0, 0, 0
	getVMErrors, insertErrors := 0, 0
	// записываем данные по виртуальным машинам кластера
	for _, vmk := range vml.KeyRecs {
		if vmk == nil {
			saveLog.Println("\t\t\t\tОшибка получения данных виртуальной машины vmk == nil")
			continue
		}
		vm, err := grpcclient.GetVM(vmk.Key) //читает полные данные по VM
		if err != nil {
			getVMErrors++
			saveLog.Println("\t\t\t\tОшибка получения данных виртуальной машины ", vmk.Key, err)
			continue
		}
		if vm.Cluster == "не в кластере" && vm.Datacenter == "нет данных" { //пропускаем vm без заполненных данных (возникает при длительной потере связи с vcenter)
			skippedNoData++
			continue
		}

		if vm.Template { //пропускаем шаблоны
			skippedTemplate++
			continue
		}
		// Служебные ВМ vSphere Cluster Services (vCLS-...) в учёте не нужны:
		// ни справочники, ни vm_record/insight_vm по ним не пишем.
		if IsVCLSVM(vm.Name) {
			skippedVCLS++
			continue
		}

		//блок для записи данных для Игоря Титова
		insightVm := models.InsightVm{Vcenter: vm.Vcenter,
			Datacenter: vm.Datacenter,
			Cluster:    vm.Cluster,
			Name:       vm.Name,
			Production: cl.TypeWork}
		err = o.Read(&insightVm, "Vcenter", "Datacenter", "Cluster", "Name")
		importInsightVM(&vm, &insightVm)

		CapacityGb := float64(0)
		FreeSpaceGb := float64(0)
		PercentUsed := float64(0)

		for _, dsk := range vm.Disk {
			CapacityGb += dsk.CapacityGb
			FreeSpaceGb += dsk.FreeSpaceGb
		}
		if CapacityGb > 0 {
			PercentUsed = (CapacityGb - FreeSpaceGb) / CapacityGb
		}
		if err != nil {
			insightVm.Time = time.Now().Local()
			num, err := o.Insert(&insightVm)
			if err != nil {
				saveLog.Println("\t\t\t\tОшибка вставки записи в таблицу insight_vm", vmLogContext(vm), err, num)
			}
		} else {
			num, err := o.Update(&insightVm)
			if err != nil {
				saveLog.Println("\t\t\t\tОшибка обновления записи в таблице insight_vm", vmLogContext(vm), err, num)
			}
		}

		// Пакетная вставка чанками: не копим весь ряд Perf VM в памяти,
		// но и не делаем отдельный INSERT на каждую точку метрик.
		insightPerfBatch := make([]*models.InsightVmPerf, 0, vmPerfInsertBatch)
		flushInsightPerf := func() {
			if len(insightPerfBatch) == 0 {
				return
			}
			if _, err := o.InsertMulti(len(insightPerfBatch), insightPerfBatch); err != nil {
				saveLog.Printf("\t\t\t\tОшибка пакетной вставки записей в таблицу insight_vm_perf: %s batch=%d: %v",
					vmLogContext(vm), len(insightPerfBatch), err)
			}
			insightPerfBatch = insightPerfBatch[:0]
		}
		for _, perf := range vm.Perf {
			if perf == nil {
				saveLog.Println("\t\t\t\tОшибка в метриках perf == nil")
				continue
			}
			insightPerf := &models.InsightVmPerf{Vcenter: vm.Vcenter,
				Datacenter:      vm.Datacenter,
				Cluster:         vm.Cluster,
				Name:            vm.Name,
				HostName:        vm.HostName,
				DiskCommittedGB: insightVm.DiskCommittedGB,
				CapacityGb:      CapacityGb,
				FreeSpaceGb:     FreeSpaceGb,
				PercentUsed:     PercentUsed}

			importInsightVMPerf(perf, insightPerf)
			insightPerfBatch = append(insightPerfBatch, insightPerf)
			if len(insightPerfBatch) >= vmPerfInsertBatch {
				flushInsightPerf()
			}
		}
		flushInsightPerf()
		// конец блока записи для Игоря Титова
		/*
			if vm.WorkStation { //Запись данных по рабочим станциям только для Титова Игоря
				continue
			}
		*/
		if vm.Template { //пропускаем шаблоны
			continue
		}
		// Служебные ВМ vSphere Cluster Services (vCLS-...) в учёте не нужны:
		// ни справочники, ни vm_record/insight_vm по ним не пишем.
		if IsVCLSVM(vm.Name) {
			continue
		}
		//rec := models.VMRecord{ClusterId: clusterId, Date: time.Now().Local()} //создаем пустую запись по виртуальной машине и запоминаем привязку к кластеру
		rec := models.VMRecord{ClusterId: clusterId, Date: currentTime} //создаем пустую запись по виртуальной машине и запоминаем привязку к кластеру
		importVMRecord(&vm, &rec)                                       //копируем данные по виртуальной машине

		if rec.Cpu_usage_maximum == 0.0 && rec.Mem_usage_maximum == 0.0 { //пропускаем записи с пустыми метриками
			skippedNoMetrics++
			saveLog.Printf("\t\t\t\tSaveVMRecord %s: VM %s пропущена: пустые CPU/RAM метрики", cl.Name, vm.Name)
			continue
		}

		// max/avg считаются накоплением float. При постоянной нагрузке среднее
		// может оказаться на уровне 1e-12 больше максимума из-за округления -
		// значения выводятся полностью, чтобы отличить это от реального
		// расхождения (например, когда среднее не поделено на PerfCount).
		if rec.Cpu_usage_maximum < rec.Cpu_usage_average {
			saveLog.Printf("\t\t\t\t%s rec.Cpu_usage_maximum < rec.Cpu_usage_average: max=%v avg=%v min=%v delta=%v perf=%d PerfCount=%d",
				vmLogContext(vm), rec.Cpu_usage_maximum, rec.Cpu_usage_average, rec.Cpu_usage_minimum,
				rec.Cpu_usage_average-rec.Cpu_usage_maximum, len(vm.Perf), vm.PerfCount)
		}
		if rec.Mem_usage_maximum < rec.Mem_usage_average {
			saveLog.Printf("\t\t\t\t%s rec.Mem_usage_maximum < rec.Mem_usage_average: max=%v avg=%v min=%v delta=%v perf=%d PerfCount=%d",
				vmLogContext(vm), rec.Mem_usage_maximum, rec.Mem_usage_average, rec.Mem_usage_minimum,
				rec.Mem_usage_average-rec.Mem_usage_maximum, len(vm.Perf), vm.PerfCount)
		}
		if rec.Cpu_usage_maximum > 100.0 {
			saveLog.Printf("\t\t\t\t%s rec.Cpu_usage_maximum > 100.0: %.9f", vmLogContext(vm), rec.Cpu_usage_maximum)
		}

		if rec.Cpu_usage_average > 100.0 {
			saveLog.Printf("\t\t\t\t%s rec.Cpu_usage_average > 100.0: %.9f", vmLogContext(vm), rec.Cpu_usage_average)
		}

		if rec.Cpu_usage_minimum > 100.0 {
			saveLog.Printf("\t\t\t\t%s rec.Cpu_usage_minimum > 100.0: %.9f", vmLogContext(vm), rec.Cpu_usage_minimum)
		}

		if rec.Mem_usage_maximum > 100.0 {
			saveLog.Printf("\t\t\t\t%s rec.Mem_usage_maximum > 100.0: %.9f", vmLogContext(vm), rec.Mem_usage_maximum)
		}

		if rec.Mem_usage_average > 100.0 {
			saveLog.Printf("\t\t\t\t%s rec.Mem_usage_average > 100.0: %.9f", vmLogContext(vm), rec.Mem_usage_average)
		}

		if rec.Mem_usage_minimum > 100.0 {
			saveLog.Printf("\t\t\t\t%s rec.Mem_usage_minimum > 100.0: %.9f", vmLogContext(vm), rec.Mem_usage_minimum)
		}

		vmSpr := models.VMSprRecord{Vcenter: vm.Vcenter, Vm_Uuid: vm.UUID, Vm_InstanceUuid: vm.InstanceUUID}
		srvSpr := models.ServerSprRecords{}
		VMSprId := int64(0)
		serverId := int64(0)

		var ok bool
		VMSprId, serverId, ok = saveVMSprTx(o, vm, cl, &vmSpr, &srvSpr)
		if !ok {
			continue
		}

		vmSpr.Id = VMSprId
		err = o.Read(&vmSpr, "Id") //читаем запись в справочнике по id виртуальной машины

		if err != nil {
			saveLog.Println("\t\t\t\tОшибка поиска виртуальной машины с Id=", VMSprId, "в справочнике виртуальных машин: ", vmLogContext(vm), err)
			continue
		}
		srvSpr.Id = vmSpr.ServerId
		err = o.Read(&srvSpr, "Id") //читаем запись в справочнике по serverid сервера
		if err == nil && models.IsServerSprDestroyed(&srvSpr) {
			srvSpr = models.ServerSprRecords{} // помеченная к уничтожению запись считается отсутствующей
			err = fmt.Errorf("запись помечена к уничтожению (Stat=%d)", models.ServerSprStatDestroy)
		}

		srvSpr.TagName = vm.TagName
		srvSpr.TagDescription = vm.TagDescription

		srvSpr.Vcenter = vm.Vcenter
		srvSpr.Datacenter = vm.Datacenter
		srvSpr.Cluster = vm.Cluster
		if err != nil {
			saveLog.Println("\t\t\t\tОшибка поиска сервера Id=", vmSpr.ServerId, "в справочнике серверов: ", vmLogContext(vm), err)
			srvSpr.VMSprId = VMSprId
			err = models.ServerSprQS(o).Filter("VMSprId", srvSpr.VMSprId).Limit(1).One(&srvSpr) //читаем запись в справочнике по serverid сервера
			if err != nil {
				saveLog.Println("\t\t\t\tОшибка поиска сервера VMSprId=", VMSprId, "в справочнике серверов: ", vmLogContext(vm), err)
			} else {
				o.Read(&vmSpr, "Id")
				vmSpr.ServerId = srvSpr.Id
				srvSpr.TypeWork = cl.TypeWork //запоминаем режим работы по кластеру
				o.Update(&vmSpr)              //обновляем ссылку в справочнике виртуальных машин
			}
		} else {
			srvSpr.VMSprId = VMSprId
			srvSpr.TypeWork = cl.TypeWork //запоминаем режим работы по кластеру
			o.Update(&srvSpr)             //обновляем ссылку в справочнике серверов
		}
		saveVMwareTags(o, models.VMwareTagObjectVM, serverId, vm.Vcenter, vm.Datacenter, vm.Cluster, vm.Name, vm.Tags, vm.TagsLoaded)

		// Дата суточной записи должна совпадать с датой запуска ночного
		// сохранения (currentTime), а не с моментом обработки конкретной VM:
		// SaveMetricData стартует в 23:59:59 и для большого кластера может
		// работать далеко за полночь. Из-за time.Now() здесь VM, обработанные
		// после 00:00, попадали в vm_record СЛЕДУЮЩИХ суток, тогда как
		// cluster_record/host_record того же прогона оставались за предыдущие.
		rec.Date = currentTime
		rec.ServerId = serverId           //ссылка на справочник серверов
		rec.VMSprId = VMSprId             //заполняем ссылку на справочник виртуальных машин
		vmRecordId, err := o.Insert(&rec) //добавляем запись по виртуальной машине в переменной vmRecordId запоминаем номер записи по виртуальной машине по нему будет строиться связь с зависимыми данными

		if err != nil {
			insertErrors++
			saveLog.Println("\t\t\t\tОшибка записи данных по виртуальной машине: ", vmLogContext(vm), err)
			continue
		}
		saved++

		// Stage 1 доработки хранения сетевых интерфейсов (см. CHANGELOG.md,
		// запись про ServerNetworkInterface): дополнительно, не заменяя
		// существующую сборку ";"-строк vm.IPAddress/vm.MacAddress/vm.Network
		// (заполняется в vspheremetrics/importdata.go как и раньше), сохраняем
		// структурированные данные из vm.Interfaces (vm.Guest.Net) в новую
		// таблицу. NetworkName здесь есть (в отличие от Zabbix/host vnic).
		if serverId > 0 && len(vm.Interfaces) > 0 {
			var ifaceRows []*models.ServerNetworkInterface
			for _, iface := range vm.Interfaces {
				if iface.IPAddress == "" {
					continue
				}
				ver := int8(4)
				if strings.Contains(iface.IPAddress, ":") {
					ver = 6
				}
				ifaceRows = append(ifaceRows, &models.ServerNetworkInterface{
					ServerSprId: serverId,
					Source:      "vmware_vm_guest",
					MacAddress:  iface.MacAddress,
					IPAddress:   iface.IPAddress,
					IPVersion:   ver,
					NetworkName: iface.NetworkName,
				})
			}
			if err := models.ReplaceServerNetworkInterfaces(context.Background(), o, serverId, "vmware_vm_guest", ifaceRows); err != nil {
				saveLog.Println("\t\t\t\tОшибка записи models.ServerNetworkInterface (vmware_vm_guest)", vm.Name, err)
			}
		}

		// Детальные ("сырые", по каждому замеру vSphere) метрики загрузки ВМ -
		// таблица vm_perf (models.VMPerfRecord), в отличие от только что
		// вставленной агрегированной суточной записи rec (vm_record). Раньше
		// эта вставка была отключена (закомментирована как отладочная) -
		// таблица vm_perf не заполнялась вовсе. Включено по требованию:
		// хранить детальные метрики только для серверов, рабочие станции
		// Windows (vm.WorkStation - поле уже по своему определению означает
		// именно "рабочая станция Windows", см. комментарий к полю в
		// vspheremetrics/datatypes.go) в детальную запись не включать - для
		// них остаётся только суточная агрегированная запись rec выше.
		// Хранение ограничено 3 сутками - см. ClearOldMetric
		// (cmdb/savemetric_orchestration.go).
		if !vm.WorkStation {
			// Аналогично детальные метрики пишем чанками по 500 строк.
			vmPerfBatch := make([]*models.VMPerfRecord, 0, vmPerfInsertBatch)
			flushVMPerf := func() {
				if len(vmPerfBatch) == 0 {
					return
				}
				if _, err := o.InsertMulti(len(vmPerfBatch), vmPerfBatch); err != nil {
					saveLog.Printf("\t\t\t\tОшибка пакетной записи детальных метрик VM=%s batch=%d: %v",
						vm.Name, len(vmPerfBatch), err)
				}
				vmPerfBatch = vmPerfBatch[:0]
			}
			for _, perf := range vm.Perf {
				if perf == nil {
					continue
				}
				vmperf := &models.VMPerfRecord{}
				ImportVMPerf(vmperf, perf)
				vmperf.VMId = vmRecordId
				vmperf.Vm_EsxHost = vm.EsxHost
				vmPerfBatch = append(vmPerfBatch, vmperf)
				if len(vmPerfBatch) >= vmPerfInsertBatch {
					flushVMPerf()
				}
			}
			flushVMPerf()
		}
		if len(vm.UsageDatastore) > 0 { // проверяем есть ли данные по использованию хранилищ виртуальной машиной
			//вставить запись данных записей хранилища (дополнение к записям кластеров)
			for _, st := range vm.UsageDatastore {

				//                                         ds, ok := Infra.DS_maplist.Get(st.Datastore) // ищем хранилище в карте хранилищ
				ds, ok := grpcclient.GetDSData(st.Datastore)
				datastoreId := int64(0) // инициализируем ссылку на datastore
				if ds != nil && ok {
					usd := models.VMUsageDatastore{VMSprId: VMSprId, UID: strings.ToUpper(st.UID)}
					if err := o.Read(&usd, "VMSprId", "UID"); err == nil {
						//обновляем данные
						usd.Vcenter = st.Vcenter
						usd.Datacenter = st.Datacenter
						usd.Cluster = st.Cluster
						usd.Datastore = st.Datastore
						usd.StorageName = st.StorageName
						usd.CommittedGb = st.CommittedGb
						usd.UncommittedGb = st.UncommittedGb
						usd.UnsharedGb = st.UncommittedGb
						usd.PercentAllocateStorage = st.PercentAllocateStorage
						count, err := o.Update(&usd)
						if err != nil || count < 1 {
							saveLog.Println("\t\t\t\tОшибка обновления данных по хранилищам vm", vm.Name, err)
						}
					} else {

						//вставляем новую запись
						usd.VMSprId = VMSprId
						usd.UID = strings.ToUpper(st.UID)
						usd.Vcenter = st.Vcenter
						usd.Datacenter = st.Datacenter
						usd.Cluster = st.Cluster
						usd.Datastore = st.Datastore
						usd.StorageName = st.StorageName
						usd.CommittedGb = st.CommittedGb
						usd.UncommittedGb = st.UncommittedGb
						usd.UnsharedGb = st.UncommittedGb
						usd.PercentAllocateStorage = st.PercentAllocateStorage
						count, err := o.Insert(&usd)
						if err != nil || count < 1 {
							saveLog.Println("\t\t\t\tОшибка вставки данных по хранилищам vm", vm.Name, err)
						}
					}

					dsRecord := models.Datastore{ClusterId: clusterId,
						ShortName:   "", //временно
						StorageName: ds.StorageName,
						CapacityGb:  ds.CapacityGb,
						FreeSpaceGb: ds.FreeSpaceGb,
						PercentUsed: ds.PercentUsed}

					volume := models.StorageVolumes{}
					if ds.UID != "" { //если хранилище на СХД
						volume.UID = strings.ToUpper(ds.UID)
						err = o.Read(&volume, "UID") //Ищем запись в базе по UID (Предварительно все записи с СХД перенесены в базу и обновлены)
					} else {
						volume.VirtualName = ds.StorageName //если хранилище не на СХД ищем по имени хранилища в виртуальной структуре (могут различаться с именами LUN)
						err = o.Read(&volume, "VirtualName")
					}

					volume.VirtualName = ds.StorageName
					//volume.StorageName = ds.StorageName
					volume.Vcenter = vm.Vcenter
					volume.Datacenter = vm.Datacenter
					volume.Cluster = vm.Cluster

					//volume.Server, _ = SplitNameFQDN(vm.Name)

					if err == nil { //есть такая запись в списке томов
						dsRecord.StorageSystemsId = volume.StorageSystemsId //ссылка на хранилище в справочнике
						volume.UID = strings.ToUpper(ds.UID)
						//dsRecord.ShortName = volume.ShortName //наименование хранилища из справочника
						dsRecord.ShortName = volume.VirtualName //наименование хранилища из справочника !!!!!! проверить логику
						volume.Status = 1
						volume.CapacityGb = ds.CapacityGb
						volume.FreeSpaceGb = ds.FreeSpaceGb
						volume.PercentUsed = ds.PercentUsed
						volume.Id_User = int64(0)
						volume.Time_Mfy = time.Now().Local()
						_, err = o.Update(&volume)
						if err != nil {
							saveLog.Println("\t\t\t\tОшибка обновления записи тома:", volume.StorageName, volume.VirtualName, ds.UID)
						}
					} else { //записи нет вставляем новую
						volume.Status = 1
						volume.UID = strings.ToUpper(ds.UID)
						volume.CapacityGb = ds.CapacityGb
						volume.FreeSpaceGb = ds.FreeSpaceGb
						volume.PercentUsed = ds.PercentUsed
						volume.Id_User = int64(0)
						volume.Time_Mfy = time.Now().Local()
						_, err = o.Insert(&volume)
						if err != nil {
							saveLog.Println("\t\t\t\tОшибка вставки записи тома:", volume.StorageName, volume.VirtualName, ds.UID)
						}
					}
					qs := o.QueryTable("datastore")
					qs = qs.OrderBy("ClusterId")
					qs = qs.Filter("ClusterId__eq", clusterId)
					qs = qs.Filter("StorageName__eq", ds.StorageName)
					err = qs.One(&dsRecord)
					if err == nil {
						datastoreId = dsRecord.Id
					} else { //нужно вставить запись по хранилищу
						datastoreId, err = o.Insert(&dsRecord)
						if err != nil {
							saveLog.Println("\t\t\t\tОшибка вставки записи харнилища", err)
						}
					}
				} else {
					// RDM/внешний LUN: Datastore здесь — vcenter/canonical LUN,
					// а не ключ DataStoreMapList; ищем том по UID ниже.
					if st.UID == "" {
						saveLog.Println("Хранилище", st.Datastore, "не найдено") // добавить создание записи о хранилище
					}
					dsRecord := models.Datastore{ClusterId: clusterId,
						ShortName:   strings.ToUpper(st.UID), //временно
						StorageName: st.StorageName,
						CapacityGb:  st.CommittedGb,
						FreeSpaceGb: 0,
						PercentUsed: 0}

					volume := models.StorageVolumes{}
					if st.UID != "" { // RDM/внешний LUN: Datastore в этом пути — vcenter/canonical LUN, а не ключ DataStoreMapList
						volume.UID = strings.ToUpper(st.UID)
						err = o.Read(&volume, "UID") //Ищем запись в базе по UID (Предварительно все записи с СХД перенесены в Базу и обновлены)
					} else {
						volume.VirtualName = st.StorageName //если хранилище не на СХД ищем по имени хранилища в виртуальной структуре (могут различаться с именами LUN)
						err = o.Read(&volume, "VirtualName")
					}
					// Для уже существующего тома (UID найден) не затираем его
					// VirtualName именем RDM-диска вида "VM/Hard disk N".
					if err != nil || volume.VirtualName == "" {
						volume.VirtualName = st.StorageName
					}
					//volume.StorageName = st.StorageName
					volume.Vcenter = vm.Vcenter
					volume.Datacenter = vm.Datacenter
					volume.Cluster = vm.Cluster

					volume.Server, _ = SplitNameFQDN(vm.Name)

					if err == nil { //есть такая запись в списке томов
						dsRecord.StorageSystemsId = volume.StorageSystemsId //ссылка на хранилище в справочнике
						volume.UID = strings.ToUpper(st.UID)
						//dsRecord.ShortName = volume.ShortName //наименование хранилища из справочника перетирается UID
						dsRecord.ShortName = volume.VirtualName //наименование хранилища из справочника перетирается UID
						volume.Status = 1
						volume.CapacityGb = st.CommittedGb
						volume.Id_User = int64(0)
						volume.Time_Mfy = time.Now().Local()
						_, err = o.Update(&volume)
						if err != nil {
							saveLog.Println("\t\t\t\tОшибка обновления записи тома:", volume.StorageName, volume.VirtualName, st.UID)
						}
					} else { //записи нет вставляем новую
						volume.Status = 1
						volume.UID = strings.ToUpper(st.UID)
						volume.CapacityGb = st.CommittedGb
						volume.Id_User = int64(0)
						volume.Time_Mfy = time.Now().Local()
						_, err = o.Insert(&volume)
						if err != nil {
							saveLog.Println("\t\t\t\tОшибка вставки записи тома:", volume.StorageName, volume.VirtualName, st.UID)
						}
					}
					qs := o.QueryTable("datastore")
					qs = qs.OrderBy("ClusterId")
					qs = qs.Filter("ClusterId__eq", clusterId)
					qs = qs.Filter("StorageName__eq", st.StorageName)
					err = qs.One(&dsRecord)
					if err == nil {
						datastoreId = dsRecord.Id
					} else { //нужно вставить запись по хранилищу
						datastoreId, err = o.Insert(&dsRecord)
						if err != nil {
							saveLog.Println("\t\t\t\tОшибка вставки записи харнилища", err)
						}
					}
				}

				usageDatastore := models.VMRecordUsageOnDatastore{VMRecordId: vmRecordId,
					DatastoreId:            datastoreId, //добавить ссылку на запись хранилища кластера
					CommittedGb:            st.CommittedGb,
					UncommittedGb:          st.UncommittedGb,
					UnsharedGb:             st.UnsharedGb,
					PercentAllocateStorage: st.PercentAllocateStorage}
				_, err := o.Insert(&usageDatastore)
				if err != nil {
					saveLog.Println("\t\t\t\tОшибка вставки записи по использованию хранилища", err)
				}
			}
		}

		/* отключена запись гостевых дисков
		if len(vm.Disk) > 0 {
			for _, disk := range vm.Disk {
				discRecord := models.VMRecordGuestDiskInfo{VMRecordId: vmRecordId, DiskPath: disk.DiskPath, CapacityGb: disk.CapacityGb, FreeSpaceGb: disk.FreeSpaceGb, PercentUsed: disk.PercentUsed}
				_, err := o.Insert(&discRecord)
				if err != nil {
					saveLog.Println("Ошибка вставки записей по дискам гостевой системы", err)

					return
				}

				num, err = o.InsertMulti(len(disk_data), disk_data)
				if err != nil {
					saveLog.Println(vm.Name, "Ошибка записи данных по дискам: записано ", num, "из", len(disk_data), err)
					return
				}
			}
		}
		*/
	}
	saveLog.Printf("\t\t\tSaveVMRecord %s: завершено: сохранено=%d, шаблоны=%d, vCLS=%d, без данных=%d, без метрик=%d, ошибок GetVM=%d, ошибок вставки=%d", cl.Name, saved, skippedTemplate, skippedVCLS, skippedNoData, skippedNoMetrics, getVMErrors, insertErrors)
}

// saveVMSprTx в одной транзакции создаёт либо обновляет связанные записи
// справочника ВМ (vmSpr) и справочника серверов (srvSpr) для ВМ vm.
// Возвращает Id записи VMSprRecord, Id записи ServerSprRecords и false, если
// транзакция откатилась.
func saveVMSprTx(o orm.Ormer, vm vsphere.VMPoint, cl *vsphere.Cluster, vmSpr *models.VMSprRecord, srvSpr *models.ServerSprRecords) (int64, int64, bool) {
	VMSprId := int64(0)
	serverId := int64(0)

	//поиск в справочнике виртуальных машин
	trn, err := beginNightlyTx(o)
	if err != nil {
		saveLog.Println("\t\t\t\tОшибка начала транзакции справочника виртуальных машин: ", vmLogContext(vm), err)
		return 0, 0, false
	}
	defer trn.RollbackUnlessCommit()

	// Переходный dual-read: сначала ищем по Instance UUID, затем по BIOS UUID,
	// затем по естественному ключу. При совпадении по BIOS CopyVmToSprVm
	// обновит Instance UUID в записи.
	found := false
	foundBy := ""
	if strings.TrimSpace(vmSpr.Vm_InstanceUuid) != "" {
		if e := trn.Read(vmSpr, "Vcenter", "Vm_InstanceUuid"); e == nil {
			found = true
			foundBy = "instance_uuid"
		}
	}
	if !found && strings.TrimSpace(vmSpr.Vm_Uuid) != "" {
		if e := trn.Read(vmSpr, "Vcenter", "Vm_Uuid"); e == nil {
			found = true
			foundBy = "bios_uuid"
		}
	}
	if !found {
		vmSpr.KeyName = fmt.Sprintf("%s/%s/%s/%s", vm.Vcenter, vm.Datacenter, vm.Cluster, vm.Name)
		if e := trn.Read(vmSpr, "KeyName"); e == nil {
			found = true
			foundBy = "key_name"
		}
	}
	if !found {
		err = fmt.Errorf("vm_spr_record не найдена")
	} else {
		err = nil
	}
	//
	if err != nil { //Новая виртуальная машина
		CopyVmToSprVm(vm, vmSpr)       //копируем данные в структуру записи справочника VM !!! нет привязки к справочнику серверов
		vmSpr.Production = cl.TypeWork //наследуем из clusterspr
		vmSpr.ClusterId = cl.ClusterID
		VMSprId, err = trn.Insert(vmSpr) //вставляем новую запись в справочник
		if err != nil {                  //ошибка вставки новой записи, видимо она уже есть
			saveLog.Printf("\t\t\t\tОшибка сохранения в справочник виртуальных машин: %s key_name=%q: %v", vmLogContext(vm), vmSpr.KeyName, err)
			return 0, 0, false
		}
		CopyVmToSprSrv(vm, srvSpr) //копируем данные в структуру о сервере
		srvSpr.ClusterId = cl.ClusterID

		srvSpr.Type = 1
		srvSpr.Stat = 1
		srvSpr.Details = "Добавлен из Vsphere, требуется правка"
		srvSpr.VMSprId = VMSprId
		srvSpr.Time_Mfy = time.Now().Local() // время модификации
		srvSpr.SourceUpdateType = models.SourceUpdateVMware
		// 2026-09-14, по запросу пользователя - фиксируем время создания и источник
		// (10002 - VMware/vSphere) для новой записи ServerSprRecords.
		srvSpr.TimeCreate = time.Now().Local()
		srvSpr.CreatorUser = 10002
		serverId, err = trn.Insert(srvSpr)
		if err != nil {
			saveLog.Println("\t\t\t\tОшибка вставки в справочник серверов: ", vmLogContext(vm), err)
			return 0, 0, false
		}
		vmSpr.Id = VMSprId
		err = trn.Read(vmSpr, "Id") //читаем запись в справочнике по id сервера
		if err != nil {
			saveLog.Println("\t\t\t\tОшибка чтения из справочника виртуальных машин: ", vmLogContext(vm), err)
			return 0, 0, false
		}
		vmSpr.ServerId = serverId
		vmSpr.Production = cl.TypeWork
		vmSpr.WorkStation = vm.WorkStation
		_, err = trn.Update(vmSpr)
		if err != nil {
			saveLog.Printf("\t\t\t\tОшибка обновления справочника виртуальных машин: %s key_name=%q: %v", vmLogContext(vm), vmSpr.KeyName, err)
			return 0, 0, false
		}
	} else { //обновление существующей

		CopyVmToSprVm(vm, vmSpr)       //копируем данные в структуру записи справочника VM !!! нет привязки к справочнику серверов
		vmSpr.Production = cl.TypeWork //наследуем из clusterspr
		vmSpr.TypeWork = cl.TypeWork
		vmSpr.ClusterId = cl.ClusterID
		_, err = trn.Update(vmSpr) //обновляем запись в справочнике
		VMSprId = vmSpr.Id
		if err != nil { //ошибка обновления записи, видимо она уже есть
			saveLog.Printf("\t\t\t\tОшибка обновления в справочнике виртуальных машин: %s key_name=%q found_by=%s id=%d: %v", vmLogContext(vm), vmSpr.KeyName, foundBy, vmSpr.Id, err)
			return 0, 0, false
		}
		serverId = vmSpr.ServerId
		srvSpr.Id = serverId
		err = trn.Read(srvSpr, "Id")
		if err == nil && models.IsServerSprDestroyed(srvSpr) {
			err = fmt.Errorf("запись помечена к уничтожению (Stat=%d)", models.ServerSprStatDestroy)
		}
		if err != nil {
			// Связь VMSprRecord.ServerId могла не заполниться, хотя
			// ServerSprRecords.VMSprId уже указывает на эту ВМ. Ищем карточку
			// по VMSprId (и в крайнем случае по имени в том же кластере),
			// вместо того чтобы пропускать ВМ или создавать дубль.
			hints := models.ServerSprRecords{
				Name:       vm.Name,
				NameFQDN:   vm.HostName,
				Vcenter:    vm.Vcenter,
				Datacenter: vm.Datacenter,
				Cluster:    vm.Cluster,
			}
			if got, ok := findServerSprForVM(trn, vmSpr, hints); ok {
				*srvSpr = got
				serverId = got.Id
				vmSpr.ServerId = serverId
				err = nil
			}
		}
		if err != nil {
			saveLog.Println("\t\t\t\tОшибка чтения в справочнике серверов: ", vmLogContext(vm), err, "по Id: ", serverId)
			return 0, 0, false
		}
		CopyVmToSprSrv(vm, srvSpr) //копируем данные в структуру о сервере
		srvSpr.ClusterId = cl.ClusterID
		srvSpr.Type = 1
		srvSpr.VMSprId = VMSprId
		srvSpr.Time_Mfy = time.Now().Local() // время модификации
		srvSpr.SourceUpdateType = models.SourceUpdateVMware
		_, err = trn.Update(srvSpr) //обновление справочника серверов

		if err != nil {
			saveLog.Println("\t\t\t\tОшибка вставки в справочник серверов: ", vmLogContext(vm), err)
			return 0, 0, false
		}
		vmSpr.Id = VMSprId
		err = trn.Read(vmSpr, "Id") //читаем запись в справочнике по id сервера
		if err != nil {
			saveLog.Println("\t\t\t\tОшибка чтения из справочника виртуальных машин: ", vmLogContext(vm), err)
			return 0, 0, false
		}
		vmSpr.ServerId = serverId
		vmSpr.Production = cl.TypeWork
		vmSpr.WorkStation = vm.WorkStation
		vmSpr.TypeWork = cl.TypeWork
		vmSpr.ClusterId = cl.ClusterID
		_, err = trn.Update(vmSpr)
		if err != nil {
			saveLog.Printf("\t\t\t\tОшибка обновления справочника виртуальных машин: %s key_name=%q: %v", vmLogContext(vm), vmSpr.KeyName, err)
			return 0, 0, false
		}
	}
	if err = trn.Commit(); err != nil {
		saveLog.Println("\t\t\t\tОшибка commit справочника виртуальных машин: ", vmLogContext(vm), err)
		return 0, 0, false
	}
	return VMSprId, serverId, true
}
