// Package linksfix выполняет безопасную нормализацию связей трёх
// справочников CMDB: ServerSprRecords, ServerHardware и VMSprRecord.
//
// По умолчанию работает в режиме предпросмотра (apply=false) и ничего не
// меняет в БД. При apply=true выполняются только однозначные операции:
//   - деактивация действующих карточек ВМ, ссылающихся на историческую ВМ;
//   - перепривязка/очистка ServerHardware.ServerId при ссылке на отсутствующую
//     или уничтоженную карточку ServerSprRecords;
//   - заполнение обратной ссылки ServerHardware.ServerId;
//   - снятие ServerId у лишних карточек оборудования у действующего сервера;
//   - слияние действующих дублей карточек ВМ с одним VMSprId.
//
// ServerHardware без ServerSprRecords — нормальное состояние и не трогается.
package linksfix

import (
	"context"
	"fmt"
	"io"
	"log"
	"sort"
	"strings"
	"time"

	"loadmon/cmdb"
	"loadmon/models"

	"github.com/beego/beego/v2/client/orm"
)

// Options настраивает запуск нормализации.
type Options struct {
	Apply  bool
	RunID  string
	Logger *log.Logger
}

// Report содержит счётчики одного прогона.
type Report struct {
	RunID                   string
	Apply                   bool
	Planned                 int
	Applied                 int
	Failed                  int
	Manual                  int
	DeactivatedHistoricalVM int
	HardwareRelinked        int
	HardwareTargetCleared   int
	HardwareBacklinkFilled  int
	ExtraHardwareUnlinked   int
	ServerCardGroups        int
	ServerCardsDemoted      int
	ServerVMLinksFilled     int
	ServerHWLlinksFilled    int
	ServerSerialsFilled     int
	VMPlacementFilled       int
	NonVMVMSprCleared       int
	VmHWLinksCleared        int
	VMCardGroups            int
	VMCardDemoted           int
}

type fixer struct {
	o        orm.Ormer
	logger   *log.Logger
	apply    bool
	runID    string
	report   Report
	servers  []models.ServerSprRecords
	hardware []models.ServerHardware
	vms      []models.VMSprRecord

	serversByID      map[int64]*models.ServerSprRecords
	hardwareByID     map[int64]*models.ServerHardware
	vmsByID          map[int64]*models.VMSprRecord
	currentByHW      map[int64][]*models.ServerSprRecords
	hardwareBySerial map[string][]*models.ServerHardware
	vmsByServerID    map[int64][]*models.VMSprRecord
}

// Run выполняет предпросмотр или применение безопасных исправлений.
func Run(ctx context.Context, o orm.Ormer, opts Options) (Report, error) {
	if opts.Logger == nil {
		opts.Logger = log.New(io.Discard, "", 0)
	}
	f := &fixer{
		o:      o,
		logger: opts.Logger,
		apply:  opts.Apply,
		runID:  opts.RunID,
	}
	if f.runID == "" {
		f.runID = time.Now().Format("20060102-150405")
	}
	f.report.RunID = f.runID
	f.report.Apply = f.apply
	f.logger.Printf("op=fix_run_start run_id=%s apply=%t scope=server_spr_records,server_hardware,vm_spr_record", f.runID, f.apply)

	if err := f.load(ctx); err != nil {
		return f.report, err
	}
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.fillServerVMLinks(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.fillServerHWLlinks(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.fillServerSerials(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.fillVMPlacement(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.clearNonVMVMSpr(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.clearVmHWLink(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.deactivateHistoricalVMCards(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.repairHardwareTargets(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.fillHardwareBacklinks(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.unlinkExtraHardware(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.deduplicateServerCards(ctx)
	if err := ctx.Err(); err != nil {
		return f.report, err
	}
	f.mergeVMCards(ctx)

	f.logger.Printf("op=fix_run_end planned=%d applied=%d failed=%d manual=%d deactivated_historical_vm=%d hardware_relinked=%d hardware_target_cleared=%d hardware_backlink_filled=%d extra_hardware_unlinked=%d server_card_groups=%d server_cards_demoted=%d server_vm_links_filled=%d server_hw_links_filled=%d server_serials_filled=%d vm_placement_filled=%d non_vm_vmspr_cleared=%d vm_hw_links_cleared=%d vm_card_groups=%d vm_card_demoted=%d",
		f.report.Planned, f.report.Applied, f.report.Failed, f.report.Manual,
		f.report.DeactivatedHistoricalVM, f.report.HardwareRelinked, f.report.HardwareTargetCleared,
		f.report.HardwareBacklinkFilled, f.report.ExtraHardwareUnlinked,
		f.report.ServerCardGroups, f.report.ServerCardsDemoted,
		f.report.ServerVMLinksFilled, f.report.ServerHWLlinksFilled,
		f.report.ServerSerialsFilled, f.report.VMPlacementFilled,
		f.report.NonVMVMSprCleared, f.report.VmHWLinksCleared,
		f.report.VMCardGroups, f.report.VMCardDemoted)
	return f.report, nil
}

func (f *fixer) load(ctx context.Context) error {
	start := time.Now()
	if _, err := f.o.QueryTable(new(models.ServerSprRecords)).All(&f.servers); err != nil {
		return fmt.Errorf("загрузка server_spr_records: %w", err)
	}
	if _, err := f.o.QueryTable(new(models.ServerHardware)).All(&f.hardware); err != nil {
		return fmt.Errorf("загрузка server_hardware: %w", err)
	}
	if _, err := f.o.QueryTable(new(models.VMSprRecord)).All(&f.vms); err != nil {
		return fmt.Errorf("загрузка vm_spr_record: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	f.serversByID = make(map[int64]*models.ServerSprRecords, len(f.servers))
	f.hardwareByID = make(map[int64]*models.ServerHardware, len(f.hardware))
	f.vmsByID = make(map[int64]*models.VMSprRecord, len(f.vms))
	f.currentByHW = make(map[int64][]*models.ServerSprRecords)
	f.hardwareBySerial = make(map[string][]*models.ServerHardware)
	f.vmsByServerID = make(map[int64][]*models.VMSprRecord)
	for i := range f.servers {
		s := &f.servers[i]
		f.serversByID[s.Id] = s
		if serverIsCurrent(s) && (s.Type == 0 || s.Type == 2) && s.HWSprId > 0 {
			f.currentByHW[s.HWSprId] = append(f.currentByHW[s.HWSprId], s)
		}
	}
	for i := range f.hardware {
		h := &f.hardware[i]
		f.hardwareByID[h.Id] = h
		if serial := normalized(h.SerialNum); serial != "" {
			f.hardwareBySerial[serial] = append(f.hardwareBySerial[serial], h)
		}
	}
	for i := range f.vms {
		vm := &f.vms[i]
		f.vmsByID[vm.Id] = vm
		if vm.ServerId > 0 {
			f.vmsByServerID[vm.ServerId] = append(f.vmsByServerID[vm.ServerId], vm)
		}
	}
	f.logger.Printf("op=fix_load_done servers=%d hardware=%d vms=%d duration=%s",
		len(f.servers), len(f.hardware), len(f.vms), time.Since(start).Round(time.Millisecond))
	return nil
}

func serverIsCurrent(s *models.ServerSprRecords) bool {
	return s.Stat == models.ServerSprStatUsed && s.Active != 2
}

func isVMHistorical(vm *models.VMSprRecord) bool {
	return vm != nil && vm.Vm_InstanceUuid == ""
}

func normalized(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func (f *fixer) serverIsManual(s *models.ServerSprRecords) bool {
	if s.SourceUpdateType == models.SourceUpdateManual {
		return true
	}
	if h := f.hardwareByID[s.HWSprId]; h != nil {
		return h.SourceUpdateType == models.SourceUpdateManual
	}
	return false
}

func (f *fixer) action(actionName, state string, fields ...string) {
	if state == "planned" || state == "applied" {
		f.report.Planned++
	}
	if state == "applied" {
		f.report.Applied++
	}
	if state == "error" {
		f.report.Failed++
	}
	if state == "manual" {
		f.report.Manual++
	}
	line := fmt.Sprintf("op=fix action=%s state=%s applied=%t", actionName, state, state == "applied")
	for _, field := range fields {
		line += " " + field
	}
	f.logger.Print(line)
}

func field(k string, v interface{}) string {
	switch x := v.(type) {
	case string:
		return fmt.Sprintf("%s=%q", k, x)
	case int64:
		return fmt.Sprintf("%s=%d", k, x)
	case int:
		return fmt.Sprintf("%s=%d", k, x)
	case bool:
		return fmt.Sprintf("%s=%t", k, x)
	default:
		return fmt.Sprintf("%s=%v", k, v)
	}
}

func (f *fixer) fillServerVMLinks(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if s.Type != 1 || s.Stat == models.ServerSprStatDestroy || s.VMSprId > 0 {
			continue
		}
		candidates := f.vmsByServerID[s.Id]
		switch len(candidates) {
		case 1:
			candidate := candidates[0]
			oldID := s.VMSprId
			s.VMSprId = candidate.Id
			s.Time_Mfy = time.Now().Local()
			if f.apply {
				if _, err := f.o.Update(s, "VMSprId", "Time_Mfy"); err != nil {
					s.VMSprId = oldID
					f.action("fill_vm_link", "error", field("error", err.Error()),
						field("source_id", s.Id), field("v_m_spr_id_after", candidate.Id))
					continue
				}
			}
			f.report.ServerVMLinksFilled++
			state := "planned"
			if f.apply {
				state = "applied"
			}
			f.action("fill_vm_link", state,
				field("source_id", s.Id), field("name", s.Name),
				field("v_m_spr_id_before", oldID), field("v_m_spr_id_after", candidate.Id),
				field("vm_name", candidate.Vm_Name), field("vm_instance_uuid", candidate.Vm_InstanceUuid),
				field("vm_historical", isVMHistorical(candidate)))
		case 0:
			if serverIsCurrent(s) {
				f.action("fill_vm_link", "manual",
					field("reason", "no_vm_candidate"), field("source_id", s.Id), field("name", s.Name))
			}
		default:
			if serverIsCurrent(s) {
				f.action("fill_vm_link", "manual",
					field("reason", "ambiguous_vm_candidates"), field("source_id", s.Id),
					field("name", s.Name), field("candidate_count", len(candidates)))
			}
		}
	}
}

func (f *fixer) fillServerHWLlinks(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if (s.Type != 0 && s.Type != 2) || s.Stat == models.ServerSprStatDestroy || s.HWSprId > 0 {
			continue
		}
		serial := normalized(s.SerialNumber)
		candidates := f.hardwareBySerial[serial]
		switch len(candidates) {
		case 1:
			candidate := candidates[0]
			if candidate.ServerId != 0 && candidate.ServerId != s.Id {
				if serverIsCurrent(s) {
					f.action("fill_hardware_link", "manual",
						field("reason", "hardware_linked_to_other_server"),
						field("source_id", s.Id), field("hardware_id", candidate.Id),
						field("hardware_server_id", candidate.ServerId))
				}
				continue
			}
			oldID := s.HWSprId
			s.HWSprId = candidate.Id
			s.Time_Mfy = time.Now().Local()
			if f.apply {
				if _, err := f.o.Update(s, "HWSprId", "Time_Mfy"); err != nil {
					s.HWSprId = oldID
					f.action("fill_hardware_link", "error", field("error", err.Error()),
						field("source_id", s.Id), field("hardware_id", candidate.Id))
					continue
				}
			}
			if serverIsCurrent(s) {
				already := false
				for _, cur := range f.currentByHW[candidate.Id] {
					if cur.Id == s.Id {
						already = true
						break
					}
				}
				if !already {
					f.currentByHW[candidate.Id] = append(f.currentByHW[candidate.Id], s)
				}
			}
			f.report.ServerHWLlinksFilled++
			state := "planned"
			if f.apply {
				state = "applied"
			}
			f.action("fill_hardware_link", state,
				field("source_id", s.Id), field("name", s.Name),
				field("h_w_spr_id_before", oldID), field("h_w_spr_id_after", candidate.Id),
				field("serial", candidate.SerialNum))
		case 0:
			if serverIsCurrent(s) {
				f.action("fill_hardware_link", "manual",
					field("reason", "no_hardware_candidate"), field("source_id", s.Id), field("name", s.Name))
			}
		default:
			if serverIsCurrent(s) {
				ids := make([]string, 0, len(candidates))
				for _, h := range candidates {
					ids = append(ids, fmt.Sprintf("%d", h.Id))
				}
				f.action("fill_hardware_link", "manual",
					field("reason", "ambiguous_hardware_candidates"), field("source_id", s.Id),
					field("name", s.Name), field("candidates", strings.Join(ids, ",")))
			}
		}
	}
}

func (f *fixer) clearVmHWLink(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if s.Type == 0 || s.Type == 2 { // только Type=0/2 могут иметь HWSprId
			continue
		}
		if s.Stat == models.ServerSprStatDestroy || s.HWSprId <= 0 {
			continue
		}
		oldID := s.HWSprId
		oldMfy := s.Time_Mfy
		s.HWSprId = 0
		s.Time_Mfy = time.Now().Local()
		if f.apply {
			if _, err := f.o.Update(s, "HWSprId", "Time_Mfy"); err != nil {
				s.HWSprId, s.Time_Mfy = oldID, oldMfy
				f.action("clear_vm_hw_link", "error", field("error", err.Error()),
					field("source_id", s.Id), field("h_w_spr_id_before", oldID), field("h_w_spr_id_after", int64(0)))
				continue
			}
		}
		f.report.VmHWLinksCleared++
		state := "planned"
		if f.apply {
			state = "applied"
		}
		f.action("clear_vm_hw_link", state,
			field("source_id", s.Id), field("name", s.Name), field("type", s.Type),
			field("h_w_spr_id_before", oldID), field("h_w_spr_id_after", int64(0)))
	}
}

func (f *fixer) deactivateHistoricalVMCards(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if s.Type != 1 || s.Stat != models.ServerSprStatUsed || s.Active != 1 || s.VMSprId <= 0 {
			continue
		}
		vm := f.vmsByID[s.VMSprId]
		if !isVMHistorical(vm) {
			continue
		}
		if f.serverIsManual(s) {
			f.action("deactivate_historical_vm_card", "manual",
				field("reason", "manual_record"),
				field("source_id", s.Id), field("name", s.Name), field("v_m_spr_id", s.VMSprId))
			continue
		}

		oldActive, oldPower := s.Active, s.PowerState
		oldMfy := s.Time_Mfy
		oldDeactiveTime, oldDeactivator := s.TimeDeActiveState, s.DeActivatorUser
		oldActiveTime, oldActivator := s.TimeActiveState, s.ActivatorUser

		// В предпросмотре меняем только локальную копию, чтобы показать
		// планируемое состояние; БД не затрагивается.
		models.SetActiveWithAudit(&s.Active, &s.TimeActiveState, &s.ActivatorUser,
			&s.TimeDeActiveState, &s.DeActivatorUser, 2, models.UserSourceManual)
		s.PowerState = 2
		s.Time_Mfy = time.Now().Local()

		if f.apply {
			if _, err := f.o.Update(s, "Active", "PowerState", "TimeDeActiveState", "DeActivatorUser", "Time_Mfy"); err != nil {
				s.Active, s.PowerState = oldActive, oldPower
				s.TimeActiveState, s.ActivatorUser = oldActiveTime, oldActivator
				s.TimeDeActiveState, s.DeActivatorUser = oldDeactiveTime, oldDeactivator
				s.Time_Mfy = oldMfy
				f.action("deactivate_historical_vm_card", "error",
					field("reason", "update_failed"), field("error", err.Error()),
					field("source_id", s.Id), field("name", s.Name), field("v_m_spr_id", s.VMSprId))
				continue
			}
			f.report.DeactivatedHistoricalVM++
			f.action("deactivate_historical_vm_card", "applied",
				field("source_id", s.Id), field("name", s.Name), field("v_m_spr_id", s.VMSprId),
				field("stat_before", 1), field("stat_after", 1),
				field("active_before", oldActive), field("active_after", s.Active),
				field("power_state_before", oldPower), field("power_state_after", s.PowerState),
				field("vm_instance_uuid", vm.Vm_InstanceUuid), field("vm_historical", true))
			continue
		}
		f.report.DeactivatedHistoricalVM++
		f.action("deactivate_historical_vm_card", "planned",
			field("source_id", s.Id), field("name", s.Name), field("v_m_spr_id", s.VMSprId),
			field("stat_before", 1), field("stat_after", 1),
			field("active_before", oldActive), field("active_after", 2),
			field("power_state_before", oldPower), field("power_state_after", 2),
			field("vm_instance_uuid", vm.Vm_InstanceUuid), field("vm_historical", true))
	}
}

func (f *fixer) updateHardwareServerID(h *models.ServerHardware, newID int64) error {
	oldID, oldMfy := h.ServerId, h.Time_Mfy
	h.ServerId = newID
	if !f.apply {
		return nil
	}
	h.Time_Mfy = time.Now().Local()
	if _, err := f.o.Update(h, "ServerId", "Time_Mfy"); err != nil {
		h.ServerId, h.Time_Mfy = oldID, oldMfy
		return err
	}
	return nil
}

func (f *fixer) repairHardwareTargets(ctx context.Context) {
	for i := range f.hardware {
		if ctx.Err() != nil {
			return
		}
		h := &f.hardware[i]
		if h.ServerId <= 0 {
			continue
		}
		target := f.serversByID[h.ServerId]
		if target != nil && target.Stat != models.ServerSprStatDestroy {
			continue
		}
		reason := "target_missing"
		if target != nil {
			reason = "target_destroyed"
		}
		candidates := f.currentByHW[h.Id]
		if len(candidates) > 1 {
			f.action("relink_hardware_server", "manual",
				field("reason", "ambiguous_server_candidates"),
				field("hardware_id", h.Id), field("server_id", h.ServerId),
				field("candidate_count", len(candidates)), field("serial", h.SerialNum))
			continue
		}
		newID := int64(0)
		actionName := "clear_hardware_server"
		if len(candidates) == 1 {
			newID = candidates[0].Id
			actionName = "relink_hardware_server"
		}
		oldID := h.ServerId
		oldActive, oldPower := h.Active, h.PowerState
		if err := f.updateHardwareServerID(h, newID); err != nil {
			f.action(actionName, "error", field("reason", reason), field("error", err.Error()),
				field("hardware_id", h.Id), field("server_id_before", oldID), field("server_id_after", newID))
			continue
		}
		if actionName == "relink_hardware_server" {
			f.report.HardwareRelinked++
		} else {
			f.report.HardwareTargetCleared++
		}
		state := "planned"
		if f.apply {
			state = "applied"
		}
		f.action(actionName, state,
			field("reason", reason), field("hardware_id", h.Id), field("serial", h.SerialNum),
			field("server_id_before", oldID), field("server_id_after", newID),
			field("active_before", oldActive), field("active_after", oldActive),
			field("power_state_before", oldPower), field("power_state_after", oldPower))
	}
}

func (f *fixer) fillHardwareBacklinks(ctx context.Context) {
	for i := range f.hardware {
		if ctx.Err() != nil {
			return
		}
		h := &f.hardware[i]
		if h.ServerId > 0 {
			continue
		}
		candidates := f.currentByHW[h.Id]
		if len(candidates) != 1 {
			if len(candidates) > 1 {
				f.action("fill_hardware_backlink", "manual",
					field("reason", "ambiguous_server_candidates"),
					field("hardware_id", h.Id), field("serial", h.SerialNum), field("candidate_count", len(candidates)))
			}
			continue
		}
		oldID := h.ServerId
		if err := f.updateHardwareServerID(h, candidates[0].Id); err != nil {
			f.action("fill_hardware_backlink", "error", field("error", err.Error()),
				field("hardware_id", h.Id), field("server_id_before", oldID), field("server_id_after", candidates[0].Id))
			continue
		}
		f.report.HardwareBacklinkFilled++
		state := "planned"
		if f.apply {
			state = "applied"
		}
		f.action("fill_hardware_backlink", state,
			field("hardware_id", h.Id), field("serial", h.SerialNum),
			field("server_id_before", oldID), field("server_id_after", candidates[0].Id))
	}
}

func (f *fixer) unlinkExtraHardware(ctx context.Context) {
	byServer := make(map[int64][]*models.ServerHardware)
	for i := range f.hardware {
		h := &f.hardware[i]
		if h.ServerId > 0 {
			byServer[h.ServerId] = append(byServer[h.ServerId], h)
		}
	}
	ids := make([]int64, 0, len(byServer))
	for id := range byServer {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, serverID := range ids {
		if ctx.Err() != nil {
			return
		}
		list := byServer[serverID]
		if len(list) < 2 {
			continue
		}
		s := f.serversByID[serverID]
		if s == nil || !serverIsCurrent(s) || (s.Type != 0 && s.Type != 2) {
			continue
		}
		var keeper *models.ServerHardware
		for _, h := range list {
			if h.Id == s.HWSprId {
				keeper = h
				break
			}
		}
		if keeper == nil {
			f.action("unlink_extra_hardware", "manual",
				field("reason", "keeper_not_found"),
				field("server_id", serverID), field("server_h_w_spr_id", s.HWSprId), field("hardware_count", len(list)))
			continue
		}
		for _, h := range list {
			if h.Id == keeper.Id || h.ServerId != serverID {
				continue
			}
			oldID := h.ServerId
			oldActive, oldPower := h.Active, h.PowerState
			if err := f.updateHardwareServerID(h, 0); err != nil {
				f.action("unlink_extra_hardware", "error", field("error", err.Error()),
					field("hardware_id", h.Id), field("server_id_before", oldID), field("server_id_after", int64(0)))
				continue
			}
			f.report.ExtraHardwareUnlinked++
			state := "planned"
			if f.apply {
				state = "applied"
			}
			f.action("unlink_extra_hardware", state,
				field("reason", "server_links_multiple_hardware"),
				field("hardware_id", h.Id), field("serial", h.SerialNum),
				field("server_id_before", oldID), field("server_id_after", int64(0)),
				field("keeper_hardware_id", keeper.Id),
				field("active_before", oldActive), field("active_after", oldActive),
				field("power_state_before", oldPower), field("power_state_after", oldPower))
		}
	}
}

func (f *fixer) deduplicateServerCards(ctx context.Context) {
	groups := make(map[int64][]*models.ServerSprRecords)
	for i := range f.servers {
		s := &f.servers[i]
		if !serverIsCurrent(s) || (s.Type != 0 && s.Type != 2) || s.HWSprId <= 0 {
			continue
		}
		groups[s.HWSprId] = append(groups[s.HWSprId], s)
	}
	ids := make([]int64, 0, len(groups))
	for id, list := range groups {
		if len(list) >= 2 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, hwID := range ids {
		if ctx.Err() != nil {
			return
		}
		h := f.hardwareByID[hwID]
		if h == nil {
			f.action("deduplicate_server_cards", "manual",
				field("reason", "hardware_not_found"), field("hardware_id", hwID), field("member_count", len(groups[hwID])))
			continue
		}
		if h.ServerId <= 0 {
			// Если ServerId=0, fillHardwareBacklinks уже обработал/пометил
			// такую группу как ручную; здесь не дублируем сообщение.
			continue
		}
		list := groups[hwID]
		var keeper *models.ServerSprRecords
		for _, s := range list {
			if s.Id == h.ServerId {
				keeper = s
				break
			}
		}
		if keeper == nil {
			f.action("deduplicate_server_cards", "manual",
				field("reason", "hardware_server_id_not_in_current_group"),
				field("hardware_id", hwID), field("hardware_server_id", h.ServerId), field("member_count", len(list)))
			continue
		}
		f.report.ServerCardGroups++
		for _, s := range list {
			if s.Id == keeper.Id {
				continue
			}
			oldStat, oldMfy := s.Stat, s.Time_Mfy
			oldActive, oldPower := s.Active, s.PowerState
			s.Stat = models.ServerSprStatDestroy
			s.Time_Mfy = time.Now().Local()
			if f.apply {
				if _, err := f.o.Update(s, "Stat", "Time_Mfy"); err != nil {
					s.Stat, s.Time_Mfy = oldStat, oldMfy
					f.action("deduplicate_server_cards", "error", field("error", err.Error()),
						field("hardware_id", hwID), field("keeper_id", keeper.Id), field("demoted_id", s.Id))
					continue
				}
			}
			f.report.ServerCardsDemoted++
			state := "planned"
			if f.apply {
				state = "applied"
			}
			f.action("deduplicate_server_cards", state,
				field("hardware_id", hwID), field("serial", s.SerialNumber),
				field("keeper_id", keeper.Id), field("keeper_name", keeper.Name),
				field("demoted_id", s.Id), field("demoted_name", s.Name),
				field("stat_before", oldStat), field("stat_after", s.Stat),
				field("active_before", oldActive), field("active_after", oldActive),
				field("power_state_before", oldPower), field("power_state_after", oldPower))
		}
	}
}

func (f *fixer) fillServerSerials(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if (s.Type != 0 && s.Type != 2) || s.Stat == models.ServerSprStatDestroy || s.HWSprId <= 0 {
			continue
		}
		if strings.TrimSpace(s.SerialNumber) != "" {
			continue
		}
		h := f.hardwareByID[s.HWSprId]
		if h == nil || strings.TrimSpace(h.SerialNum) == "" {
			continue
		}
		oldSerial, oldMfy := s.SerialNumber, s.Time_Mfy
		s.SerialNumber = h.SerialNum
		s.Time_Mfy = time.Now().Local()
		if f.apply {
			if _, err := f.o.Update(s, "SerialNumber", "Time_Mfy"); err != nil {
				s.SerialNumber, s.Time_Mfy = oldSerial, oldMfy
				f.action("fill_server_serial", "error", field("error", err.Error()),
					field("source_id", s.Id), field("serial_before", oldSerial), field("serial_after", h.SerialNum))
				continue
			}
		}
		f.report.ServerSerialsFilled++
		state := "planned"
		if f.apply {
			state = "applied"
		}
		f.action("fill_server_serial", state,
			field("source_id", s.Id), field("name", s.Name), field("type", s.Type),
			field("hardware_id", h.Id), field("serial_before", oldSerial), field("serial_after", h.SerialNum))
	}
}

func (f *fixer) fillVMPlacement(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if s.Type != 1 || s.Stat == models.ServerSprStatDestroy || s.VMSprId <= 0 {
			continue
		}
		vm := f.vmsByID[s.VMSprId]
		if vm == nil || isVMHistorical(vm) {
			continue
		}
		oldV, oldD, oldC := s.Vcenter, s.Datacenter, s.Cluster
		changed := false
		if strings.TrimSpace(s.Vcenter) == "" && strings.TrimSpace(vm.Vcenter) != "" {
			s.Vcenter, changed = vm.Vcenter, true
		}
		if strings.TrimSpace(s.Datacenter) == "" && strings.TrimSpace(vm.Datacenter) != "" {
			s.Datacenter, changed = vm.Datacenter, true
		}
		if strings.TrimSpace(s.Cluster) == "" && strings.TrimSpace(vm.Cluster) != "" {
			s.Cluster, changed = vm.Cluster, true
		}
		if !changed {
			continue
		}
		oldMfy := s.Time_Mfy
		s.Time_Mfy = time.Now().Local()
		if f.apply {
			if _, err := f.o.Update(s, "Vcenter", "Datacenter", "Cluster", "Time_Mfy"); err != nil {
				s.Vcenter, s.Datacenter, s.Cluster, s.Time_Mfy = oldV, oldD, oldC, oldMfy
				f.action("fill_vm_placement", "error", field("error", err.Error()),
					field("source_id", s.Id), field("v_m_spr_id", vm.Id))
				continue
			}
		}
		f.report.VMPlacementFilled++
		state := "planned"
		if f.apply {
			state = "applied"
		}
		f.action("fill_vm_placement", state,
			field("source_id", s.Id), field("name", s.Name), field("v_m_spr_id", vm.Id),
			field("vcenter_before", oldV), field("vcenter_after", s.Vcenter),
			field("datacenter_before", oldD), field("datacenter_after", s.Datacenter),
			field("cluster_before", oldC), field("cluster_after", s.Cluster))
	}
}

func (f *fixer) clearNonVMVMSpr(ctx context.Context) {
	for i := range f.servers {
		if ctx.Err() != nil {
			return
		}
		s := &f.servers[i]
		if s.Type == 1 { // только Type=1 может иметь VMSprId
			continue
		}
		if s.Stat == models.ServerSprStatDestroy || s.VMSprId <= 0 {
			continue
		}
		vm := f.vmsByID[s.VMSprId]
		oldID := s.VMSprId
		oldMfy := s.Time_Mfy
		s.VMSprId = 0
		s.Time_Mfy = time.Now().Local()
		if f.apply {
			if _, err := f.o.Update(s, "VMSprId", "Time_Mfy"); err != nil {
				s.VMSprId, s.Time_Mfy = oldID, oldMfy
				f.action("clear_non_vm_vmspr", "error", field("error", err.Error()),
					field("source_id", s.Id), field("v_m_spr_id_before", oldID), field("v_m_spr_id_after", int64(0)))
				continue
			}
		}
		f.report.NonVMVMSprCleared++
		state := "planned"
		if f.apply {
			state = "applied"
		}
		vmName, vmInst, vmHistorical := "", "", false
		if vm != nil {
			vmName, vmInst, vmHistorical = vm.Vm_Name, vm.Vm_InstanceUuid, isVMHistorical(vm)
		}
		f.action("clear_non_vm_vmspr", state,
			field("source_id", s.Id), field("name", s.Name), field("type", s.Type),
			field("v_m_spr_id_before", oldID), field("v_m_spr_id_after", int64(0)),
			field("vm_name", vmName), field("vm_instance_uuid", vmInst), field("vm_historical", vmHistorical))
	}
}

func (f *fixer) mergeVMCards(ctx context.Context) {
	groups := make(map[int64][]*models.ServerSprRecords)
	for i := range f.servers {
		s := &f.servers[i]
		if s.Type != 1 || s.VMSprId <= 0 || !serverIsCurrent(s) {
			continue
		}
		groups[s.VMSprId] = append(groups[s.VMSprId], s)
	}
	ids := make([]int64, 0, len(groups))
	for id, list := range groups {
		if len(list) >= 2 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, vmID := range ids {
		if ctx.Err() != nil {
			return
		}
		vm := f.vmsByID[vmID]
		if vm == nil || isVMHistorical(vm) {
			continue
		}
		list := groups[vmID]
		manual := false
		for _, s := range list {
			if f.serverIsManual(s) {
				manual = true
				break
			}
		}
		if manual {
			beforeIDs := make([]string, 0, len(list))
			for _, s := range list {
				beforeIDs = append(beforeIDs, fmt.Sprintf("%d", s.Id))
			}
			f.action("merge_vm_cards", "manual",
				field("reason", "manual_card_in_group"), field("v_m_spr_id", vmID),
				field("before_ids", joinIDs(beforeIDs)))
			continue
		}
		res, err := cmdb.MergeVMServerCards(f.o, vmID, f.apply)
		if err != nil {
			f.action("merge_vm_cards", "error", field("error", err.Error()),
				field("v_m_spr_id", vmID), field("vm_name", vm.Vm_Name))
			continue
		}
		if len(res.Items) < 2 {
			continue
		}
		beforeIDs := make([]string, 0, len(res.Items))
		demotedIDs := make([]string, 0)
		for _, item := range res.Items {
			beforeIDs = append(beforeIDs, fmt.Sprintf("%d", item.ID))
			if item.Action == "demote" {
				demotedIDs = append(demotedIDs, fmt.Sprintf("%d", item.ID))
			}
		}
		f.report.VMCardGroups++
		f.report.VMCardDemoted += len(demotedIDs)
		state := "planned"
		if f.apply {
			state = "applied"
		}
		f.action("merge_vm_cards", state,
			field("v_m_spr_id", vmID), field("vm_name", vm.Vm_Name),
			field("before_ids", joinIDs(beforeIDs)), field("keep_id", res.KeepID),
			field("keep_name", res.KeepName), field("demoted_ids", joinIDs(demotedIDs)),
			field("migrated", migratedSummary(res.Migrated)))
		for _, warning := range res.Warnings {
			f.logger.Printf("op=fix action=merge_vm_cards_warning severity=WARN v_m_spr_id=%d message=%q", vmID, warning)
		}
	}
}

func joinIDs(ids []string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += id
	}
	return out
}

func migratedSummary(m map[string]int64) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", k, m[k]))
	}
	return joinIDs(parts)
}
