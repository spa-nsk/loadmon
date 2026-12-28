package controllers

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/beego/beego/v2/client/orm"

	"loadmon/grpcclient"
	"loadmon/itsystem"
	"loadmon/models"
)

type serverITSystemsByHypervisorRequest struct {
	ServerId int64 `json:"serverId"`
}

// resolveVMHypervisorServer находит карточку гипервизора (ServerSprRecords
// Type=2), на котором в момент запроса выполняется ВМ. Используется тот же
// живой gRPC-запрос к vCenter, что и для физического размещения ВМ
// (resolveVMPlacementText).
func resolveVMHypervisorServer(o orm.Ormer, vmSpr models.ServerSprRecords) (models.ServerSprRecords, error) {
	if vmSpr.VMSprId <= 0 {
		return models.ServerSprRecords{}, fmt.Errorf("у виртуальной машины не указана ссылка на справочник ВМ")
	}
	var vm models.VMSprRecord
	if err := o.QueryTable(new(models.VMSprRecord)).Filter("Id", vmSpr.VMSprId).
		One(&vm, "Vcenter", "Datacenter", "Cluster", "Vm_Name"); err != nil {
		return models.ServerSprRecords{}, fmt.Errorf("запись ВМ Id=%d не найдена: %v", vmSpr.VMSprId, err)
	}
	if strings.TrimSpace(vm.Vcenter) == "" || strings.TrimSpace(vm.Vm_Name) == "" {
		return models.ServerSprRecords{}, fmt.Errorf("у ВМ не заполнены vCenter или имя")
	}
	live, err := grpcclient.GetVMByKeyDirect(vm.Vcenter, vm.Datacenter, vm.Cluster, vm.Vm_Name)
	if err != nil {
		return models.ServerSprRecords{}, fmt.Errorf("не удалось определить гипервизор через vCenter: %v", err)
	}
	hostName := strings.TrimSpace(live.EsxHost)
	if hostName == "" {
		return models.ServerSprRecords{}, fmt.Errorf("vCenter не вернул гипервизор для ВМ")
	}
	var host models.ServerSprRecords
	cond := orm.NewCondition().
		And("Type", 2).
		AndCond(orm.NewCondition().Or("Name__iexact", hostName).Or("NameFQDN__iexact", hostName))
	if err := models.ServerSprQS(o).SetCond(models.ExcludeDestroyedCond(cond)).
		One(&host, "Id", "Name", "NameFQDN", "Type", "ITSystemKey"); err != nil {
		return models.ServerSprRecords{}, fmt.Errorf("гипервизор %q не найден в справочнике серверов", hostName)
	}
	return host, nil
}

// SprServerITSystemsByHypervisor — кнопка «Связь по гипервизору» для ВМ:
// добавляет в связанные ИТ системы ВМ те ИТ системы, в которые входит
// гипервизор, где выполняется ВМ. Учитываются основная ИТ система
// гипервизора, его связанные ИТ системы и ИТ системы его связанных групп.
// Уже имеющиеся у ВМ системы (основная/связанные/из групп) не дублируются.
//
// Маршрут: POST /sprsrv/serveritsystemsbyhypervisor (JSON)
func (this *MainController) SprServerITSystemsByHypervisor() {
	if !this.CanEditReference() {
		this.jsonServerITSystemsError(403, "Недостаточно прав. Требуются права редактирования справочников или администратора.")
		return
	}
	var req serverITSystemsByHypervisorRequest
	if err := json.NewDecoder(this.Ctx.Request.Body).Decode(&req); err != nil {
		this.jsonServerITSystemsError(400, "Некорректный запрос: "+err.Error())
		return
	}
	if req.ServerId <= 0 {
		this.jsonServerITSystemsError(400, "Не указан сервер.")
		return
	}
	o := orm.NewOrm()
	var vm models.ServerSprRecords
	if err := models.ServerSprQS(o).Filter("Id", req.ServerId).One(&vm); err != nil {
		this.jsonServerITSystemsError(404, "Сервер не найден.")
		return
	}
	if vm.Type != 1 {
		this.jsonServerITSystemsError(400, "Кнопка «Связь по гипервизору» доступна только для виртуальных машин.")
		return
	}
	host, err := resolveVMHypervisorServer(o, vm)
	if err != nil {
		this.jsonServerITSystemsError(400, err.Error())
		return
	}

	effective := effectiveServerITSystems(o, []models.ServerSprRecords{vm, host})
	vmSystems := effective[vm.Id]
	hostSystems := effective[host.Id]
	toAdd := make([]string, 0)
	for _, key := range sortedEffectiveSystemsKeys(hostSystems) {
		if !vmSystems[key] {
			toAdd = append(toAdd, key)
		}
	}
	if len(toAdd) > 0 {
		trn, err := o.Begin()
		if err != nil {
			this.jsonServerITSystemsError(500, "Не удалось начать транзакцию: "+err.Error())
			return
		}
		for _, key := range toAdd {
			rec := models.ServerITSystems{ServerId: vm.Id, GroupFlag: false, ITSystemKey: key}
			if _, err := trn.Insert(&rec); err != nil {
				_ = trn.Rollback()
				this.jsonServerITSystemsError(500, "Не удалось добавить ИТ систему "+key+": "+err.Error())
				return
			}
		}
		if err := trn.Commit(); err != nil {
			this.jsonServerITSystemsError(500, "Не удалось зафиксировать изменения: "+err.Error())
			return
		}
		RegisterRequest(this, LogTypeEditReference)
	}

	itSystems := itsystem.ImportITSystemSpr()
	groups, err := loadITSystemGroups(o)
	if err != nil {
		this.jsonServerITSystemsError(500, "Не удалось загрузить справочник групп: "+err.Error())
		return
	}
	rows, err := loadRelatedITSystemRows(o, vm.Id, itSystems, groups)
	if err != nil {
		this.jsonServerITSystemsError(500, "Не удалось загрузить связанные ИТ системы: "+err.Error())
		return
	}
	message := ""
	if len(hostSystems) == 0 {
		message = "У гипервизора " + host.Name + " не найдено ИТ систем."
	} else if len(toAdd) == 0 {
		message = "Все ИТ системы гипервизора уже есть в связанных ИТ системах ВМ."
	}
	this.Data["json"] = map[string]interface{}{
		"ok":         true,
		"rows":       rows,
		"added":      len(toAdd),
		"already":    len(hostSystems) - len(toAdd),
		"hypervisor": host.Name,
		"message":    message,
	}
	this.ServeJSON()
}
