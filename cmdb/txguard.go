package cmdb

import (
	"fmt"
	"loadmon/config"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

// ApplyTxLockTimeout задаёт lock_timeout на время транзакции (SET LOCAL,
// PGTxLockTimeoutMs в app2.json): операция, ждущая чужую блокировку дольше
// порога, падает с ошибкой, транзакция откатывается, а не висит до
// statement_timeout. На sqlite ничего не делает.
func ApplyTxLockTimeout(trn orm.TxOrmer) {
	if trn == nil || config.ConfigData.DriverName == "sqlite3" {
		return
	}
	ms, ok := config.ConfigData.EffectivePGTxLockTimeoutMs()
	if !ok {
		return
	}
	if _, err := trn.Raw(fmt.Sprintf("SET LOCAL lock_timeout = %d", ms)).Exec(); err != nil {
		log.Printf("cmdb: SET LOCAL lock_timeout: %v", err)
	}
}

// beginNightlyTx открывает транзакцию с lock_timeout (ApplyTxLockTimeout).
func beginNightlyTx(o orm.Ormer) (orm.TxOrmer, error) {
	trn, err := o.Begin()
	if err != nil {
		return nil, err
	}
	ApplyTxLockTimeout(trn)
	return trn, nil
}
