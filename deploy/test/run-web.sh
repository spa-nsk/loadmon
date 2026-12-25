#!/usr/bin/env bash
# Запуск server_web_new на тестовой базе PostgreSQL (deploy/test).
#
#   deploy/test/run-web.sh                 # поднять БД, собрать при необходимости и запустить на :9001
#   deploy/test/run-web.sh --seed          # + наполнить БД (tools/testseed -reset)
#   deploy/test/run-web.sh --reset         # пересоздать контейнер с нуля и наполнить
#   deploy/test/run-web.sh --port 9002     # другой порт (не трогая conf/app.conf в репозитории)
#   deploy/test/run-web.sh --no-build      # без пересборки бинарника
#   deploy/test/run-web.sh --stop-db       # остановить контейнер PostgreSQL
#
# Docker нужен только чтобы поднять/пересоздать контейнер: если база уже
# слушает 127.0.0.1:55432, скрипт работает без доступа к docker-демону.
# В DSH-песочнице docker-сокет доступен только через `sg docker` (группа не
# попадает в сессию) — скрипт сам это определяет.
# Если домашний кэш Go недоступен для записи (та же песочница), сборка идёт
# через .dsh-tools/gocache и .dsh-tools/gomodcache.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE="$ROOT/deploy/test/docker-compose.yml"
CONFIG="$ROOT/deploy/test/app2.test.json"
BIN="$ROOT/.dsh-tools/bin/server_web_new"
DB_PORT=55432

PORT=9001
DO_SEED=0
DO_RESET=0
DO_BUILD=1
STOP_DB=0

usage() {
  awk 'NR>1 && /^#/ {sub(/^# ?/, ""); print; next} NR>1 && !/^#/ {exit}' "${BASH_SOURCE[0]}"
}

while [ $# -gt 0 ]; do
  case "$1" in
    --port) PORT="${2:?--port требует номер}"; shift 2 ;;
    --seed) DO_SEED=1; shift ;;
    --reset) DO_RESET=1; DO_SEED=1; shift ;;
    --no-build) DO_BUILD=0; shift ;;
    --stop-db) STOP_DB=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Неизвестный аргумент: $1" >&2; usage; exit 2 ;;
  esac
done

port_open() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

DOCKER_MODE=""
detect_docker() {
  if docker info >/dev/null 2>&1; then
    DOCKER_MODE=direct
  elif sg docker -c 'docker info' >/dev/null 2>&1; then
    DOCKER_MODE=sg
  else
    echo "Docker недоступен: нет доступа к /var/run/docker.sock." >&2
    echo "Проверьте, что демон запущен, а пользователь входит в группу docker" >&2
    echo "(после добавления в группу нужен повторный вход или запуск через 'sg docker')." >&2
    exit 1
  fi
}

dk() {
  if [ "$DOCKER_MODE" = sg ]; then
    sg docker -c "$(printf '%q ' "$@")"
  else
    "$@"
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

wait_db() {
  local tries="${1:-90}"
  for _ in $(seq 1 "$tries"); do
    if port_open "$DB_PORT"; then return 0; fi
    sleep 1
  done
  return 1
}

# --- база -------------------------------------------------------------------
if [ "$STOP_DB" = 1 ]; then
  detect_docker
  dk docker compose -f "$COMPOSE" down
  echo "Контейнер PostgreSQL остановлен (данные сохранены в томе loadmon_pgdata)."
  exit 0
fi

if [ "$DO_RESET" = 1 ]; then
  detect_docker
  echo "== Пересоздаю контейнер PostgreSQL (данные будут удалены)"
  dk docker compose -f "$COMPOSE" down -v
fi

if ! port_open "$DB_PORT"; then
  detect_docker
  if [ -z "$(dk docker compose -f "$COMPOSE" ps --status running -q postgres 2>/dev/null)" ]; then
    echo "== Запускаю PostgreSQL"
    dk docker compose -f "$COMPOSE" up -d
  else
    echo "== PostgreSQL уже запущен, жду готовности"
  fi
  if ! wait_db 90; then
    echo "PostgreSQL не поднялся на 127.0.0.1:$DB_PORT за 90 с." >&2
    dk docker compose -f "$COMPOSE" logs --tail=30 postgres >&2 || true
    exit 1
  fi
else
  echo "== PostgreSQL уже слушает 127.0.0.1:$DB_PORT"
fi

# --- бинарник ---------------------------------------------------------------
ensure_go_cache
if [ "$DO_BUILD" = 1 ]; then
  echo "== Собираю server_web_new"
  ( cd "$ROOT" && go build -o "$BIN" ./server_web_new )
fi
[ -x "$BIN" ] || { echo "Нет бинарника $BIN (запустите без --no-build)." >&2; exit 1; }

# --- наполнение -------------------------------------------------------------
if [ "$DO_SEED" = 1 ]; then
  echo "== Наполняю тестовую БД"
  ( cd "$ROOT" && LOADMON_CONFIG="$CONFIG" go run ./tools/testseed -reset )
fi

# --- каталог запуска (beego ищет conf/, views/, static/ в рабочей директории) --
RUN="$ROOT/.dsh-tools/run/web-$PORT"
# Вложения справки/базы знаний должны переживать перезапуск тестового
# веб-процесса: каталог запуска пересоздаётся, но uploads сохраняем.
UPLOADS_BACKUP="$ROOT/.dsh-tools/run/web-${PORT}-uploads"
if [ -d "$RUN/uploads" ]; then
  rm -rf "$UPLOADS_BACKUP"
  cp -a "$RUN/uploads" "$UPLOADS_BACKUP"
fi
rm -rf "$RUN"
mkdir -p "$RUN/conf" "$RUN/reports"
if [ -d "$UPLOADS_BACKUP" ]; then
  mv "$UPLOADS_BACKUP" "$RUN/uploads"
fi
cp -a "$ROOT/server_web_new/conf/." "$RUN/conf/"
sed -i "s/^[[:space:]]*httpport[[:space:]]*=.*/httpport = $PORT/" "$RUN/conf/app.conf"
ln -s "$ROOT/server_web_new/views" "$RUN/views"
ln -s "$ROOT/server_web_new/static" "$RUN/static"

if port_open "$PORT"; then
  echo "Порт $PORT уже занят — запустите с --port <другой>." >&2
  exit 1
fi

echo
echo "== server_web_new: http://127.0.0.1:$PORT"
echo "   вход: admin@test.local / admin  (администратор, Priv 3)"
echo "         viewer@test.local / viewer (только просмотр)"
echo "   конфигурация: $CONFIG"
echo "   остановка: Ctrl+C"
echo

cd "$RUN"
exec env LOADMON_CONFIG="$CONFIG" "$BIN"
