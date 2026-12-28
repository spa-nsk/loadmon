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

// ITSystemTagDetailRow — строка детальной расшифровки
// «сервер → тег → ИТ-система».
type ITSystemTagDetailRow struct {
	ITSystemKey     string
	ITSystemName    string
	ObjectKind      string // vm / host
	ObjectKindLabel string
	ObjectKey       string
	ObjectName      string
	TagName         string
	CategoryName    string
	TagDescription  string
}

// ITSystemTagFilter — фильтры отчёта. Все текстовые условия проверяются
// без учёта регистра по подстроке; Tag и Category должны совпасть на одном
// и том же теге.
type ITSystemTagFilter struct {
	View        string // summary / detail
	Code        string
	Name        string
	Tag         string
	Category    string
	Object      string
	ObjectKind  string // all / vm / host (только detail)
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

// SprITSystemTags отображает отчёт «Связь ИТ систем и тэгов» и его вариант
// «Детальная расшифровка: сервер → тег → ИТ-система» (view=detail).
//
// Маршрут: /sprsrv/itsystemtags
func (this *MainController) SprITSystemTags() {
	this.activeContent("sprsrv/itsystemtags")

	view := strings.ToLower(strings.TrimSpace(this.GetString("view")))
	if view != "detail" {
		view = "summary"
	}
	filter := ITSystemTagFilter{
		View:       view,
		Code:       strings.TrimSpace(this.GetString("code")),
		Name:       strings.TrimSpace(this.GetString("name")),
		Tag:        strings.TrimSpace(this.GetString("tag")),
		Category:   strings.TrimSpace(this.GetString("category")),
		Object:     strings.TrimSpace(this.GetString("object")),
		ObjectKind: strings.TrimSpace(this.GetString("object_type")),
	}
	if view == "detail" {
		if filter.ObjectKind == "" {
			filter.ObjectKind = "all"
		}
	} else {
		filter.WithoutTags = this.GetString("without_tags") == "1"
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
	rows, details, warning := loadITSystemTagData(orm.NewOrm())

	var summaryRows []ITSystemTagRow
	var detailRows []ITSystemTagDetailRow
	total := 0
	if view == "detail" {
		detailRows = filterITSystemTagDetails(details, filter)
		total = len(detailRows)
	} else {
		summaryRows = filterITSystemTagRows(rows, filter)
		total = len(summaryRows)
	}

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
	if view == "detail" {
		qv.Set("view", "detail")
		if filter.Object != "" {
			qv.Set("object", filter.Object)
		}
		if filter.ObjectKind != "" && filter.ObjectKind != "all" {
			qv.Set("object_type", filter.ObjectKind)
		}
	} else if filter.WithoutTags {
		qv.Set("without_tags", "1")
	}
	qv.Set("pagesize", strconv.Itoa(pageSize))
	baseQuery := qv.Encode()

	cloneQuery := func() url.Values {
		c := url.Values{}
		for k, v := range qv {
			c[k] = append([]string(nil), v...)
		}
		return c
	}
	summaryQ := cloneQuery()
	summaryQ.Del("view")
	summaryQ.Del("object")
	summaryQ.Del("object_type")
	detailQ := cloneQuery()
	detailQ.Set("view", "detail")
	detailQ.Del("without_tags")

	this.Data["View"] = view
	this.Data["Filter"] = filter
	this.Data["BaseQuery"] = baseQuery
	this.Data["ExportURL"] = "/sprsrv/itsystemtags?" + baseQuery + "&export=xlsx"
	this.Data["SummaryURL"] = "/sprsrv/itsystemtags?" + summaryQ.Encode()
	this.Data["DetailURL"] = "/sprsrv/itsystemtags?" + detailQ.Encode()
	this.Data["Warning"] = warning

	if view == "detail" {
		this.Data["DetailObjects"] = countITSystemTagDetailObjects(detailRows)
		this.Data["DetailSystems"] = countITSystemTagDetailSystems(detailRows)
	} else {
		this.Data["HasTags"] = countITSystemTagRows(summaryRows, true)
		this.Data["WithoutTagsCount"] = countITSystemTagRows(summaryRows, false)
	}

	if export {
		if total == 0 {
			flash.Notice("Нет строк для экспорта по выбранным фильтрам.")
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemtags?"+baseQuery, 302)
			return
		}
		if view == "detail" {
			header, data := itSystemTagDetailExportTable(detailRows)
			this.exportTableFile(header, data, true, "itsystemtags-detail", "Детальная расшифровка", flash)
		} else {
			header, data := itSystemTagExportTable(summaryRows)
			this.exportTableFile(header, data, true, "itsystemtags", "Связь ИТ систем и тэгов", flash)
		}
		return
	}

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

	if view == "detail" {
		this.Data["DetailRows"] = detailRows[offset:end]
	} else {
		this.Data["Rows"] = summaryRows[offset:end]
	}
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

// SprITSystemTagsRelated — детальная расшифровка «сервер → тег → ИТ-система»
// с учётом связанных ИТ систем сервера (ServerITSystems, GroupFlag=false) и
// ИТ систем, входящих в связанные группы (ServerITSystems.GroupFlag=true +
// ITSystemGroupMembers). Базовая ИТ система сервера также учитывается.
//
// Маршрут: /sprsrv/itsystemtagsrelated
func (this *MainController) SprITSystemTagsRelated() {
	this.activeContent("sprsrv/itsystemtagsrelated")
	filter := ITSystemTagFilter{
		View:       "detail",
		Code:       strings.TrimSpace(this.GetString("code")),
		Name:       strings.TrimSpace(this.GetString("name")),
		Tag:        strings.TrimSpace(this.GetString("tag")),
		Category:   strings.TrimSpace(this.GetString("category")),
		Object:     strings.TrimSpace(this.GetString("object")),
		ObjectKind: strings.TrimSpace(this.GetString("object_type")),
	}
	if filter.ObjectKind == "" {
		filter.ObjectKind = "all"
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
	_, details, warning := loadITSystemTagDataWithRelated(orm.NewOrm())
	detailRows := filterITSystemTagDetails(details, filter)
	total := len(detailRows)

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
	if filter.Object != "" {
		qv.Set("object", filter.Object)
	}
	if filter.ObjectKind != "" && filter.ObjectKind != "all" {
		qv.Set("object_type", filter.ObjectKind)
	}
	qv.Set("pagesize", strconv.Itoa(pageSize))
	baseQuery := qv.Encode()

	this.Data["Filter"] = filter
	this.Data["BaseQuery"] = baseQuery
	this.Data["ExportURL"] = "/sprsrv/itsystemtagsrelated?" + baseQuery + "&export=xlsx"
	this.Data["Warning"] = warning
	this.Data["DetailObjects"] = countITSystemTagDetailObjects(detailRows)
	this.Data["DetailSystems"] = countITSystemTagDetailSystems(detailRows)

	if export {
		if total == 0 {
			flash.Notice("Нет строк для экспорта по выбранным фильтрам.")
			flash.Store(&this.Controller)
			this.Redirect("/sprsrv/itsystemtagsrelated?"+baseQuery, 302)
			return
		}
		header, data := itSystemTagDetailExportTable(detailRows)
		this.exportTableFile(header, data, true, "itsystemtags-related-detail", "Связанные ИТ системы", flash)
		return
	}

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
	this.Data["DetailRows"] = detailRows[offset:end]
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

// loadITSystemTagData собирает сводные строки и детальную расшифровку отчёта:
//   - справочник ИТ-систем (код и наименование) — из локального справочника
//     itsystem, загруженного из Jira; если его нет — из ключей карточек серверов;
//   - привязка ВМ/хоста к ИТ-системе — по активным ServerSprRecords;
//   - теги ВМ и хостов — из памяти metrics_grpc (gRPC), не из vmware_tags.
func loadITSystemTagData(o orm.Ormer) ([]ITSystemTagRow, []ITSystemTagDetailRow, string) {
	return loadITSystemTagDataMode(o, false)
}

// loadITSystemTagDataWithRelated — вариант детальной расшифровки, в котором
// учитываются связанные ИТ системы сервера (ServerITSystems, GroupFlag=false)
// и ИТ системы, входящие в связанные группы (ServerITSystems.GroupFlag=true +
// ITSystemGroupMembers). Основная ИТ система сервера также учитывается.
func loadITSystemTagDataWithRelated(o orm.Ormer) ([]ITSystemTagRow, []ITSystemTagDetailRow, string) {
	return loadITSystemTagDataMode(o, true)
}

func loadITSystemTagDataMode(o orm.Ormer, withRelated bool) ([]ITSystemTagRow, []ITSystemTagDetailRow, string) {
	catalog := itsystem.ImportITSystemSpr()
	names := make(map[string]string, len(catalog))
	accums := make(map[string]*itSystemTagAccum)
	taggedObjects := make([]itSystemTaggedObject, 0)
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
	sprsQS := models.ServerSprQS(o).Filter("Active", 1)
	if !withRelated {
		sprsQS = sprsQS.Exclude("ITSystemKey", "")
	}
	_, err := sprsQS.All(&sprs, "Id", "Type", "Name", "NameFQDN", "Vcenter", "Datacenter", "Cluster",
		"ITSystemKey", "VMSprId", "SerialNumber", "Active", "Stat")
	if err != nil {
		return sortedITSystemTagRows(accums), nil, "Ошибка чтения активных карточек серверов: " + err.Error()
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

	// Системы сервера с учётом связанных ИТ систем и групп (только для
	// нового отчёта; базовый отчёт по-прежнему использует только основную
	// ITSystemKey карточки сервера).
	var serverSystems map[int64]map[string]bool
	if withRelated {
		serverSystems = make(map[int64]map[string]bool)
		addServerSystem := func(serverID int64, key string) {
			key = strings.TrimSpace(key)
			if serverID <= 0 || key == "" {
				return
			}
			if serverSystems[serverID] == nil {
				serverSystems[serverID] = map[string]bool{}
			}
			serverSystems[serverID][key] = true
		}
		for i := range sprs {
			addServerSystem(sprs[i].Id, sprs[i].ITSystemKey)
		}

		serverIDs := make([]int64, 0, len(sprs))
		for i := range sprs {
			serverIDs = append(serverIDs, sprs[i].Id)
		}
		var links []models.ServerITSystems
		if len(serverIDs) > 0 {
			_, _ = o.QueryTable(new(models.ServerITSystems)).Filter("ServerId__in", serverIDs).All(&links)
		}
		needGroups := false
		for i := range links {
			if links[i].GroupFlag {
				needGroups = true
				break
			}
		}
		groupIDByKey := map[string]int64{}
		membersByGroupID := map[int64][]string{}
		if needGroups {
			var groups []models.ITSystemGroups
			_, _ = o.QueryTable(new(models.ITSystemGroups)).All(&groups)
			for i := range groups {
				groupIDByKey[groups[i].ITSystemGroupKey] = groups[i].Id
			}
			var members []models.ITSystemGroupMembers
			_, _ = o.QueryTable(new(models.ITSystemGroupMembers)).All(&members)
			for i := range members {
				membersByGroupID[members[i].ITSystemGroupId] = append(membersByGroupID[members[i].ITSystemGroupId], members[i].ITSystemKey)
			}
		}
		for i := range links {
			l := &links[i]
			if l.GroupFlag {
				if gid, ok := groupIDByKey[strings.TrimSpace(l.ITSystemKey)]; ok {
					for _, memberKey := range membersByGroupID[gid] {
						addServerSystem(l.ServerId, memberKey)
					}
				}
				continue
			}
			addServerSystem(l.ServerId, l.ITSystemKey)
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
		var systems []string
		if withRelated {
			for sysKey := range serverSystems[s.Id] {
				systems = append(systems, sysKey)
			}
		} else if sysKey := strings.TrimSpace(s.ITSystemKey); sysKey != "" {
			systems = []string{sysKey}
		}
		if len(systems) == 0 {
			continue
		}
		for _, sysKey := range systems {
			sysKey = strings.TrimSpace(sysKey)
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
				taggedObjects = append(taggedObjects, obj)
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
			taggedObjects = append(taggedObjects, obj)
			addITSystemTagObject(accums, obj)
		}
	}

	details := buildITSystemTagDetails(taggedObjects, accums)
	if len(warnings) > 0 {
		return sortedITSystemTagRows(accums), details, strings.Join(warnings, " ")
	}
	return sortedITSystemTagRows(accums), details, ""
}

// filterITSystemTagDetails применяет фильтры к детальной расшифровке.
func filterITSystemTagDetails(rows []ITSystemTagDetailRow, f ITSystemTagFilter) []ITSystemTagDetailRow {
	out := make([]ITSystemTagDetailRow, 0, len(rows))
	if f.WithoutTags {
		return out
	}
	for i := range rows {
		r := rows[i]
		if f.Code != "" && !containsFold(r.ITSystemKey, f.Code) {
			continue
		}
		if f.Name != "" && !containsFold(r.ITSystemName, f.Name) {
			continue
		}
		if f.Object != "" && !containsFold(r.ObjectName, f.Object) && !containsFold(r.ObjectKey, f.Object) {
			continue
		}
		if f.ObjectKind != "" && f.ObjectKind != "all" && r.ObjectKind != f.ObjectKind {
			continue
		}
		if f.Tag != "" && !containsFold(r.TagName, f.Tag) {
			continue
		}
		if f.Category != "" && !containsFold(r.CategoryName, f.Category) {
			continue
		}
		out = append(out, r)
	}
	return out
}

func itSystemTagDetailExportTable(rows []ITSystemTagDetailRow) ([]string, [][]string) {
	header := []string{"Сервер/объект", "Тип объекта", "Тег", "Категория тега", "Описание тега", "Код ИТ системы", "Наименование ИТ системы"}
	data := make([][]string, 0, len(rows))
	for i := range rows {
		r := rows[i]
		category := r.CategoryName
		if category == "" {
			category = "—"
		}
		description := r.TagDescription
		if description == "" {
			description = "—"
		}
		data = append(data, []string{r.ObjectName, r.ObjectKindLabel, r.TagName, category, description, r.ITSystemKey, r.ITSystemName})
	}
	return header, data
}

func countITSystemTagDetailObjects(rows []ITSystemTagDetailRow) int {
	seen := map[string]bool{}
	for i := range rows {
		key := rows[i].ObjectKind + ":" + rows[i].ObjectKey
		if rows[i].ObjectKey == "" {
			key = rows[i].ObjectKind + ":" + rows[i].ObjectName
		}
		seen[key] = true
	}
	return len(seen)
}

func countITSystemTagDetailSystems(rows []ITSystemTagDetailRow) int {
	seen := map[string]bool{}
	for i := range rows {
		seen[rows[i].ITSystemKey] = true
	}
	return len(seen)
}

func itSystemObjectKindLabel(kind string) string {
	switch kind {
	case "vm":
		return "ВМ"
	case "host":
		return "хост"
	default:
		return kind
	}
}

func itSystemTagIdentity(t vsphere.TagInfo) string {
	if id := strings.TrimSpace(t.ID); id != "" {
		return id
	}
	return strings.TrimSpace(t.Name) + "\x00" + strings.TrimSpace(t.CategoryID) + "\x00" + strings.TrimSpace(t.CategoryName)
}

// buildITSystemTagDetails строит строки «сервер → тег → ИТ-система» из тех же
// объектов и привязок, что и сводка. Показываются только объекты с тегами.
func buildITSystemTagDetails(objs []itSystemTaggedObject, accums map[string]*itSystemTagAccum) []ITSystemTagDetailRow {
	out := make([]ITSystemTagDetailRow, 0)
	seen := map[string]bool{}
	for i := range objs {
		obj := objs[i]
		if len(obj.Tags) == 0 {
			continue
		}
		// Уникальные теги объекта (одна строка на тег).
		uniqueTags := make([]vsphere.TagInfo, 0, len(obj.Tags))
		seenTags := map[string]bool{}
		for _, t := range obj.Tags {
			if strings.TrimSpace(t.Name) == "" {
				continue
			}
			tagKey := itSystemTagIdentity(t)
			if seenTags[tagKey] {
				continue
			}
			seenTags[tagKey] = true
			uniqueTags = append(uniqueTags, t)
		}
		for sysKey := range obj.System {
			a := accums[sysKey]
			if a == nil {
				continue
			}
			for _, t := range uniqueTags {
				key := sysKey + "\x00" + obj.Kind + "\x00" + obj.Key + "\x00" + itSystemTagIdentity(t)
				if seen[key] {
					continue
				}
				seen[key] = true
				out = append(out, ITSystemTagDetailRow{
					ITSystemKey:     sysKey,
					ITSystemName:    a.row.Name,
					ObjectKind:      obj.Kind,
					ObjectKindLabel: itSystemObjectKindLabel(obj.Kind),
					ObjectKey:       obj.Key,
					ObjectName:      obj.Name,
					TagName:         strings.TrimSpace(t.Name),
					CategoryName:    strings.TrimSpace(t.CategoryName),
					TagDescription:  strings.TrimSpace(t.Description),
				})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ki := strings.ToLower(out[i].ITSystemKey)
		kj := strings.ToLower(out[j].ITSystemKey)
		if ki != kj {
			return ki < kj
		}
		ni := strings.ToLower(out[i].ObjectName)
		nj := strings.ToLower(out[j].ObjectName)
		if ni != nj {
			return ni < nj
		}
		ci := strings.ToLower(out[i].CategoryName)
		cj := strings.ToLower(out[j].CategoryName)
		if ci != cj {
			return ci < cj
		}
		ti := strings.ToLower(out[i].TagName)
		tj := strings.ToLower(out[j].TagName)
		if ti != tj {
			return ti < tj
		}
		return out[i].TagName < out[j].TagName
	})
	return out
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
			key := itSystemTagIdentity(t)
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
