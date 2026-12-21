// Package savedatalock содержит общий PostgreSQL advisory lock суточного
// сохранения VMware. Вынесен из cmdb, чтобы его могли использовать и cmdb,
// и grpcserver без циклического импорта (cmdb -> grpcclient).
package savedatalock

import (
	"context"
	"loadmon/config"
	"strings"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// Ключ PostgreSQL advisory lock: два int4, совместим с
// pg_try_advisory_lock(int4,int4) и проверяется по pg_locks.
const (
	classID = int32(0x4C4D) // 'LM'
	objID   = int32(0x5356) // 'SV'
)

func isPostgres() bool {
	return strings.Contains(strings.ToLower(config.ConfigData.DriverName), "postgres")
}

// Acquire берёт session-level advisory lock на отдельном соединении с БД.
// Соединение удерживается до вызова release; при падении процесса PostgreSQL
// освободит lock автоматически. Для SQLite lock не нужен.
func Acquire(ctx context.Context) (release func(), acquired bool, err error) {
	if !isPostgres() {
		return func() {}, true, nil
	}
	db, err := orm.GetDB("default")
	if err != nil {
		return nil, false, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, false, err
	}
	var ok bool
	if err = conn.QueryRowContext(ctx,
		`SELECT pg_try_advisory_lock($1::int4, $2::int4)`,
		classID, objID).Scan(&ok); err != nil {
		_ = conn.Close()
		return nil, false, err
	}
	if !ok {
		_ = conn.Close()
		return nil, false, nil
	}
	release = func() {
		rctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.ExecContext(rctx,
			`SELECT pg_advisory_unlock($1::int4, $2::int4)`,
			classID, objID)
		_ = conn.Close()
	}
	return release, true, nil
}

// Held проверяет, удерживает ли какой-либо процесс advisory lock суточного
// сохранения. Используется gRPC-статусом metrics_grpc и писателем.
func Held() (bool, error) {
	if !isPostgres() {
		return false, nil
	}
	db, err := orm.GetDB("default")
	if err != nil {
		return false, err
	}
	var held bool
	err = db.QueryRowContext(context.Background(), `
		SELECT EXISTS (
			SELECT 1 FROM pg_locks
			WHERE locktype = 'advisory' AND granted
			  AND classid = $1::oid AND objid = $2::oid AND objsubid = 2
		)`, classID, objID).Scan(&held)
	return held, err
}
