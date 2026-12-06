package cmdb

import (
	"fmt"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

// OneViewCommitBatch - через сколько серверов OneView коммитить транзакцию
// (2026-12-06, 4.3). Раньше коммит был на каждый сервер; теперь один коммит
// на N серверов, но каждый сервер обёрнут в SAVEPOINT, поэтому ошибка
// одного сервера откатывает только его, а не весь батч.
// 0/отрицательное - 20.
var OneViewCommitBatch = 20

func oneViewBatchSize() int {
	n := OneViewCommitBatch
	if n <= 0 {
		n = 20
	}
	if n > 100 {
		n = 100
	}
	return n
}

// savepointBegin создаёт точку сохранения для одного сервера.
func savepointBegin(trn orm.TxOrmer, name string) bool {
	if trn == nil {
		return false
	}
	if _, err := trn.Raw("SAVEPOINT " + name).Exec(); err != nil {
		log.Printf("cmdb: SAVEPOINT %s: %v", name, err)
		return false
	}
	return true
}

// savepointRollback откатывает изменения одного сервера и освобождает
// точку сохранения. Возвращает false, если транзакция уже непригодна -
// тогда вызывающий обязан сделать полный Rollback.
func savepointRollback(trn orm.TxOrmer, name string) bool {
	if trn == nil {
		return false
	}
	if _, err := trn.Raw("ROLLBACK TO SAVEPOINT " + name).Exec(); err != nil {
		log.Printf("cmdb: ROLLBACK TO SAVEPOINT %s: %v", name, err)
		return false
	}
	if _, err := trn.Raw("RELEASE SAVEPOINT " + name).Exec(); err != nil {
		log.Printf("cmdb: RELEASE SAVEPOINT %s: %v", name, err)
		return false
	}
	return true
}

// savepointRelease фиксирует изменения сервера внутри батча (не коммитит tx).
func savepointRelease(trn orm.TxOrmer, name string) bool {
	if trn == nil {
		return false
	}
	if _, err := trn.Raw("RELEASE SAVEPOINT " + name).Exec(); err != nil {
		log.Printf("cmdb: RELEASE SAVEPOINT %s: %v", name, err)
		return false
	}
	return true
}

// oneViewSavepointName - имя savepoint для сервера с индексом i.
func oneViewSavepointName(i int) string {
	return fmt.Sprintf("ov_srv_%d", i)
}
