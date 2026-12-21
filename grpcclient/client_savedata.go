package grpcclient

import (
	"errors"
	"fmt"
	pb "loadmon/protocol"
)

// SaveDataStatus — состояние суточного сохранения VMware, получаемое от
// metrics_grpc. SaveActive определяется по PostgreSQL advisory lock, поэтому
// его видит и внешний metrics_saver.
type SaveDataStatus struct {
	Ready           bool
	WorkMode        string
	ScheduleEnabled bool
	SaveActive      bool
	Details         string
}

// CheckAPIHealth проверяет доступность API gRPC (Loadmon).
func CheckAPIHealth() error {
	c, conn, ctx, cancel, err := dialAPI()
	if err != nil {
		return err
	}
	defer conn.Close()
	defer cancel()
	st, err := c.CheckHealth(ctx, &pb.Empty{})
	if err != nil {
		return err
	}
	if !st.GetReady() {
		return fmt.Errorf("API gRPC не готов: %s", st.GetDetails())
	}
	return nil
}

// CheckDBHealth проверяет доступность DB gRPC и подключения к БД.
func CheckDBHealth() error {
	c, conn, ctx, cancel, err := dialDB()
	if err != nil {
		return err
	}
	defer conn.Close()
	defer cancel()
	st, err := c.CheckHealth(ctx, &pb.Empty{})
	if err != nil {
		return err
	}
	if !st.GetReady() {
		return fmt.Errorf("DB gRPC не готов: %s", st.GetDetails())
	}
	return nil
}

// GetSaveDataStatus возвращает состояние суточного сохранения и флага
// расписания в metrics_grpc.
func GetSaveDataStatus() (*SaveDataStatus, error) {
	c, conn, ctx, cancel, err := dialAPI()
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	defer cancel()
	st, err := c.GetSaveDataStatus(ctx, &pb.Empty{})
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, errors.New("пустой ответ SaveDataStatus")
	}
	return &SaveDataStatus{
		Ready:           st.GetReady(),
		WorkMode:        st.GetWorkMode(),
		ScheduleEnabled: st.GetScheduleEnabled(),
		SaveActive:      st.GetSaveActive(),
		Details:         st.GetDetails(),
	}, nil
}

// PruneStaleClusters просит metrics_grpc удалить из памяти кластеры,
// исчезнувшие из vCenter, после успешного суточного сохранения.
func PruneStaleClusters() (int64, error) {
	c, conn, ctx, cancel, err := dialAPI()
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	defer cancel()
	res, err := c.PruneStaleClusters(ctx, &pb.Empty{})
	if err != nil {
		return 0, err
	}
	if res == nil {
		return 0, errors.New("пустой ответ PruneStaleClusters")
	}
	return res.GetRemoved(), nil
}
