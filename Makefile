.PHONY: proto proto-tools

# Установить закреплённые protoc и плагины в .tools/.
proto-tools:
	./tools/proto/install.sh

# Перегенерировать protocol/*.pb.go из protocol/*.proto.
proto: proto-tools
	./tools/proto/generate.sh

# Ручной запуск ночного сохранения метрик (SaveMetricData).
savemetrics:
	go run ./tools/savemetrics
