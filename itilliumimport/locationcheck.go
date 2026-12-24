package itilliumimport

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"loadmon/config"
	"loadmon/itilium"
	"loadmon/locality"
	"loadmon/models"
	"loadmon/utilities"
)

// CULocationCheckClass — класс КЕ, участвующий в проверке.
type CULocationCheckClass struct {
	CUClass   int
	ClassName string
}

// CULocationCheckRow — результат проверки одной строки getCU.
type CULocationCheckRow struct {
	CUClass   int
	ClassName string
	Key       string
	Name      string
	Status    string
	Where     string
	Placement string
	Errors    []string
	Warnings  []string
	Skipped   bool
	Note      string
}

// CULocationClassSummary — итог по одному классу КЕ.
type CULocationClassSummary struct {
	CUClass          int
	ClassName        string
	Total            int
	RowsOK           int
	RowsWithErrors   int
	RowsWithWarnings int
	RowsSkipped      int
	FetchError       string
}

// CULocationCheckResult — общий результат проверки полей «Местоположение» и
// «Размещение» через getCU.
type CULocationCheckResult struct {
	GeneratedAt      time.Time
	Classes          []CULocationClassSummary
	Rows             []CULocationCheckRow
	Total            int
	RowsOK           int
	RowsWithErrors   int
	RowsWithWarnings int
	RowsSkipped      int
}

// CULocationCheckClasses возвращает все классы оборудования, которые
// используются в SyncGetCU/импорте из Итиллиум.
func CULocationCheckClasses() []CULocationCheckClass {
	out := make([]CULocationCheckClass, 0, len(syncCUClasses))
	for _, c := range syncCUClasses {
		name := itilium.CUClassName(c)
		if name == "" {
			name = fmt.Sprintf("КЕ %d", c)
		}
		out = append(out, CULocationCheckClass{CUClass: c, ClassName: name})
	}
	return out
}

// CheckCULocations запрашивает getCU по всем классам импорта и проверяет
// заполненность/согласованность полей «Местоположение» (where) и
// «Размещение» (linksUnit). Функция не изменяет БД.
func CheckCULocations(ctx context.Context) (*CULocationCheckResult, error) {
	cfg := config.ConfigData.ConfigItilium
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Login) == "" {
		return nil, fmt.Errorf("в конфигурации не заполнены ConfigItilium.BaseURL/Login")
	}
	pass := utilities.GetKeyData(strings.TrimSpace(cfg.Login))
	if pass == "" || pass == "key" {
		return nil, fmt.Errorf("пароль для Login=%q не найден (GetKeyData)", cfg.Login)
	}
	auth := strings.TrimSpace(cfg.AuthMode)
	if auth == "" {
		if strings.TrimSpace(cfg.Domain) != "" {
			auth = itilium.AuthNTLM
		} else {
			auth = itilium.AuthBasic
		}
	}
	timeout := 2 * time.Minute
	if cfg.TimeoutSec > 0 {
		timeout = time.Duration(cfg.TimeoutSec) * time.Second
	}

	// http(s)_proxy часто ломает NTLM к публикации 1С (как в SyncGetCU).
	httpKey, httpsKey := "http_proxy", "https_proxy"
	httpEnv, httpsEnv := os.Getenv(httpKey), os.Getenv(httpsKey)
	defer os.Setenv(httpKey, httpEnv)
	defer os.Setenv(httpsKey, httpsEnv)
	os.Unsetenv(httpKey)
	os.Unsetenv(httpsKey)

	client, err := itilium.NewClient(itilium.Config{
		Name: "admin-location-check", BaseURL: cfg.BaseURL, Login: cfg.Login, Password: pass,
		Domain: cfg.Domain, AuthMode: auth, APIPrefix: cfg.APIPrefix,
		Timeout: timeout, InsecureSkipVerify: cfg.InsecureSkipVerify,
	})
	if err != nil {
		return nil, fmt.Errorf("подключение к Итиллиум: %w", err)
	}

	api := client.API()
	rs := locality.NewResolver()
	cuStatus := strings.TrimSpace(cfg.CUStatus)
	if cuStatus == "" {
		cuStatus = itilium.CUStatusAll
	}

	type fetchedClass struct {
		cuClass int
		rows    []itilium.CURow
		err     error
	}
	fetched := make([]fetchedClass, 0, len(syncCUClasses))
	for _, cuClass := range syncCUClasses {
		rows, fetchErr := fetchAllCU(ctx, api, cuClass, cuStatus)
		fetched = append(fetched, fetchedClass{cuClass: cuClass, rows: rows, err: fetchErr})
	}

	// Для блейд-серверов размещение берётся из корзины: заранее собираем
	// имена корзин (КЕ 159), чтобы проверить ссылку Bucket у КЕ 142.
	enclosureNames := map[string]bool{}
	enclosuresKnown := false
	for _, fc := range fetched {
		if fc.cuClass != itilium.CUClassBladeEnclosures || fc.err != nil {
			continue
		}
		enclosuresKnown = true
		for _, row := range fc.rows {
			if name := cuTrim(row.Name); name != "" {
				enclosureNames[name] = true
			}
		}
	}

	res := &CULocationCheckResult{GeneratedAt: time.Now().Local()}
	for _, fc := range fetched {
		cuClass := fc.cuClass
		cs := CULocationClassSummary{CUClass: cuClass, ClassName: itilium.CUClassName(cuClass)}
		if cs.ClassName == "" {
			cs.ClassName = fmt.Sprintf("КЕ %d", cuClass)
		}
		if fc.err != nil {
			cs.FetchError = fc.err.Error()
			res.Classes = append(res.Classes, cs)
			continue
		}
		for _, row := range fc.rows {
			rr := analyzeCULocationRow(cuClass, row, rs)
			if cuClass == itilium.CUClassBlades {
				rr = analyzeBladeLocationRow(row, enclosureNames, enclosuresKnown)
			}
			rr.ClassName = cs.ClassName
			res.Rows = append(res.Rows, rr)
			cs.Total++
			switch {
			case rr.Skipped:
				cs.RowsSkipped++
			case len(rr.Errors) > 0:
				cs.RowsWithErrors++
			case len(rr.Warnings) > 0:
				cs.RowsWithWarnings++
			default:
				cs.RowsOK++
			}
		}
		res.Classes = append(res.Classes, cs)
	}
	for _, cs := range res.Classes {
		res.Total += cs.Total
		res.RowsOK += cs.RowsOK
		res.RowsWithErrors += cs.RowsWithErrors
		res.RowsWithWarnings += cs.RowsWithWarnings
		res.RowsSkipped += cs.RowsSkipped
	}
	return res, nil
}

func cuLocationRowKey(row itilium.CURow) string {
	key := cuTechFromRow(row)
	if key == "" {
		key = strings.TrimSpace(row.UID)
	}
	if key == "" {
		key = cuTrim(row.SN)
	}
	if key == "" {
		key = cuTrim(row.Name)
	}
	return key
}

func cuLocationRowName(row itilium.CURow) string {
	for _, v := range []string{cuTrim(row.Name), cuTrim(row.Hostname), cuTrim(row.SN), strings.TrimSpace(row.UID)} {
		if v != "" {
			return v
		}
	}
	return ""
}

func cuPosText(p *locality.Position) string {
	if p == nil {
		return ""
	}
	return p.String()
}

func cuPosError(p *locality.Position) string {
	if p == nil {
		return ""
	}
	if p.Start <= 0 || p.End <= 0 || p.End < p.Start {
		return fmt.Sprintf("некорректный диапазон юнитов %s", p.String())
	}
	return ""
}

func cuLocationParsed(where string, rs *locality.Resolver) *locality.Location {
	isLocality := func(string) bool { return false }
	if rs != nil {
		isLocality = rs.IsLocality
	}
	return locality.ParseLocation(where, isLocality)
}

// isFederalCityMatch — города федерального значения (Москва, СПб,
// Севастополь) заводятся в справочнике с отдельным кодом ОКТМО (см.
// locality/load.go:federalCities). Одноимённые записи не должны давать
// предупреждение «неоднозначно» для Москвы и других федеральных городов.
func isFederalCityMatch(m *locality.Match) bool {
	if m == nil || m.Loc == nil {
		return false
	}
	switch strings.TrimSpace(m.Loc.RegionCode) {
	case "45", "40", "67":
		return true
	default:
		return false
	}
}

func localityMatchWarning(name string, m *locality.Match) string {
	if m == nil {
		return fmt.Sprintf("населённый пункт «%s» не найден в справочнике", name)
	}
	if m.Fuzzy {
		return fmt.Sprintf("населённый пункт «%s» найден приблизительно как «%s»", name, m.Loc.Name)
	}
	if m.Candidates > 1 && !isFederalCityMatch(m) {
		return fmt.Sprintf("название населённого пункта «%s» неоднозначно (%d совпадений)", name, m.Candidates)
	}
	return ""
}

// analyzeBladeLocationRow: размещение блейд-сервера наследуется от блейд-
// корзины (КЕ 159), поля where/linksUnit самой блейд-ВМ не обязательны.
func analyzeBladeLocationRow(row itilium.CURow, enclosures map[string]bool, enclosuresKnown bool) CULocationCheckRow {
	out := CULocationCheckRow{
		CUClass:   itilium.CUClassBlades,
		Key:       cuLocationRowKey(row),
		Name:      cuLocationRowName(row),
		Status:    strings.TrimSpace(row.Status.Label),
		Where:     cuTrim(row.Where),
		Placement: cuLinksUnit(row),
	}
	if name := itilium.CUClassName(itilium.CUClassBlades); name != "" {
		out.ClassName = name
	}
	mapped, known := MapCUStatusLabel(out.Status)
	itiliumStatus := 0
	if known {
		itiliumStatus = mapped.ItiliumStatus
	} else {
		out.Warnings = append(out.Warnings, fmt.Sprintf("неизвестный статус «%s»", out.Status))
	}
	if known && itiliumStatus != models.ItiliumStatusInService {
		if out.Where == "" && out.Placement == "" {
			out.Skipped = true
			out.Note = fmt.Sprintf("статус «%s» — размещение не требуется", out.Status)
			return out
		}
	}
	bucket := parseBladeBucketName(cuTrim(row.Bucket))
	if bucket == "" {
		if known && itiliumStatus != models.ItiliumStatusInService {
			out.Skipped = true
			out.Note = fmt.Sprintf("статус «%s» — размещение не требуется", out.Status)
			return out
		}
		out.Warnings = append(out.Warnings, "не указана блейд-корзина (Bucket) — размещение не определить")
		return out
	}
	if enclosuresKnown && !enclosures[bucket] {
		out.Warnings = append(out.Warnings, fmt.Sprintf("блейд-корзина «%s» не найдена среди КЕ 159", bucket))
	}
	return out
}

// analyzeCULocationRow разбирает одну строку getCU и возвращает замечания.
// Проверяются: наличие/формат Местоположения, наличие/формат Размещения,
// совпадение шкафа и диапазона юнитов между полями, корректность диапазона.
func analyzeCULocationRow(cuClass int, row itilium.CURow, rs *locality.Resolver) CULocationCheckRow {
	out := CULocationCheckRow{
		CUClass:   cuClass,
		Key:       cuLocationRowKey(row),
		Name:      cuLocationRowName(row),
		Status:    strings.TrimSpace(row.Status.Label),
		Where:     cuTrim(row.Where),
		Placement: cuLinksUnit(row),
	}
	className := itilium.CUClassName(cuClass)
	if className == "" {
		className = fmt.Sprintf("КЕ %d", cuClass)
	}
	out.ClassName = className

	mapped, known := MapCUStatusLabel(out.Status)
	itiliumStatus := 0
	if known {
		itiliumStatus = mapped.ItiliumStatus
	} else {
		out.Warnings = append(out.Warnings, fmt.Sprintf("неизвестный статус «%s»", out.Status))
	}

	// Вне эксплуатации/служебные отметки: размещение не требуется.
	if known && locationUndefinedForCU(out.Where, itiliumStatus) {
		out.Skipped = true
		out.Note = fmt.Sprintf("статус «%s» — проверка размещения не требуется", out.Status)
		return out
	}
	if strings.HasPrefix(strings.TrimSpace(out.Where), "!") {
		out.Skipped = true
		out.Note = "служебная отметка в Местоположении — проверка размещения не требуется"
		return out
	}
	if cuWhereScrap(out.Where) {
		out.Skipped = true
		out.Note = "в Местоположении признак списания/продажи/утилизации — проверка размещения не требуется"
		return out
	}

	required := known && itiliumStatus == models.ItiliumStatusInService
	// Для статусов вне эксплуатации (включая «На складе») размещение и
	// местоположение могут отсутствовать — это нормально.
	optional := known && itiliumStatus != models.ItiliumStatusInService
	addError := func(msg string) { out.Errors = append(out.Errors, msg) }
	addWarning := func(msg string) { out.Warnings = append(out.Warnings, msg) }
	if out.Where == "" && out.Placement == "" {
		msg := "не заполнены поля «Местоположение» и «Размещение»"
		if optional {
			out.Skipped = true
			out.Note = fmt.Sprintf("статус «%s» — размещение не требуется", out.Status)
			return out
		}
		if required {
			addError(msg)
		} else {
			addWarning(msg)
		}
		return out
	}

	var loc *locality.Location
	if out.Where == "" {
		if !optional {
			msg := "не заполнено поле «Местоположение»"
			if required {
				addError(msg)
			} else {
				addWarning(msg)
			}
		}
	} else {
		loc = cuLocationParsed(out.Where, rs)
		if loc.Service {
			out.Skipped = true
			out.Note = "служебная отметка в Местоположении — проверка размещения не требуется"
			return out
		}
		if strings.TrimSpace(loc.Locality) == "" {
			addError("в «Местоположении» не удалось определить населённый пункт")
		} else if rs != nil {
			if w := localityMatchWarning(loc.Locality, rs.Find(loc.Locality)); w != "" {
				addWarning(w)
			}
		}
		if msg := cuPosError(loc.Pos); msg != "" {
			addError("в «Местоположении» " + msg)
		}
	}

	if out.Placement == "" {
		if !optional {
			addWarning("не заполнено поле «Размещение»")
			if loc != nil && (strings.TrimSpace(loc.Cabinet) != "" || loc.Pos != nil) {
				addWarning("шкаф/юниты будут взяты из «Местоположения» (fallback)")
			}
		}
		return out
	}

	var pl *locality.Placement
	var segments []storagePlacementSegment
	if cuClass == itilium.CUClassStorage {
		segments = parseStoragePlacementSegments(out.Placement)
		if len(segments) == 0 {
			pl = locality.ParsePlacement(out.Placement)
			if pl == nil || strings.TrimSpace(pl.Cabinet) == "" {
				addError("не удалось разобрать поле «Размещение» (ожидается «шкаф | начало-конец»)")
			} else {
				addWarning("в поле «Размещение» не указан диапазон юнитов")
				if msg := cuPosError(pl.Pos); msg != "" {
					addError("в «Размещении» " + msg)
				}
			}
		} else {
			for _, seg := range segments {
				pos := &locality.Position{Start: seg.StartUnitPos, End: seg.EndUnitPos}
				if msg := cuPosError(pos); msg != "" {
					addError(fmt.Sprintf("в «Размещении» шкаф %s: %s", seg.CabinetCode, msg))
				}
			}
		}
	} else {
		pl = locality.ParsePlacement(out.Placement)
		if pl == nil || strings.TrimSpace(pl.Cabinet) == "" {
			addError("не удалось разобрать поле «Размещение» (ожидается «шкаф | начало-конец»)")
		} else {
			if msg := cuPosError(pl.Pos); msg != "" {
				addError("в «Размещении» " + msg)
			}
			if pl.Pos == nil {
				addWarning("в поле «Размещение» не указаны юниты")
			}
			if len(parseStoragePlacementSegments(out.Placement)) > 1 {
				addError("в поле «Размещение» указано несколько шкафов — для этого типа импортируется одно размещение")
			}
		}
	}

	// Синхронность: шкаф и юниты из «Местоположения» должны совпадать с
	// «Размещением», если оба значения заполнены. Название ЦОД перед «/» в
	// «Размещении» (colocation) с адресом «Местоположения» не сравниваем — это
	// допустимое отличие (см. itilliumimport/site.go).
	if loc == nil {
		return out
	}
	locCab := strings.TrimSpace(loc.Cabinet)
	if cuClass == itilium.CUClassStorage && len(segments) > 0 {
		if locCab != "" {
			matched := false
			for _, seg := range segments {
				if strings.EqualFold(strings.TrimSpace(seg.CabinetCode), locCab) {
					matched = true
					if loc.Pos != nil && (loc.Pos.Start != seg.StartUnitPos || loc.Pos.End != seg.EndUnitPos) {
						addError(fmt.Sprintf("юниты в «Местоположении» (%s) не совпадают с «Размещением» (%d-%d) для шкафа %s",
							cuPosText(loc.Pos), seg.StartUnitPos, seg.EndUnitPos, seg.CabinetCode))
					}
				}
			}
			if !matched {
				addError(fmt.Sprintf("шкаф «%s» из «Местоположения» не найден в «Размещении»", locCab))
			}
		}
		return out
	}

	if pl != nil {
		plCab := strings.TrimSpace(pl.Cabinet)
		if locCab != "" && plCab != "" && !strings.EqualFold(locCab, plCab) {
			addError(fmt.Sprintf("шкаф в «Местоположении» («%s») не совпадает со шкафом в «Размещении» («%s»)", locCab, plCab))
		}
		if loc.Pos != nil && pl.Pos != nil && (loc.Pos.Start != pl.Pos.Start || loc.Pos.End != pl.Pos.End) {
			addError(fmt.Sprintf("юниты в «Местоположении» (%s) не совпадают с «Размещением» (%s)", cuPosText(loc.Pos), cuPosText(pl.Pos)))
		}
		if loc.Pos != nil && pl.Pos == nil {
			addWarning("юниты указаны в «Местоположении», но не указаны в «Размещении»")
		}
	}
	return out
}
