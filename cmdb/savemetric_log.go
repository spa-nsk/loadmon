package cmdb

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// saveLogger пишет сообщения ночного сохранения в экран и в файл
// logs/save_metric_YYYY-MM-DD.log. Вне SaveMetricData (saveLogCurrent == nil)
// поведение остаётся обычным: сообщения идут через стандартный log.
type saveLogger struct{}

var saveLog saveLogger

var (
	saveLogMu      sync.RWMutex
	saveLogCurrent *log.Logger
)

func (saveLogger) Println(v ...interface{}) {
	if l := currentSaveLogger(); l != nil {
		l.Println(v...)
		return
	}
	log.Println(v...)
}

func (saveLogger) Printf(format string, v ...interface{}) {
	if l := currentSaveLogger(); l != nil {
		l.Printf(format, v...)
		return
	}
	log.Printf(format, v...)
}

func (saveLogger) Print(v ...interface{}) {
	if l := currentSaveLogger(); l != nil {
		l.Print(v...)
		return
	}
	log.Print(v...)
}

func currentSaveLogger() *log.Logger {
	saveLogMu.RLock()
	defer saveLogMu.RUnlock()
	return saveLogCurrent
}

// beginSaveMetricLog включает tee-логирование (экран + файл) на время
// ночного сохранения. Возвращает путь к файлу и функцию отключения.
func beginSaveMetricLog() (string, func()) {
	dir := "logs"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("cmdb.SaveMetricData: не удалось создать каталог %s (%v), пишу только на экран", dir, err)
		dir = "."
	}
	path := filepath.Join(dir, "save_metric_"+time.Now().Format("2006-01-02")+".log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Printf("cmdb.SaveMetricData: не удалось открыть файл лога %s (%v), пишу только на экран", path, err)
		return path, func() {}
	}
	tee := log.New(io.MultiWriter(os.Stderr, f), "", log.LstdFlags)
	saveLogMu.Lock()
	saveLogCurrent = tee
	saveLogMu.Unlock()
	cleanup := func() {
		saveLogMu.Lock()
		saveLogCurrent = nil
		saveLogMu.Unlock()
		_ = f.Close()
	}
	return path, cleanup
}
