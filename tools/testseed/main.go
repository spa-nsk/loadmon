// Команда testseed — наполнение тестовой БД loadmon (PostgreSQL) связным
// демонстрационным набором данных: площадки и шкафы, аппаратные серверы с
// компонентами, карточки серверов (физические, ВМ, гипервизор), метрики
// серверов (Zabbix), суточные записи ВМ и метрики СХД.
//
// Схема создаётся самим приложением: config.DBInit() + RunSyncdb/миграции
// (в конфиге DBMigrate=true), поэтому сидер не дублирует DDL.
//
// Запуск (из корня репозитория):
//
//	LOADMON_CONFIG=$PWD/deploy/test/app2.test.json go run ./tools/testseed -reset
//
// Флаг -reset очищает только те таблицы, которые сидер наполняет.
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/config"
	"loadmon/models"
	pk "loadmon/utilities/pbkdf2"
)

func main() {
	reset := flag.Bool("reset", false, "очистить таблицы перед наполнением")
	flag.Parse()

	if _, err := config.ConfigData.LoadConfigData(); err != nil {
		log.Fatalf("конфигурация: %v", err)
	}
	config.DBInit()

	o := orm.NewOrm()
	if *reset {
		if err := truncate(o); err != nil {
			log.Fatalf("очистка: %v", err)
		}
	}
	if err := seed(o); err != nil {
		log.Fatalf("наполнение: %v", err)
	}
	if err := report(o); err != nil {
		log.Fatalf("отчёт: %v", err)
	}
}

// truncate очищает таблицы в порядке, безопасном для ссылок (PG: CASCADE).
func truncate(o orm.Ormer) error {
	tables := []string{
		"server_metric", "storage_metric", "vm_record", "zabbix_host",
		"server_hardware_components", "server_spr_records", "server_hardware",
		"storage_volumes", "storage_systems", "cmdb_rack_cabinet",
		"cmdb_datacenter_site", "users",
	}
	for _, t := range tables {
		if _, err := o.Raw("TRUNCATE TABLE " + t + " RESTART IDENTITY CASCADE").Exec(); err != nil {
			return fmt.Errorf("%s: %w", t, err)
		}
	}
	return nil
}

// ins вставляет запись и возвращает её Id, останавливаясь на первой ошибке.
func ins(o orm.Ormer, v interface{}) int64 {
	id, err := o.Insert(v)
	if err != nil {
		log.Fatalf("insert %T: %v", v, err)
	}
	return id
}

type hwSpec struct {
	name       string
	vendor     string
	model      string
	partNum    string
	serial     string
	formFactor int
	cpuModel   string
	cpuCount   int
	corePerCPU int
	coreMHz    int
	memoryMb   int
	diskGb     int
	rom        string
	iloModel   string
	iloVersion string
	iloIP      string
	rack       int64
	unit       int
	active     int
	itilium    int
	os         string
}

func seed(o orm.Ormer) error {
	rnd := rand.New(rand.NewSource(20261209))
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// --- пользователи для входа в веб (AuthMode=local) --------------------
	users := []struct {
		email, password, first, last string
		priv                        int
	}{
		{"admin@test.local", "admin", "Администратор", "Тестовый", 3},
		{"viewer@test.local", "viewer", "Наблюдатель", "Тестовый", 0},
	}
	for _, u := range users {
		h := pk.HashPassword(u.password)
		ins(o, &models.AuthUser{
			Group: 1, First: u.first, Last: u.last, Email: u.email,
			Password: hex.EncodeToString(h.Hash) + hex.EncodeToString(h.Salt),
			Priv:     u.priv,
		})
	}

	// --- площадки и шкафы -------------------------------------------------
	sites := []*models.DatacenterSite{
		{Name: "ЦОД «Север»", AltName: "DC-NORTH", IsDatacenter: true, Address: "г. Новосибирск, ул. Северная, 1", Floor: "1", Room: "Зал 1", CodeJira: "DCN", Annotation: "Основной ЦОД, 2 зала"},
		{Name: "ЦОД «Восток»", AltName: "DC-EAST", IsDatacenter: true, Address: "г. Новосибирск, ул. Восточная, 10", Floor: "2", Room: "Зал 2", CodeJira: "DCE"},
		{Name: "Офис «Центр»", AltName: "OFF-CENTER", IsDatacenter: false, Address: "г. Новосибирск, Красный пр-т, 5", Floor: "3", Room: "Серверная"},
	}
	for _, s := range sites {
		s.Id = ins(o, s)
	}

	racks := []*models.RackCabinet{
		{DatacenterSiteId: sites[0].Id, Name: "R01-01", AltName: "A-01", Model: "APC NetShelter SX", UHeight: 42},
		{DatacenterSiteId: sites[0].Id, Name: "R01-02", AltName: "A-02", Model: "APC NetShelter SX", UHeight: 42},
		{DatacenterSiteId: sites[1].Id, Name: "R02-01", AltName: "B-01", Model: "Rittal TS8", UHeight: 47},
		{DatacenterSiteId: sites[2].Id, Name: "O-01", AltName: "OFC-1", Model: "Rittal TS8", UHeight: 47},
	}
	for _, r := range racks {
		r.Id = ins(o, r)
	}

	// --- аппаратные серверы ----------------------------------------------
	specs := []hwSpec{
		{name: "srv-app-01", vendor: "HPE", model: "ProLiant DL380 Gen10", partNum: "P19720-B21", serial: "CZ2001A01", formFactor: 1,
			cpuModel: "Intel Xeon Gold 6130", cpuCount: 2, corePerCPU: 16, coreMHz: 2100, memoryMb: 393216, diskGb: 7680,
			rom: "U30 v2.76", iloModel: "iLO 5", iloVersion: "2.78", iloIP: "10.20.1.101", rack: racks[0].Id, unit: 1, active: 1, itilium: models.ItiliumStatusInService, os: "Ubuntu 24.04 LTS"},
		{name: "srv-db-01", vendor: "HPE", model: "ProLiant DL380 Gen11", partNum: "P52534-B21", serial: "CZ2002B02", formFactor: 1,
			cpuModel: "Intel Xeon Gold 6430", cpuCount: 2, corePerCPU: 32, coreMHz: 2100, memoryMb: 524288, diskGb: 15360,
			rom: "U46 v1.52", iloModel: "iLO 6", iloVersion: "1.58", iloIP: "10.20.1.102", rack: racks[0].Id, unit: 3, active: 1, itilium: models.ItiliumStatusInService, os: "Red OS 7.3"},
		{name: "srv-backup-01", vendor: "Dell", model: "PowerEdge R740", partNum: "R740-8SFF", serial: "D7400X103", formFactor: 1,
			cpuModel: "Intel Xeon Silver 4214", cpuCount: 2, corePerCPU: 12, coreMHz: 2200, memoryMb: 262144, diskGb: 11520,
			rom: "2.19.1", iloModel: "iDRAC9", iloVersion: "7.10.30", iloIP: "10.20.1.103", rack: racks[1].Id, unit: 5, active: 1, itilium: models.ItiliumStatusInService, os: "Oracle Linux 9"},
		{name: "srv-mon-01", vendor: "Supermicro", model: "SYS-1029U-TR4", partNum: "SYS-1029U-TR4", serial: "SM1029U114", formFactor: 1,
			cpuModel: "Intel Xeon Silver 4110", cpuCount: 2, corePerCPU: 8, coreMHz: 2100, memoryMb: 131072, diskGb: 3840,
			rom: "3.3", iloModel: "IPMI", iloVersion: "1.73", iloIP: "10.30.1.201", rack: racks[2].Id, unit: 1, active: 1, itilium: models.ItiliumStatusInService, os: "AlmaLinux 9"},
		{name: "srv-file-01", vendor: "Lenovo", model: "ThinkSystem SR650", partNum: "7X06", serial: "LN6500D05", formFactor: 1,
			cpuModel: "Intel Xeon Gold 5218", cpuCount: 2, corePerCPU: 16, coreMHz: 2300, memoryMb: 262144, diskGb: 23040,
			rom: "IVE136Q-2.60", iloModel: "XClarity Controller", iloVersion: "4.10", iloIP: "10.30.1.202", rack: racks[2].Id, unit: 10, active: 1, itilium: models.ItiliumStatusReserved, os: "Windows Server 2022"},
		{name: "srv-legacy-01", vendor: "HPE", model: "ProLiant DL360 Gen10", partNum: "P19718-B21", serial: "CZ2003C06", formFactor: 1,
			cpuModel: "Intel Xeon Silver 4210", cpuCount: 2, corePerCPU: 10, coreMHz: 2200, memoryMb: 196608, diskGb: 1920,
			rom: "U32 v2.76", iloModel: "iLO 5", iloVersion: "2.60", iloIP: "10.40.1.1", rack: racks[3].Id, unit: 1, active: 2, itilium: models.ItiliumStatusDecommissioned, os: "Windows Server 2016"},
	}

	itSystems := []string{"ITSM-0001", "ITSM-0002", "ITSM-0003"}
	owners := []string{"Иванов И.И.", "Петров П.П.", "Сидорова А.А."}
	allocations := []string{"ДИТ", "ДЭП", "ДРБ"}

	for i, sp := range specs {
		hw := &models.ServerHardware{
			PowerState:       1,
			Active:           sp.active,
			ItiliumStatus:    sp.itilium,
			Description:      fmt.Sprintf("Тестовый сервер %s (%s %s)", sp.name, sp.vendor, sp.model),
			StatusHistory:    now.AddDate(0, -3, 0),
			Vendor:           sp.vendor,
			Model:            sp.model,
			PartNum:          sp.partNum,
			FormFactor:       sp.formFactor,
			SerialNum:        sp.serial,
			CPUModel:         sp.cpuModel,
			CPUCount:         sp.cpuCount,
			CorePerCPU:       sp.corePerCPU,
			CoreMHz:          sp.coreMHz,
			MemoryMb:         sp.memoryMb,
			RackCabinetId:    sp.rack,
			StartUnitPos:     sp.unit,
			SizeUnit:         2,
			InventoryNum:     fmt.Sprintf("INV-%04d", 100+i),
			InventoryNumBuh:  fmt.Sprintf("BUH-%04d", 100+i),
			Counterparty:     "ООО «Тестовый поставщик»",
			ContractDoc:      "ДГ-2025/42",
			DateContractDoc:  now.AddDate(-1, -2, 0),
			DateService:      now.AddDate(2, 0, 0),
			RomVersion:       sp.rom,
			MpModel:          sp.iloModel,
			MpFirmwareVersion: sp.iloVersion,
			MpIPAddress:      sp.iloIP,
			MpHostName:       sp.name + "-ilo",
			SourceUpdate:     "Вручную",
			SourceUpdateType: models.SourceUpdateManual,
			TimeCreate:       now.AddDate(-1, -6, 0),
			Time_Mfy:         now.AddDate(0, 0, -7),
			CreatorUser:      models.UserSourceManual,
		}
		hw.Id = ins(o, hw)

		// компоненты: процессоры, память, диски, сеть, прошивки
		ins(o, &models.ServerHardwareComponents{ServerId: hw.Id, Type: 11, Vendor: "Intel", Model: sp.cpuModel, SerialNum: sp.serial + "-CPU1", Slot: "Сокет 1", Status: "OK", Time_Mfy: now})
		ins(o, &models.ServerHardwareComponents{ServerId: hw.Id, Type: 11, Vendor: "Intel", Model: sp.cpuModel, SerialNum: sp.serial + "-CPU2", Slot: "Сокет 2", Status: "OK", Time_Mfy: now})
		ramGb := 32.0
		ramModules := int(float64(sp.memoryMb) / 1024 / ramGb)
		if ramModules > 8 {
			ramModules = 8
		}
		for m := 0; m < ramModules; m++ {
			ins(o, &models.ServerHardwareComponents{ServerId: hw.Id, Type: 1, Vendor: "Samsung", Model: "M393A4K40CB2-CVF", CapacityGb: ramGb, Slot: fmt.Sprintf("DIMM %d", m+1), Status: "OK", Time_Mfy: now})
		}
		diskRoles := []string{"Data", "Data", "Spare", "Raw"}
		for d, role := range diskRoles {
			sub := 1 // SSD
			capGb := 960.0
			if role != "Data" {
				sub, capGb = 2, 1920.0 // SAS
			}
			ins(o, &models.ServerHardwareComponents{
				ServerId: hw.Id, Type: 2, SubType: sub, Vendor: "HPE", Model: "EG001200JWJKN",
				SerialNum: fmt.Sprintf("%s-DISK%d", sp.serial, d+1), CapacityGb: capGb,
				Slot: fmt.Sprintf("1I:1:%d", d+1), Role: role, Status: "OK", Time_Mfy: now,
			})
		}
		ins(o, &models.ServerHardwareComponents{ServerId: hw.Id, Type: 3, Vendor: "HPE", Model: "Ethernet 10Gb 2-port 562FLR-SFP+", Slot: "Слот 1, порт 1", Status: "OK", Time_Mfy: now})
		ins(o, &models.ServerHardwareComponents{ServerId: hw.Id, Type: 10, Vendor: sp.vendor, Model: fmt.Sprintf("System ROM v%s (Current)", sp.rom), Slot: "System ROM", Status: "OK", Time_Mfy: now})
		ins(o, &models.ServerHardwareComponents{ServerId: hw.Id, Type: 10, Vendor: sp.vendor, Model: fmt.Sprintf("%s v%s (Current)", sp.iloModel, sp.iloVersion), Slot: sp.iloModel, Status: "OK", Time_Mfy: now})

		// карточка сервера в справочнике
		spr := &models.ServerSprRecords{
			Type:         0,
			SerialNumber: sp.serial,
			HWSprId:      hw.Id,
			TypeWork:     1,
			CriticalLevel: 1 + i%3,
			Stat:         1,
			PowerState:   1,
			Active:       sp.active,
			TimeCreate:   now.AddDate(-1, -6, 0),
			Time_Mfy:     now,
			CreatorUser:  models.UserSourceManual,
			Name:         sp.name,
			NameFQDN:     sp.name + ".test.local",
			IPAddress:    fmt.Sprintf("10.20.%d.%d", 1+i/2, 10+i),
			CPUCount:     float64(sp.cpuCount),
			CPULogical:   float64(sp.cpuCount * sp.corePerCPU * 2),
			MemSize:      float64(sp.memoryMb) / 1024,
			DiskSize:     float64(sp.diskGb),
			ITSystemKey:  itSystems[i%len(itSystems)],
			OS:           sp.os,
			Owner:        owners[i%len(owners)],
			Allocation:   allocations[i%len(allocations)],
			SourceUpdateType: models.SourceUpdateManual,
		}
		spr.Id = ins(o, spr)

		// Zabbix-хост и поминутные метрики за 2 суток (шаг 1 час, чтобы не
		// раздувать тестовую базу) — только для активных серверов
		if sp.active == 1 {
			zh := &models.ZabbixHost{
				ServerId: spr.Id, Host: sp.name, Name: sp.name, NameFQDN: sp.name + ".test.local",
				OperationalSystem: sp.os, OSArchitecture: "x86_64",
				LogicalNumCPU: sp.cpuCount * sp.corePerCPU * 2, MemoryTotal: float64(sp.memoryMb) * 1024 * 1024,
				IpAddress: spr.IPAddress, TimeMfy: now,
			}
			zh.Id = ins(o, zh)
			spr.ZabbixHostId = zh.Id
			if _, err := o.Update(spr, "ZabbixHostId"); err != nil {
				return err
			}
			for h := 0; h < 48; h++ {
				ts := now.Add(-time.Duration(h) * time.Hour).Truncate(time.Hour)
				ins(o, &models.ServerMetric{
					Source: 0, HostId: zh.Id, CollectedAt: ts, ServerName: sp.name,
					CPUUtilPercent: 15 + rnd.Float64()*45,
					RAMUtilPercent: 35 + rnd.Float64()*40,
					DiskReadMBps:   2 + rnd.Float64()*25,
					DiskWriteMBps:  1 + rnd.Float64()*18,
					NetRecvMBps:    0.5 + rnd.Float64()*8,
					NetSentMBps:    0.3 + rnd.Float64()*6,
				})
			}
		}
	}

	// --- виртуальные машины и гипервизор ---------------------------------
	vmSpecs := []struct {
		name   string
		vc     string
		dc     string
		cl     string
		cpu    float64
		memGb  float64
		diskGb float64
		os     string
	}{
		{"vm-app-01", "vc-nsk-01", "DC-NORTH", "CL-PROD", 8, 32, 200, "Ubuntu 24.04 LTS"},
		{"vm-app-02", "vc-nsk-01", "DC-NORTH", "CL-PROD", 8, 32, 200, "Ubuntu 24.04 LTS"},
		{"vm-db-01", "vc-nsk-01", "DC-NORTH", "CL-PROD", 16, 64, 500, "Red OS 7.3"},
		{"vm-test-01", "vc-nsk-01", "DC-NORTH", "CL-TEST", 4, 8, 100, "AlmaLinux 9"},
		{"vm-mail-01", "vc-east-01", "DC-EAST", "CL-PROD", 4, 16, 150, "Windows Server 2022"},
	}
	for i, vm := range vmSpecs {
		spr := &models.ServerSprRecords{
			Type: 1,
			Vcenter: vm.vc, Datacenter: vm.dc, Cluster: vm.cl,
			TypeWork: 1, CriticalLevel: 2, Stat: 1, PowerState: 1, Active: 1,
			TimeCreate: now.AddDate(0, -8, 0), Time_Mfy: now, CreatorUser: models.UserSourceManual,
			Name: vm.name, NameFQDN: vm.name + ".test.local",
			IPAddress: fmt.Sprintf("10.20.2.%d", 50+i),
			CPUCount: 1, CPULogical: vm.cpu, MemSize: vm.memGb, DiskSize: vm.diskGb,
			ITSystemKey: itSystems[i%len(itSystems)], OS: vm.os,
			Owner: owners[i%len(owners)], Allocation: allocations[i%len(allocations)],
		}
		spr.Id = ins(o, spr)

		for d := 0; d < 7; d++ {
			date := today.AddDate(0, 0, -d)
			ins(o, &models.VMRecord{
				ServerId: spr.Id, Date: date,
				Vm_NumCPU: 1, Vm_NumCores: int32(vm.cpu), Vm_MemorySizeGB: vm.memGb,
				Vm_IpAddress: spr.IPAddress, Vm_Network: "VLAN-100",
				Vm_NumEthernetCards: 1, Vm_NumVirtualDisks: 2,
				Vm_CapacityGb: vm.diskGb, Vm_FreeSpaceGb: vm.diskGb * 0.4, Vm_PercentUsed: 60,
				Cpu_usage_average: 20 + rnd.Float64()*40, Cpu_usage_maximum: 60 + rnd.Float64()*30, Cpu_usage_minimum: 5 + rnd.Float64()*10,
				Mem_usage_average: 40 + rnd.Float64()*35, Mem_usage_maximum: 75 + rnd.Float64()*20, Mem_usage_minimum: 25 + rnd.Float64()*10,
				Disk_read_average: 2 + rnd.Float64()*20, Disk_write_average: 1 + rnd.Float64()*15,
				Net_usage_average: 100 + rnd.Float64()*900,
			})
		}
	}

	hyper := &models.ServerSprRecords{
		Type: 2, SerialNumber: "VMware-42 1a 2b 3c 4d 5e 6f 70",
		Vcenter: "vc-nsk-01", Datacenter: "DC-NORTH", Cluster: "CL-PROD",
		HWSprId: 1, TypeWork: 1, CriticalLevel: 1, Stat: 1, PowerState: 1, Active: 1,
		TimeCreate: now.AddDate(-1, 0, 0), Time_Mfy: now, CreatorUser: models.UserSourceManual,
		Name: "esxi-nsk-01", NameFQDN: "esxi-nsk-01.test.local", IPAddress: "10.20.1.101",
		CPUCount: 2, CPULogical: 64, MemSize: 384, DiskSize: 7680,
		OS: "VMware ESXi 8.0", Owner: owners[0], Allocation: allocations[0],
	}
	ins(o, hyper)

	// --- СХД --------------------------------------------------------------
	storeSpecs := []struct {
		uid, short, vendor, model, serial, ip, fw string
		api, size, used                          int
		totalRaw, usedPct                        float64
		status, itilium                          int
	}{
		{"DORADO-5000-01", "DORADO-01", "Huawei", "OceanStor Dorado 5000 V6", "HW5000A001", "10.10.10.11", "6.1.8", 3, 25, 25, 512000, 62.5, 1, models.ItiliumStatusInService},
		{"UNITY-480F-01", "UNITY-01", "Dell EMC", "Unity 480F", "UN480F0002", "10.10.10.12", "5.3.0", 2, 25, 18, 256000, 54.0, 1, models.ItiliumStatusInService},
		{"DE4000H-01", "DE4000-01", "Lenovo", "ThinkSystem DE4000H", "LN4000H003", "10.30.10.21", "8.52", 5, 24, 12, 192000, 41.5, 1, models.ItiliumStatusReserved},
	}
	for i, st := range storeSpecs {
		// Для локального стенда (deploy/test): Dorado смотрит на эмулятор
		// tools/doradosim (127.0.0.1:8088), остальные СХД выключены по
		// питанию, чтобы сборщик не ходил на недоступные адреса.
		stIP, stPower := st.ip, 1
		if st.short == "DORADO-01" {
			stIP = "127.0.0.1"
		} else {
			stPower = 0
		}
		s := &models.StorageSystems{
			UID: st.uid, ShortName: st.short, TagName: st.short,
			TypeWork: 1, Vendor: st.vendor, Model: st.model, PartNum: "",
			Status: st.status, ItiliumStatus: st.itilium,
			Description: fmt.Sprintf("Тестовая СХД %s %s", st.vendor, st.model),
			Size: st.size, Used: st.used, IpAddress: stIP,
			TotalSizeRAW: st.totalRaw, UsedPercent: st.usedPct,
			Firmware: st.fw, SerialNum: st.serial, Power: stPower, ApiType: st.api,
			SourceUpdateType: models.StorageSourceUpdateManual,
			Time_Mfy: now.Add(-time.Hour),
		}
		s.Id = ins(o, s)

		for v := 0; v < 3; v++ {
			cap := 4096.0 + float64(v)*2048
			ins(o, &models.StorageVolumes{
				StorageSystemsId: s.Id, Status: 2,
				UID: fmt.Sprintf("%s-LUN-%02d", st.uid, v+1),
				Vcenter: "vc-nsk-01", Datacenter: "DC-NORTH", Cluster: "CL-PROD",
				Server:      "esxi-nsk-01",
				VirtualName: fmt.Sprintf("LUN_%s_%02d", st.short, v+1),
				ShortName: st.short, DiskType: "SSD", MediaType: "SSD", StorageName: st.short,
				CapacityGb: cap, FreeSpaceGb: cap * 0.35, PercentUsed: 65,
				Owner: owners[i%len(owners)], Allocation: allocations[i%len(allocations)],
				SourceUpdateType: models.StorageSourceUpdateManual,
				Time_Mfy: now,
			})
		}

		for h := 0; h < 24; h++ {
			ts := now.Add(-time.Duration(h) * time.Hour).Truncate(time.Hour)
			iops := 500 + rnd.Float64()*4500
			ins(o, &models.StorageMetric{
				StorageSystemsId: s.Id, CollectedAt: ts, ShortName: st.short,
				CPUUtilPercent: 10 + rnd.Float64()*30,
				UsedPercent:    st.usedPct,
				ReadIOPS:       iops * 0.6, WriteIOPS: iops * 0.4, TotalIOPS: iops,
				ReadMBps:       20 + rnd.Float64()*180, WriteMBps: 10 + rnd.Float64()*120,
				ReadLatencyMs:  0.2 + rnd.Float64()*1.2, WriteLatencyMs: 0.3 + rnd.Float64()*1.5,
				PollOK: true,
			})
		}
	}

	return nil
}

// report печатает количество записей в наполненных таблицах.
func report(o orm.Ormer) error {
	type entry struct {
		name  string
		model interface{}
	}
	entries := []entry{
		{"площадки", new(models.DatacenterSite)},
		{"шкафы", new(models.RackCabinet)},
		{"аппаратные серверы", new(models.ServerHardware)},
		{"компоненты", new(models.ServerHardwareComponents)},
		{"карточки серверов/ВМ", new(models.ServerSprRecords)},
		{"Zabbix-хосты", new(models.ZabbixHost)},
		{"метрики серверов", new(models.ServerMetric)},
		{"суточные записи ВМ", new(models.VMRecord)},
		{"СХД", new(models.StorageSystems)},
		{"тома СХД", new(models.StorageVolumes)},
		{"метрики СХД", new(models.StorageMetric)},
		{"пользователи веба", new(models.AuthUser)},
	}
	fmt.Println("Наполнение тестовой БД:")
	for _, e := range entries {
		n, err := o.QueryTable(e.model).Count()
		if err != nil {
			return fmt.Errorf("%s: %w", e.name, err)
		}
		fmt.Printf("  %-22s %6d\n", e.name, n)
	}
	return nil
}
