-- Проверка истории утилизации на рабочей БД (PostgreSQL).
--
-- Только SELECT: ничего не меняет, можно выполнять на проде.
-- Запуск:
--   psql -U loadmon -d loadmon -f sql/check_utilization_history.sql
--
-- Зона: отчёты /sprsrv/vmperfperiod и /sprsrv/clusterperfperiod считают
-- границы суток в локальной зоне процесса. Если сервер loadmon работает не
-- в Asia/Novosibirsk — замените зону в AT TIME ZONE ниже.
--
-- Период проверки: последние 30 дней. Для периода "с 1 декабря" замените
-- now() - interval '30 days' на timestamptz '2026-12-01 00:00:00+07'.

-- ===========================================================================
-- 1. ГЛАВНЫЙ ВЕРДИКТ: сдвинут ли vm_record на следующие сутки относительно
--    cluster_record того же прогона.
--
-- Если vm_next_day > 0 — это подтверждение ошибки записи: ночное сохранение
-- перевалило за полночь, VM записались следующим днём, и vmperfperiod за
-- запрошенные сутки их не видит, хотя clusterperfperiod кластер видит.
-- ===========================================================================
WITH p AS (
    SELECT timestamptz '2026-12-01 00:00:00+07' AS from_ts
),
d AS (
    SELECT
        (vr.date AT TIME ZONE 'Asia/Novosibirsk')::date AS vm_day,
        (cr.date AT TIME ZONE 'Asia/Novosibirsk')::date AS cl_day
    FROM vm_record vr
    JOIN cluster_record cr ON cr.id = vr.cluster_id
    CROSS JOIN p
    WHERE vr.date >= p.from_ts
)
SELECT
    count(*)                                                  AS pairs,
    count(*) FILTER (WHERE vm_day = cl_day)                   AS same_day,
    count(*) FILTER (WHERE vm_day = cl_day + 1)               AS vm_next_day,
    count(*) FILTER (WHERE vm_day = cl_day - 1)               AS vm_prev_day,
    count(*) FILTER (WHERE vm_day NOT IN (cl_day, cl_day + 1, cl_day - 1)) AS other,
    CASE
        WHEN count(*) = 0 THEN 'НЕТ ДАННЫХ: vm_record не связаны с cluster_record'
        WHEN count(*) FILTER (WHERE vm_day = cl_day + 1) > 0
            THEN 'FAIL: vm_record сдвинут на следующие сутки'
        WHEN count(*) FILTER (WHERE vm_day <> cl_day) > 0
            THEN 'WARN: есть расхождения дат VM и кластера'
        ELSE 'OK: даты VM и cluster_record совпадают'
    END                                                       AS verdict
FROM d;


-- ===========================================================================
-- 2. СЕМАНТИКА ИДЕНТИФИКАТОРОВ
--
-- Ожидаемо:
--   vm_record.cluster_id      -> cluster_record.id        ~100%
--   host_record.cluster_id    -> cluster_record.id        ~100%
--   cluster_record.cluster_id -> cluster_spr_records.id   ~100%
--   cluster_perf.cluster_id   -> cluster_record.id        ~100%
--   vm_perf.v_m_id            -> vm_record.id             ~100%
--
-- Строка "ошибочный ключ" показывает, сколько строк случайно/исторически
-- ссылаются на ClusterRecord.ClusterId (Id справочника) вместо ClusterRecord.Id.
-- ===========================================================================
WITH p AS (
    SELECT timestamptz '2026-12-01 00:00:00+07' AS from_ts
),
checks AS (
    SELECT
        'vm_record.cluster_id -> cluster_record.id' AS check_name,
        count(*) AS total,
        count(*) FILTER (WHERE EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.id = vr.cluster_id
        )) AS matched,
        count(*) FILTER (WHERE NOT EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.id = vr.cluster_id
        )) AS dangling
    FROM vm_record vr CROSS JOIN p
    WHERE vr.cluster_id <> 0 AND vr.date >= p.from_ts

    UNION ALL
    SELECT
        'vm_record.cluster_id -> cluster_record.cluster_id (ошибочный ключ)',
        count(*),
        count(*) FILTER (WHERE EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.cluster_id = vr.cluster_id
        )),
        count(*) FILTER (WHERE NOT EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.cluster_id = vr.cluster_id
        ))
    FROM vm_record vr CROSS JOIN p
    WHERE vr.cluster_id <> 0 AND vr.date >= p.from_ts

    UNION ALL
    SELECT
        'host_record.cluster_id -> cluster_record.id',
        count(*),
        count(*) FILTER (WHERE EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.id = hr.cluster_id
        )),
        count(*) FILTER (WHERE NOT EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.id = hr.cluster_id
        ))
    FROM host_record hr CROSS JOIN p
    WHERE hr.cluster_id <> 0 AND hr.date >= p.from_ts

    UNION ALL
    SELECT
        'cluster_record.cluster_id -> cluster_spr_records.id',
        count(*),
        count(*) FILTER (WHERE EXISTS (
            SELECT 1 FROM cluster_spr_records csr WHERE csr.id = cr.cluster_id
        )),
        count(*) FILTER (WHERE NOT EXISTS (
            SELECT 1 FROM cluster_spr_records csr WHERE csr.id = cr.cluster_id
        ))
    FROM cluster_record cr CROSS JOIN p
    WHERE cr.cluster_id <> 0 AND cr.date >= p.from_ts

    UNION ALL
    SELECT
        'cluster_perf.cluster_id -> cluster_record.id',
        count(*),
        count(*) FILTER (WHERE EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.id = cp.cluster_id
        )),
        count(*) FILTER (WHERE NOT EXISTS (
            SELECT 1 FROM cluster_record cr WHERE cr.id = cp.cluster_id
        ))
    FROM cluster_perf cp CROSS JOIN p
    WHERE cp.cluster_id <> 0 AND cp.start >= p.from_ts

    UNION ALL
    SELECT
        'vm_perf.v_m_id -> vm_record.id',
        count(*),
        count(*) FILTER (WHERE EXISTS (
            SELECT 1 FROM vm_record vr WHERE vr.id = vp.v_m_id
        )),
        count(*) FILTER (WHERE NOT EXISTS (
            SELECT 1 FROM vm_record vr WHERE vr.id = vp.v_m_id
        ))
    FROM vm_perf vp CROSS JOIN p
    WHERE vp.v_m_id <> 0 AND vp.start >= p.from_ts
)
SELECT
    check_name,
    total,
    matched,
    dangling,
    round(100.0 * matched / NULLIF(total, 0), 2) AS matched_pct,
    round(100.0 * dangling / NULLIF(total, 0), 2) AS dangling_pct
FROM checks
ORDER BY check_name;


-- ===========================================================================
-- 3. ПРИМЕРЫ СДВИГА ДАТ
-- ===========================================================================
SELECT
    vr.id                                            AS vm_record_id,
    vr.vm_name,
    (vr.date AT TIME ZONE 'Asia/Novosibirsk')::date  AS vm_day,
    cr.id                                            AS cluster_record_id,
    cr.name                                          AS cluster_name,
    (cr.date AT TIME ZONE 'Asia/Novosibirsk')::date  AS cluster_day,
    (vr.date AT TIME ZONE 'Asia/Novosibirsk')::date
        - (cr.date AT TIME ZONE 'Asia/Novosibirsk')::date AS day_diff
FROM vm_record vr
JOIN cluster_record cr ON cr.id = vr.cluster_id
WHERE vr.date >= timestamptz '2026-12-01 00:00:00+07'
  AND (vr.date AT TIME ZONE 'Asia/Novosibirsk')::date
      <> (cr.date AT TIME ZONE 'Asia/Novosibirsk')::date
ORDER BY vr.date DESC
LIMIT 50;


-- ===========================================================================
-- 4. ПОКРЫТИЕ СУТОЧНЫМИ ЗАПИСЯМИ ПО ДНЯМ
-- ===========================================================================
WITH p AS (
    SELECT timestamptz '2026-12-01 00:00:00+07' AS from_ts
),
src AS (
    SELECT (date AT TIME ZONE 'Asia/Novosibirsk')::date AS day, 'cluster_record' AS src
    FROM cluster_record CROSS JOIN p WHERE date >= p.from_ts
    UNION ALL
    SELECT (date AT TIME ZONE 'Asia/Novosibirsk')::date, 'host_record'
    FROM host_record CROSS JOIN p WHERE date >= p.from_ts
    UNION ALL
    SELECT (date AT TIME ZONE 'Asia/Novosibirsk')::date, 'vm_record'
    FROM vm_record CROSS JOIN p WHERE date >= p.from_ts
)
SELECT
    day,
    count(*) FILTER (WHERE src = 'cluster_record') AS cluster_record,
    count(*) FILTER (WHERE src = 'host_record')    AS host_record,
    count(*) FILTER (WHERE src = 'vm_record')      AS vm_record
FROM src
GROUP BY day
ORDER BY day DESC;


-- ===========================================================================
-- 5. ОСИРОТЕВШИЕ ПОДРОБНЫЕ МЕТРИКИ
--
-- В норме 0. Если >0 — cluster_perf/vm_perf ссылаются на удалённые или
-- пересозданные суточные записи; raw-ряд отчёта и 3D-таймлайн теряют точки.
-- ===========================================================================
WITH p AS (
    SELECT timestamptz '2026-12-01 00:00:00+07' AS from_ts
)
SELECT 'cluster_perf' AS table_name, count(*) AS total,
       count(*) FILTER (WHERE NOT EXISTS (
           SELECT 1 FROM cluster_record cr WHERE cr.id = cp.cluster_id
       )) AS orphan
FROM cluster_perf cp CROSS JOIN p
WHERE cp.cluster_id <> 0 AND cp.start >= p.from_ts
UNION ALL
SELECT 'vm_perf', count(*),
       count(*) FILTER (WHERE NOT EXISTS (
           SELECT 1 FROM vm_record vr WHERE vr.id = vp.v_m_id
       ))
FROM vm_perf vp CROSS JOIN p
WHERE vp.v_m_id <> 0 AND vp.start >= p.from_ts;


-- ===========================================================================
-- 6. ФАКТИЧЕСКИЙ СРОК ХРАНЕНИЯ
-- ===========================================================================
SELECT 'cluster_perf' AS table_name, count(*) AS rows,
       min(start) AS min_start, max(start) AS max_start,
       round(extract(epoch FROM (max(start) - min(start))) / 86400.0, 2) AS span_days
FROM cluster_perf
UNION ALL
SELECT 'vm_perf', count(*), min(start), max(start),
       round(extract(epoch FROM (max(start) - min(start))) / 86400.0, 2)
FROM vm_perf
UNION ALL
SELECT 'cluster_record', count(*), min(date), max(date),
       round(extract(epoch FROM (max(date) - min(date))) / 86400.0, 2)
FROM cluster_record
UNION ALL
SELECT 'host_record', count(*), min(date), max(date),
       round(extract(epoch FROM (max(date) - min(date))) / 86400.0, 2)
FROM host_record
UNION ALL
SELECT 'vm_record', count(*), min(date), max(date),
       round(extract(epoch FROM (max(date) - min(date))) / 86400.0, 2)
FROM vm_record;
