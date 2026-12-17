package models

import "time"

// DatastorePerf — снимок метрик производительности датастора vSphere
// (LoadDatastoreMetricN), сохраняется периодическим заданием
// util3d-object-snapshot. Используется отчётами по датасторам на странице
// ИТ-систем; сырые снимки хранятся 30 суток.
type DatastorePerf struct {
	Id            int64     `form:"Id" orm:"auto;pk"`
	Vcenter       string    `form:"Vcenter" orm:"size(255);index"`
	Datacenter    string    `form:"Datacenter" orm:"size(255);index"`
	Cluster       string    `form:"Cluster" orm:"size(255);index"`
	DatastoreName string    `form:"DatastoreName" orm:"size(255);index"`
	UID           string    `form:"UID" orm:"size(255);index"`
	Start         time.Time `form:"Start" orm:"index"`

	ReadIops       float64 `form:"ReadIops" orm:"digits(16);decimals(4)"`
	WriteIops      float64 `form:"WriteIops" orm:"digits(16);decimals(4)"`
	ReadMBps       float64 `form:"ReadMBps" orm:"digits(16);decimals(6)"`
	WriteMBps      float64 `form:"WriteMBps" orm:"digits(16);decimals(6)"`
	ReadLatencyMs  float64 `form:"ReadLatencyMs" orm:"digits(16);decimals(6)"`
	WriteLatencyMs float64 `form:"WriteLatencyMs" orm:"digits(16);decimals(6)"`
}

func (m *DatastorePerf) TableName() string { return "datastore_perf" }

func (m *DatastorePerf) TableUnique() [][]string {
	return [][]string{{"Vcenter", "Datacenter", "Cluster", "DatastoreName", "Start"}}
}
