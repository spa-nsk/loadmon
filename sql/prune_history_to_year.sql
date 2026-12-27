-- =============================================================================
-- Обрезка исторических данных БД: оставить только записи за указанный год.
--
-- PostgreSQL. Перед запуском сделайте резервную копию БД.
--
-- Скрипт просматривает ВСЕ таблицы с датой/временем (блок ниже), но удаляет
-- строки только из исторических/метрических/журнальных таблиц. Текущие
-- справочники и текущее состояние не трогаются, даже если у них есть поля
-- time__mfy / time_mfy / time_create / даты договоров и т.п.:
--
--   НЕ УДАЛЯЮТСЯ (текущие/справочные):
--     server_spr_records, server_spr_records_arch, server_hardware,
--     server_hardware_components, blade_systems, storage_systems,
--     storage_system_placement, storage_volumes, storage_disk,
--     storage_enclosure, storage_pool, switch_spr_records, tape_library,
--     san_systems, cmdb_* (справочники), datacenter_spr_records,
--     vcenter_spr_records, cluster_spr_records, network_spr_records,
--     ip_address_spr_records, zabbix_host, scom_host, server_network_interface,
--     vmware_tags, users, help_* (справка и обращения), vcenter_alarm
--     (актуальные алармы), vcenter_alarm_sync, insight_vm,
--     model_personal_equipment, cmdb_models_end_life.
--
--   УДАЛЯЮТСЯ строки вне выбранного года (и с NULL в дате/времени) из:
--     метрик и суточных агрегатов, журналов событий/изменений, логов
--     импорта/пользователей, истории владения и старых отчётов.
--
-- Удаление выполняется батчами по 1000 строк; после каждого батча COMMIT
-- (общей транзакции нет). При остановке скрипта уже удалённые батчи остаются
-- удалёнными, а неотработанные данные — на месте. Для сжатия свободного
-- пространства после обрезки используйте отдельный скрипт
-- sql/vacuum_after_prune.sql.
--
-- ПАРАМЕТР (год): измените только значение ниже.
-- Формат дат в timestamptz-границах года учитывает часовой пояс из
-- app.history_keep_timezone; для календарных date-колонок используются
-- календарные границы года.
-- =============================================================================

SET app.history_keep_year = '2026';
SET app.history_keep_timezone = 'Asia/Novosibirsk';

-- -----------------------------------------------------------------------------
-- 1. Полный список таблиц, где есть дата/время (только чтение).
--    Этот запрос ничего не меняет; по нему видно, что скрипт не пропустил
--    таблицы с временными колонками. Удаляются только таблицы из списка
--    targets в блоке ниже; остальные перечисленные таблицы — текущие данные.
-- -----------------------------------------------------------------------------
SELECT c.table_name,
       string_agg(c.column_name || ' (' || c.data_type || ')',
                  ', ' ORDER BY c.ordinal_position) AS date_time_columns
FROM information_schema.columns c
WHERE c.table_schema = current_schema()
  AND c.data_type IN ('date', 'timestamp without time zone', 'timestamp with time zone')
GROUP BY c.table_name
ORDER BY c.table_name;

-- -----------------------------------------------------------------------------
-- 2. Удаление исторических строк вне выбранного года.
--    Батчами по 1000 строк; каждый батч фиксируется отдельным COMMIT.
--    Запускать без внешнего BEGIN/COMMIT (обычный psql -f, не psql -1).
-- -----------------------------------------------------------------------------
DROP PROCEDURE IF EXISTS prune_history_to_year_batches(integer, text);

CREATE OR REPLACE PROCEDURE prune_history_to_year_batches(keep_year integer, keep_tz text)
LANGUAGE plpgsql
AS $$
DECLARE
    start_date date        := make_date(keep_year, 1, 1);
    end_date   date        := make_date(keep_year + 1, 1, 1);
    start_ts   timestamptz := make_timestamptz(keep_year, 1, 1, 0, 0, 0, keep_tz);
    end_ts     timestamptz := make_timestamptz(keep_year + 1, 1, 1, 0, 0, 0, keep_tz);
    start_local timestamp  := start_ts AT TIME ZONE keep_tz;
    end_local   timestamp  := end_ts AT TIME ZONE keep_tz;
    batch_size integer      := 1000;
    t          record;
    col_type   text;
    deleted    bigint;
    total      bigint;
BEGIN
    -- Таблица + основная временная колонка, по которой определяется год.
    -- Для таблиц с несколькими датами (date + time_mfy и т.п.) берётся
    -- именно дата события/метрики, а не служебное время изменения записи.
    FOR t IN
        SELECT * FROM (VALUES
            ('blade_power_record',     'date'),
            ('cluster_perf',           'start'),
            ('cluster_record',         'date'),
            ('datastore_perf',         'start'),
            ('hardware_event_log',     'time'),
            ('host_perf',              'start'),
            ('host_record',            'date'),
            ('insight_vm_perf',        'time'),
            ('itilium_import_log',     'time'),
            ('rack_power_record',      'date'),
            ('report',                 'time'),
            ('server_metric',          'collected_at'),
            ('server_metric_record',   'date'),
            ('server_ownership_history','date'),
            ('server_perf_zabbix',     'date'),
            ('server_power_metric',    'collected_at'),
            ('server_power_record',    'date'),
            ('server_spr_event_log',   'time'),
            ('site_power_record',      'date'),
            ('storage_event_log',      'time'),
            ('storage_lun_metric',     'collected_at'),
            ('storage_lun_metric_record','date'),
            ('storage_metric',         'collected_at'),
            ('storage_metric_record',  'date'),
            ('storage_power_metric',   'collected_at'),
            ('storage_power_record',   'date'),
            ('userlog',                'time'),
            ('vcenter_alarm_event',    'time'),
            ('vm_perf',                'start'),
            ('vm_record',              'date'),
            ('zabbix_item',            'clock')
        ) AS src(table_name, time_column)
    LOOP
        SELECT c.data_type
        INTO col_type
        FROM information_schema.columns c
        WHERE c.table_schema = current_schema()
          AND c.table_name = t.table_name
          AND c.column_name = t.time_column;

        IF col_type IS NULL THEN
            RAISE NOTICE 'ПРОПУСК %: нет колонки % (или таблицы) - возможно, другая версия схемы',
                t.table_name, t.time_column;
            CONTINUE;
        END IF;

        total := 0;
        LOOP
            IF col_type = 'date' THEN
                EXECUTE format(
                    'DELETE FROM %I WHERE id IN (SELECT id FROM %I WHERE %I IS NULL OR %I < $1 OR %I >= $2 LIMIT %s)',
                    t.table_name, t.table_name, t.time_column, t.time_column, t.time_column, batch_size
                ) USING start_date, end_date;
            ELSIF col_type = 'timestamp without time zone' THEN
                EXECUTE format(
                    'DELETE FROM %I WHERE id IN (SELECT id FROM %I WHERE %I IS NULL OR %I < $1 OR %I >= $2 LIMIT %s)',
                    t.table_name, t.table_name, t.time_column, t.time_column, t.time_column, batch_size
                ) USING start_local, end_local;
            ELSE
                EXECUTE format(
                    'DELETE FROM %I WHERE id IN (SELECT id FROM %I WHERE %I IS NULL OR %I < $1 OR %I >= $2 LIMIT %s)',
                    t.table_name, t.table_name, t.time_column, t.time_column, t.time_column, batch_size
                ) USING start_ts, end_ts;
            END IF;

            GET DIAGNOSTICS deleted = ROW_COUNT;
            total := total + deleted;
            COMMIT;
            EXIT WHEN deleted < batch_size;
        END LOOP;

        RAISE NOTICE '%: удалено строк вне % года: % (батчами по %)',
            t.table_name, keep_year, total, batch_size;
    END LOOP;
END $$;

CALL prune_history_to_year_batches(
    current_setting('app.history_keep_year')::int,
    current_setting('app.history_keep_timezone')
);

DROP PROCEDURE IF EXISTS prune_history_to_year_batches(integer, text);

-- -----------------------------------------------------------------------------
-- 3. Проверка результата (только чтение).
-- -----------------------------------------------------------------------------
SELECT c.table_name,
       string_agg(c.column_name, ', ' ORDER BY c.ordinal_position) AS date_time_columns
FROM information_schema.columns c
WHERE c.table_schema = current_schema()
  AND c.data_type IN ('date', 'timestamp without time zone', 'timestamp with time zone')
GROUP BY c.table_name
ORDER BY c.table_name;

-- Сжатие свободного пространства (VACUUM FULL) выполняется отдельно:
--   psql -v ON_ERROR_STOP=1 -U ... -d ... -f sql/vacuum_after_prune.sql
