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
	Row        int      `json:"row"`                   // номер строки в Excel
	Label      string   `json:"label"`                 // значение колонки "Label"
	ITSystemID string   `json:"cmdb_id"`               // значение колонки "CMDB ID"
	ServerName string   `json:"server_name,omitempty"` // имя найденной карточки
	ServerId   int64    `json:"server_id,omitempty"`
	MatchField string   `json:"match_field,omitempty"` // по какому полю нашли: Name / NameFQDN
	ITSystemOK bool     `json:"itsystem_ok"`           // код найден в справочнике ИТ-систем (Jira)
	Status     string   `json:"status"`
	Changed    []string `json:"changed,omitempty"` // человекочитаемые названия изменённых полей
	Message    string   `json:"message,omitempty"`
}

// Progress - состояние одного запущенного в фоне импорта связей серверов с
// ИТ системами. Разбор и запись идут в отдельной горутине, HTTP-страница
// опрашивает состояние через AJAX (см. controllers/adminimportserversystems.go),
// поэтому все поля читаются/пишутся только под мьютексом, а наружу отдаётся
// неизменяемый Snapshot.
type Progress struct {
	mu sync.Mutex

	fileRows  int // всего строк файла, дошедших до обработки (знаменатель процента)
	processed int // сколько строк уже прошло цикл (успех/пропуск/ошибка)

	updated   int // сохранено изменений в БД
	preview   int // изменений было бы N (режим проверки, без сохранения)
	unchanged int // менять нечего
	skipped   int // пропущено/ошибка

	apply bool // режим: true - писать в БД, false - только проверка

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
	FileRows  int         `json:"file_rows"`
	Processed int         `json:"processed"`
	Updated   int         `json:"updated"`
	Preview   int         `json:"preview"`
	Unchanged int         `json:"unchanged"`
	Skipped   int         `json:"skipped"`
	Apply     bool        `json:"apply"`
	Done      bool        `json:"done"`
	Err       string      `json:"err,omitempty"`
	Percent   int         `json:"percent"`
	Rows      []RowResult `json:"rows,omitempty"`
	Truncated bool        `json:"truncated,omitempty"`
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
	p := &Progress{apply: apply}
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

func (p *Progress) tick() {
	p.mu.Lock()
	p.processed++
	p.mu.Unlock()
}

// addRow фиксирует итог строки: результат для отчёта и счётчик по статусу.
func (p *Progress) addRow(r RowResult) {
	p.mu.Lock()
	defer p.mu.Unlock()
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
func (p *Progress) Snapshot() ProgressSnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()

	percent := 0
	switch {
	case p.fileRows > 0:
		percent = p.processed * 100 / p.fileRows
		if percent > 100 {
			percent = 100
		}
	case p.done:
		percent = 100
	}

	snap := ProgressSnapshot{
		FileRows:  p.fileRows,
		Processed: p.processed,
		Updated:   p.updated,
		Preview:   p.preview,
		Unchanged: p.unchanged,
		Skipped:   p.skipped,
		Apply:     p.apply,
		Done:      p.done,
		Err:       p.err,
		Percent:   percent,
	}
	if p.done {
		n := len(p.rows)
		if n > SnapshotRowLimit {
			n = SnapshotRowLimit
			snap.Truncated = true
		}
		snap.Rows = append([]RowResult(nil), p.rows[:n]...)
	}
	return snap
}
