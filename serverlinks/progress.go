package serverlinks

import "sync"

// Результаты обработки одной строки файла (см. RowResult.Status).
const (
	// StatusUpdated - поля карточки изменены и сохранены в БД.
	StatusUpdated = "updated"
	// StatusPreview - изменения есть, но импорт запущен в режиме проверки
	// ("без сохранения"), в БД ничего не записано.
	StatusPreview = "preview"
	// StatusUnchanged - карточка уже в таком состоянии, менять нечего
	// (повторный запуск того же файла идемпотентен).
	StatusUnchanged = "unchanged"
	// StatusSkipped - строку не удалось применить: пустое имя/код, сервер не
	// найден или найден неоднозначно, ошибка чтения/записи БД. Текст причины -
	// в RowResult.Message.
	StatusSkipped = "skipped"
)

// RowResult - итог обработки одной строки листа "1 + 1" для страницы импорта
// (таблица результата) и для отладки по логам.
type RowResult struct {
	Row         int      `json:"row"`                    // номер строки в Excel
	Label       string   `json:"label"`                  // значение колонки "Label"
	ITSystemID  string   `json:"cmdb_id"`                // значение колонки "CMDB ID"
	ServerName  string   `json:"server_name,omitempty"`  // имя найденной карточки (нескольких - через "; ")
	ServerId    int64    `json:"server_id,omitempty"`    // Id, если карточка одна
	ServerCount int      `json:"server_count,omitempty"` // сколько карточек обновлено (ВМ с одинаковым именем в разных кластерах)
	MatchField  string   `json:"match_field,omitempty"`  // по какому полю нашли: Name / NameFQDN
	ITSystemOK  bool     `json:"itsystem_ok"`            // код найден в справочнике ИТ-систем (Jira)
	Status      string   `json:"status"`
	Changed     []string `json:"changed,omitempty"` // человекочитаемые названия изменённых полей
	Message     string   `json:"message,omitempty"`

	// dbErr - не сериализуется: сигнал вызывающему коду, что строку не
	// удалось записать в БД (нужен, чтобы откатить пачку и повторить её в
	// автокоммите, см. applyBatch в import.go).
	dbErr error
}

// Progress - состояние одного запущенного в фоне импорта связей серверов с
// ИТ системами. Разбор и запись идут в отдельной горутине, HTTP-страница
// опрашивает состояние через AJAX (см. controllers/adminimportserversystems.go),
// поэтому все поля читаются/пишутся только под мьютексом, а наружу отдаётся
// неизменяемый Snapshot.
type Progress struct {
	mu sync.Mutex

	jobID string // идентификатор задания (имя загруженного файла) - для выгрузки отчёта

	fileRows  int // всего строк файла, дошедших до обработки (знаменатель процента)
	processed int // сколько строк уже обработано (после addRow == сумма всех счётчиков)

	updated   int // сохранено изменений в БД
	preview   int // изменений было бы N (режим проверки, без сохранения)
	unchanged int // менять нечего
	skipped   int // пропущено/ошибка

	apply bool // режим: true - писать в БД, false - только проверка

	// currentRow/currentLabel - строка, которая обрабатывается прямо сейчас:
	// показываются на странице, чтобы было видно, что задание живо, даже если
	// между строками проходит заметное время (например, запрос к Jira).
	currentRow   int
	currentLabel string

	// attrTotal/attrDone - ход предзагрузки атрибутов ИТ-систем из Jira
	// (до начала обработки строк) - отдельный счётчик, чтобы первая фаза тоже
	// была видна на индикаторе.
	attrTotal int
	attrDone  int

	// jiraOff - в этом запуске атрибуты ИТ-систем перестали запрашиваться
	// (Jira не отвечает) - страница показывает предупреждение.
	jiraOff     bool
	jiraOffText string

	// catalogEmpty - локальный справочник ИТ-систем пуст (Jira ещё не
	// загрузилась после перезапуска или недоступна): импорт перенесёт только
	// коды ИТ-систем, без зависимых полей.
	catalogEmpty bool

	done bool
	err  string

	rows []RowResult
}

// SnapshotRowLimit - сколько строк результата отдаётся странице в JSON.
// Для очень больших выгрузок полный список в браузер не нужен (и может
// заметно весить) - отдаётся ограниченное число строк и флаг обрезки.
const SnapshotRowLimit = 1000

// ProgressSnapshot - неизменяемый снимок Progress для отдачи в JSON
// (см. admin/importserversystems.tpl).
type ProgressSnapshot struct {
	FileRows     int         `json:"file_rows"`
	Processed    int         `json:"processed"`
	Updated      int         `json:"updated"`
	Preview      int         `json:"preview"`
	Unchanged    int         `json:"unchanged"`
	Skipped      int         `json:"skipped"`
	Apply        bool        `json:"apply"`
	CurrentRow   int         `json:"current_row,omitempty"`
	CurrentLabel string      `json:"current_label,omitempty"`
	AttrsTotal   int         `json:"attrs_total,omitempty"`
	AttrsDone    int         `json:"attrs_done,omitempty"`
	JiraOff      bool        `json:"jira_off,omitempty"`
	JiraOffText  string      `json:"jira_off_text,omitempty"`
	CatalogEmpty bool        `json:"catalog_empty,omitempty"`
	Done         bool        `json:"done"`
	Err          string      `json:"err,omitempty"`
	Percent      float64     `json:"percent"`
	Rows         []RowResult `json:"rows,omitempty"`
	Truncated    bool        `json:"truncated,omitempty"`
}

// jobs - реестр запущенных импортов по идентификатору задания (имя
// сохранённого файла, уникальное из-за временной метки в имени). Хранится в
// памяти процесса: при перезапуске сервера прогресс теряется вместе с самим
// импортом, что для административной утилиты ожидаемо.
var (
	jobsMu sync.Mutex
	jobs   = map[string]*Progress{}
)

// newJob регистрирует новое задание импорта под ключом jobId.
func newJob(jobId string, apply bool) *Progress {
	p := &Progress{apply: apply, jobID: jobId}
	jobsMu.Lock()
	jobs[jobId] = p
	jobsMu.Unlock()
	return p
}

// GetJob возвращает задание импорта по jobId и признак, что оно известно -
// используется HTTP-хендлером опроса прогресса.
func GetJob(jobId string) (*Progress, bool) {
	jobsMu.Lock()
	p, ok := jobs[jobId]
	jobsMu.Unlock()
	return p, ok
}

func (p *Progress) setFileRows(n int) {
	p.mu.Lock()
	p.fileRows = n
	p.mu.Unlock()
}

// setCurrent отмечает строку, которая обрабатывается прямо сейчас.
func (p *Progress) setCurrent(row int, label string) {
	p.mu.Lock()
	p.currentRow = row
	p.currentLabel = label
	p.mu.Unlock()
}

// setJiraOff фиксирует, что атрибуты ИТ-систем больше не запрашиваются
// (Jira недоступна) - показывается предупреждением на странице.
func (p *Progress) setJiraOff(text string) {
	p.mu.Lock()
	p.jiraOff = true
	p.jiraOffText = text
	p.mu.Unlock()
}

// setCatalogEmpty отмечает, что справочник ИТ-систем пуст (страница
// показывает предупреждение: переносятся только коды ИТ-систем).
func (p *Progress) setCatalogEmpty(empty bool) {
	p.mu.Lock()
	p.catalogEmpty = empty
	p.mu.Unlock()
}

// setAttrTotal задаёт общее число ИТ-систем, для которых грузятся атрибуты// (фаза предзагрузки перед обработкой строк).
func (p *Progress) setAttrTotal(n int) {
	p.mu.Lock()
	p.attrTotal = n
	p.attrDone = 0
	p.mu.Unlock()
}

// setAttrProgress отмечает, что атрибуты ещё одной ИТ-системы получены
// (успешно или с ошибкой) - двигает индикатор фазы предзагрузки.
func (p *Progress) setAttrProgress(done int) {
	p.mu.Lock()
	p.attrDone = done
	p.mu.Unlock()
}

// addRow фиксирует итог строки: результат для отчёта и счётчики. processed
// увеличивается здесь же - чтобы «обработано» всегда равнялось сумме
// счётчиков по статусам и не отличалось от них на строку «в работе».
func (p *Progress) addRow(r RowResult) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.processed++
	p.rows = append(p.rows, r)
	switch r.Status {
	case StatusUpdated:
		p.updated++
	case StatusPreview:
		p.preview++
	case StatusUnchanged:
		p.unchanged++
	default:
		p.skipped++
	}
}

// finish помечает задание завершённым, опционально с общей ошибкой (файл не
// прочитан/нет БД - импорт не смог начаться).
func (p *Progress) finish(errText string) {
	p.mu.Lock()
	p.done = true
	p.err = errText
	p.mu.Unlock()
}

// Snapshot возвращает текущее состояние задания. Percent считается по
// processed/fileRows, чтобы строки с ошибками тоже двигали индикатор; если
// fileRows == 0 (ошибка разбора ещё до цикла), при done == true процент
// принудительно 100, чтобы индикатор не висел на нуле.
//
// Rows попадают в снимок только при done == true и ограничены
// SnapshotRowLimit - опрос раз в секунду не должен каждый раз тащить в
// браузер весь список обработанных строк.
func (p *Progress) Snapshot() ProgressSnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()

	percent := 0.0
	totalUnits := p.fileRows + p.attrTotal
	doneUnits := p.processed + p.attrDone
	switch {
	case totalUnits > 0:
		percent = float64(doneUnits) * 100 / float64(totalUnits)
		if percent > 100 {
			percent = 100
		}
	case p.done:
		percent = 100
	}

	snap := ProgressSnapshot{
		FileRows:     p.fileRows,
		Processed:    p.processed,
		Updated:      p.updated,
		Preview:      p.preview,
		Unchanged:    p.unchanged,
		Skipped:      p.skipped,
		Apply:        p.apply,
		CurrentRow:   p.currentRow,
		CurrentLabel: p.currentLabel,
		AttrsTotal:   p.attrTotal,
		AttrsDone:    p.attrDone,
		JiraOff:      p.jiraOff,
		JiraOffText:  p.jiraOffText,
		CatalogEmpty: p.catalogEmpty,
		Done:         p.done,
		Err:          p.err,
		Percent:      percent,
	}
	if p.done {
		// В отчёт попадают в первую очередь ПРОБЛЕМНЫЕ строки (пропуски и
		// ошибки) - именно их администратору нужно разбирать, а на файле в
		// 6475 строк в лимит 1000 попадут все пропуски и лишь часть успешных.
		rows := make([]RowResult, 0, SnapshotRowLimit)
		for _, r := range p.rows {
			if r.Status == StatusSkipped && len(rows) < SnapshotRowLimit {
				rows = append(rows, r)
			}
		}
		for _, r := range p.rows {
			if r.Status != StatusSkipped && len(rows) < SnapshotRowLimit {
				rows = append(rows, r)
			}
		}
		snap.Rows = rows
		snap.Truncated = len(p.rows) > len(rows)
	}
	return snap
}
