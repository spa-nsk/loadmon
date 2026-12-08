package oneview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// FindServerHardware locates a server by URI, UUID, name, serverName or serialNumber.
func (c *Client) FindServerHardware(ctx context.Context, ident string) (*ServerHardware, error) {
	ident = strings.TrimSpace(ident)
	if ident == "" {
		return nil, fmt.Errorf("oneview: empty server identifier")
	}
	if strings.HasPrefix(ident, "/rest/server-hardware/") || looksLikeUUID(ident) {
		hw, err := c.GetServerHardware(ctx, ident)
		if err == nil {
			return hw, nil
		}
		if !IsNotFound(err) {
			return nil, err
		}
	}
	filters := []string{
		fmt.Sprintf("name='%s'", ident),
		fmt.Sprintf("serverName='%s'", ident),
		fmt.Sprintf("serialNumber='%s'", ident),
		fmt.Sprintf("uuid='%s'", ident),
	}
	for _, f := range filters {
		col, err := c.ListServerHardware(ctx, ListOptions{Count: -1, Filter: []string{f}})
		if err != nil {
			continue
		}
		if len(col.Members) == 1 {
			return c.GetServerHardware(ctx, col.Members[0].URI)
		}
		if len(col.Members) > 1 {
			return nil, fmt.Errorf("oneview: identifier %q matched %d servers", ident, len(col.Members))
		}
	}
	return nil, fmt.Errorf("oneview: server %q not found", ident)
}

// ExportServer dumps the detailed configuration of one server (CPU, RAM, disks,
// PCI devices, NICs, firmware, BIOS, profile). ident is URI, UUID, name or serial.
func (c *Client) ExportServer(ctx context.Context, ident string, opts ExportOptions) (*ServerExport, error) {
	hw, err := c.FindServerHardware(ctx, ident)
	if err != nil {
		return nil, err
	}
	return c.exportHardware(ctx, hw, opts)
}

// ExportServers dumps every server matching listOpts (use Count:-1 for all).
func (c *Client) ExportServers(ctx context.Context, listOpts ListOptions, opts ExportOptions) ([]*ServerExport, error) {
	col, err := c.ListServerHardware(ctx, listOpts)
	if err != nil {
		return nil, err
	}
	total := len(col.Members)
	workers := opts.Concurrency
	if workers < 1 {
		workers = 1
	}
	if workers > maxExportConcurrency {
		workers = maxExportConcurrency
	}
	if workers > total {
		workers = total
	}

	// D (2026-10-05): пул воркеров; результаты складываются по индексу, чтобы
	// порядок серверов в итоговом списке не зависел от скорости ответов.
	// C (2026-10-05): сбой одного сервера не прерывает остальных - ошибки
	// накапливаются и возвращаются вместе с уже собранным списком; при
	// отмене/таймауте контекста оставшиеся серверы не запрашиваются.
	type result struct {
		exp     *ServerExport
		err     error
		skipped bool // не обработан из-за отмены контекста
	}
	results := make([]result, total)
	var counter int32
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					results[i].skipped = true
					continue
				}
				m := &col.Members[i]
				log.Printf("Exporting server: %d/%d %s (%s)", atomic.AddInt32(&counter, 1), total, m.Name, m.SerialNumber)
				results[i].exp, results[i].err = c.safeExportHardware(ctx, m, opts)
			}
		}()
	}
	for i := 0; i < total; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	out := make([]*ServerExport, 0, total)
	var errs []error
	skipped := 0
	for i := range results {
		r := results[i]
		switch {
		case r.skipped:
			skipped++
		case r.err != nil:
			log.Printf("Exporting server: ошибка %s (%s): %v - сервер пропущен, сбор продолжается", col.Members[i].Name, col.Members[i].SerialNumber, r.err)
			errs = append(errs, fmt.Errorf("oneview: export %s: %w", col.Members[i].Name, r.err))
		case r.exp != nil:
			out = append(out, r.exp)
		}
	}
	if skipped > 0 {
		errs = append(errs, fmt.Errorf("oneview: сбор прерван, не обработано серверов: %d из %d: %w", skipped, total, ctx.Err()))
	}
	return out, errors.Join(errs...)
}

// safeExportHardware - exportHardware с защитой от паники воркера (паника в
// одной горутине без recover уронила бы весь процесс metrics_grpc).
func (c *Client) safeExportHardware(ctx context.Context, listed *ServerHardware, opts ExportOptions) (exp *ServerExport, err error) {
	defer func() {
		if r := recover(); r != nil {
			exp, err = nil, fmt.Errorf("oneview: паника при сборе сервера: %v", r)
		}
	}()
	return c.exportHardware(ctx, listed, opts)
}

// WriteServerExportJSON writes one dump as indented JSON.
func WriteServerExportJSON(w io.Writer, exp *ServerExport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(exp)
}

// SaveServerExportJSON writes one dump to path.
func SaveServerExportJSON(path string, exp *ServerExport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && !os.IsExist(err) {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return WriteServerExportJSON(f, exp)
}

func (c *Client) exportHardware(ctx context.Context, listed *ServerHardware, opts ExportOptions) (*ServerExport, error) {
	hw := listed
	if listed.URI != "" {
		full, err := c.GetServerHardware(ctx, listed.URI)
		if err == nil {
			hw = full
		}
	}
	exp := &ServerExport{
		CollectedAt:  time.Now().UTC(),
		APIVersion:   c.APIVersion(),
		Product:      c.Product().String(),
		Hardware:     hw,
		Identity:     identityFrom(hw),
		Processors:   ProcessorInventory{Sockets: []ProcessorInfo{}},
		Memory:       MemoryInventory{Modules: []MemoryModule{}, Boards: []MemoryBoard{}},
		Storage:      StorageInventory{Controllers: []StorageController{}, Drives: []PhysicalDrive{}, Volumes: []LogicalDrive{}},
		Devices:      []PCIDevice{},
		NetworkPorts: []NetworkPortExport{},
		Firmware:     []FirmwareComponent{},
		Warnings:     []string{},
	}
	exp.Processors = processorsFrom(hw, nil)
	exp.Memory.TotalMiB = hw.MemoryMb.Int()
	exp.NetworkPorts = networkPortsFrom(hw.PortMap)

	if !opts.SkipSubresources {
		c.fillSubresources(ctx, hw, exp)
	} else {
		parseEmbeddedSubresources(hw, exp)
	}

	if !opts.SkipFirmware {
		c.fillFirmware(ctx, hw, exp)
		applyFirmwareToIdentity(exp)
	}
	if !opts.SkipLocalStorage {
		c.fillLocalStorageV2(ctx, hw, exp)
	}
	if !opts.SkipBIOS {
		c.fillOptionalJSON(ctx, joinPath(hw.URI, "bios"), &exp.BIOS, exp, "bios")
	}
	if !opts.SkipEnvironment {
		c.fillOptionalJSON(ctx, joinPath(hw.URI, "environmentalConfiguration"), &exp.Environment, exp, "environmentalConfiguration")
	}
	if !opts.SkipProfile && hw.ServerProfileURI != "" {
		p, err := c.GetServerProfile(ctx, hw.ServerProfileURI)
		if err != nil {
			exp.warn("profile: %v", err)
		} else {
			exp.Profile = p
		}
	}
	if !opts.SkipHardwareType && hw.ServerHardwareTypeURI != "" {
		t, err := c.GetServerHardwareType(ctx, hw.ServerHardwareTypeURI)
		if err != nil {
			exp.warn("hardware type: %v", err)
		} else {
			exp.HardwareType = t
		}
	}
	if !opts.SkipEnclosure && hw.LocationURI != "" {
		enc, err := c.GetEnclosure(ctx, hw.LocationURI)
		if err != nil {
			exp.warn("enclosure: %v", err)
		} else {
			exp.Enclosure = enc
		}
	}
	return exp, nil
}

func (c *Client) fillSubresources(ctx context.Context, hw *ServerHardware, exp *ServerExport) {
	parseEmbeddedSubresources(hw, exp)
	id := IDFromURI(hw.URI)
	fetch := []struct {
		name string
		path string
		fn   func([]byte)
	}{
		{"memory", joinPath(URIServerHardware, id, "memory"), func(b []byte) {
			exp.Memory.Modules = mergeMemory(exp.Memory.Modules, decodeSubData[rawMemory](b, exp, "memory"))
		}},
		{"memoryList", joinPath(URIServerHardware, id, "memoryList"), func(b []byte) {
			exp.Memory.Boards = mergeBoards(exp.Memory.Boards, decodeSubData[MemoryBoard](b, exp, "memoryList"))
		}},
		{"devices", joinPath(URIServerHardware, id, "devices"), func(b []byte) {
			exp.Devices = mergeDevices(exp.Devices, decodeSubData[rawDevice](b, exp, "devices"))
		}},
		{"processors", joinPath(URIServerHardware, id, "processors"), func(b []byte) {
			socks := decodeSubData[rawProcessor](b, exp, "processors")
			if len(socks) > 0 {
				exp.Processors = processorsFrom(hw, socks)
			}
		}},
		{"localStorage", joinPath(URIServerHardware, id, "localStorage"), func(b []byte) {
			if len(exp.Storage.Controllers) > 0 {
				return
			}
			applyLocalStorage(exp, decodeSubData[rawController](b, exp, "localStorage"), "localStorage")
		}},
	}
	for _, f := range fetch {
		var raw json.RawMessage
		if err := c.GetJSON(ctx, f.path, &raw); err != nil {
			if !skipOptional(err) {
				exp.warn("%s: %v", f.name, err)
			}
			continue
		}
		f.fn(raw)
	}
}

func (c *Client) fillFirmware(ctx context.Context, hw *ServerHardware, exp *ServerExport) {
	path := joinPath(hw.URI, "firmware")
	var body json.RawMessage
	if err := c.GetJSON(ctx, path, &body); err != nil {
		if c.IsGlobalDashboard() {
			col, err2 := c.ListServerFirmware(ctx, ListOptions{
				Count:  -1,
				Filter: []string{fmt.Sprintf("serverHardwareUri='%s'", hw.OriginalURI)},
			})
			if err2 != nil {
				col, err2 = c.ListServerFirmware(ctx, ListOptions{
					Count: -1,
					Query: fmt.Sprintf("serverHardwareUri EQ '%s'", hw.URI),
				})
			}
			if err2 != nil {
				exp.warn("firmware: %v", err)
				return
			}
			for _, row := range col.Members {
				exp.Firmware = append(exp.Firmware, FirmwareComponent{
					Name:     row.Name,
					Version:  row.Version,
					Location: row.Location,
					State:    row.State,
					Status:   row.Status,
				})
			}
			return
		}
		if !skipOptional(err) {
			exp.warn("firmware: %v", err)
		}
		return
	}
	exp.Firmware = parseFirmwareBody(body)
}

func (c *Client) fillLocalStorageV2(ctx context.Context, hw *ServerHardware, exp *ServerExport) {
	var raw json.RawMessage
	if err := c.GetJSON(ctx, joinPath(hw.URI, "localStorageV2"), &raw); err != nil {
		if !skipOptional(err) {
			exp.warn("localStorageV2: %v", err)
		}
		return
	}
	ctrls := decodeSubData[rawController](raw, exp, "localStorageV2")
	if len(ctrls) == 0 {
		var wrap struct {
			Controllers JSONList[rawController] `json:"controllers"`
			Members     JSONList[rawController] `json:"members"`
		}
		if json.Unmarshal(raw, &wrap) == nil {
			ctrls = wrap.Controllers
			if len(ctrls) == 0 {
				ctrls = wrap.Members
			}
		}
	}
	if len(ctrls) > 0 {
		applyLocalStorage(exp, ctrls, "localStorageV2")
	}
}

func (c *Client) fillOptionalJSON(ctx context.Context, path string, dest *json.RawMessage, exp *ServerExport, name string) {
	var raw json.RawMessage
	if err := c.GetJSON(ctx, path, &raw); err != nil {
		if !skipOptional(err) {
			exp.warn("%s: %v", name, err)
		}
		return
	}
	*dest = raw
}

func skipOptional(err error) bool {
	var ae *APIError
	if !asAPIError(err, &ae) {
		return false
	}
	switch ae.StatusCode {
	case 400, 404, 405, 412:
		return true
	}
	return false
}

func looksLikeUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

func identityFrom(hw *ServerHardware) ServerIdentity {
	host := hw.MpHostInfo.MpHostName
	return ServerIdentity{
		Name:                   hw.Name,
		ServerName:             hw.ServerName,
		URI:                    hw.URI,
		UUID:                   first(hw.UUID, hw.ID),
		SerialNumber:           hw.SerialNumber,
		Model:                  hw.Model,
		ShortModel:             hw.ShortModel,
		PartNumber:             hw.PartNumber,
		AssetTag:               hw.AssetTag,
		FormFactor:             hw.FormFactor,
		Platform:               hw.Platform,
		PowerState:             hw.PowerState,
		Status:                 hw.Status,
		State:                  hw.State,
		OperatingSystem:        hw.OperatingSystem,
		RomVersion:             hw.RomVersion,
		MpModel:                hw.MpModel,
		MpFirmwareVersion:      hw.MpFirmwareVersion,
		MpIPAddress:            hw.MpIpAddress,
		MpHostName:             host,
		Position:               hw.Position.Int(),
		LocationURI:            hw.LocationURI,
		ServerProfileURI:       hw.ServerProfileURI,
		ServerHardwareTypeURI:  hw.ServerHardwareTypeURI,
		ServerHardwareTypeName: hw.ServerHardwareTypeName,
		ApplianceLocation:      hw.ApplianceLocation,
		ApplianceName:          hw.ApplianceName,
		VirtualSerialNumber:    hw.VirtualSerialNumber,
		MaintenanceMode:        hw.MaintenanceMode.Bool(),
		HostOsType:             hw.HostOsType.String(),
	}
}

func first(vals ...string) string { return nonEmpty(vals...) }

func processorsFrom(hw *ServerHardware, socks []rawProcessor) ProcessorInventory {
	inv := ProcessorInventory{
		Count:       hw.ProcessorCount.Int(),
		CoresPerCPU: hw.ProcessorCoreCount.Int(),
		SpeedMHz:    hw.ProcessorSpeedMhz.Int(),
		Model:       hw.ProcessorType,
	}
	if inv.Count > 0 && inv.CoresPerCPU > 0 {
		inv.TotalCores = inv.Count * inv.CoresPerCPU
	}
	inv.Sockets = processorList(hw, socks)
	if len(inv.Sockets) > 0 {
		inv.Count = len(inv.Sockets)
		var cores int
		for _, s := range inv.Sockets {
			cores += s.TotalCores
			if inv.Model == "" {
				inv.Model = s.Model
			}
		}
		if cores > 0 {
			inv.TotalCores = cores
		}
	}
	return inv
}

// isCPUSocket отличает настоящий процессор от записи-акселератора в подресурсе
// processors. HPE OneView/iLO для серверов с GPU (DL380 Gen11 + NVIDIA L4)
// отдают в processors и сами ускорители: у них пустой Socket, нулевые
// ядра/потоки, а модель — партномер карты (900-2G193-0000-000). Такие записи
// не должны попадать в ServerHardware.CPUCount (иначе 2-сокетный сервер
// выглядит 8-процессорным), в ServerSprRecords.CPUCount и в компоненты
// Type=11 — их место в PCI (srv.Devices), где они уже есть (2026-12-04).
func isCPUSocket(s rawProcessor) bool {
	if strings.TrimSpace(s.Socket) != "" {
		return true
	}
	return s.TotalCores > 0 || s.TotalThreads > 0
}

func processorList(hw *ServerHardware, socks []rawProcessor) []ProcessorInfo {
	out := make([]ProcessorInfo, 0, len(socks))
	for _, s := range socks {
		if !isCPUSocket(s) {
			continue
		}
		p := ProcessorInfo{
			ID:                s.ID,
			Socket:            s.Socket,
			Model:             s.Model,
			Manufacturer:      s.Manufacturer,
			TotalCores:        s.TotalCores,
			TotalThreads:      s.TotalThreads,
			MaxSpeedMHz:       s.MaxSpeedMHz,
			OperatingSpeedMHz: s.OperatingSpeedMHz,
			Health:            s.Status.Health,
			State:             s.Status.State,
		}
		if p.Model == "" && hw != nil {
			p.Model = hw.ProcessorType
		}
		// На некоторых версиях appliance API (воспроизведено на API 7400)
		// подресурс "processors" отдаёт OperatingSpeedMHz нулём для каждого
		// сокета, хотя модель/ядра/потоки заполнены корректно. Раньше здесь
		// был фолбэк на сводное поле базового ресурса hw.ProcessorSpeedMhz -
		// он был убран (2026-08-26), т.к. на реальном appliance это поле
		// оказалось ненадёжным: для CPU без частоты в названии модели оно
		// хранит одинаковое "круглое" значение (например, 4000 сразу у
		// нескольких разных моделей CPU - Xeon Gold 5520+, Xeon Gold 6548N,
		// AMD EPYC 9554), похожее на generic-заглушку OneView, а не реальную
		// частоту - фолбэк на него подменял корректные показания (2800,
		// 2200 и т.п.) одинаковым неверным числом у всех серверов. Вместо
		// этого сначала пробуем сокетный MaxSpeedMHz (тот же сокет, более
		// надёжный источник), а если и его нет - извлекаем частоту из
		// строки модели/типа CPU по маске "@ X.XXGHz" (так HPE/Intel обычно
		// публикуют базовую частоту в имени модели, см. hw.json пример:
		// "Intel(R) Xeon(R) Gold 5218R CPU @ 2.10GHz" -> 2100 МГц, что
		// совпадало с реальным correct-значением). Если частоты в названии
		// нет - оставляем 0, это честнее, чем показывать выдуманное число.
		//
		// ВАЖНО: "@ X.XXGHz" на практике встречается в processorType
		// БАЗОВОГО ресурса server-hardware (hw.ProcessorType), а не в поле
		// Model самого подресурса processors - там модель обычно без
		// суффикса частоты. Поэтому ищем частоту в обеих строках: сначала
		// в Model сокета (на случай, если она там всё же есть), затем в
		// hw.ProcessorType.
		modelMHz := speedFromModelString(p.Model)
		if modelMHz == 0 && hw != nil {
			modelMHz = speedFromModelString(hw.ProcessorType)
		}
		if p.OperatingSpeedMHz == 0 {
			if p.MaxSpeedMHz > 0 {
				p.OperatingSpeedMHz = p.MaxSpeedMHz
			} else if modelMHz > 0 {
				p.OperatingSpeedMHz = modelMHz
			}
		}
		if p.MaxSpeedMHz == 0 && modelMHz > 0 {
			p.MaxSpeedMHz = modelMHz
		}
		out = append(out, p)
	}
	if len(out) > 0 {
		// Подресурс processors на некоторых версиях API отдаёт меньше
		// сокетов, чем указано в ProcessorCount базового server-hardware
		// (наблюдалось до исправления decodeSubData выше, но оставляем
		// подстраховку и на будущее) - дозаполняем недостающие сокеты по
		// данным базового ресурса, чтобы количество процессоров не
		// занижалось.
		//
		// Но не больше 4 сокетов: если базовый ресурс врёт (например, считает
		// GPU-акселераторы процессорами и отдаёт processorCount=8), дозаполнение
		// нарисовало бы несуществующие CPU. 4 — практический максимум сокетов
		// в парке и предел 3D-раскладки (2026-12-04).
		if hw != nil {
			if want := hw.ProcessorCount.Int(); want > len(out) && want <= 4 {
				mhz := speedFromModelString(hw.ProcessorType)
				for i := len(out); i < want; i++ {
					out = append(out, ProcessorInfo{
						Socket:            fmt.Sprintf("%d", i+1),
						Model:             hw.ProcessorType,
						TotalCores:        hw.ProcessorCoreCount.Int(),
						MaxSpeedMHz:       mhz,
						OperatingSpeedMHz: mhz,
					})
				}
			}
		}
		return out
	}
	if hw == nil {
		return []ProcessorInfo{}
	}
	n := hw.ProcessorCount.Int()
	if n <= 0 {
		return []ProcessorInfo{}
	}
	// Та же страховка, что и в дозаполнении выше: processorCount базового
	// ресурса иногда учитывает GPU-акселераторы. Больше 4 сокетов не рисуем
	// (2026-12-04).
	if n > 4 {
		n = 4
	}
	mhz := speedFromModelString(hw.ProcessorType)
	for i := 0; i < n; i++ {
		out = append(out, ProcessorInfo{
			Socket:            fmt.Sprintf("%d", i+1),
			Model:             hw.ProcessorType,
			TotalCores:        hw.ProcessorCoreCount.Int(),
			MaxSpeedMHz:       mhz,
			OperatingSpeedMHz: mhz,
		})
	}
	return out
}

// speedFromModelString извлекает базовую тактовую частоту процессора (МГц)
// из строки модели/типа CPU вида "Intel(R) Xeon(R) Gold 5218R CPU @ 2.10GHz"
// - в таком формате HPE/Intel обычно публикуют частоту прямо в имени модели.
// Возвращает 0, если паттерн "@ X.XXGHz" не найден - в этом случае вызывающий
// код должен оставить частоту нулевой, а не подставлять недостоверное
// значение (см. комментарий в processorList о фолбэке на
// hw.ProcessorSpeedMhz, убранном 2026-08-26).
func speedFromModelString(model string) int {
	m := modelSpeedRe.FindStringSubmatch(model)
	if m == nil {
		return 0
	}
	ghz, err := strconv.ParseFloat(m[1], 64)
	if err != nil || ghz <= 0 {
		return 0
	}
	return int(ghz*1000 + 0.5)
}

var modelSpeedRe = regexp.MustCompile(`@\s*([0-9]+(?:\.[0-9]+)?)\s*GHz`)

func parseEmbeddedSubresources(hw *ServerHardware, exp *ServerExport) {
	if hw == nil || hw.SubResources == nil {
		return
	}
	if sr, ok := hw.SubResources["Memory"]; ok {
		exp.Memory.Modules = mergeMemory(exp.Memory.Modules, decodeSubData[rawMemory](sr.Data, exp, "Memory"))
	}
	if sr, ok := hw.SubResources["MemoryList"]; ok {
		exp.Memory.Boards = mergeBoards(exp.Memory.Boards, decodeSubData[MemoryBoard](sr.Data, exp, "MemoryList"))
	}
	if sr, ok := hw.SubResources["Devices"]; ok {
		exp.Devices = mergeDevices(exp.Devices, decodeSubData[rawDevice](sr.Data, exp, "Devices"))
	}
	if sr, ok := hw.SubResources["Processors"]; ok {
		socks := decodeSubData[rawProcessor](sr.Data, exp, "Processors")
		if len(socks) > 0 {
			exp.Processors = processorsFrom(hw, socks)
		}
	}
	if sr, ok := hw.SubResources["LocalStorage"]; ok && len(exp.Storage.Controllers) == 0 {
		applyLocalStorage(exp, decodeSubData[rawController](sr.Data, exp, "LocalStorage"), "subResources")
	}
}

func decodeSubData[T any](raw json.RawMessage, exp *ServerExport, name string) []T {
	raw = json.RawMessage(bytesTrim(raw))
	if len(raw) == 0 {
		return nil
	}
	// Бывший порядок попыток декодирования содержал баг: appliance API
	// (3800-8800, воспроизводится на 7400) и Global Dashboard (API 300)
	// оборачивают массив в объект - {"data": [...]} у appliance,
	// {"members": [...]} у GD (Redfish-стиль). Раньше код сначала пытался
	// декодировать raw НАПРЯМУЮ как JSONList[T]; JSONList.UnmarshalJSON для
	// значения, начинающегося с '{', не считает это ошибкой - он трактует
	// весь объект-обёртку как единственный элемент T (так исторически
	// сделано для PhysicalDrives/LogicalDrives, которые иногда приходят как
	// один объект без обёртки). Из-за этого объект {"data":[proc1,proc2]}
	// декодировался в T{} с пустыми полями и возвращался как список длиной
	// 1 (данные обёртки "data" в поля T не попадают) - именно поэтому
	// количество процессоров показывалось как 1 при реальных двух, а данные
	// по памяти для API 7400 приходили пустыми/некорректными. Теперь массив
	// декодируется напрямую, только если raw - это JSON-массив; для объекта
	// сначала пробуем развернуть {"data": [...]} / {"members": [...]}, и
	// лишь если там ничего не нашлось - разрешаем трактовать raw как один
	// embedded-объект (для эндпоинтов, которые действительно возвращают
	// одиночный объект без обёртки).
	if raw[0] == '[' {
		var list JSONList[T]
		if err := DecodeJSON(raw, &list); err == nil && len(list) > 0 {
			return list
		}
	}
	var wrap struct {
		Data    JSONList[T] `json:"data"`
		Members JSONList[T] `json:"members"`
	}
	if err := DecodeJSON(raw, &wrap); err == nil {
		if len(wrap.Data) > 0 {
			return wrap.Data
		}
		if len(wrap.Members) > 0 {
			return wrap.Members
		}
	}
	var list JSONList[T]
	if err := DecodeJSON(raw, &list); err == nil && len(list) > 0 {
		return list
	}
	if exp != nil && len(raw) > 2 {
		exp.warn("%s: unexpected payload shape", name)
	}
	return nil
}

func applyLocalStorage(exp *ServerExport, ctrls []rawController, source string) {
	if len(ctrls) == 0 {
		return
	}
	exp.Storage.Source = source
	exp.Storage.Controllers = []StorageController{}
	exp.Storage.Drives = []PhysicalDrive{}
	exp.Storage.Volumes = []LogicalDrive{}
	for _, c := range ctrls {
		ctrl := StorageController{
			Name:                 c.Name,
			Model:                c.Model,
			SerialNumber:         c.SerialNumber,
			AdapterType:          c.AdapterType,
			CurrentOperatingMode: c.CurrentOperatingMode,
			Location:             c.Location,
			FirmwareVersion:      c.FirmwareVersion.Current.VersionString,
			CacheMemorySizeMiB:   c.CacheMemorySizeMiB,
			Health:               c.Status.Health,
			State:                c.Status.State,
			Drives:               []PhysicalDrive{},
			Volumes:              []LogicalDrive{},
		}
		for _, d := range c.PhysicalDrives {
			drive := PhysicalDrive{
				Location:        d.Location,
				Model:           d.Model,
				SerialNumber:    d.SerialNumber,
				MediaType:       d.MediaType,
				InterfaceType:   d.InterfaceType,
				CapacityMiB:     d.CapacityMiB,
				CapacityGB:      d.CapacityGB,
				DiskDriveUse:    d.DiskDriveUse,
				FirmwareVersion: d.FirmwareVersion.Current.VersionString,
				Health:          d.Status.Health,
				State:           d.Status.State,
				Encrypted:       d.EncryptedDrive,
			}
			ctrl.Drives = append(ctrl.Drives, drive)
			exp.Storage.Drives = append(exp.Storage.Drives, drive)
		}
		for _, v := range c.LogicalDrives {
			vol := LogicalDrive{
				Name:           v.LogicalDriveName,
				Number:         v.LogicalDriveNumber,
				RAID:           fmt.Sprint(v.RAID),
				MediaType:      v.MediaType,
				InterfaceType:  v.InterfaceType,
				CapacityMiB:    v.CapacityMiB,
				Health:         v.Status.Health,
				State:          v.Status.State,
				VolumeUniqueID: v.VolumeUniqueIdentifier,
				Acceleration:   v.AccelerationMethod,
			}
			ctrl.Volumes = append(ctrl.Volumes, vol)
			exp.Storage.Volumes = append(exp.Storage.Volumes, vol)
		}
		exp.Storage.Controllers = append(exp.Storage.Controllers, ctrl)
	}
}

func mergeMemory(dst []MemoryModule, raw []rawMemory) []MemoryModule {
	if len(raw) == 0 {
		return dst
	}
	out := make([]MemoryModule, 0, len(raw))
	for _, m := range raw {
		out = append(out, MemoryModule{
			Name:              m.Name,
			DeviceLocator:     m.DeviceLocator,
			Manufacturer:      m.Manufacturer,
			PartNumber:        m.PartNumber,
			SerialNumber:      m.SerialNumber,
			CapacityMiB:       m.CapacityMiB.Int(),
			OperatingSpeedMHz: m.OperatingSpeedMhz.Int(),
			BaseModuleType:    m.BaseModuleType,
			MemoryDeviceType:  m.MemoryDeviceType,
			MemoryType:        m.MemoryType,
			RankCount:         m.RankCount.Int(),
			ErrorCorrection:   m.ErrorCorrection,
			DIMMStatus:        m.Oem.Hpe.DIMMStatus,
			Health:            m.Status.Health,
			State:             m.Status.State,
			Socket:            m.MemoryLocation.Socket.Int(),
			Controller:        m.MemoryLocation.MemoryController.Int(),
			Channel:           m.MemoryLocation.Channel.Int(),
			Slot:              m.MemoryLocation.Slot.Int(),
			Attributes:        m.Oem.Hpe.Attributes,
		})
	}
	return out
}

func mergeBoards(dst []MemoryBoard, boards []MemoryBoard) []MemoryBoard {
	if len(boards) == 0 {
		return dst
	}
	return boards
}

func mergeDevices(dst []PCIDevice, raw []rawDevice) []PCIDevice {
	if len(raw) == 0 {
		return dst
	}
	out := make([]PCIDevice, 0, len(raw))
	for _, d := range raw {
		out = append(out, PCIDevice{
			ID:                d.ID,
			Name:              d.Name,
			DeviceType:        d.DeviceType,
			Location:          d.Location,
			Manufacturer:      d.Manufacturer,
			PartNumber:        d.PartNumber,
			ProductPartNumber: d.ProductPartNumber,
			SerialNumber:      d.SerialNumber,
			FirmwareVersion:   d.FirmwareVersion.Current.VersionString,
			Health:            d.Status.Health,
			State:             d.Status.State,
		})
	}
	return out
}

func networkPortsFrom(pm PortMap) []NetworkPortExport {
	var out []NetworkPortExport
	for _, slot := range pm.DeviceSlots {
		for _, p := range slot.PhysicalPorts {
			row := NetworkPortExport{
				DeviceName:   slot.DeviceName,
				DeviceSlot:   slot.Location,
				PortNumber:   p.PortNumber.Int(),
				Type:         p.Type,
				MAC:          p.MAC,
				WWN:          p.WWN,
				Interconnect: p.InterconnectURI,
			}
			for _, v := range p.VirtualPorts {
				if v.MAC != "" {
					row.VirtualMACs = append(row.VirtualMACs, v.MAC)
				}
			}
			out = append(out, row)
		}
	}
	return out
}

// applyFirmwareToIdentity дозаполняет identity.RomVersion/
// MpFirmwareVersion из списка компонентов /firmware. OneView на части
// Gen10/Gen11 отдаёт эти поля пустыми в самом server-hardware, хотя
// System ROM/iLO в /firmware есть (2026-12-08).
func applyFirmwareToIdentity(exp *ServerExport) {
	if exp == nil {
		return
	}
	for _, f := range exp.Firmware {
		name := strings.ToLower(strings.TrimSpace(f.Name))
		v := strings.TrimSpace(f.Version)
		if v == "" {
			continue
		}
		if exp.Identity.RomVersion == "" && (strings.Contains(name, "system rom") || strings.Contains(name, "bios")) {
			exp.Identity.RomVersion = v
		}
		if exp.Identity.MpFirmwareVersion == "" && (strings.Contains(name, "ilo") || strings.Contains(name, "management processor")) {
			exp.Identity.MpFirmwareVersion = v
		}
	}
}

func parseFirmwareBody(raw json.RawMessage) []FirmwareComponent {
	var wrap struct {
		Components []struct {
			ComponentName     string `json:"componentName"`
			ComponentVersion  string `json:"componentVersion"`
			ComponentLocation string `json:"componentLocation"`
			Name              string `json:"name"`
			Version           string `json:"version"`
			Location          string `json:"location"`
			State             string `json:"state"`
			Status            string `json:"status"`
		} `json:"components"`
		Members JSONList[ServerFirmware] `json:"members"`
	}
	if json.Unmarshal(raw, &wrap) != nil {
		return nil
	}
	var out []FirmwareComponent
	for _, c := range wrap.Components {
		out = append(out, FirmwareComponent{
			Name:     nonEmpty(c.ComponentName, c.Name),
			Version:  nonEmpty(c.ComponentVersion, c.Version),
			Location: nonEmpty(c.ComponentLocation, c.Location),
			State:    c.State,
			Status:   c.Status,
		})
	}
	for _, m := range wrap.Members {
		out = append(out, FirmwareComponent{
			Name:     m.Name,
			Version:  m.Version,
			Location: m.Location,
			State:    m.State,
			Status:   m.Status,
		})
	}
	if len(out) == 0 {
		var one ServerFirmware
		if json.Unmarshal(raw, &one) == nil && one.Name != "" {
			out = append(out, FirmwareComponent{Name: one.Name, Version: one.Version, Location: one.Location, State: one.State, Status: one.Status})
		}
	}
	return out
}

type rawProcessor struct {
	ID                string       `json:"Id"`
	Socket            string       `json:"Socket"`
	Model             string       `json:"Model"`
	Manufacturer      string       `json:"Manufacturer"`
	TotalCores        int          `json:"TotalCores"`
	TotalThreads      int          `json:"TotalThreads"`
	MaxSpeedMHz       int          `json:"MaxSpeedMHz"`
	OperatingSpeedMHz int          `json:"OperatingSpeedMHz"`
	Status            HealthStatus `json:"Status"`
}

type rawMemory struct {
	Name              string  `json:"Name"`
	DeviceLocator     string  `json:"DeviceLocator"`
	Manufacturer      string  `json:"Manufacturer"`
	PartNumber        string  `json:"PartNumber"`
	SerialNumber      string  `json:"SerialNumber"`
	CapacityMiB       FlexInt `json:"CapacityMiB"`
	OperatingSpeedMhz FlexInt `json:"OperatingSpeedMhz"`
	BaseModuleType    string  `json:"BaseModuleType"`
	MemoryDeviceType  string  `json:"MemoryDeviceType"`
	MemoryType        string  `json:"MemoryType"`
	RankCount         FlexInt `json:"RankCount"`
	ErrorCorrection   string  `json:"ErrorCorrection"`
	MemoryLocation    struct {
		Channel          FlexInt `json:"Channel"`
		MemoryController FlexInt `json:"MemoryController"`
		Slot             FlexInt `json:"Slot"`
		Socket           FlexInt `json:"Socket"`
	} `json:"MemoryLocation"`
	Oem struct {
		Hpe struct {
			DIMMStatus string   `json:"DIMMStatus"`
			Attributes []string `json:"Attributes"`
		} `json:"Hpe"`
	} `json:"Oem"`
	Status HealthStatus `json:"Status"`
}

type rawDevice struct {
	ID                string                `json:"Id"`
	Name              string                `json:"Name"`
	DeviceType        string                `json:"DeviceType"`
	Location          string                `json:"Location"`
	Manufacturer      string                `json:"Manufacturer"`
	PartNumber        string                `json:"PartNumber"`
	ProductPartNumber string                `json:"ProductPartNumber"`
	SerialNumber      string                `json:"SerialNumber"`
	FirmwareVersion   NestedFirmwareVersion `json:"FirmwareVersion"`
	Status            HealthStatus          `json:"Status"`
}

type rawController struct {
	Name                 string                `json:"Name"`
	Model                string                `json:"Model"`
	SerialNumber         string                `json:"SerialNumber"`
	AdapterType          string                `json:"AdapterType"`
	CurrentOperatingMode string                `json:"CurrentOperatingMode"`
	Location             string                `json:"Location"`
	FirmwareVersion      NestedFirmwareVersion `json:"FirmwareVersion"`
	CacheMemorySizeMiB   int                   `json:"CacheMemorySizeMiB"`
	Status               HealthStatus          `json:"Status"`
	PhysicalDrives       JSONList[rawDrive]    `json:"PhysicalDrives"`
	LogicalDrives        JSONList[rawVolume]   `json:"LogicalDrives"`
}

type rawDrive struct {
	Location        string                `json:"Location"`
	Model           string                `json:"Model"`
	SerialNumber    string                `json:"SerialNumber"`
	MediaType       string                `json:"MediaType"`
	InterfaceType   string                `json:"InterfaceType"`
	CapacityMiB     int                   `json:"CapacityMiB"`
	CapacityGB      int                   `json:"CapacityGB"`
	DiskDriveUse    string                `json:"DiskDriveUse"`
	FirmwareVersion NestedFirmwareVersion `json:"FirmwareVersion"`
	EncryptedDrive  bool                  `json:"EncryptedDrive"`
	Status          HealthStatus          `json:"Status"`
}

type rawVolume struct {
	LogicalDriveName       string       `json:"LogicalDriveName"`
	LogicalDriveNumber     int          `json:"LogicalDriveNumber"`
	RAID                   any          `json:"Raid"`
	MediaType              string       `json:"MediaType"`
	InterfaceType          string       `json:"InterfaceType"`
	CapacityMiB            int          `json:"CapacityMiB"`
	VolumeUniqueIdentifier string       `json:"VolumeUniqueIdentifier"`
	AccelerationMethod     string       `json:"AccelerationMethod"`
	Status                 HealthStatus `json:"Status"`
}
