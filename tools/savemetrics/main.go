// Команда savemetrics запускает ночное сохранение метрик (cmdb.SaveMetricData)
// вручную, без ожидания 23:59.
//
// SaveMetricData получает снимок инфраструктуры через gRPC у запущенного
// metrics_grpc, поэтому перед запуском сервис metrics_grpc должен работать.
//
// Запуск:
//
//	LOADMON_CONFIG=/path/to/app2.json go run ./tools/savemetrics
package main

import (
	"log"

	"loadmon/cmdb"
	"loadmon/config"
)

func main() {
	if _, err := config.ConfigData.LoadConfigData(); err != nil {
		log.Fatalf("savemetrics: конфигурация: %v", err)
	}
	if err := config.ConfigData.InitParams(); err != nil {
		log.Printf("savemetrics: InitParams: %v", err)
	}
	config.ConfigData.DBMigrate = false
	config.ConfigData.DBConvertMode = false
	config.DBInit()
	cmdb.NightlySaveWorkers = config.ConfigData.EffectiveNightlySaveWorkers()

	log.Println("savemetrics: запускаю cmdb.SaveMetricData()")
	cmdb.SaveMetricData()
	log.Println("savemetrics: готово")
}
