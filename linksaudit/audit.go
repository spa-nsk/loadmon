// Package linksaudit выполняет read-only аудит связей и дублей трёх
// справочников CMDB: ServerSprRecords, ServerHardware и VMSprRecord.
//
// Пакет не изменяет БД. Все подробности проверки пишутся в переданный
// log.Logger; вызывающая сторона сама решает, куда направить этот лог.
package linksaudit

import (
	"context"
	"fmt"
	"io"
	"log"
	"sort"
	"strings"
	"time"

	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

const (
	SeverityError = "ERROR"
	SeverityWarn  = "WARN"
	SeverityInfo  = "INFO"
)

// Options настраивает запуск аудита.
type Options struct {
	RunID   string
	Verbose bool
	Logger  *log.Logger
}

// Report содержит итоговые счётчики одного прогона аудита.
type Report struct {
	RunID             string
	ServersTotal      int
	ServersActive     int
	ServersMarked     int
	ServersHistorical int
	ServersDestroyed  int
	HardwareTotal     int
	VMsTotal          int
	VMsActive         int
	VMsHistorical     int
	Findings          int
	Errors            int
	Warnings          int
	Infos             int
	DuplicateGroups   int
}

type auditor struct {
	o        orm.Ormer
	logger   *log.Logger
	verbose  bool
	runID    string
	report   Report
	servers  []models.ServerSprRecords
	hardware []models.ServerHardware
	vms      []models.VMSprRecord

	serversByID  map[int64]*models.ServerSprRecords
	hardwareByID map[int64]*models.ServerHardware
	vmsByID      map[int64]*models.VMSprRecord

	hardwareBySerial map[string][]*models.ServerHardware
	serversBySerial  map[string][]*models.ServerSprRecords
	serversByHWSpr   map[int64][]*models.ServerSprRecords
	serversByVMSpr   map[int64][]*models.ServerSprRecords
	serversByVMName  map[string][]*models.ServerSprRecords
	vmsByServerID    map[int64][]*models.VMSprRecord
}

// Run выполняет полный read-only аудит и возвращает итоговые счётчики.
func Run(ctx context.Context, o orm.Ormer, opts Options) (Report, error) {
	if opts.Logger == nil {
		opts.Logger = log.New(io.Discard, "", 0)
	}
	a := &auditor{
		o:       o,
		logger:  opts.Logger,
		verbose: opts.Verbose,
		runID:   opts.RunID,
	}
	if a.runID == "" {
		a.runID = time.Now().Format("20060102-150405")
	}
	a.report.RunID = a.runID

	a.logStage("run_start", "run_id=%s scope=server_spr_records,server_hardware,vm_spr_record verbose=%t", a.runID, a.verbose)

	if err := a.load(ctx); err != nil {
		return a.report, err
	}
	if err := ctx.Err(); err != nil {
		return a.report, err
	}
	a.checkLinks(ctx)
	if err := ctx.Err(); err != nil {
		return a.report, err
	}
	a.checkDuplicates(ctx)

	a.logStage("run_end", "findings=%d errors=%d warnings=%d infos=%d duplicate_groups=%d",
		a.report.Findings, a.report.Errors, a.report.Warnings, a.report.Infos, a.report.DuplicateGroups)
	return a.report, nil
}

func (a *auditor) logStage(op, format string, args ...interface{}) {
	if format == "" {
		a.logger.Printf("op=%s", op)
		return
	}
	a.logger.Printf("op=%s %s", op, fmt.Sprintf(format, args...))
}

func (a *auditor) verbosef(op, format string, args ...interface{}) {
	if a.verbose {
		a.logger.Printf("op=%s severity=%s %s", op, SeverityInfo, fmt.Sprintf(format, args...))
	}
}

func (a *auditor) finding(severity, op, reason string, fields ...string) {
	a.report.Findings++
	switch severity {
	case SeverityError:
		a.report.Errors++
	case SeverityWarn:
		a.report.Warnings++
	default:
		a.report.Infos++
	}
	line := fmt.Sprintf("op=%s severity=%s reason=%q", op, severity, reason)
	if len(fields) > 0 {
		line += " " + strings.Join(fields, " ")
	}
	a.logger.Print(line)
}

func kvString(k, v string) string {
	return fmt.Sprintf("%s=%q", k, v)
}

func kvInt(k string, v int64) string {
	return fmt.Sprintf("%s=%d", k, v)
}

func normalized(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func sameText(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func isServerDestroyed(s *models.ServerSprRecords) bool {
	return s.Stat == models.ServerSprStatDestroy
}

func isVMHistorical(vm *models.VMSprRecord) bool {
	return strings.TrimSpace(vm.Vm_InstanceUuid) == ""
}

func serverVMNameKey(s *models.ServerSprRecords) string {
	parts := []string{
		normalized(s.Vcenter),
		normalized(s.Datacenter),
		normalized(s.Cluster),
		normalized(s.NameFQDN),
	}
	if strings.TrimSpace(s.NameFQDN) == "" {
		parts[3] = normalized(s.Name)
	}
	if parts[3] == "" {
		return ""
	}
	return strings.Join(parts, "|")
}

func (a *auditor) load(ctx context.Context) error {
	start := time.Now()
	if _, err := a.o.QueryTable(new(models.ServerSprRecords)).All(&a.servers); err != nil {
		return fmt.Errorf("загрузка server_spr_records: %w", err)
	}
	if _, err := a.o.QueryTable(new(models.ServerHardware)).All(&a.hardware); err != nil {
		return fmt.Errorf("загрузка server_hardware: %w", err)
	}
	if _, err := a.o.QueryTable(new(models.VMSprRecord)).All(&a.vms); err != nil {
		return fmt.Errorf("загрузка vm_spr_record: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	a.report.ServersTotal = len(a.servers)
	a.report.HardwareTotal = len(a.hardware)
	a.report.VMsTotal = len(a.vms)
	a.buildIndexes()
	a.logStage("load_done", "servers=%d hardware=%d vms=%d duration=%s",
		len(a.servers), len(a.hardware), len(a.vms), time.Since(start).Round(time.Millisecond))
	a.logStage("load_summary", "server_active=%d server_marked=%d server_historical=%d server_destroyed=%d vm_active=%d vm_historical=%d",
		a.report.ServersActive, a.report.ServersMarked, a.report.ServersHistorical, a.report.ServersDestroyed,
		a.report.VMsActive, a.report.VMsHistorical)
	return nil
}

func (a *auditor) buildIndexes() {
	a.serversByID = make(map[int64]*models.ServerSprRecords, len(a.servers))
	a.hardwareByID = make(map[int64]*models.ServerHardware, len(a.hardware))
	a.vmsByID = make(map[int64]*models.VMSprRecord, len(a.vms))
	a.hardwareBySerial = make(map[string][]*models.ServerHardware)
	a.serversBySerial = make(map[string][]*models.ServerSprRecords)
	a.serversByHWSpr = make(map[int64][]*models.ServerSprRecords)
	a.serversByVMSpr = make(map[int64][]*models.ServerSprRecords)
	a.serversByVMName = make(map[string][]*models.ServerSprRecords)
	a.vmsByServerID = make(map[int64][]*models.VMSprRecord)

	for i := range a.servers {
		s := &a.servers[i]
		a.serversByID[s.Id] = s
		switch s.Stat {
		case models.ServerSprStatUsed:
			a.report.ServersActive++
		case models.ServerSprStatMarkedForDelete:
			a.report.ServersMarked++
		case models.ServerSprStatHistory:
			a.report.ServersHistorical++
		case models.ServerSprStatDestroy:
			a.report.ServersDestroyed++
		}
		if isServerDestroyed(s) {
			continue
		}
		if s.HWSprId > 0 {
			a.serversByHWSpr[s.HWSprId] = append(a.serversByHWSpr[s.HWSprId], s)
		}
		if s.VMSprId > 0 {
			a.serversByVMSpr[s.VMSprId] = append(a.serversByVMSpr[s.VMSprId], s)
		}
		if s.Type == 0 || s.Type == 2 {
			if serial := normalized(s.SerialNumber); serial != "" {
				a.serversBySerial[serial] = append(a.serversBySerial[serial], s)
			}
		}
		if s.Type == 1 {
			if key := serverVMNameKey(s); key != "" {
				a.serversByVMName[key] = append(a.serversByVMName[key], s)
			}
		}
	}

	for i := range a.hardware {
		h := &a.hardware[i]
		a.hardwareByID[h.Id] = h
		if serial := normalized(h.SerialNum); serial != "" {
			a.hardwareBySerial[serial] = append(a.hardwareBySerial[serial], h)
		}
	}

	for i := range a.vms {
		vm := &a.vms[i]
		a.vmsByID[vm.Id] = vm
		if isVMHistorical(vm) {
			a.report.VMsHistorical++
		} else {
			a.report.VMsActive++
		}
		if vm.ServerId > 0 {
			a.vmsByServerID[vm.ServerId] = append(a.vmsByServerID[vm.ServerId], vm)
		}
	}
}

func (a *auditor) checkLinks(ctx context.Context) {
	start := time.Now()
	a.logStage("check_links_start", "")
	a.checkServerHardwareLinks(ctx)
	if ctx.Err() != nil {
		return
	}
	a.checkServerVMLinks(ctx)
	if ctx.Err() != nil {
		return
	}
	a.checkServerPlacement(ctx)
	if ctx.Err() != nil {
		return
	}
	a.checkHardwareBacklinks(ctx)
	if ctx.Err() != nil {
		return
	}
	a.checkVMBacklinks(ctx)
	a.logStage("check_links_end", "duration=%s", time.Since(start).Round(time.Millisecond))
}

func (a *auditor) checkServerHardwareLinks(ctx context.Context) {
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) {
			continue
		}
		if s.Type != 0 && s.Type != 2 {
			if s.HWSprId > 0 {
				a.finding(SeverityWarn, "check_server_hw_links", "hardware_link_on_non_hardware_type",
					kvInt("source_id", s.Id), kvInt("type", int64(s.Type)), kvInt("h_w_spr_id", s.HWSprId), kvString("name", s.Name))
			}
			continue
		}
		if s.HWSprId > 0 {
			hw, ok := a.hardwareByID[s.HWSprId]
			if !ok {
				a.finding(SeverityError, "check_server_hw_links", "hardware_target_missing",
					kvInt("source_id", s.Id), kvInt("type", int64(s.Type)), kvInt("stat", int64(s.Stat)),
					kvInt("h_w_spr_id", s.HWSprId), kvString("name", s.Name), kvString("serial", s.SerialNumber))
				continue
			}
			if a.verbose {
				a.verbosef("check_server_hw_links", "source_id=%d h_w_spr_id=%d target_id=%d target_server_id=%d status=ok",
					s.Id, s.HWSprId, hw.Id, hw.ServerId)
			}
			continue
		}
		// HWSprId не заполнен. Для активных/помеченных карточек ищем
		// однозначный кандидат по серийному номеру.
		if s.Stat != models.ServerSprStatUsed && s.Stat != models.ServerSprStatMarkedForDelete {
			continue
		}
		serial := normalized(s.SerialNumber)
		if serial == "" {
			a.finding(SeverityInfo, "check_server_hw_links", "hardware_link_missing_no_serial",
				kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvString("name", s.Name))
			continue
		}
		candidates := a.hardwareBySerial[serial]
		switch len(candidates) {
		case 1:
			a.finding(SeverityWarn, "check_server_hw_links", "hardware_link_missing_candidate",
				kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvString("serial", s.SerialNumber),
				kvInt("candidate_hw_id", candidates[0].Id), kvInt("candidate_hw_server_id", candidates[0].ServerId))
		case 0:
			a.finding(SeverityInfo, "check_server_hw_links", "hardware_link_missing_no_candidate",
				kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvString("name", s.Name), kvString("serial", s.SerialNumber))
		default:
			ids := make([]string, 0, len(candidates))
			for _, h := range candidates {
				ids = append(ids, fmt.Sprintf("%d", h.Id))
			}
			a.finding(SeverityWarn, "check_server_hw_links", "hardware_link_missing_ambiguous",
				kvInt("source_id", s.Id), kvString("serial", s.SerialNumber), kvString("candidates", strings.Join(ids, ",")))
		}
	}
}

func (a *auditor) checkServerVMLinks(ctx context.Context) {
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) {
			continue
		}
		if s.Type != 1 {
			if s.VMSprId > 0 {
				a.finding(SeverityWarn, "check_server_vm_links", "vm_link_on_non_vm_type",
					kvInt("source_id", s.Id), kvInt("type", int64(s.Type)), kvInt("v_m_spr_id", s.VMSprId), kvString("name", s.Name))
			}
			continue
		}
		if s.VMSprId > 0 {
			vm, ok := a.vmsByID[s.VMSprId]
			if !ok {
				a.finding(SeverityError, "check_server_vm_links", "vm_target_missing",
					kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvInt("v_m_spr_id", s.VMSprId), kvString("name", s.Name))
				continue
			}
			if isVMHistorical(vm) {
				sev := SeverityInfo
				if s.Stat == models.ServerSprStatUsed {
					sev = SeverityWarn
				}
				a.finding(sev, "check_server_vm_links", "vm_link_to_historical_record",
					kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvInt("v_m_spr_id", vm.Id),
					kvString("vm_name", vm.Vm_Name), "historical=true")
			}
			a.compareVMPlacement(s, vm)
			if a.verbose {
				a.verbosef("check_server_vm_links", "source_id=%d v_m_spr_id=%d target_id=%d target_server_id=%d status=ok",
					s.Id, s.VMSprId, vm.Id, vm.ServerId)
			}
			continue
		}
		if s.Stat != models.ServerSprStatUsed && s.Stat != models.ServerSprStatMarkedForDelete {
			continue
		}
		candidates := a.vmsByServerID[s.Id]
		switch len(candidates) {
		case 1:
			a.finding(SeverityWarn, "check_server_vm_links", "vm_link_missing_candidate",
				kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvString("name", s.Name),
				kvInt("candidate_vm_id", candidates[0].Id), kvString("candidate_vm_name", candidates[0].Vm_Name))
		case 0:
			a.finding(SeverityInfo, "check_server_vm_links", "vm_link_missing_no_candidate",
				kvInt("source_id", s.Id), kvInt("stat", int64(s.Stat)), kvString("name", s.Name))
		default:
			ids := make([]string, 0, len(candidates))
			for _, vm := range candidates {
				ids = append(ids, fmt.Sprintf("%d", vm.Id))
			}
			a.finding(SeverityWarn, "check_server_vm_links", "vm_link_missing_ambiguous",
				kvInt("source_id", s.Id), kvString("candidates", strings.Join(ids, ",")))
		}
	}
}

func (a *auditor) compareVMPlacement(s *models.ServerSprRecords, vm *models.VMSprRecord) {
	severity := SeverityWarn
	if isVMHistorical(vm) && s.Stat != models.ServerSprStatUsed {
		severity = SeverityInfo
	}
	fields := []struct {
		name string
		a, b string
	}{
		{"vcenter", s.Vcenter, vm.Vcenter},
		{"datacenter", s.Datacenter, vm.Datacenter},
		{"cluster", s.Cluster, vm.Cluster},
	}
	for _, f := range fields {
		av := strings.TrimSpace(f.a)
		bv := strings.TrimSpace(f.b)
		if av == "" || bv == "" {
			a.finding(severity, "check_vm_placement", "placement_field_missing",
				kvInt("source_id", s.Id), kvInt("vm_id", vm.Id), kvString("field", f.name),
				kvString("server_value", f.a), kvString("vm_value", f.b))
			continue
		}
		if !sameText(av, bv) {
			a.finding(severity, "check_vm_placement", "placement_field_mismatch",
				kvInt("source_id", s.Id), kvInt("vm_id", vm.Id), kvString("field", f.name),
				kvString("server_value", f.a), kvString("vm_value", f.b))
		}
	}
	if strings.TrimSpace(s.ClusterId) != "" && strings.TrimSpace(vm.ClusterId) != "" && !sameText(s.ClusterId, vm.ClusterId) {
		a.finding(severity, "check_vm_placement", "placement_cluster_id_mismatch",
			kvInt("source_id", s.Id), kvInt("vm_id", vm.Id),
			kvString("server_cluster_id", s.ClusterId), kvString("vm_cluster_id", vm.ClusterId))
	}
}

func (a *auditor) checkServerPlacement(ctx context.Context) {
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) {
			continue
		}
		if s.Type != 1 && s.Type != 2 {
			continue
		}
		severity := SeverityWarn
		if s.Stat == models.ServerSprStatHistory {
			severity = SeverityInfo
		}
		fields := []struct {
			name  string
			value string
		}{
			{"vcenter", s.Vcenter},
			{"datacenter", s.Datacenter},
			{"cluster", s.Cluster},
		}
		for _, f := range fields {
			if strings.TrimSpace(f.value) == "" {
				a.finding(severity, "check_server_placement", "placement_field_missing",
					kvInt("source_id", s.Id), kvInt("type", int64(s.Type)), kvInt("stat", int64(s.Stat)),
					kvString("name", s.Name), kvString("field", f.name))
			}
		}
	}
}

func (a *auditor) checkHardwareBacklinks(ctx context.Context) {
	for i := range a.hardware {
		if ctx.Err() != nil {
			return
		}
		h := &a.hardware[i]
		if strings.TrimSpace(h.SerialNum) == "" {
			a.finding(SeverityWarn, "check_hardware_backlinks", "hardware_serial_missing",
				kvInt("hardware_id", h.Id), kvInt("server_id", h.ServerId))
		}
		if h.ServerId > 0 {
			s, ok := a.serversByID[h.ServerId]
			if !ok {
				a.finding(SeverityError, "check_hardware_backlinks", "server_target_missing",
					kvInt("hardware_id", h.Id), kvInt("server_id", h.ServerId), kvString("serial", h.SerialNum))
				continue
			}
			if isServerDestroyed(s) {
				a.finding(SeverityError, "check_hardware_backlinks", "server_target_destroyed",
					kvInt("hardware_id", h.Id), kvInt("server_id", h.ServerId), kvInt("server_stat", int64(s.Stat)), kvString("serial", h.SerialNum))
				continue
			}
			if s.Type != 0 && s.Type != 2 {
				a.finding(SeverityWarn, "check_hardware_backlinks", "server_type_mismatch",
					kvInt("hardware_id", h.Id), kvInt("server_id", s.Id), kvInt("server_type", int64(s.Type)), kvString("serial", h.SerialNum))
			}
			if s.HWSprId == 0 {
				a.finding(SeverityWarn, "check_hardware_backlinks", "hardware_forward_link_missing",
					kvInt("hardware_id", h.Id), kvInt("server_id", s.Id), kvInt("server_h_w_spr_id", s.HWSprId), kvString("serial", h.SerialNum))
			} else if s.HWSprId != h.Id {
				a.finding(SeverityError, "check_hardware_backlinks", "hardware_link_conflict",
					kvInt("hardware_id", h.Id), kvInt("server_id", s.Id),
					kvInt("server_h_w_spr_id", s.HWSprId), kvString("serial", h.SerialNum))
			}
			continue
		}
		if list := a.serversByHWSpr[h.Id]; len(list) > 0 {
			ids := make([]string, 0, len(list))
			for _, s := range list {
				ids = append(ids, fmt.Sprintf("%d", s.Id))
			}
			a.finding(SeverityWarn, "check_hardware_backlinks", "hardware_backlink_missing",
				kvInt("hardware_id", h.Id), kvInt("server_id", h.ServerId), kvString("server_ids", strings.Join(ids, ",")), kvString("serial", h.SerialNum))
		}
	}
}

func (a *auditor) checkVMBacklinks(ctx context.Context) {
	for i := range a.vms {
		if ctx.Err() != nil {
			return
		}
		vm := &a.vms[i]
		historical := isVMHistorical(vm)
		if vm.ServerId > 0 {
			s, ok := a.serversByID[vm.ServerId]
			if !ok {
				a.finding(SeverityError, "check_vm_backlinks", "server_target_missing",
					kvInt("vm_id", vm.Id), kvInt("server_id", vm.ServerId), kvString("vm_name", vm.Vm_Name))
				continue
			}
			if isServerDestroyed(s) {
				a.finding(SeverityError, "check_vm_backlinks", "server_target_destroyed",
					kvInt("vm_id", vm.Id), kvInt("server_id", vm.ServerId), kvInt("server_stat", int64(s.Stat)), kvString("vm_name", vm.Vm_Name))
				continue
			}
			if s.Type != 1 {
				a.finding(SeverityWarn, "check_vm_backlinks", "server_type_mismatch",
					kvInt("vm_id", vm.Id), kvInt("server_id", s.Id), kvInt("server_type", int64(s.Type)), kvString("vm_name", vm.Vm_Name))
			}
			if s.VMSprId == 0 {
				a.finding(SeverityWarn, "check_vm_backlinks", "vm_forward_link_missing",
					kvInt("vm_id", vm.Id), kvInt("server_id", s.Id), kvInt("server_v_m_spr_id", s.VMSprId), kvString("vm_name", vm.Vm_Name))
			} else if s.VMSprId != vm.Id {
				a.finding(SeverityError, "check_vm_backlinks", "vm_link_conflict",
					kvInt("vm_id", vm.Id), kvInt("server_id", s.Id),
					kvInt("server_v_m_spr_id", s.VMSprId), kvString("vm_name", vm.Vm_Name))
			}
			continue
		}
		if list := a.serversByVMSpr[vm.Id]; len(list) > 0 {
			ids := make([]string, 0, len(list))
			for _, s := range list {
				ids = append(ids, fmt.Sprintf("%d", s.Id))
			}
			a.finding(SeverityWarn, "check_vm_backlinks", "vm_backlink_missing",
				kvInt("vm_id", vm.Id), kvInt("server_id", vm.ServerId), kvString("server_ids", strings.Join(ids, ",")),
				kvString("vm_name", vm.Vm_Name), fmt.Sprintf("historical=%t", historical))
		}
		if !historical {
			for _, f := range []struct{ name, value string }{
				{"vcenter", vm.Vcenter}, {"datacenter", vm.Datacenter}, {"cluster", vm.Cluster},
			} {
				if strings.TrimSpace(f.value) == "" {
					a.finding(SeverityWarn, "check_vm_placement", "vm_placement_field_missing",
						kvInt("vm_id", vm.Id), kvString("vm_name", vm.Vm_Name), kvString("field", f.name))
				}
			}
		}
	}
}

func (a *auditor) checkDuplicates(ctx context.Context) {
	start := time.Now()
	a.logStage("check_duplicates_start", "")
	if ctx.Err() != nil {
		return
	}

	a.duplicateServerBySerial(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateServerByHWSpr(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateServerByVMSpr(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateServerByName(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateHardwareBySerial(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateHardwareByServer(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateVMByInstanceUUID(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateVMByBIOSUUID(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateVMByNaturalKey(ctx)
	if ctx.Err() != nil {
		return
	}
	a.duplicateVMByServer(ctx)
	a.logStage("check_duplicates_end", "duplicate_groups=%d duration=%s", a.report.DuplicateGroups, time.Since(start).Round(time.Millisecond))
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func serverGroupSeverity(list []*models.ServerSprRecords) string {
	active, marked := 0, 0
	for _, s := range list {
		if s.Stat == models.ServerSprStatUsed {
			active++
		}
		if s.Stat == models.ServerSprStatMarkedForDelete {
			marked++
		}
	}
	if active > 1 {
		return SeverityError
	}
	if active == 1 || marked > 1 {
		return SeverityWarn
	}
	return SeverityInfo
}

func (a *auditor) logServerDupGroup(op, key string, list []*models.ServerSprRecords) {
	if len(list) < 2 {
		return
	}
	a.report.DuplicateGroups++
	sev := serverGroupSeverity(list)
	ids := make([]string, 0, len(list))
	for _, s := range list {
		ids = append(ids, fmt.Sprintf("%d", s.Id))
	}
	a.finding(sev, op, "duplicate_group",
		kvString("group_key", key), kvString("ids", strings.Join(ids, ",")),
		fmt.Sprintf("members=%d", len(list)))
	for _, s := range list {
		a.logger.Printf("op=%s_member severity=%s group_key=%q id=%d name=%q type=%d stat=%d serial=%q h_w_spr_id=%d v_m_spr_id=%d",
			op, sev, key, s.Id, s.Name, s.Type, s.Stat, s.SerialNumber, s.HWSprId, s.VMSprId)
	}
}

func (a *auditor) duplicateServerBySerial(ctx context.Context) {
	groups := make(map[string][]*models.ServerSprRecords)
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) || (s.Type != 0 && s.Type != 2) {
			continue
		}
		serial := normalized(s.SerialNumber)
		if serial == "" {
			continue
		}
		groups[serial] = append(groups[serial], s)
	}
	for _, key := range sortedKeys(groups) {
		a.logServerDupGroup("duplicate_server_serial", key, groups[key])
	}
}

func (a *auditor) duplicateServerByHWSpr(ctx context.Context) {
	groups := make(map[int64][]*models.ServerSprRecords)
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) || s.HWSprId <= 0 {
			continue
		}
		groups[s.HWSprId] = append(groups[s.HWSprId], s)
	}
	ids := make([]int64, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		a.logServerDupGroup("duplicate_server_hw_link", fmt.Sprintf("h_w_spr_id:%d", id), groups[id])
	}
}

func (a *auditor) duplicateServerByVMSpr(ctx context.Context) {
	groups := make(map[int64][]*models.ServerSprRecords)
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) || s.VMSprId <= 0 {
			continue
		}
		groups[s.VMSprId] = append(groups[s.VMSprId], s)
	}
	ids := make([]int64, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		a.logServerDupGroup("duplicate_server_vm_link", fmt.Sprintf("v_m_spr_id:%d", id), groups[id])
	}
}

func (a *auditor) duplicateServerByName(ctx context.Context) {
	groups := make(map[string][]*models.ServerSprRecords)
	for i := range a.servers {
		if ctx.Err() != nil {
			return
		}
		s := &a.servers[i]
		if isServerDestroyed(s) || s.Type != 1 {
			continue
		}
		key := serverVMNameKey(s)
		if key == "" {
			continue
		}
		groups[key] = append(groups[key], s)
	}
	for _, key := range sortedKeys(groups) {
		a.logServerDupGroup("duplicate_server_vm_name", key, groups[key])
	}
}

func (a *auditor) duplicateHardwareBySerial(ctx context.Context) {
	groups := make(map[string][]*models.ServerHardware)
	for i := range a.hardware {
		if ctx.Err() != nil {
			return
		}
		h := &a.hardware[i]
		serial := normalized(h.SerialNum)
		if serial == "" {
			continue
		}
		groups[serial] = append(groups[serial], h)
	}
	for _, key := range sortedKeys(groups) {
		list := groups[key]
		if len(list) < 2 {
			continue
		}
		a.report.DuplicateGroups++
		ids := make([]string, 0, len(list))
		for _, h := range list {
			ids = append(ids, fmt.Sprintf("%d", h.Id))
		}
		a.finding(SeverityError, "duplicate_hardware_serial", "duplicate_group",
			kvString("group_key", key), kvString("ids", strings.Join(ids, ",")), fmt.Sprintf("members=%d", len(list)))
		for _, h := range list {
			a.logger.Printf("op=duplicate_hardware_serial_member severity=%s group_key=%q id=%d serial_num=%q server_id=%d",
				SeverityError, key, h.Id, h.SerialNum, h.ServerId)
		}
	}
}

func (a *auditor) duplicateHardwareByServer(ctx context.Context) {
	groups := make(map[int64][]*models.ServerHardware)
	for i := range a.hardware {
		if ctx.Err() != nil {
			return
		}
		h := &a.hardware[i]
		if h.ServerId <= 0 {
			continue
		}
		groups[h.ServerId] = append(groups[h.ServerId], h)
	}
	ids := make([]int64, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		list := groups[id]
		if len(list) < 2 {
			continue
		}
		a.report.DuplicateGroups++
		memberIDs := make([]string, 0, len(list))
		for _, h := range list {
			memberIDs = append(memberIDs, fmt.Sprintf("%d", h.Id))
		}
		a.finding(SeverityError, "duplicate_hardware_server_link", "duplicate_group",
			fmt.Sprintf("server_id=%d", id), kvString("ids", strings.Join(memberIDs, ",")), fmt.Sprintf("members=%d", len(list)))
		for _, h := range list {
			a.logger.Printf("op=duplicate_hardware_server_link_member severity=%s server_id=%d id=%d serial_num=%q",
				SeverityError, id, h.Id, h.SerialNum)
		}
	}
}

func (a *auditor) logVMGroup(op, key string, list []*models.VMSprRecord, severity string) {
	if len(list) < 2 {
		return
	}
	a.report.DuplicateGroups++
	ids := make([]string, 0, len(list))
	for _, vm := range list {
		ids = append(ids, fmt.Sprintf("%d", vm.Id))
	}
	a.finding(severity, op, "duplicate_group",
		kvString("group_key", key), kvString("ids", strings.Join(ids, ",")), fmt.Sprintf("members=%d", len(list)))
	for _, vm := range list {
		a.logger.Printf("op=%s_member severity=%s group_key=%q id=%d vcenter=%q vm_name=%q instance_uuid=%q bios_uuid=%q server_id=%d historical=%t",
			op, severity, key, vm.Id, vm.Vcenter, vm.Vm_Name, vm.Vm_InstanceUuid, vm.Vm_Uuid, vm.ServerId, isVMHistorical(vm))
	}
}

func (a *auditor) duplicateVMByInstanceUUID(ctx context.Context) {
	groups := make(map[string][]*models.VMSprRecord)
	for i := range a.vms {
		if ctx.Err() != nil {
			return
		}
		vm := &a.vms[i]
		if isVMHistorical(vm) {
			continue
		}
		groups[normalized(vm.Vcenter)+"|"+normalized(vm.Vm_InstanceUuid)] = append(groups[normalized(vm.Vcenter)+"|"+normalized(vm.Vm_InstanceUuid)], vm)
	}
	for _, key := range sortedKeys(groups) {
		a.logVMGroup("duplicate_vm_instance_uuid", key, groups[key], SeverityError)
	}
}

func (a *auditor) duplicateVMByBIOSUUID(ctx context.Context) {
	groups := make(map[string][]*models.VMSprRecord)
	for i := range a.vms {
		if ctx.Err() != nil {
			return
		}
		vm := &a.vms[i]
		if u := normalized(vm.Vm_Uuid); u != "" {
			groups[normalized(vm.Vcenter)+"|"+u] = append(groups[normalized(vm.Vcenter)+"|"+u], vm)
		}
	}
	for _, key := range sortedKeys(groups) {
		list := groups[key]
		if len(list) < 2 {
			continue
		}
		sev := SeverityInfo
		for _, vm := range list {
			if !isVMHistorical(vm) {
				sev = SeverityWarn
				break
			}
		}
		a.logVMGroup("duplicate_vm_bios_uuid", key, list, sev)
	}
}

func (a *auditor) duplicateVMByNaturalKey(ctx context.Context) {
	groups := make(map[string][]*models.VMSprRecord)
	for i := range a.vms {
		if ctx.Err() != nil {
			return
		}
		vm := &a.vms[i]
		if !isVMHistorical(vm) {
			continue
		}
		key := normalized(vm.Vcenter) + "|" + normalized(vm.Datacenter) + "|" + normalized(vm.Cluster) + "|" + normalized(vm.Vm_Name)
		if normalized(vm.Vm_Name) == "" {
			continue
		}
		groups[key] = append(groups[key], vm)
	}
	for _, key := range sortedKeys(groups) {
		a.logVMGroup("duplicate_vm_historical_natural", key, groups[key], SeverityInfo)
	}
}

func (a *auditor) duplicateVMByServer(ctx context.Context) {
	groups := make(map[int64][]*models.VMSprRecord)
	for i := range a.vms {
		if ctx.Err() != nil {
			return
		}
		vm := &a.vms[i]
		if vm.ServerId <= 0 {
			continue
		}
		groups[vm.ServerId] = append(groups[vm.ServerId], vm)
	}
	ids := make([]int64, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		list := groups[id]
		if len(list) < 2 {
			continue
		}
		a.logVMGroup("duplicate_vm_server_link", fmt.Sprintf("server_id:%d", id), list, SeverityError)
	}
}
