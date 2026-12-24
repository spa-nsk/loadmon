package controllers

import (
	"context"
	"log"
	"time"

	"loadmon/itilliumimport"
	"loadmon/models"

	beego "github.com/beego/beego/v2/server/web"
)

// AdminCheckItiliumLocations — проверка через getCU Итилиум полей
// «Местоположение» (where) и «Размещение» (linksUnit) для всех классов
// оборудования, которые участвуют в импорте. Доступ только Priv==3.
//
// Маршрут: /admin/checkitiliumlocations
func (this *MainController) AdminCheckItiliumLocations() {
	sess := this.GetSession("loadmon")
	m := sess.(models.LoadFilter).Map
	priv, _ := m["privilage"].(int)
	if priv != 3 {
		this.Redirect("/sprsrv/view2/all/0", 302)
		return
	}

	this.activeContent("admin/checkitiliumlocations")
	flash := beego.NewFlash()
	RegisterRequest(this, LogTypeAdminAction)

	showAll := this.GetString("showall") == "1"
	run := this.GetString("run") == "1"
	this.Data["Run"] = run
	this.Data["ShowAll"] = showAll
	this.Data["Classes"] = itilliumimport.CULocationCheckClasses()

	if run {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		res, err := itilliumimport.CheckCULocations(ctx)
		if err != nil {
			log.Printf("AdminCheckItiliumLocations: %v", err)
			flash.Error("Не удалось выполнить проверку через Итилиум API: %v", err)
		} else {
			this.Data["Result"] = res
			rows := make([]itilliumimport.CULocationCheckRow, 0, len(res.Rows))
			for _, row := range res.Rows {
				if showAll || len(row.Errors) > 0 || len(row.Warnings) > 0 {
					rows = append(rows, row)
				}
			}
			this.Data["Rows"] = rows
			this.Data["ShownRows"] = len(rows)
		}
	}
	flash.Store(&this.Controller)
}
