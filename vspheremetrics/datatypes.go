// Package vspheremetrics содержит доменную модель данных инфраструктуры vSphere
// (vCenter, кластеры, хосты, виртуальные машины, хранилища, метрики
// производительности) и функции её сбора/агрегации через govmomi. Пакет
// используется gRPC-слоем loadmon (metrics_grpc, grpcserver/grpcclient) как
// общее in-memory представление инфраструктуры, а также экспортирует метрики в Prometheus.
package vspheremetrics

import (
	"errors"
	"runtime"
	"sync/atomic"
	"time"

	"fmt"
	"strings"

	cmap "github.com/orcaman/concurrent-map/v2"
	"github.com/vmware/govmomi"
	"github.com/vmware/govmomi/vapi/tags"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

// TimeOut — таймаут ожидания снятия блокировки (LockFlag) в тактах планировщика, атомарно изменяемый.
var TimeOut int32 = 10000

// Init сбрасывает TimeOut в значение по умолчанию (10000).
func Init() {
	atomic.StoreInt32(&TimeOut, 10000)
}

// LockFlag — примитив блокировки на основе атомарного флага, встраиваемый в
// структуры пакета для защиты от конкурентного доступа без использования sync.Mutex.
type LockFlag struct {
	lockFlag int32
}

var (
	nilObject      string = "Указатель nil"
	lockCountLimit string = "Истекло время ожидания блокировки"
)

// LockObject устанавливает блокировку, ожидая её освобождения (spin-wait) до
// истечения TimeOut итераций; возвращает ошибку при nil-получателе или таймауте.
func (obj *LockFlag) LockObject() error {
	if obj == nil {
		return errors.New(nilObject)
	}
	for i := int32(0); !atomic.CompareAndSwapInt32(&obj.lockFlag, 0, 1); i++ { //цикл пока объект не разблокируется
		if i >= atomic.LoadInt32(&TimeOut) {
			return errors.New(lockCountLimit)
		}
		runtime.Gosched()
	}
	return nil
}

// UnLockObject снимает блокировку, установленную LockObject.
func (obj *LockFlag) UnLockObject() error {
	if obj == nil {
		return errors.New(nilObject)
	}
	atomic.StoreInt32(&obj.lockFlag, 0)
	return nil
}

// IsLockObject возвращает true, если объект в данный момент заблокирован.
func (obj *LockFlag) IsLockObject() bool {
	if obj == nil {
		return false
	}
	if atomic.LoadInt32(&obj.lockFlag) == 1 {
		return true
	} else {
		return false
	}
}

// VCenter описывает подключение к одному серверу vCenter: адрес, учётные
// данные, состояние подключения (govmomi.Client) и параметры периодического опроса метрик.
type VCenter struct {
	LockFlag
	Hostname  string `form:"Hostname"`
	Username  string `form:"Username"`
	Password  string `form:"Password"`
	Connected bool   `form:"Connected"`
	C         *govmomi.Client
	Ticker    *time.Ticker
	//Done      chan bool
	DoneFl      int32 `form:"DoneFl"`
	Wait        int   `form:"Wait"`
	CountThread int64 `form:"CountThread"`
}

// Datacenter — датацентр vSphere в составе указанного vCenter.
type Datacenter struct {
	LockFlag
	Vcenter string `form:"Vcenter"`
	Name    string `form:"Name"`
}

// ClusterShort — краткая идентификация кластера (vCenter/датацентр/имя) без деталей загрузки.
type ClusterShort struct {
	LockFlag
	Vcenter    string `form:"Vcenter"`
	Datacenter string `form:"Datacenter"`
	Name       string `form:"Name"`
	// HostCount, VMCount и MetricCount заполняет ListClustersSortedBySize
	// (gRPC GetClusterSortSize). LoadClusterList их не заполняет.
	HostCount   int64 `form:"HostCount"`
	VMCount     int64 `form:"VMCount"`
	MetricCount int64 `form:"MetricCount"`
}

// TagInfo — назначенный объекту vSphere тег с категорией.
// Используется для полного (не только первого) набора тэгов VM/хоста.
type TagInfo struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	CategoryID   string `json:"categoryId,omitempty"`
	CategoryName string `json:"categoryName,omitempty"`
}

// VMInfrastructure — корневая структура доменной модели: глобальное потокобезопасное
// состояние всей опрашиваемой инфраструктуры vSphere (vCenter, кластеры, хосты,
// виртуальные машины, хранилища, LUN, теги) и счётчики фонового опроса метрик.
// Экземпляр получается через GetGlobalVMInfrastructure.
type VMInfrastructure struct {
	LockFlag
	CountThread    int64
	CountMetrics   uint64
	MetricsPerHour uint64
	PerfLock       int32
	Ticker         *time.Ticker
	Done           chan bool
	//Initialized bool //загружена информация по кластерам, хостам, виртуальным машинам
	VCenterMapList   cmap.ConcurrentMap[string, *VCenter]
	ClusterMapList   cmap.ConcurrentMap[string, *Cluster]
	VMMapList        cmap.ConcurrentMap[string, *VMPoint]
	VMIDMapList      cmap.ConcurrentMap[string, *VMPoint]
	VMUUIDMapList    cmap.ConcurrentMap[string, *VMPoint]
	HostMapList      cmap.ConcurrentMap[string, *HostInfo]
	HostBySNMapList  cmap.ConcurrentMap[string, *HostInfo]
	DataStoreMapList cmap.ConcurrentMap[string, *Datastore]
	LUNMapListUUID   cmap.ConcurrentMap[string, *ScsiLun]
	TagsVM           cmap.ConcurrentMap[string, []tags.AttachedTags]
	TagsDC           cmap.ConcurrentMap[string, []tags.AttachedTags]
}

// Info — плоский снимок данных инфраструктуры (списки vCenter, кластеров, ВМ,
// хостов, хранилищ, LUN), используемый для передачи/сериализации между слоями приложения.
type Info struct {
	VCList      []VCenter
	ClusterList []*Cluster
	VMList      map[string]*VMPoint
	HostList    map[string]*HostInfo
	DSList      map[string]*Datastore
	LUNListUUID map[string]*ScsiLun
}

// ScsiLun описывает SCSI LUN (диск СХД), видимый хостам ESXi в кластере.
type ScsiLun struct {
	UID           string `form:"UID"`           //UID/WWN Lun ("60:06:01:60:2B:40:45:00:5D:AD:03:5B:49:F9:20:1A")
	UUID          string `form:"UUID"`          //Uuid ("0200010000600601602b4045005dad035b49f9201a565241494420")
	CanonicalName string `form:"CanonicalName"` //("naa.600601602b4045005dad035b49f9201a")
	LunType       string `form:"LunType"`       //"disk"
	Vcenter       string `form:"Vcenter"`
	Datacenter    string `form:"Datacenter"`
	Cluster       string `form:"Cluster"`
	DisplayName   string //"DGC Fibre Channel Over Ethernet Disk (naa.600601602b4045005dad03...+11 more"
}

// Metric — пара «имя инстанса — числовое значение», используется для точечных
// (по устройствам) показателей производительности.
type Metric struct {
	Instance string
	Value    float64
}

// VMPerf — снимок метрик производительности виртуальной машины (CPU, память,
// диск, сеть) за один интервал опроса.
type VMPerf struct {
	LockFlag
	ID       int64     `form:"ID" csv:"-"`
	Start    time.Time `form:"Start" csv:"Time"`
	CPUUsage float64   `form:"CPUUsage" csv:"CPU usage (%)" format:"%.2f"`
	//CPUUsageMap          []Metric  `form:"CPUUsageMap"`
	MemUsage  float64 `form:"MemUsage" csv:"MEM usage (%)" format:"%.2f"`
	DiskUsage float64 `form:"DiskUsage" csv:"Disk usage (MB/s)" format:"%f"` //скорость диска kbps
	//DiskUsageMap         []Metric  `form:"DiskUsageMap"`
	DiskTotalReadLatency     float64 `form:"DiskTotalReadLatency" csv:"Disk read latency (ms)" format:"%f"`   //Среднее время чтения с виртуального диска ms
	DiskTotalWriteLatency    float64 `form:"DiskTotalWriteLatency" csv:"Disk write latency (ms)" format:"%f"` //Среднее время записи на виртуальный диск ms
	DiskWrite                float64 `form:"DiskWrite" csv:"Disk write (MB/s)" format:"%f"`                   //Скорость записи данных на виртуальный диск kbps
	DiskRead                 float64 `form:"DiskRead" csv:"Disk read (MB/s)" format:"%f"`                     //Скорость чтения данных с виртуального диска kbps
	DiskReadIOPS             float64 `form:"DiskReadIOPS" csv:"Disk read IOPS" format:"%.2f"`                 //Среднее число операций чтения в секунду
	DiskWriteIOPS            float64 `form:"DiskWriteIOPS" csv:"Disk write IOPS" format:"%.2f"`               //Среднее число операций записи в секунду
	NetUsage                 float64 `form:"NetUsage" csv:"Net usage (MB/s)" format:"%f"`                     //Использование сети (комбинированные скорости передачи и скорости приема) в течение интервала kbps
	NetReceived              float64 `form:"NetReceived" csv:"Net received (MB/s)" format:"%f"`               //Использование сети (скорость приема) в течение интервала kbps
	NetTransmitted           float64 `form:"NetTransmitted" csv:"Net transmitted (MB/s)" format:"%f"`         //Использование сети (скорость передачи) в течение интервала kbps
	CPUReadyMs               float64 `form:"CPUReadyMs" csv:"CPU ready (ms)" format:"%.2f"`                   //CPU ready, миллисекунды за интервал
	MemBalloonKB             float64 `form:"MemBalloonKB" csv:"Memory balloon (KB)" format:"%.2f"`            //Memory balloon, КБ
	MemSwapKB                float64 `form:"MemSwapKB" csv:"Memory swapped (KB)" format:"%.2f"`               //Memory swapped, КБ
	CPUCostopMs              float64 `form:"CPUCostopMs" csv:"CPU costop (ms)" format:"%.2f"`
	MemCompressedKB          float64 `form:"MemCompressedKB" csv:"Memory compressed (KB)" format:"%.2f"`
	CPULatencyPct            float64 `form:"CPULatencyPct" csv:"CPU latency (%)" format:"%.2f"`
	MemCompressionRateKBps   float64 `form:"MemCompressionRateKBps" csv:"Memory compression rate (KBps)" format:"%.2f"`
	MemDecompressionRateKBps float64 `form:"MemDecompressionRateKBps" csv:"Memory decompression rate (KBps)" format:"%.2f"`
	DiskReadOIO              float64 `form:"DiskReadOIO" csv:"Disk read outstanding IO" format:"%.2f"`
	DiskWriteOIO             float64 `form:"DiskWriteOIO" csv:"Disk write outstanding IO" format:"%.2f"`
	//NetUsageMap          []Metric  `form:"NetUsageMap"`
	//NetReceivedMap       []Metric  `form:"NetReceivedMap"`     //приём по сети kbps
	//NetTransmittedMap    []Metric  `form:"NetTransmittedMap"` //передача по сети kbps
}

// Init подготавливает структуру VMPerf к заполнению (зарезервировано для инициализации вложенных слайсов метрик).
func (s *VMPerf) Init() {
	//s.CPUUsageMap = make([]Metric, 0)
	//s.DiskUsageMap = make([]Metric, 0)
	//s.NetUsageMap = make([]Metric, 0)
	//s.NetReceivedMap = make([]Metric, 0)
	//s.NetTransmittedMap = make([]Metric, 0)
}

// Import копирует данные из другого экземпляра VMPerf (зарезервировано для объединения детализированных метрик).
func (s *VMPerf) Import(in *VMPerf) {
	//for _, val := range in.CPUUsageMap {
	//	s.CPUUsageMap = append(s.CPUUsageMap, val)
	//}
	//for _, val := range in.DiskUsageMap {
	//	s.DiskUsageMap = append(s.DiskUsageMap, val)
	//}
	//for _, val := range in.NetUsageMap {
	//	s.NetUsageMap = append(s.NetUsageMap, val)
	//}
	//for _, val := range in.NetReceivedMap {
	//	s.NetReceivedMap = append(s.NetReceivedMap, val)
	//}
	//for _, val := range in.NetTransmittedMap {
	//	s.NetTransmittedMap = append(s.NetTransmittedMap, val)
	//}
}

// HSPerf — снимок метрик производительности хоста ESXi (CPU, память, диск, сеть) за один интервал опроса.
type HSPerf struct {
	LockFlag
	ID       int64     `form:"ID"`
	Start    time.Time `form:"Start"`
	CPUUsage float64   `form:"CPUUsage"`
	//CPUUsageMap         []Metric  `form:"CPUUsageMap"`
	CPUUtilization       float64 `form:"CPUUtilization"`
	MemUsage             float64 `form:"MemUsage"`
	DiskUsage            float64 `form:"DiskUsage"`            //скорость диска kbps
	DiskTotalReadLatency float64 `form:"DiskTotalReadLatency"` //Среднее время чтения с виртуального диска
	//DiskTotalReadLatencyMap  []Metric `form:"DiskTotalReadLatencyMap"`  //Среднее время чтения с виртуального диска
	DiskTotalWriteLatency float64 `form:"DiskTotalWriteLatency"` //Среднее время записи на виртуальный диск
	//DiskTotalWriteLatencyMap []Metric `form:"DiskTotalWriteLatencyMap"` //Среднее время записи на виртуальный диск
	DiskWrite float64 `form:"DiskWrite"` //Скорость записи данных на виртуальный диск kbps
	DiskRead  float64 `form:"DiskRead"`  //Скорость чтения данных с виртуального диска kbps
	//DiskWriteMap        []Metric  `form:"DiskWriteMap"`
	//DiskReadMap         []Metric  `form:"DiskReadMap"`
	NetUsage                float64 `form:"NetUsage"`       //Использование сети (комбинированные скорости передачи и скорости приема) в течение интервала kbps
	NetReceived             float64 `form:"NetReceived"`    //Использование сети (скорость приема) в течение интервала kbps
	NetTransmitted          float64 `form:"NetTransmitted"` //Использование сети (скорость передачи) в течение интервала kbps
	DiskReadIOPS            float64 `form:"DiskReadIOPS"`
	DiskWriteIOPS           float64 `form:"DiskWriteIOPS"`
	DiskQueueReadLatencyMs  float64 `form:"DiskQueueReadLatencyMs"`
	DiskQueueWriteLatencyMs float64 `form:"DiskQueueWriteLatencyMs"`
	DiskMaxQueueDepth       float64 `form:"DiskMaxQueueDepth"`
	NetDroppedRx            float64 `form:"NetDroppedRx"`
	NetDroppedTx            float64 `form:"NetDroppedTx"`
	NetErrorsRx             float64 `form:"NetErrorsRx"`
	NetErrorsTx             float64 `form:"NetErrorsTx"`
	//NetUsageMap         []Metric  `form:"NetUsageMap"`
	//NetReceivedMap      []Metric  `form:"NetReceivedMap"`     //приём по сети kbps
	//NetTransmittedMap   []Metric  `form:"NetTransmittedMap"` //передача по сети kbps
}

// Init подготавливает структуру HSPerf к заполнению (зарезервировано для инициализации вложенных слайсов метрик).
func (s *HSPerf) Init() {
	//s.CPUUsageMap = make([]Metric, 0)
	//s.DiskTotalReadLatencyMap = make([]Metric, 0)
	//s.DiskTotalWriteLatencyMap = make([]Metric, 0)
	//s.DiskReadMap = make([]Metric, 0)
	//s.DiskWriteMap = make([]Metric, 0)
	//s.NetUsageMap = make([]Metric, 0)
	//s.NetReceivedMap = make([]Metric, 0)
	//s.NetTransmittedMap = make([]Metric, 0)
}

// Import копирует данные из другого экземпляра HSPerf (зарезервировано для объединения детализированных метрик).
func (s *HSPerf) Import(in *HSPerf) {
	//for _, val := range in.CPUUsageMap {
	//	s.CPUUsageMap = append(s.CPUUsageMap, val)
	//}
	//for _, val := range in.DiskTotalReadLatencyMap {
	//	s.DiskTotalReadLatencyMap = append(s.DiskTotalReadLatencyMap, val)
	//}
	//for _, val := range in.DiskTotalWriteLatencyMap {
	//	s.DiskTotalWriteLatencyMap = append(s.DiskTotalWriteLatencyMap, val)
	//}
	//for _, val := range in.DiskReadMap {
	//	s.DiskReadMap = append(s.DiskReadMap, val)
	//}
	//for _, val := range in.DiskWriteMap {
	//	s.DiskWriteMap = append(s.DiskWriteMap, val)
	//}
	//
	//for _, val := range in.NetUsageMap {
	//	s.NetUsageMap = append(s.NetUsageMap, val)
	//}
	//for _, val := range in.NetReceivedMap {
	//	s.NetReceivedMap = append(s.NetReceivedMap, val)
	//}
	//for _, val := range in.NetTransmittedMap {
	//	s.NetTransmittedMap = append(s.NetTransmittedMap, val)
	//}
}

// CLPerf — снимок агрегированных метрик производительности кластера (CPU, память, диск, сеть).
type CLPerf struct {
	LockFlag
	ID                          int64     `form:"ID"`
	Start                       time.Time `form:"Start"`
	CPUUsage                    float64   `form:"CPUUsage"`
	CPUUtilization              float64   `form:"CPUUtilization"`
	MemUsage                    float64   `form:"MemUsage"`
	DiskUsage                   float64   `form:"DiskUsage"`                   //скорость диска kbps
	DiskTotalReadLatency        float64   `form:"DiskTotalReadLatency"`        //Среднее время чтения с виртуального диска
	DiskTotalWriteLatency       float64   `form:"DiskTotalWriteLatency"`       //Среднее время записи на виртуальный диск
	DiskWrite                   float64   `form:"DiskWrite"`                   //Скорость записи данных на виртуальный диск kbps
	DiskRead                    float64   `form:"DiskRead"`                    //Скорость чтения данных с виртуального диска kbps
	NetUsage                    float64   `form:"NetUsage"`                    //Использование сети (комбинированные скорости передачи и скорости приема) в течение интервала kbps
	NetReceived                 float64   `form:"NetReceived"`                 //Использование сети (скорость приема) в течение интервала kbps
	NetTransmitted              float64   `form:"NetTransmitted"`              //Использование сети (скорость передачи) в течение интервала kbps
	CPUReadyMs                  float64   `form:"CPUReadyMs"`                  //CPU ready, среднее по ВМ кластера, мс
	CPUReadyMaxMs               float64   `form:"CPUReadyMaxMs"`               //CPU ready, максимум по ВМ кластера, мс
	MemBalloonMB                float64   `form:"MemBalloonMB"`                //Memory balloon, сумма по ВМ, МБ
	MemSwapMB                   float64   `form:"MemSwapMB"`                   //Memory swapped, сумма по ВМ, МБ
	DiskReadIOPS                float64   `form:"DiskReadIOPS"`                //Disk read IOPS, сумма по ВМ
	DiskWriteIOPS               float64   `form:"DiskWriteIOPS"`               //Disk write IOPS, сумма по ВМ
	CPUCostopMs                 float64   `form:"CPUCostopMs"`                 //CPU co-stop, среднее по ВМ, мс
	CPUCostopMaxMs              float64   `form:"CPUCostopMaxMs"`              //CPU co-stop, максимум по ВМ, мс
	MemCompressedMB             float64   `form:"MemCompressedMB"`             //Memory compressed, сумма по ВМ, МБ
	HostDiskReadIOPS            float64   `form:"HostDiskReadIOPS"`            //Disk read IOPS, сумма по хостам
	HostDiskWriteIOPS           float64   `form:"HostDiskWriteIOPS"`           //Disk write IOPS, сумма по хостам
	HostDiskQueueReadLatencyMs  float64   `form:"HostDiskQueueReadLatencyMs"`  //Ожидание в очереди, чтение, среднее по хостам
	HostDiskQueueWriteLatencyMs float64   `form:"HostDiskQueueWriteLatencyMs"` //Ожидание в очереди, запись, среднее по хостам
	HostNetDroppedRx            float64   `form:"HostNetDroppedRx"`            //Отброшено входящих, сумма по хостам
	HostNetDroppedTx            float64   `form:"HostNetDroppedTx"`            //Отброшено исходящих, сумма по хостам
	HostNetErrorsRx             float64   `form:"HostNetErrorsRx"`             //Ошибки приёма, сумма по хостам
	HostNetErrorsTx             float64   `form:"HostNetErrorsTx"`             //Ошибки передачи, сумма по хостам
	HostDiskMaxQueueDepth       float64   `form:"HostDiskMaxQueueDepth"`       //Максимальная очередь диска, максимум по хостам
	CPULatencyPct               float64   `form:"CPULatencyPct"`               //CPU latency, среднее по ВМ, %
	CPULatencyMaxPct            float64   `form:"CPULatencyMaxPct"`            //CPU latency, максимум по ВМ, %
	MemCompressionRateKBps      float64   `form:"MemCompressionRateKBps"`      //Memory compression rate, сумма по ВМ, КБ/с
	MemDecompressionRateKBps    float64   `form:"MemDecompressionRateKBps"`    //Memory decompression rate, сумма по ВМ, КБ/с
	DiskReadOIO                 float64   `form:"DiskReadOIO"`                 //Disk read outstanding IO, сумма по ВМ
	DiskWriteOIO                float64   `form:"DiskWriteOIO"`                //Disk write outstanding IO, сумма по ВМ
}

// Init подготавливает структуру CLPerf к заполнению (в текущей реализации — заглушка).
func (s *CLPerf) Init() {
}

// GuestDiskInfo описывает состояние диска гостевой ОС виртуальной машины (по данным VMware Tools).
type GuestDiskInfo struct {
	DiskPath       string  //путь диска
	FileSystemType string  //ext4
	CapacityGb     float64 //емкость байт
	FreeSpaceGb    float64 //свободно байт
	PercentUsed    float64 //
}

// VMUsageOnDatastore описывает использование виртуальной машиной места на конкретном хранилище datastore.
type VMUsageOnDatastore struct {
	ID                     int64   `form:"ID"`
	UID                    string  `form:"UID"`
	Vcenter                string  `form:"Vcenter"`
	Datacenter             string  `form:"Datacenter"`
	Cluster                string  `form:"Cluster"`
	Datastore              string  `form:"Datastore"`
	StorageName            string  `form:"StorageName"`
	CommittedGb            float64 `form:"Committed"`
	UncommittedGb          float64 `form:"Uncommitted"`
	UnsharedGb             float64 `form:"Unshared"`
	PercentAllocateStorage float64 `form:"PercentAllocateStorage"` //процент выделения места под виртуальную машину на конкретном хранилище
}

// VMFile описывает файл виртуальной машины (конфигурация, диск, снапшот и т.п.) на datastore.
type VMFile struct {
	Type       string  `form:"Type"` // "config", "extendedConfig", "nvram", "snapshotList", "diskDescriptor", "diskExtent", "diskDescriptor", "diskExtent", "snapshotData", "swap", "uwswap", "log",
	Name       string  `form:"Name"`
	Size       float64 `form:"Size"` //в kb
	UniqueSize float64 `form:"UniqueSize"`
}

// VMPoint — центральная структура доменной модели, описывающая одну виртуальную
// машину: идентификация, гостевая ОС, ресурсы (CPU/память/диски/сеть),
// агрегированные метрики производительности (min/max/avg) и историю Perf.
type VMPoint struct {
	LockFlag
	ID          int64  `form:"ID"`
	Vcenter     string `form:"Vcenter"`
	Datacenter  string `form:"Datacenter"`
	Cluster     string `form:"Cluster"`
	ClusterID   string `form:"ClusterID"` //ClusterId = s-msk-vc-01.global.bcs:domain-c2638
	KeyName     string `form:"KeyName"`
	WorkStation bool   `form:"WorkStation"` //true если это рабочая станция windows
	Template    bool   `form:"Template"`    //шаблон виртуальной машины
	TypeWork    int    `form:"TypeWork"`
	Name        string `form:"Name"`
	HostName    string `form:"HostName"` //имя ГОСТЕВОЙ ОС (из VMware Tools) - НЕ путать с EsxHost ниже
	// EsxHost - имя физического хоста ESXi (HostInfo.Name), на котором
	// реально запущена эта VM (2026-09-15, по факту найденной пользователем
	// ошибки - см. комментарий у EsxHost в protocol/vm.proto). Заполняется
	// при импорте в loadvmmetrics.go/addfunction.go из уже резолвимого там
	// vm.Summary.Runtime.Host -> HostInfo, который раньше не сохранялся.
	EsxHost           string `form:"EsxHost"`
	DomainName        string `form:"DomainName"`
	ToolsStatus       string `form:"ToolsStatus"`       // статус установки vmware tools
	GuestFullName     string `form:"GuestFullName"`     //гостевая операционная система
	GuestDetailedData string `form:"GuestDetailedData"` //подробности по гостевой система
	PathName          string `form:"PathName"`
	PowerState        bool   `form:"PowerState"` //true - VM включена
	UUID              string `form:"UUID"`
	// InstanceUUID - VC-specific instance UUID (vm.Config.InstanceUuid).
	// Добавлено аддитивно 2026-12-11; UUID остаётся BIOS/SMBIOS.
	InstanceUUID string  `form:"InstanceUUID"`
	GuestID      string  `form:"GuestID"`
	Annotation   string  `form:"Annotation"`
	CPUMhz       float64 `form:"CPUMhz"`
	NumCPU       int32   `form:"NumCPU"`
	NumCores     int32   `form:"NumCores"`
	MemorySizeGB float64 `form:"MemorySizeGB"`
	Network      string  `form:"Network"`
	IPAddress    string  `form:"IPAddress"`
	MacAddress   string  `form:"MacAddress"`
	// Interfaces — структурированное (не ";"-склеенное) представление того
	// же самого перебора vm.Guest.Net, из которого выше строятся
	// IPAddress/MacAddress/Network. Добавлено аддитивно (Stage 1 доработки
	// хранения сетевых интерфейсов, см. CHANGELOG.md) - существующие поля
	// выше и код, их заполняющий, не менялись. Одна запись здесь = одна
	// пара (MAC, IP) одного NIC гостевой ОС.
	Interfaces                       []NetInterfacePoint  `form:"Interfaces"`
	NumEthernetCards                 int32                `form:"NumEthernetCards"`
	NumVirtualDisks                  int32                `form:"NumVirtualDisks"`
	DiskCommittedGB                  float64              `form:"DiskCommittedGB"`
	DiskUncommittedGB                float64              `form:"DiskUncommittedGB"`
	CapacityGb                       float64              `form:"CapacityGb"`
	FreeSpaceGb                      float64              `form:"FreeSpaceGb"`
	PercentUsed                      float64              `form:"PercentUsed"`
	TagName                          string               `form:"TagName"`             //Имя 1 тэга для виртуальных машин (Код для справочника)
	TagDescription                   string               `form:"TagDescription"`      //Описание 1 тэга для виртуальных машин
	Tags                             []TagInfo            `form:"Tags" json:"Tags"`    //Все назначенные vmware-тэги (с категориями)
	TagsLoaded                       bool                 `form:"TagsLoaded" json:"-"` // true, если последний опрос vSphere по тегам успешен
	CPUUsageMaximum                  float64              `form:"CPUUsageMaximum"`
	CPUUsageMaximumTime              time.Time            `form:"CPUUsageMaximumTime"`
	CPUUsageAverage                  float64              `form:"CPUUsageAverage"`
	CPUUsageMinimum                  float64              `form:"CPUUsageMinimum"`
	CPUUsageMinimumTime              time.Time            `form:"CPUUsageMinimumTime"`
	MemUsageMaximum                  float64              `form:"MemUsageMaximum"`
	MemUsageMaximumTime              time.Time            `form:"MemUsageMaximumTime"`
	MemUsageAverage                  float64              `form:"MemUsageAverage"`
	MemUsageMinimum                  float64              `form:"MemUsageMinimum"`
	MemUsageMinimumTime              time.Time            `form:"MemUsageMinimumTime"`
	DiskReadIOPSAverage              float64              `form:"DiskReadIOPSAverage"`
	DiskReadIOPSMaximum              float64              `form:"DiskReadIOPSMaximum"`
	DiskWriteIOPSAverage             float64              `form:"DiskWriteIOPSAverage"`
	DiskWriteIOPSMaximum             float64              `form:"DiskWriteIOPSMaximum"`
	CPUReadyAverage                  float64              `form:"CPUReadyAverage"`   //мс
	CPUReadyMaximum                  float64              `form:"CPUReadyMaximum"`   //мс
	MemBalloonAverage                float64              `form:"MemBalloonAverage"` //КБ
	MemBalloonMaximum                float64              `form:"MemBalloonMaximum"` //КБ
	MemSwapAverage                   float64              `form:"MemSwapAverage"`    //КБ
	MemSwapMaximum                   float64              `form:"MemSwapMaximum"`    //КБ
	DiskUsageMaximum                 float64              `form:"DiskUsageMaximum"`
	DiskUsageMaximumTime             time.Time            `form:"DiskUsageMaximumTime"`
	DiskUsageAverage                 float64              `form:"DiskUsageAverage"`
	DiskUsageMinimum                 float64              `form:"DiskUsageMinimum"`
	DiskUsageMinimumTime             time.Time            `form:"DiskUsageMinimumTime"`
	DiskTotalReadLatencyMaximum      float64              `form:"DiskTotalReadLatencyMaximum"`
	DiskTotalReadLatencyMaximumTime  time.Time            `form:"DiskTotalReadLatencyMaximumTime"`
	DiskTotalReadLatencyAverage      float64              `form:"DiskTotalReadLatencyAverage"`
	DiskTotalReadLatencyMinimum      float64              `form:"DiskTotalReadLatencyMinimum"`
	DiskTotalReadLatencyMinimumTime  time.Time            `form:"DiskTotalReadLatencyMinimumTime"`
	DiskTotalWriteLatencyMaximum     float64              `form:"DiskTotalWriteLatencyMaximum"`
	DiskTotalWriteLatencyMaximumTime time.Time            `form:"DiskTotalWriteLatencyMaximumTime"`
	DiskTotalWriteLatencyAverage     float64              `form:"DiskTotalWriteLatencyAverage"`
	DiskTotalWriteLatencyMinimum     float64              `form:"DiskTotalWriteLatencyMinimum"`
	DiskTotalWriteLatencyMinimumTime time.Time            `form:"DiskTotalWriteLatencyMinimumTime"`
	DiskWriteMaximum                 float64              `form:"DiskWriteMaximum"`
	DiskWriteMaximumTime             time.Time            `form:"DiskWriteMaximumTime"`
	DiskWriteAverage                 float64              `form:"DiskWriteAverage"`
	DiskWriteMinimum                 float64              `form:"DiskWriteMinimum"`
	DiskWriteMinimumTime             time.Time            `form:"DiskWriteMinimumTime"`
	DiskReadMaximum                  float64              `form:"DiskReadMaximum"`
	DiskReadMaximumTime              time.Time            `form:"DiskReadMaximumTime"`
	DiskReadAverage                  float64              `form:"DiskReadAverage"`
	DiskReadMinimum                  float64              `form:"DiskReadMinimum"`
	DiskReadMinimumTime              time.Time            `form:"DiskReadMinimumTime"`
	NetUsageMaximum                  float64              `form:"NetUsageMaximum"`
	NetUsageMaximumTime              time.Time            `form:"NetUsageMaximumTime"`
	NetUsageAverage                  float64              `form:"NetUsageAverage"`
	NetUsageMinimum                  float64              `form:"NetUsageMinimum"`
	NetUsageMinimumTime              time.Time            `form:"NetUsageMinimumTime"`
	CPUBilling                       float64              `form:"CPUBilling"`  // в мегагерц часах
	MemBilling                       float64              `form:"MemBilling"`  // в мегабайт часах
	DiskBilling                      float64              `form:"DiskBilling"` // по занимаемому месту в гигабайт часах
	NetBilling                       float64              `form:"NetBilling"`  // в мегабайт часах
	Disk                             []GuestDiskInfo      `form:"Disk"`
	Files                            []VMFile             `form:"Files"` //файлы виртуальной машины config, snapshot, log ...
	UsageDatastore                   []VMUsageOnDatastore `form:"UsageDatastore"`
	Perf                             []*VMPerf            `form:"Perf"` //14.08.2024
	PerfCount                        int64                `form:"PerfCount"`
}

// Datastore описывает хранилище данных vSphere: тип, ёмкость, свободное место
// и список размещённых на нём виртуальных машин.
type Datastore struct {
	LockFlag
	ID          int64   `form:"ID"`
	Type        string  `form:"Type"`
	UID         string  `form:"UID"` //уникальный идентификатор LUN
	StorageName string  `form:"StorageName"`
	CapacityGb  float64 `form:"CapacityGb"`
	FreeSpaceGb float64 `form:"FreeSpaceGb"`
	PercentUsed float64 `form:"PercentUsed"`
	// Последние метрики производительности датастора из vSphere
	// PerformanceManager (datastore.*). HasPerf=false, если vCenter счётчики
	// не вернул (например, выключен сбор статистики).
	ReadIops       float64    `form:"ReadIops"`
	WriteIops      float64    `form:"WriteIops"`
	ReadMBps       float64    `form:"ReadMBps"`
	WriteMBps      float64    `form:"WriteMBps"`
	ReadLatencyMs  float64    `form:"ReadLatencyMs"`
	WriteLatencyMs float64    `form:"WriteLatencyMs"`
	HasPerf        bool       `form:"HasPerf"`
	PerfAt         time.Time  `form:"PerfAt"`
	VM             []*VMPoint `form:"VM"`
	VMCount        int64      `form:"VMCount"`
	vmnames        []types.ManagedObjectReference
}

// Cluster описывает кластер vSphere (или отдельный хост при HostFlag=true):
// суммарные ресурсы (CPU/память/диски), выделение ресурсов виртуальным машинам
// и агрегированные метрики производительности (min/max/avg).
type Cluster struct {
	LockFlag
	ID         int64     `form:"ID"`
	Date       time.Time `form:"Date"`
	Vcenter    string    `form:"Vcenter"`
	Datacenter string    `form:"Datacenter"`
	HostFlag   bool      `form:"HostFlag"` //признак отдельного хоста true имитация структур кластера без внесения в справочник
	// Stale - кластер уже отсутствует в vCenter, но оставлен в памяти до
	// ближайшего ночного сохранения: он существовал в течение записываемых
	// суток, и его накопленный Perf/история ещё должны попасть в cluster_record.
	// Удаляется из ClusterMapList только после успешного SaveMetricData.
	Stale                            bool         `form:"Stale"`
	TypeWork                         int          `form:"TypeWork"` //0 - не указано 1 - продуктовая среда 2- внутренний тест 3 - внешний тест
	Name                             string       `form:"Name"`
	ClusterID                        string       `form:"ClusterID"` //ClusterId = s-msk-vc-01.global.bcs:domain-c2638
	CPUMhzAvg                        int32        `form:"CPUMhzAvg"`
	AllNumCPUPkgs                    int16        `form:"AllNumCPUPkgs"`
	AllNumCPUCores                   int16        `form:"AllNumCPUCores"`
	AllNumCPUThreads                 int16        `form:"AllNumCPUThreads"`
	AllMemorySizeGB                  float64      `form:"AllMemorySizeGB"`
	AllCapacityGb                    float64      `form:"AllCapacityGb"`
	AllFreeSpaceGb                   float64      `form:"AllFreeSpaceGb"`
	AllPercentUsed                   float64      `form:"AllPercentUsed"`
	AllocatedCoreCount               int          `form:"AllocatedCoreCount"`    //выделено ядер для виртуальных машин
	AllocatedMemorySizeGb            int          `form:"AllocatedMemorySizeGb"` //выделено оперативной памяти для виртуальных машин
	CoreTransferRate                 float64      `form:"CoreTransferRate"`      //коэффициент перевыдачи процессорных ресурсов
	MemoryTransferRate               float64      `form:"MemoryTransferRate"`    //коэффициент перевыдачи процессорных ресурсов
	StorageReadIops                  float64      `form:"StorageReadIops"`
	StorageWriteIops                 float64      `form:"StorageWriteIops"`
	StorageReadMBps                  float64      `form:"StorageReadMBps"`
	StorageWriteMBps                 float64      `form:"StorageWriteMBps"`
	StorageReadLatencyMs             float64      `form:"StorageReadLatencyMs"`
	StorageWriteLatencyMs            float64      `form:"StorageWriteLatencyMs"`
	CPUUsageMaximum                  float64      `form:"CPUUsageMaximum"`
	CPUUsageMaximumTime              time.Time    `form:"CPUUsageMaximumTime"`
	CPUUsageAverage                  float64      `form:"CPUUsageAverage"`
	CPUUsageMinimum                  float64      `form:"CPUUsageMinimum"`
	CPUUsageMinimumTime              time.Time    `form:"CPUUsageMinimumTime"`
	MemUsageMaximum                  float64      `form:"MemUsageMaximum"`
	MemUsageMaximumTime              time.Time    `form:"MemUsageMaximumTime"`
	MemUsageAverage                  float64      `form:"MemUsageAverage"`
	MemUsageMinimum                  float64      `form:"MemUsageMinimum"`
	MemUsageMinimumTime              time.Time    `form:"MemUsageMinimumTime"`
	DiskUsageMaximum                 float64      `form:"DiskUsageMaximum"`
	DiskUsageMaximumTime             time.Time    `form:"DiskUsageMaximumTime"`
	DiskUsageAverage                 float64      `form:"DiskUsageAverage"`
	DiskUsageMinimum                 float64      `form:"DiskUsageMinimum"`
	DiskUsageMinimumTime             time.Time    `form:"DiskUsageMinimumTime"`
	DiskTotalReadLatencyMaximum      float64      `form:"DiskTotalReadLatencyMaximum"`
	DiskTotalReadLatencyMaximumTime  time.Time    `form:"DiskTotalReadLatencyMaximumTime"`
	DiskTotalReadLatencyAverage      float64      `form:"DiskTotalReadLatencyAverage"`
	DiskTotalReadLatencyMinimum      float64      `form:"DiskTotalReadLatencyMinimum"`
	DiskTotalReadLatencyMinimumTime  time.Time    `form:"DiskTotalReadLatencyMinimumTime"`
	DiskTotalWriteLatencyMaximum     float64      `form:"DiskTotalWriteLatencyMaximum"`
	DiskTotalWriteLatencyMaximumTime time.Time    `form:"DiskTotalWriteLatencyMaximumTime"`
	DiskTotalWriteLatencyAverage     float64      `form:"DiskTotalWriteLatencyAverage"`
	DiskTotalWriteLatencyMinimum     float64      `form:"DiskTotalWriteLatencyMinimum"`
	DiskTotalWriteLatencyMinimumTime time.Time    `form:"DiskTotalWriteLatencyMinimumTime"`
	DiskWriteMaximum                 float64      `form:"DiskWriteMaximum"`
	DiskWriteMaximumTime             time.Time    `form:"DiskWriteMaximumTime"`
	DiskWriteAverage                 float64      `form:"DiskWriteAverage"`
	DiskWriteMinimum                 float64      `form:"DiskWriteMinimum"`
	DiskWriteMinimumTime             time.Time    `form:"DiskWriteMinimumTime"`
	DiskReadMaximum                  float64      `form:"DiskReadMaximum"`
	DiskReadMaximumTime              time.Time    `form:"DiskReadMaximumTime"`
	DiskReadAverage                  float64      `form:"DiskReadAverage"`
	DiskReadMinimum                  float64      `form:"DiskReadMinimum"`
	DiskReadMinimumTime              time.Time    `form:"DiskReadMinimumTime"`
	NetUsageMaximum                  float64      `form:"NetUsageMaximum"`
	NetUsageMaximumTime              time.Time    `form:"NetUsageMaximumTime"`
	NetUsageAverage                  float64      `form:"NetUsageAverage"`
	NetUsageMinimum                  float64      `form:"NetUsageMinimum"`
	NetUsageMinimumTime              time.Time    `form:"NetUsageMinimumTime"`
	CPUBilling                       float64      `form:"CPUBilling"`  // в мегагерц часах
	DiskBilling                      float64      `form:"DiskBilling"` // по занимаемому месту в гигабайт часах
	MemBilling                       float64      `form:"MemBilling"`  // в мегабайт часах
	NetBilling                       float64      `form:"NetBilling"`  // в мегабайт часах
	TotalCpuMhz                      int64        `form:"TotalCpuMhz"`
	EffectiveCpuMhz                  int64        `form:"EffectiveCpuMhz"`
	TotalMemoryMB                    int64        `form:"TotalMemoryMB"`
	EffectiveMemoryMB                int64        `form:"EffectiveMemoryMB"`
	CpuDemandMhz                     int64        `form:"CpuDemandMhz"`
	MemDemandMB                      int64        `form:"MemDemandMB"`
	CpuReservationMhz                int64        `form:"CpuReservationMhz"`
	MemReservationMB                 int64        `form:"MemReservationMB"`
	CpuEntitledMhz                   int64        `form:"CpuEntitledMhz"`
	MemEntitledMB                    int64        `form:"MemEntitledMB"`
	EffectiveHostCount               int64        `form:"EffectiveHostCount"`
	PoweredOffVmCount                int64        `form:"PoweredOffVmCount"`
	DrsScore                         int64        `form:"DrsScore"`
	CurrentBalance                   int64        `form:"CurrentBalance"`
	TargetBalance                    int64        `form:"TargetBalance"`
	NumVmotions                      int64        `form:"NumVmotions"`
	CurrentFailoverLevel             int64        `form:"CurrentFailoverLevel"`
	ClusterMaintenanceModeStatus     string       `form:"ClusterMaintenanceModeStatus"`
	OverallStatus                    string       `form:"OverallStatus"`
	Hosts                            []*HostInfo  `form:"Hosts"`
	HostCount                        int64        `form:"HostCount"`
	VM                               []*VMPoint   `form:"VM"`
	VMCount                          int64        `form:"VMCount"`
	Storage                          []*Datastore `form:"Storage"`
	StorageCount                     int64        `form:"StorageCount"`
	Perf                             []*CLPerf    `form:"Perf"`
	PerfCount                        int64        `form:"PerfCount"`
}

// ClusterListRecord — краткая запись кластера для формирования справочных списков.
type ClusterListRecord struct {
	LockFlag
	ID         int64  `form:"ID"`
	Vcenter    string `form:"Vcenter"`
	Datacenter string `form:"Datacenter"`
	Name       string `form:"Name"`
}

// NetInterfacePoint — один сетевой интерфейс (одна пара MAC+IP) хоста ESXi
// или гостевой ОС виртуальной машины, в структурированном виде. Добавлено
// аддитивно (Stage 1 доработки хранения сетевых интерфейсов серверов, см.
// CHANGELOG.md, запись про ServerNetworkInterface) как замена на будущее
// (Stage 2) текущему способу хранения IP/MAC как ";"-разделённых строк в
// VMPoint.IPAddress/MacAddress/Network и HostInfo.IPAddress/MacAddress —
// пока используется ТОЛЬКО для параллельного накопления данных в новую
// таблицу models.ServerNetworkInterface, никак не заменяя старые поля.
//
// NetworkName заполняется только для источника VM guest net (vm.Guest.Net,
// портгруппа), SubnetMask - только для источника ESXi host vnic
// (hi.Config.Network.Vnic) - оба поля пустые для другого источника.
type NetInterfacePoint struct {
	MacAddress  string `form:"MacAddress"`
	IPAddress   string `form:"IPAddress"`
	NetworkName string `form:"NetworkName"` // имя портгруппы (только VM guest net)
	SubnetMask  string `form:"SubnetMask"`  // маска подсети (только ESXi host vnic)
}

// HostInfo описывает хост ESXi: аппаратные характеристики (вендор, модель,
// серийный номер, CPU/память), состояние (питание, режим обслуживания) и
// агрегированные метрики производительности (min/max/avg).
type HostInfo struct {
	LockFlag
	ID                    int64           `form:"ID"`
	Vcenter               string          `form:"Vcenter"`
	Datacenter            string          `form:"Datacenter"`
	Cluster               string          `form:"Cluster"`
	ClusterID             string          `form:"ClusterID"` //ClusterId = s-msk-vc-01.global.bcs:domain-c2638
	Name                  string          `form:"Name"`
	KeyName               string          `form:"KeyName"`
	Vendor                string          `form:"Vendor"` //HostSystemInfo
	Model                 string          `form:"Model"`
	SerialNumber          string          `form:"SerialNumber"`
	VirtualSerialNumber   string          `form:"VirtualSerialNumber"`
	EnclosureSerialNumber string          `form:"EnclosureSerialNumber"`
	Product               types.AboutInfo `form:"Product"`         //подробная информация о esxi
	ProductFullName       string          `form:"ProductFullName"` //строка с наименование esxi с версией и редакцией
	UUID                  string          `form:"UUID"`
	PowerState            bool            `form:"PowerState"` //true host включен
	InMaintenanceMode     bool            `form:"InMaintenanceMode"`
	CPUModel              string          `form:"CPUModel"`
	CPUMhz                int32           `form:"CPUMhz"`
	NumCPUPkgs            int16           `form:"NumCPUPkgs"`
	NumCPUCores           int16           `form:"NumCPUCores"`
	NumCPUThreads         int16           `form:"NumCPUThreads"`
	NumNics               int32           `form:"NumNics"`
	IPAddress             string          `form:"IPAddress"`  //IP v4 адреса через разделитель ;
	MacAddress            string          `form:"MacAddress"` //Mac адреса через разделитель ;
	// Interfaces — структурированное (не ";"-склеенное) представление
	// перебора hi.Config.Network.Vnic, из которого выше строятся
	// IPAddress/MacAddress. Добавлено аддитивно (Stage 1 доработки
	// хранения сетевых интерфейсов, см. CHANGELOG.md) - существующие поля
	// выше и код, их заполняющий, не менялись. SubnetMask заполняется из
	// vnic.Spec.Ip.SubnetMask (то же поле HostIpConfig, что и уже
	// используемый в проекте vnic.Spec.Ip.IpAddress).
	Interfaces                       []NetInterfacePoint `form:"Interfaces"`
	NumHBAs                          int32               `form:"NumHBAs"`
	MemorySizeGB                     float64             `form:"MemorySizeGB"`
	HostMaxVirtualDiskCapacity       float64             `form:"HostMaxVirtualDiskCapacity"`
	TagName                          string              `form:"TagName"`             //Имя 1 тэга для хоста (Код для справочника)
	TagDescription                   string              `form:"TagDescription"`      //Описание 1 тэга для хоста
	Tags                             []TagInfo           `form:"Tags" json:"Tags"`    //Все назначенные vmware-тэги (с категориями)
	TagsLoaded                       bool                `form:"TagsLoaded" json:"-"` // true, если последний опрос vSphere по тегам успешен
	CPUUsageMaximum                  float64             `form:"CPUUsageMaximum"`
	CPUUsageMaximumTime              time.Time           `form:"CPUUsageMaximumTime"`
	CPUUsageAverage                  float64             `form:"CPUUsageAverage"`
	CPUUsageMinimum                  float64             `form:"CPUUsageMinimum"`
	CPUUsageMinimumTime              time.Time           `form:"CPUUsageMinimumTime"`
	MemUsageMaximum                  float64             `form:"MemUsageMaximum"`
	MemUsageMaximumTime              time.Time           `form:"MemUsageMaximumTime"`
	MemUsageAverage                  float64             `form:"MemUsageAverage"`
	MemUsageMinimum                  float64             `form:"MemUsageMinimum"`
	MemUsageMinimumTime              time.Time           `form:"MemUsageMinimumTime"`
	DiskUsageMaximum                 float64             `form:"DiskUsageMaximum"`
	DiskUsageMaximumTime             time.Time           `form:"DiskUsageMaximumTime"`
	DiskUsageAverage                 float64             `form:"DiskUsageAverage"`
	DiskUsageMinimum                 float64             `form:"DiskUsageMinimum"`
	DiskUsageMinimumTime             time.Time           `form:"DiskUsageMinimumTime"`
	DiskTotalReadLatencyMaximum      float64             `form:"DiskTotalReadLatencyMaximum"`
	DiskTotalReadLatencyMaximumTime  time.Time           `form:"DiskTotalReadLatencyMaximumTime"`
	DiskTotalReadLatencyAverage      float64             `form:"DiskTotalReadLatencyAverage"`
	DiskTotalReadLatencyMinimum      float64             `form:"DiskTotalReadLatencyMinimum"`
	DiskTotalReadLatencyMinimumTime  time.Time           `form:"DiskTotalReadLatencyMinimumTime"`
	DiskTotalWriteLatencyMaximum     float64             `form:"DiskTotalWriteLatencyMaximum"`
	DiskTotalWriteLatencyMaximumTime time.Time           `form:"DiskTotalWriteLatencyMaximumTime"`
	DiskTotalWriteLatencyAverage     float64             `form:"DiskTotalWriteLatencyAverage"`
	DiskTotalWriteLatencyMinimum     float64             `form:"DiskTotalWriteLatencyMinimum"`
	DiskTotalWriteLatencyMinimumTime time.Time           `form:"DiskTotalWriteLatencyMinimumTime"`
	DiskWriteMaximum                 float64             `form:"DiskWriteMaximum"`
	DiskWriteMaximumTime             time.Time           `form:"DiskWriteMaximumTime"`
	DiskWriteAverage                 float64             `form:"DiskWriteAverage"`
	DiskWriteMinimum                 float64             `form:"DiskWriteMinimum"`
	DiskWriteMinimumTime             time.Time           `form:"DiskWriteMinimumTime"`
	DiskReadMaximum                  float64             `form:"DiskReadMaximum"`
	DiskReadMaximumTime              time.Time           `form:"DiskReadMaximumTime"`
	DiskReadAverage                  float64             `form:"DiskReadAverage"`
	DiskReadMinimum                  float64             `form:"DiskReadMinimum"`
	DiskReadMinimumTime              time.Time           `form:"DiskReadMinimumTime"`
	NetUsageMaximum                  float64             `form:"NetUsageMaximum"`
	NetUsageMaximumTime              time.Time           `form:"NetUsageMaximumTime"`
	NetUsageAverage                  float64             `form:"NetUsageAverage"`
	NetUsageMinimum                  float64             `form:"NetUsageMinimum"`
	NetUsageMinimumTime              time.Time           `form:"NetUsageMinimumTime"`
	CPUBilling                       float64             `form:"CPUBilling"`  // в мегагерц часах
	MemBilling                       float64             `form:"MemBilling"`  // в мегабайт часах
	DiskBilling                      float64             `form:"DiskBilling"` // по занимаемому месту в гигабайт часах
	NetBilling                       float64             `form:"NetBilling"`  // в мегабайт часах
	Perf                             []*HSPerf           `form:"Perf"`        //14.08.2024
	PerfCount                        int64               `form:"PerfCount"`
}

// для сортировки

// ByName реализует sort.Interface для сортировки mo.VirtualMachine по имени.
type ByName []mo.VirtualMachine

func (n ByName) Len() int           { return len(n) }
func (n ByName) Swap(i, j int)      { n[i], n[j] = n[j], n[i] }
func (n ByName) Less(i, j int) bool { return n[i].Name < n[j].Name }

// VMListID реализует sort.Interface для сортировки VMPoint по идентификатору ID.
type VMListID []VMPoint

func (n VMListID) Len() int           { return len(n) }
func (n VMListID) Swap(i, j int)      { n[i], n[j] = n[j], n[i] }
func (n VMListID) Less(i, j int) bool { return n[i].ID < n[j].ID }

// VMPerfCPUorMEM реализует sort.Interface для сортировки VMPoint по убыванию
// максимальной (а при равенстве — средней) нагрузки CPU или памяти.
type VMPerfCPUorMEM []VMPoint

func (n VMPerfCPUorMEM) Len() int      { return len(n) }
func (n VMPerfCPUorMEM) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n VMPerfCPUorMEM) Less(i, j int) bool {
	jMax := 0.0
	if n[j].CPUUsageMaximum > n[j].MemUsageMaximum {
		jMax = n[j].CPUUsageMaximum
	} else {
		jMax = n[j].MemUsageMaximum
	}

	iMax := 0.0
	if n[i].CPUUsageMaximum > n[i].MemUsageMaximum {
		iMax = n[i].CPUUsageMaximum
	} else {
		iMax = n[i].MemUsageMaximum
	}

	jAverMax := 0.0
	if n[j].CPUUsageAverage/float64(n[j].PerfCount) > n[j].MemUsageAverage/float64(n[j].PerfCount) {
		jAverMax = n[j].CPUUsageAverage / float64(n[j].PerfCount)
	} else {
		jAverMax = n[j].MemUsageAverage / float64(n[j].PerfCount)
	}

	iAverMax := 0.0
	if n[i].CPUUsageAverage/float64(n[i].PerfCount) > n[i].MemUsageAverage/float64(n[i].PerfCount) {
		iAverMax = n[i].CPUUsageAverage / float64(n[i].PerfCount)
	} else {
		iAverMax = n[i].MemUsageAverage / float64(n[i].PerfCount)
	}
	if iMax == jMax {
		return iAverMax > jAverMax
	}
	return iMax > jMax
}

// VMListCluster реализует sort.Interface для сортировки VMPoint по имени кластера.
type VMListCluster []VMPoint

func (n VMListCluster) Len() int      { return len(n) }
func (n VMListCluster) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n VMListCluster) Less(i, j int) bool {
	if strings.Compare(n[i].Cluster, n[j].Cluster) < 0 {
		return true
	}
	return false
}

// VMListName реализует sort.Interface для сортировки VMPoint по имени виртуальной машины.
type VMListName []VMPoint

func (n VMListName) Len() int      { return len(n) }
func (n VMListName) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n VMListName) Less(i, j int) bool {
	if strings.Compare(n[i].Name, n[j].Name) < 0 {
		return true
	}
	return false
}

// HSListID реализует sort.Interface для сортировки HostInfo по идентификатору ID.
type HSListID []HostInfo

func (n HSListID) Len() int           { return len(n) }
func (n HSListID) Swap(i, j int)      { n[i], n[j] = n[j], n[i] }
func (n HSListID) Less(i, j int) bool { return n[i].ID < n[j].ID }

// HSListName реализует sort.Interface для сортировки HostInfo по имени.
type HSListName []*HostInfo

func (n HSListName) Len() int           { return len(n) }
func (n HSListName) Swap(i, j int)      { n[i], n[j] = n[j], n[i] }
func (n HSListName) Less(i, j int) bool { return n[i].Name < n[j].Name }

// ClusterName реализует sort.Interface для сортировки кластеров по имени.
type ClusterName []*Cluster

func (n ClusterName) Len() int           { return len(n) }
func (n ClusterName) Swap(i, j int)      { n[i], n[j] = n[j], n[i] }
func (n ClusterName) Less(i, j int) bool { return n[i].Name < n[j].Name }

// ClusterCPUPerf реализует sort.Interface для сортировки кластеров по убыванию
// суммарной вычислительной мощности хостов (МГц × число ядер).
type ClusterCPUPerf []*Cluster

func (n ClusterCPUPerf) Len() int      { return len(n) }
func (n ClusterCPUPerf) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n ClusterCPUPerf) Less(i, j int) bool {
	var summI, summJ float64
	for _, hs := range n[i].Hosts {
		summI = summI + float64(hs.CPUMhz)*float64(hs.NumCPUCores)
	}
	for _, hs := range n[j].Hosts {
		summJ = summJ + float64(hs.CPUMhz)*float64(hs.NumCPUCores)
	}
	return !(summI < summJ) //сортировка по убыванию
}

// ClusterDate реализует sort.Interface для сортировки кластеров по возрастанию даты (Date).
type ClusterDate []*Cluster

func (n ClusterDate) Len() int      { return len(n) }
func (n ClusterDate) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n ClusterDate) Less(i, j int) bool {
	return (n[i].Date.Before(n[j].Date)) //сортировка сортировка по возрастанию
}

// ClusterVcenter реализует sort.Interface для сортировки кластеров по связке Vcenter/Datacenter/Name.
type ClusterVcenter []*Cluster

func (n ClusterVcenter) Len() int      { return len(n) }
func (n ClusterVcenter) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n ClusterVcenter) Less(i, j int) bool {
	a := fmt.Sprintf("%s%s%s", n[i].Vcenter, n[i].Datacenter, n[i].Name)
	b := fmt.Sprintf("%s%s%s", n[j].Vcenter, n[j].Datacenter, n[j].Name)
	return (a < b) //сортировка сортировка по возрастанию
}
