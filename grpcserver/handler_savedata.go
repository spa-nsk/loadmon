package grpcserver

import (
	"context"
	"fmt"
	"loadmon/config"
	pb "loadmon/protocol"
	"loadmon/savedatalock"
	vsphere "loadmon/vspheremetrics"
	"log"
	"time"

	"github.com/beego/beego/v2/client/orm"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// PruneStaleClusters удаляет из памяти кластеры, исчезнувшие из vCenter.
// Вызывается metrics_saver после успешного суточного сохранения; при
// нескольких gRPC-эндпоинтах команда ретранслируется на каждый из них.
func (s *server) PruneStaleClusters(ctx context.Context, in *pb.Empty) (*pb.PruneResult, error) {
	if config.Switch.Endpoint.Count() > 0 {
		var total int64
		var details string
		for _, key := range config.Switch.Endpoint.Keys() {
			endpoint, ok := config.Switch.Endpoint.Get(key)
			if !ok {
				continue
			}
			conn, err := grpc.NewClient(endpoint.GetSrvApiAddr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				log.Printf("PruneStaleClusters: did not connect %s: %v", endpoint.GetSrvApiAddr(), err)
				return &pb.PruneResult{Details: details}, err
			}
			c := pb.NewLoadmonClient(conn)
			reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			res, err := c.PruneStaleClusters(reqCtx, in)
			cancel()
			_ = conn.Close()
			if err != nil {
				return &pb.PruneResult{Removed: total, Details: details}, err
			}
			if res != nil {
				total += res.GetRemoved()
				if res.GetDetails() != "" {
					if details != "" {
						details += "; "
					}
					details += res.GetDetails()
				}
			}
		}
		return &pb.PruneResult{Removed: total, Details: details}, nil
	}

	removed := vsphere.GetGlobalVMInfrastructure().PruneStaleClustersNow()
	return &pb.PruneResult{
		Removed: int64(removed),
		Details: fmt.Sprintf("удалено кластеров: %d", removed),
	}, nil
}

// GetSaveDataStatus сообщает, разрешён ли запуск суточного сохранения внутри
// metrics_grpc и идёт ли сейчас запись (по advisory lock в БД).
func (s *server) GetSaveDataStatus(_ context.Context, _ *pb.Empty) (*pb.SaveDataStatus, error) {
	st := &pb.SaveDataStatus{
		Ready:           true,
		WorkMode:        config.ConfigData.WorkMode,
		ScheduleEnabled: config.ConfigData.EffectiveSaveDataScheduleEnabled(),
	}
	held, err := savedatalock.Held()
	if err != nil {
		st.Details = err.Error()
	} else {
		st.SaveActive = held
	}
	return st, nil
}

// CheckHealth — health API gRPC для metrics_saver.
func (s *server) CheckHealth(_ context.Context, _ *pb.Empty) (*pb.HealthStatus, error) {
	return &pb.HealthStatus{Ready: true, Details: "api ok"}, nil
}

// CheckHealth — health DB gRPC: проверяет доступность PostgreSQL.
func (p *serverdb) CheckHealth(_ context.Context, _ *pb.Empty) (*pb.HealthStatus, error) {
	db, err := orm.GetDB("default")
	if err != nil {
		return &pb.HealthStatus{Ready: false, Details: err.Error()}, nil
	}
	if err := db.PingContext(context.Background()); err != nil {
		return &pb.HealthStatus{Ready: false, Details: err.Error()}, nil
	}
	return &pb.HealthStatus{Ready: true, Details: "db ok"}, nil
}
