#!/usr/bin/env bash
# Полный стенд отладки Loadmon: PostgreSQL + эмуляторы VMware/OneView/Zabbix/СХД
# + metrics_grpc (и, по желанию, server_web_new).
#
#   deploy/test/run-stand.sh                # поднять всё и оставить в фоне
#   deploy/test/run-stand.sh --reset        # пересоздать БД с нуля и наполнить
#   deploy/test/run-stand.sh --seed         # только перенаполнить данные
#   deploy/test/run-stand.sh --web          # дополнительно запустить server_web_new :9001
#   deploy/test/run-stand.sh --no-build     # без пересборки бинарников
#   deploy/test/run-stand.sh --wait         # не выходить, держать стенд в этой сессии (Ctrl+C — стоп)
#   deploy/test/run-stand.sh --stop         # остановить процессы стенда (БД остаётся)
#   deploy/test/run-stand.sh --stop-all     # остановить процессы и контейнер PostgreSQL
#   deploy/test/run-stand.sh --status       # показать состояние
#
# Компоненты и порты:
#   PostgreSQL (docker)      127.0.0.1:55432
#   vcsim (VMware)           https://127.0.0.1:8989
#   oneview-simulator        http://127.0.0.1:8740 (API 7400), :8300 (API 300)
#   zabbixmock               http://127.0.0.1:18080/api_jsonrpc.php
#   doradosim (Huawei СХД)   https://127.0.0.1:8088
#   metrics_grpc             gRPC :50063/:50064, Prometheus :9090
#   server_web_new           http://127.0.0.1:9001 (с --web)
#
# Логи и pid-файлы: .dsh-tools/run/stand/
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BIN="$ROOT/.dsh-tools/bin"
RUN="$ROOT/.dsh-tools/run/stand"
COMPOSE="$ROOT/deploy/test/docker-compose.yml"
CONFIG="$ROOT/deploy/test/app2.stand.json"
WEB_CONFIG="$ROOT/deploy/test/app2.test.json"
DB_PORT=55432

DO_RESET=0
DO_SEED=0
DO_WEB=0
DO_BUILD=1
DO_WAIT=0
ACTION=start

while [ $# -gt 0 ]; do
  case "$1" in
    --reset) DO_RESET=1; DO_SEED=1; shift ;;
    --seed) DO_SEED=1; shift ;;
    --web) DO_WEB=1; shift ;;
    --no-build) DO_BUILD=0; shift ;;
    --wait) DO_WAIT=1; shift ;;
    --stop) ACTION=stop; shift ;;
    --stop-all) ACTION=stop-all; shift ;;
    --status) ACTION=status; shift ;;
    -h|--help) awk 'NR>1 && /^#/ {sub(/^# ?/, ""); print; next} NR>1 && !/^#/ {exit}' "${BASH_SOURCE[0]}"; exit 0 ;;
    *) echo "Неизвестный аргумент: $1" >&2; exit 2 ;;
  esac
done

port_open() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

DOCKER_MODE=""
dk() {
  if [ "$DOCKER_MODE" = sg ]; then
    sg docker -c "$(printf '%q ' "$@")"
  else
    "$@"
  fi
}

detect_docker() {
  [ -n "$DOCKER_MODE" ] && return 0
  if docker info >/dev/null 2>&1; then
    DOCKER_MODE=direct
  elif sg docker -c 'docker info' >/dev/null 2>&1; then
    DOCKER_MODE=sg
  else
    echo "Docker недоступен, а база на 127.0.0.1:$DB_PORT не слушает." >&2
    echo "Запустите Docker или проверьте членство в группе docker." >&2
    exit 1
  fi
}

ensure_go_cache() {
  local cache="${GOCACHE:-$HOME/.cache/go-build}"
  if ! mkdir -p "$cache" 2>/dev/null || [ ! -w "$cache" ]; then
    export GOCACHE="$ROOT/.dsh-tools/gocache"
    export GOMODCACHE="$ROOT/.dsh-tools/gomodcache"
    mkdir -p "$GOCACHE" "$GOMODCACHE"
  fi
}

wait_port() {
  local p="$1" tries="${2:-90}"
  for _ in $(seq 1 "$tries"); do
    port_open "$p" && return 0
    sleep 1
  done
  return 1
}

start_proc() {
  local name="$1"; shift
  local bin="${1:-}"
  if [ -f "$RUN/$name.pid" ]; then
    local oldpid; oldpid="$(cat "$RUN/$name.pid")"
    if kill -0 "$oldpid" 2>/dev/null; then
      # pid мог достаться другому процессу после перезапуска сессии — сверяем cmdline
      local cmd; cmd="$(tr '\0' ' ' < "/proc/$oldpid/cmdline" 2>/dev/null || true)"
      case "$cmd" in
        *"$(basename "${bin:-x}")"*)
          echo "  $name уже запущен (pid $oldpid)"
          return 0
          ;;
      esac
    fi
    rm -f "$RUN/$name.pid"
  fi
  # setsid — отдельная сессия: процесс переживает завершение команды,
  # которая запустила стенд (иначе харнес убивает всю группу процессов).
  setsid nohup "$@" >"$RUN/$name.log" 2>&1 < /dev/null &
  echo $! >"$RUN/$name.pid"
  echo "  $name → pid $! (лог $RUN/$name.log)"
}

stop_proc() {
  local name="$1" pidf="$RUN/$1.pid"
  [ -f "$pidf" ] || return 0
  local pid; pid="$(cat "$pidf")"
  if kill -0 "$pid" 2>/dev/null; then
    kill "$pid" 2>/dev/null || true
    for _ in $(seq 1 20); do kill -0 "$pid" 2>/dev/null || break; sleep 0.5; done
    kill -9 "$pid" 2>/dev/null || true
    echo "  $name остановлен"
  fi
  rm -f "$pidf"
}

status_line() {
  local name="$1" port="$2"
  if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
    echo "  $name: слушает :$port"
  elif [ -f "$RUN/$name.pid" ] && kill -0 "$(cat "$RUN/$name.pid")" 2>/dev/null; then
    echo "  $name: процесс есть, порт :$port пока закрыт (стартует?)"
  else
    echo "  $name: не запущен"
  fi
}

mkdir -p "$RUN" "$BIN"

case "$ACTION" in
  stop|stop-all)
    echo "== Останавливаю стенд"
    for n in web metrics_grpc doradosim zabbixmock oneview-simulator vcsim; do stop_proc "$n"; done
    if [ "$ACTION" = stop-all ]; then
      if port_open "$DB_PORT" || docker info >/dev/null 2>&1 || sg docker -c 'docker info' >/dev/null 2>&1; then
        detect_docker
        dk docker compose -f "$COMPOSE" down
        echo "  PostgreSQL остановлен (данные сохранены)"
      fi
    fi
    exit 0
    ;;
  status)
    echo "== Статус стенда"
    status_line postgres "$DB_PORT"
    status_line vcsim 8989
    status_line oneview-simulator 8740
    status_line zabbixmock 18080
    status_line doradosim 8088
    status_line metrics_grpc 50063
    status_line web 9001
    exit 0
    ;;
esac

ensure_go_cache

# --- база -------------------------------------------------------------------
if [ "$DO_RESET" = 1 ]; then
  detect_docker
  echo "== Пересоздаю контейнер PostgreSQL"
  dk docker compose -f "$COMPOSE" down -v
fi
if ! port_open "$DB_PORT"; then
  detect_docker
  echo "== Запускаю PostgreSQL"
  dk docker compose -f "$COMPOSE" up -d
  wait_port "$DB_PORT" 90 || { echo "PostgreSQL не поднялся" >&2; exit 1; }
else
  echo "== PostgreSQL уже слушает :$DB_PORT"
fi

# --- сборка -----------------------------------------------------------------
if [ "$DO_BUILD" = 1 ]; then
  echo "== Собираю бинарники"
  ( cd "$ROOT" && go build -o "$BIN/metrics_grpc" ./metrics_grpc \
      && go build -o "$BIN/vcsim" ./tools/vcsim \
      && go build -o "$BIN/zabbixmock" ./tools/zabbixmock \
      && go build -o "$BIN/doradosim" ./tools/doradosim )
  ( cd "$ROOT/oneview2" && go build -o "$BIN/oneview-simulator" ./cmd/oneview-simulator )
fi
for b in metrics_grpc vcsim oneview-simulator zabbixmock doradosim; do
  [ -x "$BIN/$b" ] || { echo "нет бинарника $BIN/$b (запустите без --no-build)" >&2; exit 1; }
done

# --- наполнение ---------------------------------------------------------------
if [ "$DO_SEED" = 1 ]; then
  echo "== Наполняю БД (tools/testseed -reset)"
  ( cd "$ROOT" && LOADMON_CONFIG="$WEB_CONFIG" go run ./tools/testseed -reset >"$RUN/seed.log" 2>&1 ) \
    || { echo "наполнение не удалось, см. $RUN/seed.log" >&2; exit 1; }
  tail -15 "$RUN/seed.log"
fi

# --- эмуляторы ----------------------------------------------------------------
echo "== Запускаю эмуляторы"
start_proc vcsim "$BIN/vcsim" -config "$ROOT/tools/vcsim/conf/vcsim.json"
start_proc oneview-simulator "$BIN/oneview-simulator" -config "$ROOT/oneview2/simulator/simconfig.example.json"
start_proc zabbixmock "$BIN/zabbixmock" -addr 127.0.0.1:18080 -token zbx-token \
  -names "srv-app-01,srv-db-01,srv-backup-01,srv-mon-01,srv-file-01"
start_proc doradosim "$BIN/doradosim" -addr 127.0.0.1:8088

for p in 8989 8740 18080 8088; do
  wait_port "$p" 120 || { echo "эмулятор на :$p не поднялся (см. $RUN/*.log)" >&2; exit 1; }
done

# --- сборщик и веб -------------------------------------------------------------
echo "== Запускаю metrics_grpc"
start_proc metrics_grpc env LOADMON_CONFIG="$CONFIG" "$BIN/metrics_grpc"
wait_port 50063 120 || { echo "metrics_grpc не поднялся, см. $RUN/metrics_grpc.log" >&2; exit 1; }

if [ "$DO_WEB" = 1 ]; then
  echo "== Запускаю server_web_new"
  "$ROOT/deploy/test/run-web.sh" --no-build --port 9001 >"$RUN/web.log" 2>&1 &
  echo $! >"$RUN/web.pid"
  wait_port 9001 120 || { echo "server_web_new не поднялся, см. $RUN/web.log" >&2; exit 1; }
fi

echo
echo "== Стенд запущен"
status_line postgres "$DB_PORT"
status_line vcsim 8989
status_line oneview-simulator 8740
status_line zabbixmock 18080
status_line doradosim 8088
status_line metrics_grpc 50063
[ "$DO_WEB" = 1 ] && status_line web 9001
echo
echo "  метрики СХД и Zabbix появляются в БД в течение ~1 минуты"
echo "  логи: $RUN/*.log"
echo "  остановка: $0 --stop    (с БД: $0 --stop-all)"

if [ "$DO_WAIT" = 1 ]; then
  echo "== Держу стенд в этой сессии (Ctrl+C: $0 --stop)"
  while true; do
    sleep 5
    if [ -f "$RUN/metrics_grpc.pid" ] && ! kill -0 "$(cat "$RUN/metrics_grpc.pid")" 2>/dev/null; then
      echo "metrics_grpc завершился — смотрите $RUN/metrics_grpc.log" >&2
      exit 1
    fi
  done
fi
