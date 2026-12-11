package cmdb

import (
	"fmt"
	"strconv"
	"strings"

	models "loadmon/models"

	"github.com/beego/beego/v2/client/orm"
	oneview "github.com/spa-nsk/oneview2"
)

// Типы записей models.ServerHardwareComponents (поле Type) - см. также
// комментарий к самому полю в models/models_add.go. Значения 1/2/5 были
// заведены раньше (транскрипция со скриншотов, см. kontext) и уже
// заполняются (RAM/диски/RAID-контроллер); 3/4/6/7 были ЗАДОКУМЕНТИРОВАНЫ
// изначально, но никогда не заполнялись кодом - сетевые/FC-контроллеры
// сервера (3/4) заполняются теперь этой функцией, 6/7 (interconnect/
// management card блейд-корзины) - см. cmdb/syncbladesystemcomponents.go.
// 9/10/11 - новые типы, добавленные вместе с этой функцией (2026-09-04) по
// запросу "полноценная обработка сбора конфигураций серверов из oneview2 с
// сохранением данных по всем компонентам" - раньше срv.Devices/
// srv.NetworkPorts/srv.Firmware/сокеты процессоров кроме первого от
// oneview2.Server читались (или не читались вовсе), но НИКУДА не
// сохранялись, то есть эти данные были доступны в API и просто терялись.
const (
	ServerHWComponentRAM          = 1  // модуль оперативной памяти
	ServerHWComponentDisk         = 2  // физический диск
	ServerHWComponentNetwork      = 3  // сетевой порт/контроллер (Ethernet)
	ServerHWComponentFC           = 4  // порт/контроллер Fibre Channel
	ServerHWComponentRAID         = 5  // RAID/storage-контроллер
	ServerHWComponentInterconnect = 6  // interconnect-модуль блейд-корзины
	ServerHWComponentManagement   = 7  // management/OA-модуль блейд-корзины
	ServerHWComponentPCIDevice    = 9  // прочее PCI-устройство (не диск/сеть/RAID)
	ServerHWComponentFirmware     = 10 // компонент прошивки (BIOS/iLO/адаптер/...)
	ServerHWComponentProcessor    = 11 // процессор (сокет)
	ServerHWComponentPowerSupply  = 12 // блок питания блейд-корзины
	ServerHWComponentFan          = 13 // вентиляторный модуль блейд-корзины
)

// SyncServerHardwareComponents полностью пересобирает записи
// models.ServerHardwareComponents (таблица server_hardware_components) для
// ОДНОГО сервера (hw.Id) по данным oneview2.Server: память, диски, RAID-
// контроллеры (логика идентична исторически существовавшей, ранее была
// продублирована по коду трижды - в cmdb/insertHWSpr.go:InsertHWSpr,
// cmdb/updatehwsprhp.go:UpdateHwSprHPServers и
// cmdb/updatehwsprhp.go:UpdateHwSprHPServersInfra - вынесена сюда один раз,
// чтобы дальнейшие правки/новые типы компонентов не пришлось синхронизировать
// в трёх местах), а также НОВЫЕ типы компонентов, которые oneview2.Server
// уже предоставляет, но раньше нигде не сохранялись: сетевые/FC-порты
// (srv.NetworkPorts), прочие PCI-устройства (srv.Devices), компоненты
// прошивки (srv.Firmware), все процессоры по всем сокетам (srv.Processors -
// раньше в ServerHardware попадали только агрегированные CPUModel/CorePerCPU/
// CoreMHz по сокету 0, полный список нигде не хранился).
//
// Приём "удалить всё по (ServerId, Type), записать заново" - простой и
// устойчивый к дублям/переименованиям способ актуализации набора
// компонентов на каждом цикле синхронизации (сервер физически не может сам
// сообщить diff, поэтому полная пересборка дешевле и надёжнее точечного
// UPDATE по совпадению серийника слота).
func SyncServerHardwareComponents(o orm.QueryExecutor, hw *models.ServerHardware, srv *oneview.Server) {
	if hw == nil || hw.Id <= 0 || srv == nil {
		return
	}

	fill := func(c models.ServerHardwareComponents) models.ServerHardwareComponents {
		c.ServerId = hw.Id
		c.ContractDoc = hw.ContractDoc
		c.DateContractDoc = hw.DateContractDoc
		c.Invoice = hw.Invoice
		c.DateInvoice = hw.DateInvoice
		c.ServiceContract = hw.ServiceContract
		c.DateService = hw.DateService
		c.Time_Mfy = hw.Time_Mfy
		c.Id_User = hw.Id_User
		return c
	}

	// syncType сравнивает уже сохранённый (в предыдущем цикле опроса) набор
	// строк данного типа с только что построенным newRows, пишет разницу в
	// hardware_event_log (см. cmdb/hardwareeventlog.go:diffAndLogComponents
	// - 2026-09-04, по запросу "фиксировать изменение конфигурации... в
	// отдельном логе"), и только затем выполняет прежний приём "удалить
	// всё по (ServerId, Type), записать заново".
	syncType := func(t int, rows []models.ServerHardwareComponents) {
		var old []models.ServerHardwareComponents
		if _, err := o.QueryTable("server_hardware_components").Filter("ServerId", hw.Id).Filter("Type", t).All(&old); err != nil {
			fmt.Println("SyncServerHardwareComponents: ошибка чтения предыдущих записей типа", t, "сервер", hw.SerialNum, err)
		}
		changed := diffAndLogComponents(o, "Server", hw.Id, 0, hw.SerialNum, t, old, rows)

		// 2026-12-06 (4.3): если состав/характеристики не изменились, не
		// перезаписываем тип «удалить всё + вставить заново» - diff уже
		// построен выше. Но если в карточке сервера изменились реквизиты
		// договора/инвентаря (они копируются в строки компонентов), строки
		// всё же пересобираем, чтобы не показывать устаревшие значения.
		if !changed {
			metaSame := len(old) == 0 && len(rows) == 0
			if len(old) > 0 && len(rows) > 0 {
				o0 := old[0]
				metaSame = o0.ContractDoc == hw.ContractDoc &&
					o0.DateContractDoc.Equal(hw.DateContractDoc) &&
					o0.Invoice == hw.Invoice &&
					o0.DateInvoice.Equal(hw.DateInvoice) &&
					o0.ServiceContract == hw.ServiceContract &&
					o0.DateService.Equal(hw.DateService) &&
					o0.Time_Mfy.Equal(hw.Time_Mfy) &&
					o0.Id_User == hw.Id_User
			}
			if metaSame {
				return
			}
		}

		m := models.ServerHardwareComponents{ServerId: hw.Id, Type: t}
		if _, err := o.Delete(&m, "ServerId", "Type"); err != nil {
			fmt.Println("SyncServerHardwareComponents: ошибка удаления старых записей типа", t, "сервер", hw.SerialNum, err)
		}
		if len(rows) == 0 {
			return
		}
		// Пакетная вставка чанками по 500 вместо одиночных Insert на каждый
		// компонент (4.3): меньше round-trip'ов к БД.
		batch := make([]*models.ServerHardwareComponents, 0, len(rows))
		for i := range rows {
			c := fill(rows[i])
			batch = append(batch, &c)
		}
		const chunk = 500
		for start := 0; start < len(batch); start += chunk {
			end := start + chunk
			if end > len(batch) {
				end = len(batch)
			}
			if _, err := o.InsertMulti(len(batch[start:end]), batch[start:end]); err != nil {
				fmt.Println("SyncServerHardwareComponents: ошибка пакетной записи компонентов типа", t, "сервер", hw.SerialNum, err)
			}
		}
	}

	// --- Память (Type=1) ---
	var ram []models.ServerHardwareComponents
	for idx, mem := range srv.Memory {
		ram = append(ram, models.ServerHardwareComponents{
			Type:       ServerHWComponentRAM,
			Vendor:     mem.Manufacturer,
			Model:      fmt.Sprintf("%.0fGb %s %s %d", float64(mem.CapacityMiB)/1024.0, mem.BaseModuleType, mem.MemoryDeviceType, mem.OperatingSpeedMHz),
			CapacityGb: float64(mem.CapacityMiB) * 1024.0 * 1024.0 / 1e9,
			SerialNum:  firstNonEmpty(strings.TrimSpace(mem.SerialNumber), hw.SerialNum+"-ram-"+strconv.Itoa(idx)),
			Slot:       mem.Name,
			Status:     healthStatus(mem.Health, mem.State),
		})
	}
	syncType(ServerHWComponentRAM, ram)

	// --- Диски и RAID/storage-контроллеры (Type=2/5) ---
	var raid, disks []models.ServerHardwareComponents
	for _, storage := range srv.Controllers {
		raid = append(raid, models.ServerHardwareComponents{
			Type:       ServerHWComponentRAID,
			Vendor:     "HPE",
			Model:      hwComponentModelWithFW(fmt.Sprintf("%s %s", storage.Model, storage.AdapterType), storage.FirmwareVersion, "Mode: "+storage.CurrentOperatingMode),
			CapacityGb: float64(storage.CacheMemorySizeMiB) * 1024.0 * 1024.0 / 1e9,
			SerialNum:  strings.TrimSpace(storage.SerialNumber),
			Slot:       storage.Location, // формат строки расположения "ControllerPort:Box:Bay"
			Status:     healthStatus(storage.Health, storage.State),
		})
		for _, disk := range storage.Drives {
			dsk := models.ServerHardwareComponents{
				Type:       ServerHWComponentDisk,
				Vendor:     "HPE",
				Model:      hwComponentModelWithFW(fmt.Sprintf("%.0fGb %s %s (%s)", float64(disk.CapacityMiB)*1024.0*1024.0/1e9, disk.MediaType, strings.TrimSpace(disk.Model), strings.TrimSpace(disk.SerialNumber)), disk.FirmwareVersion, ""),
				CapacityGb: float64(disk.CapacityMiB) / 1000.0,
				SerialNum:  strings.TrimSpace(disk.SerialNumber),
				Slot:       disk.Location,
				// DiskDriveUse (Data/Spare/Raw/Failed/Cache) раньше читался oneview2, но
				// в БД не попадал - из-за этого в 3D нельзя было отличить рабочий диск
				// от горячего резерва (2026-11-07).
				Role:   normalizeDiskRole(disk.DiskDriveUse),
				Status: healthStatus(disk.Health, disk.State),
			}
			switch disk.MediaType {
			case "HDD":
				dsk.SubType = 2
			case "SSD":
				dsk.SubType = 1
			}
			disks = append(disks, dsk)
		}
	}
	syncType(ServerHWComponentRAID, raid)
	syncType(ServerHWComponentDisk, disks)

	// --- Сетевые/FC-порты (Type=3/4) - НОВОЕ (2026-09-04): srv.NetworkPorts
	// раньше вообще не читался в cmdb, хотя SDK его отдаёт полностью (MAC/
	// WWN/слот/interconnect). Разделяем Ethernet и Fibre Channel по
	// подстроке в NetworkPortExport.Type ("FC"/"Fibre") - это единственный
	// признак типа порта, который есть в структуре.
	var netPorts, fcPorts []models.ServerHardwareComponents
	for idx, port := range srv.NetworkPorts {
		t := ServerHWComponentNetwork
		portType := strings.ToUpper(port.Type)
		if strings.Contains(portType, "FC") || strings.Contains(portType, "FIBRE") {
			t = ServerHWComponentFC
		}
		ident := strings.TrimSpace(port.MAC)
		if ident == "" {
			ident = strings.TrimSpace(port.WWN)
		}
		row := models.ServerHardwareComponents{
			Type:      t,
			Vendor:    port.DeviceName,
			Model:     fmt.Sprintf("%s порт %d, тип %s, MAC=%s WWN=%s", port.DeviceName, port.PortNumber, port.Type, port.MAC, port.WWN),
			SerialNum: firstNonEmpty(ident, hw.SerialNum+"-net-"+strconv.Itoa(idx)),
			Slot:      fmt.Sprintf("Слот %s, порт %d", port.DeviceSlot, port.PortNumber),
		}
		if t == ServerHWComponentFC {
			fcPorts = append(fcPorts, row)
		} else {
			netPorts = append(netPorts, row)
		}
	}
	syncType(ServerHWComponentNetwork, netPorts)
	syncType(ServerHWComponentFC, fcPorts)

	// --- Прочие PCI-устройства (Type=9) - НОВОЕ: srv.Devices (GPU/HBA/
	// доп. контроллеры, которые не попали в Controllers/NetworkPorts).
	var pci []models.ServerHardwareComponents
	for idx, dev := range srv.Devices {
		pci = append(pci, models.ServerHardwareComponents{
			Type:      ServerHWComponentPCIDevice,
			Vendor:    dev.Manufacturer,
			Model:     hwComponentModelWithFW(fmt.Sprintf("%s (%s)", dev.Name, dev.DeviceType), dev.FirmwareVersion, ""),
			SerialNum: firstNonEmpty(strings.TrimSpace(dev.SerialNumber), hw.SerialNum+"-pci-"+strconv.Itoa(idx)),
			Slot:      dev.Location,
			Status:    healthStatus(dev.Health, dev.State),
		})
	}
	syncType(ServerHWComponentPCIDevice, pci)

	// --- Компоненты прошивки (Type=10) - НОВОЕ: srv.Firmware (версии BIOS/
	// iLO/адаптеров и т.п. - раньше вообще нигде не хранились, поэтому не
	// было истории версий прошивок по серверу).
	var fw []models.ServerHardwareComponents
	for idx, f := range srv.Firmware {
		fw = append(fw, models.ServerHardwareComponents{
			Type:      ServerHWComponentFirmware,
			Vendor:    "HPE",
			Model:     fmt.Sprintf("%s v%s (%s)", f.Name, f.Version, f.State),
			SerialNum: hw.SerialNum + "-fw-" + strconv.Itoa(idx),
			Slot:      f.Location,
		})
	}
	syncType(ServerHWComponentFirmware, fw)

	// --- Процессоры по ВСЕМ сокетам (Type=11) - НОВОЕ: раньше в
	// ServerHardware.CPUModel/CorePerCPU/CoreMHz агрегировался только сокет
	// 0 (см. cmdb/initrec.go:ImportHWSprRecord) - для многопроцессорных
	// серверов данные по остальным сокетам терялись полностью.
	var cpus []models.ServerHardwareComponents
	for _, p := range srv.Processors {
		// GPU-акселераторы в подресурсе processors (пустой Socket, 0 ядер) —
		// не процессоры: их место в PCI (Type=9), куда они уже пишутся из
		// srv.Devices. Иначе 2-сокетный DL380 Gen11 + 6 NVIDIA L4 даёт
		// 8 «процессоров» и CPUCount=8 (2026-12-04).
		if strings.TrimSpace(p.Socket) == "" && p.TotalCores <= 0 && p.TotalThreads <= 0 {
			continue
		}
		speed := p.OperatingSpeedMHz
		if speed == 0 {
			speed = p.MaxSpeedMHz
		}
		slot := "Сокет"
		if s := strings.TrimSpace(p.Socket); s != "" {
			slot += " " + s
		}
		cpus = append(cpus, models.ServerHardwareComponents{
			Type:      ServerHWComponentProcessor,
			Vendor:    p.Manufacturer,
			Model:     fmt.Sprintf("%s (%d ядер/%d потоков, %d МГц)", p.Model, p.TotalCores, p.TotalThreads, speed),
			SerialNum: firstNonEmpty(strings.TrimSpace(p.ID), hw.SerialNum+"-cpu-"+p.Socket),
			Slot:      slot,
			Status:    healthStatus(p.Health, p.State),
		})
	}
	syncType(ServerHWComponentProcessor, cpus)
}

// hwCleanFirmware убирает артефакты вида "{object Object}"/"[object Object]":
// OneView/iLO для части устройств отдают firmwareVersion не строкой, и в
// тексте модели остаётся JS-представление объекта (2026-12-04, DL380 Gen11:
// "NVIDIA L4 (GPU) FW:{object Object}").
func hwCleanFirmware(s string) string {
	v := strings.TrimSpace(s)
	if v == "" || strings.Contains(strings.ToLower(v), "object object") {
		return ""
	}
	return v
}

// hwComponentModelWithFW собирает «база [FW:<прошивка>] [хвост]» без пустых
// и мусорных частей (см. hwCleanFirmware).
func hwComponentModelWithFW(base, fw, tail string) string {
	parts := make([]string, 0, 3)
	if v := strings.TrimSpace(base); v != "" {
		parts = append(parts, v)
	}
	if v := hwCleanFirmware(fw); v != "" {
		parts = append(parts, "FW:"+v)
	}
	if v := strings.TrimSpace(tail); v != "" {
		parts = append(parts, v)
	}
	return strings.Join(parts, " ")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
