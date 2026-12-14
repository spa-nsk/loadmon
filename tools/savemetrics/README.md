# savemetrics

Ручной запуск `cmdb.SaveMetricData()` без ожидания 23:59.

`SaveMetricData` читает снимок инфраструктуры через gRPC у запущенного
`metrics_grpc`, поэтому сервис должен работать.

```sh
LOADMON_CONFIG=/path/to/app2.json make savemetrics
# или
LOADMON_CONFIG=/path/to/app2.json go run ./tools/savemetrics
```

Команда пишет суточные `cluster_record`/`host_record`/`vm_record`, а также
`host_perf`/`vm_perf` за текущие сутки.
