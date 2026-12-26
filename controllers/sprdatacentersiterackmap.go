package controllers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"strconv"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"

	"loadmon/config"
	"loadmon/models"
)

// rackMapSaveRequest — тело POST-запроса сохранения плана.
type rackMapSaveRequest struct {
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	EntranceX float64 `json:"entranceX"`
	EntranceY float64 `json:"entranceY"`
	Racks     []struct {
		Id  int64   `json:"id"`
		X   float64 `json:"x"`
		Y   float64 `json:"y"`
		Rot int     `json:"rot"`
	} `json:"racks"`
}

const (
	rackMapDefaultWidth  = 40
	rackMapDefaultHeight = 24
	rackMapMinSize       = 1
	rackMapMaxSize       = 10000
)

// SprDatacenterSiteRackMap — редактор размещения шкафов на площадке/ЦОД.
// Использует ТУ ЖЕ 3D-сцену, что и просмотр оборудования
// (/sprsrv/datacentersiteview/:id): полная изометрия с объёмными шкафами
// (внешний вид NetShelter: перфорированная дверь, боковые панели, верхняя
// панель с именем), но в режиме редактирования: шкафы и точка входа
// перетаскиваются мышью, позиции сохраняются в БД.
//
// Если у площадки ещё нет ни одного сохранённого шкафа, шкафы сразу
// раскладываются сеткой («первоначальное автозаполнение»), а точка входа
// ставится в центр нижней кромки; в БД это попадёт только после «Сохранить».
//
// Вызывается из контекстного меню /sprsrv/datacentersitelist.
//
// Маршрут: /sprsrv/datacentersiterackmap/:id([0-9]+)
func (this *MainController) SprDatacenterSiteRackMap() {
	idStr := this.Ctx.Input.Param(":id")
	RegisterRequest(this, LogTypeViewLoadTable)
	this.activeContent("sprsrv/datacentersiteview")

	this.Data["EditMode"] = true
	this.Data["ShowEquipFilters"] = false
	this.Data["Id"] = idStr
	this.Data["SiteName"] = ""
	this.Data["RackCount"] = 0
	this.Data["DCJSON"] = template.JS("null")
	this.Data["PowerLight"] = config.ConfigData.PowerLightMode()

	flash := beego.NewFlash()
	defer func() {
		if len(flash.Data) > 0 {
			flash.Store(&this.Controller)
		}
	}()

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		flash.Error("Некорректный идентификатор площадки: %s", idStr)
		return
	}

	o := orm.NewOrm()
	var site models.DatacenterSite
	if err := o.QueryTable(new(models.DatacenterSite)).Filter("Id", id).One(&site); err != nil {
		flash.Error("Площадка Id=%d не найдена: %v", id, err)
		return
	}
	this.Data["SiteName"] = site.Name

	var racks []models.RackCabinet
	if _, err := o.QueryTable(new(models.RackCabinet)).Filter("DatacenterSiteId", id).OrderBy("Name").All(&racks); err != nil {
		flash.Error("Шкафы не загружены: %v", err)
		return
	}
	this.Data["RackCount"] = len(racks)

	data := dcViewData{SiteId: id, SiteName: site.Name, EditMode: true, MapEnabled: true,
		Racks: make([]dcViewRack, 0, len(racks))}
	data.MapWidth, data.MapHeight = site.MapWidth, site.MapHeight
	if data.MapWidth < rackMapMinSize {
		data.MapWidth = rackMapDefaultWidth
	}
	if data.MapHeight < rackMapMinSize {
		data.MapHeight = rackMapDefaultHeight
	}
	data.EntranceX, data.EntranceY = site.EntranceX, site.EntranceY
	if data.EntranceX == 0 && data.EntranceY == 0 {
		data.EntranceX = float64(data.MapWidth) / 2
		data.EntranceY = float64(data.MapHeight) - 1
	}
	data.EntranceX = clampRackMapEdge(data.EntranceX, float64(data.MapWidth))
	data.EntranceY = clampRackMapEdge(data.EntranceY, float64(data.MapHeight))

	n := len(racks)
	// Осмысленный план: есть хотя бы один размещённый шкаф, но это не
	// ситуация «все шкафы стоят в одной и той же клетке» (старые 0;0).
	placedCount := 0
	uniqueCells := map[[2]int64]bool{}
	for _, r := range racks {
		if r.MapX >= 0 && r.MapY >= 0 {
			placedCount++
			uniqueCells[rackMapExactCoordKey(r.MapX, r.MapY)] = true
		}
	}
	anyPlaced := placedCount > 0 && !(placedCount == n && len(uniqueCells) == 1)

	// План пуст — первоначальное автозаполнение (пока не сохранено): шкафы
	// укладываются плотно друг к другу без отступов, а габариты площадки
	// ровно совпадают с габаритами группы шкафов (cols × rows клеток).
	cols, rows := 0, 0
	if !anyPlaced && n > 0 {
		cols = int(math.Ceil(math.Sqrt(float64(n))))
		if cols < 1 {
			cols = 1
		}
		rows = (n + cols - 1) / cols
		data.MapWidth, data.MapHeight = cols, rows
		data.EntranceX, data.EntranceY = float64(cols)/2, float64(rows)
		data.EditAutoFilled = true
	}
	data.MapFilled = anyPlaced

	// Для сохранения явных координат используем точный ключ (включая
	// полклетки). Для автозаполнения свободных целых клеток отдельно
	// помечаем занятые целые клетки: иначе шкаф на 0.5 мог бы быть ошибочно
	// принят за дубль шкафа на 1.0 и переставлен.
	exactOccupied := map[[2]int64]bool{}
	keepPos := make([]bool, len(racks))
	for i, r := range racks {
		if anyPlaced && r.MapX >= 0 && r.MapY >= 0 {
			key := rackMapExactCoordKey(r.MapX, r.MapY)
			if !exactOccupied[key] {
				exactOccupied[key] = true
				keepPos[i] = true
			}
		}
	}
	occupied := map[[2]int64]bool{}
	for i, r := range racks {
		if keepPos[i] {
			occupied[[2]int64{int64(math.Round(r.MapX)), int64(math.Round(r.MapY))}] = true
		}
	}
	auto := autoRackMapPositions(n, data.MapWidth, data.MapHeight, occupied)
	for i, r := range racks {
		u := int(r.UHeight)
		if u <= 0 {
			u = 42
		}
		x, y := r.MapX, r.MapY
		placed := keepPos[i]
		if !placed {
			if !anyPlaced && cols > 0 {
				x, y = float64(i%cols), float64(i/cols)
			} else {
				x, y = auto[i][0], auto[i][1]
			}
		}
		data.Racks = append(data.Racks, dcViewRack{Id: r.Id, Name: r.Name, UHeight: u,
			MapX:   clampRackMapCoord(x, float64(data.MapWidth)),
			MapY:   clampRackMapCoord(y, float64(data.MapHeight)),
			MapRot: normalizeRackMapRot(r.MapRot)})
	}

	raw, err := json.Marshal(data)
	if err != nil {
		flash.Error("Не удалось сериализовать план: %v", err)
		return
	}
	this.Data["DCJSON"] = template.JS(raw)
}

// SprDatacenterSiteRackMapSave — сохранение плана размещения шкафов (JSON).
//
// Маршрут: POST /sprsrv/datacentersiterackmapsave/:id([0-9]+)
func (this *MainController) SprDatacenterSiteRackMapSave() {
	if !this.CanEditReference() {
		this.Ctx.Output.SetStatus(403)
		this.Data["json"] = map[string]any{"ok": false,
			"error": "Недостаточно прав для изменения размещения (требуется право редактирования справочников или администратора)"}
		this.ServeJSON()
		return
	}

	idStr := this.Ctx.Input.Param(":id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		this.jsonRackMapError(400, "Некорректный идентификатор площадки: "+idStr)
		return
	}

	var req rackMapSaveRequest
	if err := json.NewDecoder(this.Ctx.Request.Body).Decode(&req); err != nil {
		this.jsonRackMapError(400, "Некорректный JSON: "+err.Error())
		return
	}
	if req.Width < rackMapMinSize || req.Width > rackMapMaxSize ||
		req.Height < rackMapMinSize || req.Height > rackMapMaxSize {
		this.jsonRackMapError(400, fmt.Sprintf("Размер площадки должен быть от %d до %d клеток", rackMapMinSize, rackMapMaxSize))
		return
	}
	req.EntranceX = clampRackMapEdge(req.EntranceX, float64(req.Width))
	req.EntranceY = clampRackMapEdge(req.EntranceY, float64(req.Height))

	o := orm.NewOrm()
	var site models.DatacenterSite
	if err := o.QueryTable(new(models.DatacenterSite)).Filter("Id", id).One(&site); err != nil {
		this.jsonRackMapError(404, fmt.Sprintf("Площадка Id=%d не найдена", id))
		return
	}

	// Принадлежность шкафов площадке: чужие/несуществующие id отклоняем.
	var racks []models.RackCabinet
	if _, err := o.QueryTable(new(models.RackCabinet)).Filter("DatacenterSiteId", id).All(&racks); err != nil {
		this.jsonRackMapError(500, "Не удалось прочитать шкафы: "+err.Error())
		return
	}
	byId := make(map[int64]*models.RackCabinet, len(racks))
	for i := range racks {
		byId[racks[i].Id] = &racks[i]
	}

	trn, err := o.Begin()
	if err != nil {
		this.jsonRackMapError(500, "Не удалось начать транзакцию: "+err.Error())
		return
	}
	rollback := func(msg string) {
		_ = trn.Rollback()
		this.jsonRackMapError(400, msg)
	}

	site.MapWidth = req.Width
	site.MapHeight = req.Height
	site.EntranceX = req.EntranceX
	site.EntranceY = req.EntranceY
	if _, err := trn.Update(&site, "MapWidth", "MapHeight", "EntranceX", "EntranceY"); err != nil {
		rollback("Не удалось сохранить площадку: " + err.Error())
		return
	}

	for _, pos := range req.Racks {
		rec, ok := byId[pos.Id]
		if !ok {
			rollback(fmt.Sprintf("Шкаф Id=%d не принадлежит площадке Id=%d", pos.Id, id))
			return
		}
		if pos.Rot%90 != 0 {
			rollback(fmt.Sprintf("Поворот шкафа Id=%d должен быть кратен 90 градусам", pos.Id))
			return
		}
		rec.MapX = clampRackMapCoord(pos.X, float64(req.Width))
		rec.MapY = clampRackMapCoord(pos.Y, float64(req.Height))
		rec.MapRot = normalizeRackMapRot(pos.Rot)
		if _, err := trn.Update(rec, "MapX", "MapY", "MapRot"); err != nil {
			rollback(fmt.Sprintf("Не удалось сохранить шкаф Id=%d: %v", rec.Id, err))
			return
		}
	}
	if err := trn.Commit(); err != nil {
		this.jsonRackMapError(500, "Не удалось зафиксировать изменения: "+err.Error())
		return
	}

	RegisterRequest(this, LogTypeEditReference)
	this.Data["json"] = map[string]any{"ok": true,
		"saved": len(req.Racks), "width": req.Width, "height": req.Height}
	this.ServeJSON()
}

// SprDatacenterSiteRackMapDelete - удаление шкафа из 3D-редактора
// размещения /sprsrv/datacentersiterackmap. Доступно только администратору;
// оборудование отвязывается тем же deleteRackCabinet, что и при удалении из
// списка шкафов.
//
// Маршрут: POST /sprsrv/datacentersiterackmapdelete/:siteId/:rackId
func (this *MainController) SprDatacenterSiteRackMapDelete() {
	if !this.CanAdmin() {
		this.jsonRackMapError(403, "Недостаточно прав. Требуются права администратора.")
		return
	}
	siteId, err := strconv.ParseInt(this.Ctx.Input.Param(":siteId"), 10, 64)
	if err != nil || siteId <= 0 {
		this.jsonRackMapError(400, "Некорректный идентификатор площадки")
		return
	}
	rackId, err := strconv.ParseInt(this.Ctx.Input.Param(":rackId"), 10, 64)
	if err != nil || rackId <= 0 {
		this.jsonRackMapError(400, "Некорректный идентификатор шкафа")
		return
	}

	o := orm.NewOrm()
	var rec models.RackCabinet
	if err := o.QueryTable(new(models.RackCabinet)).Filter("Id", rackId).One(&rec); err != nil {
		this.jsonRackMapError(404, fmt.Sprintf("Шкаф Id=%d не найден", rackId))
		return
	}
	if rec.DatacenterSiteId != siteId {
		this.jsonRackMapError(404, fmt.Sprintf("Шкаф Id=%d не принадлежит площадке Id=%d", rackId, siteId))
		return
	}

	name, unlinked, err := deleteRackCabinet(o, rackId)
	if err != nil {
		this.jsonRackMapError(500, err.Error())
		return
	}
	RegisterRequest(this, LogTypeEditReference)
	this.Data["json"] = map[string]any{"ok": true, "id": rackId, "name": name, "unlinked": unlinked}
	this.ServeJSON()
}

// jsonRackMapError отдаёт JSON-ошибку с HTTP-статусом (для fetch на странице).
func (this *MainController) jsonRackMapError(status int, msg string) {
	this.Ctx.Output.SetStatus(status)
	this.Data["json"] = map[string]any{"ok": false, "error": msg}
	this.ServeJSON()
}

// normalizeRackMapRot приводит поворот к 0/90/180/270.
func normalizeRackMapRot(v int) int {
	v %= 360
	if v < 0 {
		v += 360
	}
	return v - v%90
}

// clampRackMapEdge ограничивает координату точки входа диапазоном [0, limit]:
// полоска входа стоит на внешнем краю площадки, поэтому координата вдоль
// края может быть равна и ширине/высоте (limit), а не только limit-1.
func clampRackMapEdge(v, limit float64) float64 {
	if v < 0 {
		return 0
	}
	if v > limit {
		return limit
	}
	return v
}

// clampRackMapCoord ограничивает координату диапазоном [0, limit)
// (дробную часть сохраняем: сетка редактора допускает полклетки).
func rackMapExactCoordKey(x, y float64) [2]int64 {
	return [2]int64{int64(math.Round(x * 1000000)), int64(math.Round(y * 1000000))}
}

func clampRackMapCoord(v, limit float64) float64 {
	if v < 0 {
		return 0
	}
	max := limit - 1
	if max < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}

// autoRackMapPositions раскладывает n шкафов сеткой с отступом в 1 клетку от
// края площадки, пропуская клетки, уже занятые явно размещёнными шкафами
// (occupied). Если свободных клеток не хватает, оставшиеся шкафы получают
// последовательные позиции за пределами занятой сетки, но не накладываются
// друг на друга.
func autoRackMapPositions(n, width, height int, occupied map[[2]int64]bool) [][2]float64 {
	out := make([][2]float64, n)
	if n == 0 {
		return out
	}
	if occupied == nil {
		occupied = map[[2]int64]bool{}
	}
	cols := width - 2
	if cols < 1 {
		cols = 1
	}
	rows := height - 2
	if rows < 1 {
		rows = 1
	}
	cursor := 0
	extra := 0
	for i := 0; i < n; i++ {
		placed := false
		for cursor < cols*rows {
			x := 1 + cursor%cols
			y := 1 + (cursor/cols)%rows
			cursor++
			key := [2]int64{int64(x), int64(y)}
			if occupied[key] {
				continue
			}
			occupied[key] = true
			out[i] = [2]float64{float64(x), float64(y)}
			placed = true
			break
		}
		if !placed {
			for {
				x := 1 + extra%cols
				y := 1 + extra/cols
				extra++
				key := [2]int64{int64(x), int64(y)}
				if occupied[key] {
					continue
				}
				occupied[key] = true
				out[i] = [2]float64{float64(x), float64(y)}
				break
			}
		}
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
