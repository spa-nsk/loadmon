package controllers

import (
	"strconv"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"

	"loadmon/models"
)

// parseStorageVolumeIds разбирает список Id томов из формы списка ("1,2,3"),
// отбрасывая пустые и некорректные значения и дубли.
func parseStorageVolumeIds(s string) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0)
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.ParseInt(p, 10, 64)
		if err != nil || v <= 0 || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// SprStorageVolumeBulkEdit — групповое редактирование выбранных в списке
// томов СХД (по аналогии с /sprsrv/hwconfbulkedit для серверов).
//
// Правим только «ручные» поля (Status/DiskType/ShortName/Owner/Allocation/
// Annotation); каждое поле применяется лишь при отмеченном рядом чекбоксе
// apply_<Поле>, иначе значения у выделенных томов остаются как есть.
// MediaType/MediaComposition и UID не редактируются — они рассчитываются/
// приходят из автосинхронизации. SourceUpdateType намеренно не трогаем
// (см. пояснение в SprHwConfigBulkEdit и kontext/05-conventions-and-gotchas.md).
//
// Маршрут: /sprsrv/storagevolumebulkedit (get,post)
func (this *MainController) SprStorageVolumeBulkEdit() {
	apply := this.GetString("ApplyBulk") == "1"
	if apply {
		RegisterRequest(this, LogTypeEditReference)
	} else {
		RegisterRequest(this, LogTypeViewReference)
	}

	this.activeContent("sprsrv/storagevolumebulkedit")

	flash := beego.NewFlash()
	ids := parseStorageVolumeIds(this.GetString("ids"))
	this.Data["IdsCSV"] = this.GetString("ids")
	this.Data["IdsCount"] = len(ids)

	if len(ids) == 0 {
		flash.Error("Не выбрано ни одного тома для группового редактирования.")
		flash.Store(&this.Controller)
		return
	}

	o := orm.NewOrm()

	if apply {
		if !this.CanEditReference() {
			flash.Error("Недостаточно прав для группового редактирования томов")
			flash.Store(&this.Controller)
		} else {
			values := orm.Params{}
			var parseErr error
			if this.GetString("apply_Status") == "on" {
				v, err := strconv.Atoi(strings.TrimSpace(this.GetString("Status")))
				if err != nil {
					parseErr = err
				} else {
					values["Status"] = v
				}
			}
			if this.GetString("apply_DiskSpeed") == "on" {
				v, err := strconv.Atoi(strings.TrimSpace(this.GetString("DiskSpeed")))
				if err != nil {
					parseErr = err
				} else {
					values["DiskSpeed"] = v
				}
			}
			for _, f := range []string{"DiskType", "ShortName", "Owner", "Allocation", "Annotation"} {
				if this.GetString("apply_"+f) == "on" {
					values[f] = strings.TrimSpace(this.GetString(f))
				}
			}
			if parseErr != nil {
				flash.Error("Некорректный статус: %v", parseErr)
				flash.Store(&this.Controller)
			} else if len(values) == 0 {
				flash.Error("Не отмечено ни одно поле для изменения — отметьте чекбокс рядом с полем, значение которого нужно применить.")
				flash.Store(&this.Controller)
			} else {
				values["Time_Mfy"] = time.Now().Local()
				n, err := o.QueryTable("storage_volumes").Filter("Id__in", ids).Update(values)
				if err != nil {
					flash.Error("Ошибка группового сохранения: %v", err)
				} else {
					flash.Notice("Изменено записей: %d.", n)
				}
				flash.Store(&this.Controller)
			}
		}
	}

	// Значения формы по умолчанию — из первой выбранной записи (для удобства);
	// к остальным применяются только явно отмеченные поля.
	var rec models.StorageVolumes
	if err := o.QueryTable("storage_volumes").Filter("Id", ids[0]).One(&rec); err == nil {
		this.Data["SV"] = rec
	} else {
		this.Data["SV"] = models.StorageVolumes{}
	}
}
