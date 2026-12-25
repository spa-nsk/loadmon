package controllers

import (
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"

	"loadmon/grpcclient"
	"loadmon/itsystem"
	"loadmon/models"
	pb "loadmon/protocol"
	vsphere "loadmon/vspheremetrics"
)

// ITSystemTagInfo — тег vSphere в разрезе ИТ-системы.
type ITSystemTagInfo struct {
	Name         string
	CategoryName string
	Description  string
}

// ITSystemTagRow — строка отчёта «Связь ИТ систем и тэгов».
type ITSystemTagRow struct {
	Key         string
	Name        string
	Tags        []ITSystemTagInfo
	TagsText    string
	ObjectCount int
}

// ITSystemTagFilter — фильтры отчёта. Все текстовые условия проверяются
// без учёта регистра по подстроке; Tag и Category должны совпасть на одном
// и том же теге.
type ITSystemTagFilter struct {
	Code        string
	Name        string
	Tag         string
	Category    string
	WithoutTags bool
}

type itSystemTaggedObject struct {
	Kind   string // vm / host
	Key    string
	Name   string
	Tags   []vsphere.TagInfo
	System map[string]bool
}

type itSystemTagAccum struct {
	row     *ITSystemTagRow
	tags    map[string]ITSystemTagInfo
	objects map[string]bool
}

// SprITSystemTags отображает отчёт «Связь ИТ систем и тэгов».
//
// Маршрут: /sprsrv/itsystemtags
func (this *MainController) SprITSystemTags() {
	this.activeContent("sprsrv/itsystemtags")

	filter := ITSystemTagFilter{
		Code:        strings.TrimSpace(this.GetString("code")),
		Name:        strings.TrimSpace(this.GetString("name")),
		Tag:         strings.TrimSpace(this.GetString("tag")),
		Category:    strings.TrimSpace(this.GetString("category")),
		WithoutTags: this.GetString("without_tags") == "1",
	}
	export := this.GetString("export") == "xlsx"
	if export {
		RegisterRequest(this, LogTypeExport)
	} else {
		RegisterRequest(this, LogTypeViewReference)
	}

	pageSize := 50
	switch this.GetString("pagesize") {
	case "25":
		pageSize = 25
	case "50":
		pageSize = 50
	case "100":
		pageSize = 100
	case "200":
		pageSize = 200
	}
	page, _ := strconv.Atoi(this.GetString("page"))
	if page < 1 {
		page = 1
	}

	flash := beego.NewFlash()
	rows, warning := loadITSystemTagRows(orm.NewOrm())
	filtered := filterITSystemTagRows(rows, filter)

	// Ссылки пагинации и выгрузки должны сохранять текущие фильтры, но не
	// номер страницы: выгрузка всегда идёт по всей выборке.
	qv := url.Values{}
	if filter.Code != "" {
		qv.Set("code", filter.Code)
	}
	if filter.Name != "" {
		qv.Set("name", filter.Name)
	}
	if filter.Tag != "" {
		qv.Set("tag", filter.Tag)
	}
	if filter.Category != "" {
		qv.Set("category", filter.Category)
	}
	if filter.WithoutTags {
		qv.Set("without_tags", "1")
	}
	qv.Set("pagesize", strconv.Itoa(pageSize))
	baseQuery := qv.Encode()
	this.Data["BaseQuery"] = baseQuery
	this.Data["ExportURL"] = "/sprsrv/itsystemtags?" + baseQuery + "&export=xlsx"

	this.Data["Filter"] = filter
	this.Data["Warning"] = warning
	this.Data["HasTags"] = countITSystemTagRows(filtered, true)
	this.Data["WithoutTagsCount"] = countITSystemTagRows(filtered, false)

	if export {
		if len(filtered) == 0 {
			flash.Notice("Нет строк для экспорта по выбранным фильтрам.")
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemtags?"+baseQuery, 302)
			return
		}
		header, data := itSystemTagExportTable(filtered)
		this.exportTableFile(header, data, true, "itsystemtags", "Связь ИТ систем и тэгов", flash)
		return
	}

	total := len(filtered)
	totalPages := int((total + pageSize - 1) / pageSize)
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * pageSize
	end := offset + pageSize
	if offset > total {
		offset = total
	}
	if end > total {
		end = total
	}
	paged := filtered[offset:end]

	this.Data["Rows"] = paged
	this.Data["TotalRecords"] = total
	this.Data["Page"] = page
	this.Data["PageSize"] = pageSize
	this.Data["TotalPages"] = totalPages
	this.Data["PageFrom"] = 0
	if total > 0 {
		this.Data["PageFrom"] = offset + 1
	}
	this.Data["PageTo"] = end
}

// countITSystemTagRows считает строки с тегами (has=true) или без тегов.
func countITSystemTagRows(rows []ITSystemTagRow, has bool) int {
	n := 0
	for i := range rows {
		if (len(rows[i].Tags) > 0) == has {
			n++
		}
	}
	return n
}

// filterITSystemTagRows применяет фильтры отчёта. Порядок условий: сначала
// код/наименование/наличие тегов, затем текст тега и его категории (оба
// условия должны выполняться на одном теге).
func filterITSystemTagRows(rows []ITSystemTagRow, f ITSystemTagFilter) []ITSystemTagRow {
	out := make([]ITSystemTagRow, 0, len(rows))
	for i := range rows {
		r := rows[i]
		if f.Code != "" && !containsFold(r.Key, f.Code) {
			continue
		}
		if f.Name != "" && !containsFold(r.Name, f.Name) {
			continue
		}
		if f.WithoutTags && len(r.Tags) > 0 {
			continue
		}
		if f.Tag != "" || f.Category != "" {
			matched := false
			for _, t := range r.Tags {
				if f.Tag != "" && !containsFold(t.Name, f.Tag) {
					continue
				}
				if f.Category != "" && !containsFold(t.CategoryName, f.Category) {
					continue
				}
				matched = true
				break
			}
			if !matched {
				continue
			}
		}
		out = append(out, r)
	}
	return out
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(strings.TrimSpace(sub)))
}

func itSystemTagExportTable(rows []ITSystemTagRow) ([]string, [][]string) {
	header := []string{"Код ИТ системы", "Наименование ИТ системы", "Набор тегов", "Объектов с тегами"}
	data := make([][]string, 0, len(rows))
	for i := range rows {
		tags := rows[i].TagsText
		if tags == "" {
			tags = "—"
		}
		data = append(data, []string{
			rows[i].Key,
			rows[i].Name,
			tags,
			strconv.Itoa(rows[i].ObjectCount),
		})
	}
	return header, data
}

// loadITSystemTagRows собирает строки отчёта:
//   - справочник ИТ-систем (код и наименование) — из локального справочника
//     itsystem, загруженного из Jira; если его нет — из ключей карточек серверов;
//   - привязка ВМ/хоста к ИТ-системе — по активным ServerSprRecords;
//   - теги ВМ и хостов — из памяти metrics_grpc (gRPC), не из vmware_tags.
func loadITSystemTagRows(o orm.Ormer) ([]ITSystemTagRow, string) {
	catalog := itsystem.ImportITSystemSpr()
	names := make(map[string]string, len(catalog))
	accums := make(map[string]*itSystemTagAccum)
	getAccum := func(key, name string) *itSystemTagAccum {
		key = strings.TrimSpace(key)
		if key == "" {
			return nil
		}
		if a, ok := accums[key]; ok {
			if a.row.Name == "" || a.row.Name == key {
				if name != "" {
					a.row.Name = name
				}
			}
			return a
		}
		if name == "" {
			name = key
		}
		a := &itSystemTagAccum{
			row:     &ITSystemTagRow{Key: key, Name: name},
			tags:    map[string]ITSystemTagInfo{},
			objects: map[string]bool{},
		}
		accums[key] = a
		return a
	}
	for i := range catalog {
		key := strings.TrimSpace(catalog[i].ObjectKey)
		if key == "" {
			key = strings.TrimSpace(catalog[i].Key)
		}
		name := firstNonEmpty(strings.TrimSpace(catalog[i].Label), strings.TrimSpace(catalog[i].FullName), strings.TrimSpace(catalog[i].Name), key)
		names[key] = name
		getAccum(key, name)
	}

	var sprs []models.ServerSprRecords
	_, err := models.ServerSprQS(o).
		Filter("Active", 1).
		Exclude("ITSystemKey", "").
		All(&sprs, "Id", "Type", "Name", "NameFQDN", "Vcenter", "Datacenter", "Cluster",
			"ITSystemKey", "VMSprId", "SerialNumber", "Active", "Stat")
	if err != nil {
		return sortedITSystemTagRows(accums), "Ошибка чтения активных карточек серверов: " + err.Error()
	}

	// Ключ VM из vm_spr_record.KeyName (тот же формат, что VMPoint.KeyName).
	vmSprIds := make([]int64, 0)
	vmSprIdSet := map[int64]bool{}
	for i := range sprs {
		if sprs[i].Type == 1 && sprs[i].VMSprId > 0 && !vmSprIdSet[sprs[i].VMSprId] {
			vmSprIdSet[sprs[i].VMSprId] = true
			vmSprIds = append(vmSprIds, sprs[i].VMSprId)
		}
	}
	vmSprKey := make(map[int64]string, len(vmSprIds))
	vmSprComposite := make(map[int64]string, len(vmSprIds))
	if len(vmSprIds) > 0 {
		var vms []models.VMSprRecord
		_, _ = o.QueryTable(new(models.VMSprRecord)).Filter("Id__in", vmSprIds).
			All(&vms, "Id", "KeyName", "Vcenter", "Datacenter", "Cluster", "Vm_Name")
		for i := range vms {
			if k := normalizeITSystemTagKey(vms[i].KeyName); k != "" {
				vmSprKey[vms[i].Id] = k
			}
			vmSprComposite[vms[i].Id] = normalizeITSystemTagKey(vms[i].Vcenter, vms[i].Datacenter, vms[i].Cluster, vms[i].Vm_Name)
		}
	}

	vmKeyToSys := map[string]map[string]bool{}
	hostSerialToSys := map[string]map[string]bool{}
	hostNameToSys := map[string]map[string]bool{}
	addMap := func(m map[string]map[string]bool, key, sysKey string) {
		key = strings.TrimSpace(key)
		sysKey = strings.TrimSpace(sysKey)
		if key == "" || sysKey == "" {
			return
		}
		if m[key] == nil {
			m[key] = map[string]bool{}
		}
		m[key][sysKey] = true
	}
	for i := range sprs {
		s := &sprs[i]
		sysKey := strings.TrimSpace(s.ITSystemKey)
		if sysKey == "" {
			continue
		}
		getAccum(sysKey, names[sysKey])
		switch s.Type {
		case 1:
			if s.VMSprId > 0 {
				if k := vmSprKey[s.VMSprId]; k != "" {
					addMap(vmKeyToSys, k, sysKey)
				}
				if k := vmSprComposite[s.VMSprId]; k != "" {
					addMap(vmKeyToSys, k, sysKey)
				}
			}
			addMap(vmKeyToSys, normalizeITSystemTagKey(s.Vcenter, s.Datacenter, s.Cluster, s.Name), sysKey)
		case 2:
			if sn := strings.ToUpper(strings.TrimSpace(s.SerialNumber)); sn != "" {
				addMap(hostSerialToSys, sn, sysKey)
			}
			for _, nm := range []string{s.Name, s.NameFQDN} {
				addMap(hostNameToSys, normalizeITSystemTagKey(s.Vcenter, s.Datacenter, s.Cluster, nm), sysKey)
			}
		}
	}

	warnings := make([]string, 0, 2)
	if len(catalog) == 0 {
		warnings = append(warnings, "Справочник ИТ-систем Jira не загружен — показаны коды из карточек серверов.")
	}

	// ВМ: берём только ключи, привязанные к активным ИТ-системам, и запрашиваем
	// у metrics_grpc поток VMPointShort — без Perf/дисков/снапшотов.
	if len(vmKeyToSys) > 0 {
		allKeys := grpcclient.LoadVMListKeys("all", "all", "all", "all")
		keyRecs := make([]*pb.VMKeyRec, 0, len(vmKeyToSys))
		seen := map[string]bool{}
		for _, k := range allKeys {
			if k == nil {
				continue
			}
			nk := normalizeITSystemTagKey(k.Key)
			if len(vmKeyToSys[nk]) == 0 || seen[nk] {
				continue
			}
			seen[nk] = true
			keyRecs = append(keyRecs, &pb.VMKeyRec{Key: k.Key, VMName: k.VMName})
		}
		if len(keyRecs) > 0 {
			vms := grpcclient.LoadVMShortByKeyRecs(keyRecs)
			for i := range vms {
				vm := vms[i]
				systems := vmKeyToSys[normalizeITSystemTagKey(vm.KeyName)]
				if len(systems) == 0 {
					continue
				}
				obj := itSystemTaggedObject{
					Kind: "vm", Key: normalizeITSystemTagKey(vm.KeyName),
					Name: vm.Name, Tags: vm.Tags, System: systems,
				}
				addITSystemTagObject(accums, obj)
			}
			if len(vms) < len(keyRecs) {
				warnings = append(warnings, "Часть тегов ВМ не получена из памяти metrics_grpc.")
			}
		} else if len(allKeys) == 0 {
			warnings = append(warnings, "Нет данных ВМ из памяти metrics_grpc.")
		}
	}

	// Хосты: их немного, полный HostFull содержит теги и не требует отдельного
	// нового RPC. Сопоставляем по серийному номеру и по ключу
	// vCenter/Датацентр/Кластер/Имя (с учётом FQDN).
	if len(hostSerialToSys) > 0 || len(hostNameToSys) > 0 {
		hosts := grpcclient.LoadHostListFull("all", "all", "all", "all")
		for i := range hosts {
			h := hosts[i]
			if h == nil {
				continue
			}
			systems := map[string]bool{}
			if sn := strings.ToUpper(strings.TrimSpace(h.SerialNumber)); sn != "" {
				for k := range hostSerialToSys[sn] {
					systems[k] = true
				}
			}
			for k := range hostNameToSys[normalizeITSystemTagKey(h.Vcenter, h.Datacenter, h.Cluster, h.Name)] {
				systems[k] = true
			}
			if len(systems) == 0 {
				continue
			}
			obj := itSystemTaggedObject{
				Kind: "host", Key: normalizeITSystemTagKey(h.KeyName),
				Name: h.Name, Tags: h.Tags, System: systems,
			}
			addITSystemTagObject(accums, obj)
		}
	}

	if len(warnings) > 0 {
		return sortedITSystemTagRows(accums), strings.Join(warnings, " ")
	}
	return sortedITSystemTagRows(accums), ""
}

func addITSystemTagObject(accums map[string]*itSystemTagAccum, obj itSystemTaggedObject) {
	if len(obj.Tags) == 0 {
		return
	}
	for sysKey := range obj.System {
		a := accums[sysKey]
		if a == nil {
			continue
		}
		if obj.Key != "" {
			a.objects[obj.Kind+":"+obj.Key] = true
		}
		for _, t := range obj.Tags {
			name := strings.TrimSpace(t.Name)
			if name == "" {
				continue
			}
			id := strings.TrimSpace(t.ID)
			key := id
			if key == "" {
				key = name + "\x00" + strings.TrimSpace(t.CategoryID) + "\x00" + strings.TrimSpace(t.CategoryName)
			}
			if _, ok := a.tags[key]; !ok {
				a.tags[key] = ITSystemTagInfo{
					Name:         name,
					CategoryName: strings.TrimSpace(t.CategoryName),
					Description:  strings.TrimSpace(t.Description),
				}
			}
		}
	}
}

func sortedITSystemTagRows(accums map[string]*itSystemTagAccum) []ITSystemTagRow {
	rows := make([]ITSystemTagRow, 0, len(accums))
	for _, a := range accums {
		tags := make([]ITSystemTagInfo, 0, len(a.tags))
		for _, t := range a.tags {
			tags = append(tags, t)
		}
		sort.Slice(tags, func(i, j int) bool {
			ci := strings.ToLower(tags[i].CategoryName)
			cj := strings.ToLower(tags[j].CategoryName)
			if ci != cj {
				return ci < cj
			}
			ni := strings.ToLower(tags[i].Name)
			nj := strings.ToLower(tags[j].Name)
			if ni != nj {
				return ni < nj
			}
			return tags[i].Name < tags[j].Name
		})
		names := make([]string, 0, len(tags))
		for _, t := range tags {
			names = append(names, t.Name)
		}
		a.row.Tags = tags
		a.row.TagsText = strings.Join(names, ", ")
		a.row.ObjectCount = len(a.objects)
		rows = append(rows, *a.row)
	}
	sort.Slice(rows, func(i, j int) bool {
		ki := strings.ToLower(rows[i].Key)
		kj := strings.ToLower(rows[j].Key)
		if ki != kj {
			return ki < kj
		}
		return rows[i].Key < rows[j].Key
	})
	return rows
}

func normalizeITSystemTagKey(parts ...string) string {
	out := make([]string, len(parts))
	for i := range parts {
		out[i] = strings.ToLower(strings.TrimSpace(parts[i]))
	}
	return strings.Join(out, "/")
}
