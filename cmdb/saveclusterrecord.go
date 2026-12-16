package cmdb

import (
	"loadmon/grpcclient"
	vsphere "loadmon/vspheremetrics"
	"strings"

	//"loadmon/itsystem"
	models "loadmon/models"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

func SaveClusterRecord(cl *vsphere.Cluster, clId int64, currentTime time.Time) (int64, error) {
	//flMetrics := int32(0)
	//perf := make([]*vsphere.CLPerf, 0)
	//go func() {
	// Метрики кластера берём через gRPC (как в рабочем варианте): это
	// позволяет вынести источник vSphere в отдельный процесс и не держать
	// в памяти ночного сохранения все Perf-ряды сразу.
	// В старых/неполных справочниках и снимках кластер может прийти без
	// datacenter. Перед записью подставляем его из HostRecord/ClusterSpr,
	// иначе cluster_record остаётся с пустым datacenter, а ссылки на отчёты
	// (/clusterperfperiod/...//...) получают неверный путь.
	if strings.TrimSpace(cl.Datacenter) == "" {
		o := orm.NewOrm()
		var hr models.HostRecord
		if err := o.QueryTable(new(models.HostRecord)).
			Filter("Vcenter", cl.Vcenter).Filter("Cluster", cl.Name).
			OrderBy("-Date").Limit(1).One(&hr); err == nil && strings.TrimSpace(hr.Datacenter) != "" {
			cl.Datacenter = hr.Datacenter
		}
		if strings.TrimSpace(cl.Datacenter) == "" {
			var spr models.ClusterSprRecords
			if err := o.QueryTable("cluster_spr_records").
				Filter("Vcenter", cl.Vcenter).Filter("Name", cl.Name).Limit(1).One(&spr); err == nil {
				cl.Datacenter = spr.Datacenter
			}
		}
	}
	saveLog.Printf("SaveClusterRecord %s: старт (ClusterId=%d, vcenter=%s, datacenter=%s)", cl.Name, clId, cl.Vcenter, cl.Datacenter)
	perf := grpcclient.LoadClusterMetrics(cl.Vcenter, cl.Datacenter, cl.Name)
	//atomic.StoreInt32(&flMetrics, int32(1))
	//}()

	o := orm.NewOrm()

	// формируем запись по кластеру и вставляем в базу данных (по одной записи на кластер в сутки с итоговыми данными за сутки)
	//clusterRecord := models.ClusterRecord{Name: cl.Name, ClusterId: clId, Date: time.Now().Local()}
	clusterRecord := models.ClusterRecord{Name: cl.Name, ClusterId: clId, Date: currentTime}
	importClusterRecord(&clusterRecord, cl)
	clusterId, err := o.Insert(&clusterRecord) // в переменной clusterId запоминаем id записи о кластере, далее этот номер будет использоваться для связи с хостами, харнилищами и виртуальными
	if err != nil {
		saveLog.Printf("SaveClusterRecord %s: ошибка вставки cluster_record: %v", cl.Name, err)
		return 0, err
	}
	//ждем окончания запроса по метрикам
	//for i := int32(0); !atomic.CompareAndSwapInt32(&flMetrics, 1, 0); i++ { //ожидаем 1 в переменной flEnd
	//	if i >= atomic.LoadInt32(&vsphere.TimeOut) {
	//		saveLog.Println(timeOutError, cl.Name)
	//		break
	//	}
	//	time.Sleep(time.Millisecond)
	//runtime.Gosched() //передаём управление планировщику
	// }

	//записываем метрики по кластеру
	for _, clPerf := range perf {
		clusterPerf := models.ClusterPerf{ClusterId: clusterId}
		ImportClusterPerf(&clusterPerf, clPerf)
		_, err := o.Insert(&clusterPerf)
		if err != nil {
			// Одна битая точка не должна отменять остальные: данные живут
			// недолго, сохраняем всё, что можем.
			saveLog.Println("Ошибка вставки записи метрик по кластеру", cl.Name, err)
			continue
		}
	}
	saveLog.Printf("SaveClusterRecord %s: cluster_record id=%d, perf-точек=%d", cl.Name, clusterId, len(perf))
	return clusterId, nil
}

// CheckEnclosureSprRecord проверяет наличие в справочнике блейд-корзин (BladeSystems)
// записи для корзины хоста и при необходимости создаёт новую. Возвращает Id корзины.
