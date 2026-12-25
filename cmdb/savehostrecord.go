package cmdb

import (
	"context"
	"loadmon/grpcclient"
	vsphere "loadmon/vspheremetrics"

	//"loadmon/itsystem"
	models "loadmon/models"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

func CheckEnclosureSprRecord(host *vsphere.HostInfo) (int64, error) {
	if host == nil {
		return 0, nil
	}
	if host.EnclosureSerialNumber == "" {
		return 0, nil
	}

	o := orm.NewOrm()
	blhw := models.BladeSystems{SerialNum: host.EnclosureSerialNumber}
	bladeSystemID := int64(0)
	//ищем запись в справочнике
	if err := o.Read(&blhw, "SerialNum"); err == nil {
		bladeSystemID = blhw.Id
	} else { //создаем пустую при отсутствии
		blhw.Name = "blade system for host: " + host.Name
		blhw.InventoryNum = host.EnclosureSerialNumber
		blhw.SerialNum = host.EnclosureSerialNumber
		zeroDate := time.Date(1901, time.January, 1, 0, 0, 0, 0, time.Local)
		blhw.DateContractDoc = zeroDate
		blhw.DateInvoice = zeroDate
		blhw.DateService = zeroDate
		blhw.Id_User = 0
		blhw.Time_Mfy = time.Now().Local()
		bladeSystemID, err = o.Insert(&blhw)
		if err != nil {
			//saveLog.Println("Ошибка вставки записи о корзине с SN ", host.EnclosureSerialNumber, err)
			return 0, err
		}
	}
	return bladeSystemID, nil
}

// SaveHostRecord сохраняет метрики производительности всех хостов указанного кластера
// vSphere, получая аппаратную конфигурацию и данные корзины при их наличии.
// fillHostRecordNewMetrics заполняет суточные средние/максимумы новых
// счётчиков хоста (disk IOPS/queue latency, network dropped/errors) по
// временному ряду HSPerf. GetHostByKey возвращает краткое сообщение без Perf,
// поэтому для этих полей используется отдельный LoadHostMetrics.
func fillHostRecordNewMetrics(rec *models.HostRecord, perf []*vsphere.HSPerf) {
	if rec == nil || len(perf) == 0 {
		return
	}
	var n int
	var readIOPS, writeIOPS, qRead, qWrite, dropRx, dropTx, errRx, errTx float64
	var readMax, writeMax, qReadMax, qWriteMax, dropRxMax, dropTxMax, errRxMax, errTxMax, qDepthMax float64
	var qDepthSum float64
	for _, p := range perf {
		if p == nil {
			continue
		}
		n++
		readIOPS += p.DiskReadIOPS
		writeIOPS += p.DiskWriteIOPS
		qRead += p.DiskQueueReadLatencyMs
		qWrite += p.DiskQueueWriteLatencyMs
		dropRx += p.NetDroppedRx
		dropTx += p.NetDroppedTx
		errRx += p.NetErrorsRx
		errTx += p.NetErrorsTx
		qDepthSum += p.DiskMaxQueueDepth
		if p.DiskMaxQueueDepth > qDepthMax {
			qDepthMax = p.DiskMaxQueueDepth
		}
		if p.DiskReadIOPS > readMax {
			readMax = p.DiskReadIOPS
		}
		if p.DiskWriteIOPS > writeMax {
			writeMax = p.DiskWriteIOPS
		}
		if p.DiskQueueReadLatencyMs > qReadMax {
			qReadMax = p.DiskQueueReadLatencyMs
		}
		if p.DiskQueueWriteLatencyMs > qWriteMax {
			qWriteMax = p.DiskQueueWriteLatencyMs
		}
		if p.NetDroppedRx > dropRxMax {
			dropRxMax = p.NetDroppedRx
		}
		if p.NetDroppedTx > dropTxMax {
			dropTxMax = p.NetDroppedTx
		}
		if p.NetErrorsRx > errRxMax {
			errRxMax = p.NetErrorsRx
		}
		if p.NetErrorsTx > errTxMax {
			errTxMax = p.NetErrorsTx
		}
	}
	if n == 0 {
		return
	}
	d := float64(n)
	rec.Disk_read_iops_average = readIOPS / d
	rec.Disk_read_iops_maximum = readMax
	rec.Disk_write_iops_average = writeIOPS / d
	rec.Disk_write_iops_maximum = writeMax
	rec.Disk_queue_read_latency_ms_average = qRead / d
	rec.Disk_queue_read_latency_ms_maximum = qReadMax
	rec.Disk_queue_write_latency_ms_average = qWrite / d
	rec.Disk_queue_write_latency_ms_maximum = qWriteMax
	rec.Net_dropped_rx_average = dropRx / d
	rec.Net_dropped_rx_maximum = dropRxMax
	rec.Net_dropped_tx_average = dropTx / d
	rec.Net_dropped_tx_maximum = dropTxMax
	rec.Net_errors_rx_average = errRx / d
	rec.Net_errors_rx_maximum = errRxMax
	rec.Net_errors_tx_average = errTx / d
	rec.Net_errors_tx_maximum = errTxMax
	rec.Disk_max_queue_depth_average = qDepthSum / d
	rec.Disk_max_queue_depth_maximum = qDepthMax
}

func SaveHostRecord(cl *vsphere.Cluster, clusterId int64, currentTime time.Time) {
	o := orm.NewOrm()

	hostKeys := grpcclient.LoadHostListKey(cl.Vcenter, cl.Datacenter, cl.Name, "all")
	saveLog.Printf("SaveHostRecord %s: clusterId=%d hosts=%d", cl.Name, clusterId, len(hostKeys))
	saved, skipped, failedHosts := 0, 0, 0
	for _, key := range hostKeys {
		host := grpcclient.GetHostByKey(key)
		if host == nil {
			failedHosts++
			saveLog.Println("Ошибка получения данных хоста: ", key)
			continue
		}

		serverId := int64(0)
		var err error
		if host.SerialNumber == "" {
			// С host без серийного номера UpdateHostSprRecord создал бы
			// безымянную запись оборудования. Если такой хост уже есть в
			// истории, переиспользуем его ServerId: иначе новый
			// ClusterRecord остаётся без HostRecord, и 3D/VM-дерево теряет
			// хосты после ручного/ночного сохранения.
			var prev models.HostRecord
			if e := o.QueryTable(new(models.HostRecord)).
				Filter("Name", host.Name).OrderBy("-Date").Limit(1).One(&prev); e != nil || prev.ServerId == 0 {
				skipped++
				continue
			}
			serverId = prev.ServerId
		} else {
			serverId, err = UpdateHostSprRecord(*host, cl) //поиск в справочнике, при отсутствии вставка записи
			if err != nil {                                //если ошибка то пропускаем хост
				failedHosts++
				saveLog.Printf("SaveHostRecord %s: хост %s: UpdateHostSprRecord: %v", cl.Name, host.Name, err)
				continue
			}
		}

		serverSprRecord := models.ServerSprRecords{Id: serverId}
		saveVMwareTags(o, models.VMwareTagObjectHost, serverId, host.Vcenter, host.Datacenter, host.Cluster, host.Name, host.Tags, host.TagsLoaded)

		// Stage 1 доработки хранения сетевых интерфейсов (см. CHANGELOG.md,
		// запись про ServerNetworkInterface): дополнительно, не заменяя
		// существующую сборку ";"-строк host.IPAddress/host.MacAddress
		// (заполняется в vspheremetrics/importdata.go как и раньше),
		// сохраняем структурированные данные из host.Interfaces
		// (hi.Config.Network.Vnic) в новую таблицу. MacAddress здесь есть
		// (в отличие от Zabbix), SubnetMask - тоже (источник "vmware_host_vnic").
		if serverId > 0 && len(host.Interfaces) > 0 {
			var ifaceRows []*models.ServerNetworkInterface
			for _, iface := range host.Interfaces {
				if iface.IPAddress == "" {
					continue
				}
				ver := int8(4)
				if strings.Contains(iface.IPAddress, ":") {
					ver = 6
				}
				ifaceRows = append(ifaceRows, &models.ServerNetworkInterface{
					ServerSprId: serverId,
					Source:      "vmware_host_vnic",
					MacAddress:  iface.MacAddress,
					IPAddress:   iface.IPAddress,
					IPVersion:   ver,
					SubnetMask:  iface.SubnetMask,
				})
			}
			if err := models.ReplaceServerNetworkInterfaces(context.Background(), o, serverId, "vmware_host_vnic", ifaceRows); err != nil {
				saveLog.Println("Ошибка записи models.ServerNetworkInterface (vmware_host_vnic)", host.Name, err)
			}
		}

		//формируем запись для метрик хоста
		//hostRecord := models.HostRecord{ClusterId: clusterId, Date: time.Now().Local()} // запоминаем связку с кластером и текущее время записи
		hostRecord := models.HostRecord{ClusterId: clusterId, Date: currentTime} // запоминаем связку с кластером и текущее время записи
		importHostRecord(host, &hostRecord)
		fillHostRecordNewMetrics(&hostRecord, grpcclient.LoadHostMetrics(key))
		hostRecord.ServerId = serverSprRecord.Id // запоминаем ссылку на запись в справочнике серверов

		// вставляем запись о хосте в базу данных
		hostId := int64(0)
		if hostId, err = o.Insert(&hostRecord); err != nil {
			failedHosts++
			saveLog.Println("Ошибка вставки записи данных хоста: ", err)
		} else {
			saved++
		}
		_ = hostId
	}
	saveLog.Printf("SaveHostRecord %s: завершено: сохранено=%d, пропущено=%d, ошибок=%d", cl.Name, saved, skipped, failedHosts)
}

// SaveHostRecordOld — устаревшая версия SaveHostRecord для сохранения метрик
// производительности хостов кластера vSphere.
func SaveHostRecordOld(cl *vsphere.Cluster, clusterId int64, currentTime time.Time) {
	o := orm.NewOrm()

	hsKeys := grpcclient.LoadHostListKey(cl.Vcenter, cl.Datacenter, cl.Name, "all")
	for _, key := range hsKeys {
		//получить аппаратную конфигурацию хоста и серийный номер корзины, при наличие
		//saveLog.Println("запись метрик хоста: ", cl.Name, host.Name)
		host := grpcclient.GetHostByKey(key)

		hw, serialNum, snEnc := GetHostData(host.SerialNumber) //проверяем наличие сервера в hp one view
		if serialNum == "" {
			serialNum = host.SerialNumber
		}

		host.EnclosureSerialNumber = snEnc
		bladeSystemID, err := CheckEnclosureSprRecord(host)
		_ = err

		serverId, err := UpdateHostSprRecord(*host, cl) //поиск в справочнике, при отсутствии вставка записи
		if err != nil {                                 //если ошибка то пропускаем хост
			continue
		}

		//проверяем наличие записи в справочнике конфигураций по серийному номеру
		srvhw := models.ServerHardware{}
		if serialNum != "" {
			srvhw.SerialNum = serialNum
			if err := o.Read(&srvhw, "SerialNum"); err != nil {
				//конфигурация сервера не обнаружена, необходимо вставить новую запись
				if bladeSystemID != 0 {
					srvhw.BladeSystemId = bladeSystemID
				}
				srvhw.ServerId = serverId
				if hw != nil { //пока оставил так
					srvhw.Vendor = host.Vendor
					srvhw.Model = host.Model
					srvhw.InventoryNum = serialNum
					srvhw.SerialNum = serialNum
					srvhw.CPUModel = host.CPUModel
					srvhw.CPUCount = int(host.NumCPUPkgs)
					srvhw.CorePerCPU = int(host.NumCPUCores)
					srvhw.CoreMHz = int(host.CPUMhz)
				} else {
					srvhw.Vendor = host.Vendor
					srvhw.Model = host.Model
					srvhw.InventoryNum = serialNum
					srvhw.SerialNum = serialNum
					srvhw.CPUModel = host.CPUModel
					srvhw.CPUCount = int(host.NumCPUPkgs)
					srvhw.CorePerCPU = int(host.NumCPUCores)
					srvhw.CoreMHz = int(host.CPUMhz)
				}
				srvhw.Id_User = 0
				srvhw.Time_Mfy = time.Now().Local()
				srvhw.SourceUpdateType = models.SourceUpdateVMware // поля выше берутся из host.* (vSphere), не из hw.* (HP OneView)
				// 2026-09-14, по запросу пользователя - фиксируем время создания и источник
				// (10002 - VMware/vSphere) для новой записи ServerHardware.
				srvhw.TimeCreate = time.Now().Local()
				srvhw.CreatorUser = 10002
				if srvhw.SerialNum != "" {
					srvhw.Id, err = o.Insert(&srvhw) //вставляем запись и запоминаем значение Id для повторного чтения
					if err != nil {
						saveLog.Println("Ошибка вставки записи о конфигурации сервера", host.Name, err) //дальнейшая обработка в следующей итерации
					}
				}
			}
		}

		serverSprRecord := models.ServerSprRecords{Id: serverId}

		//читаем запись в справочнике серверов (должна быть)
		if err := o.Read(&serverSprRecord, "Id"); err == nil && !models.IsServerSprDestroyed(&serverSprRecord) {
			//добавлено 27.02.2023

			CopyHostToSprSrv(*host, &serverSprRecord)      //формируем данные для обновления записи в справочнике серверов (включая, vcenter, datacenter, cluster)
			serverSprRecord.SerialNumber = srvhw.SerialNum //запоминаем серийный номер
			serverSprRecord.HWSprId = srvhw.Id

			serverSprRecord.Time_Mfy = time.Now().Local()
			serverSprRecord.SourceUpdateType = models.SourceUpdateVMware
			_, err = o.Update(&serverSprRecord) //обновляем данные в справочнике
			_ = err

			if serialNum != "" {

				if err := o.Read(&srvhw, "Id"); err == nil && srvhw.Id > 0 { //если запись реально есть
					switch {
					case serverSprRecord.Id == srvhw.ServerId: // все хорошо, ничего не делаем
						if bladeSystemID != 0 {
							srvhw.BladeSystemId = bladeSystemID
							_, err := o.Update(&srvhw)
							if err != nil {
								saveLog.Println("Ошибка обновления записи о конфигурации сервера", host.Name, err)
							}
						}
					case srvhw.ServerId == 0: //нет записи о конфигурации, нужно привязать найденную
						srvhw.ServerId = serverSprRecord.Id
						if bladeSystemID != 0 {
							srvhw.BladeSystemId = bladeSystemID
						}
						_, err := o.Update(&srvhw)
						if err != nil {
							saveLog.Println("Ошибка обновления записи о конфигурации сервера", host.Name, err)
						}
					default: //есть запись, но конфигурация с таким серийным номерам привязана к другому серверу
						chksrv := models.ServerSprRecords{Id: srvhw.ServerId}
						o.Read(&chksrv, "Id")
						saveLog.Println("!!! На хосте", host.Name, "изменилось оборудование, новый инвентарный и серийный номера", srvhw.InventoryNum, host.SerialNumber, "\nОборудование при")
						srvhw.ServerId = serverId

						if bladeSystemID != 0 {
							srvhw.BladeSystemId = bladeSystemID
						}
						_, err := o.Update(&srvhw)
						if err != nil {
							saveLog.Println("Ошибка обновления записи о конфигурации сервера", host.Name, err)
						}
					}
				}
			}
		}

		//формируем запись для метрик хоста
		//hostRecord := models.HostRecord{ClusterId: clusterId, Date: time.Now().Local()} // запоминаем связку с кластером и текущее время записи
		hostRecord := models.HostRecord{ClusterId: clusterId, Date: currentTime} // запоминаем связку с кластером и текущее время записи
		importHostRecord(host, &hostRecord)
		hostRecord.ServerId = serverSprRecord.Id // запоминаем ссылку на запись в справочнике серверов

		// вставляем запись о хосте в базу данных
		hostId := int64(0)
		if hostId, err = o.Insert(&hostRecord); err != nil {
			saveLog.Println("Ошибка вставки записи данных хоста: ", err)
		}
		_ = hostId
	}
}

// SaveVMRecord сохраняет метрики производительности всех виртуальных машин указанного
// кластера vSphere.
