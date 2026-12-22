-- Проверка количества записей, сделанных суточным сохранением VMware,
-- в разрезе кластеров.
--
-- Показывает для последнего прогона SaveMetricData (берётся максимальная
-- cluster_record.date) по каждому кластеру:
--   * сколько создано host_record (хостов кластера);
--   * сколько создано vm_record (виртуальных машин кластера);
--   * сколько строк host_perf привязано к этим host_record;
--   * сколько строк vm_perf привязано к этим vm_record.
--
-- Только SELECT, ничего не меняет. Запуск (PostgreSQL):
--   psql -U loadmon -d loadmon -f sql/check_cluster_save_counts.sql
--
-- Для другого прогона замените блок latest на нужную метку запуска,
-- например:
--   SELECT timestamptz '2026-12-21 23:59:59+07' AS run_date
--
-- Важно про сырые метрики:
--   * vm_perf пишется и ночным SaveMetricData (точки из vSphere), и
--     пятиминутными снимками SaveUtil3DObjectSnapshot;
--   * host_perf ночным SaveMetricData не пишется — его заполняет только
--     SaveUtil3DObjectSnapshot (раз в 5 минут) для последних HostRecord;
--   * поэтому host_perf_rows/vm_perf_rows — это все строки, привязанные к
--     записям данного прогона, а не строго число строк, вставленных внутри
--     SaveMetricData.

WITH latest AS (
    SELECT max(date) AS run_date
    FROM cluster_record
),
clusters AS (
    SELECT
        cr.id          AS cluster_record_id,
        cr.cluster_id  AS cluster_spr_id,
        cr.name        AS cluster_name,
        cr.vcenter,
        cr.datacenter,
        cr.date        AS cluster_record_date
    FROM cluster_record cr
    CROSS JOIN latest l
    WHERE cr.date = l.run_date
),
host_counts AS (
    SELECT hr.cluster_id AS cluster_record_id, count(*) AS host_records
    FROM host_record hr
    JOIN clusters c ON c.cluster_record_id = hr.cluster_id
    GROUP BY hr.cluster_id
),
vm_counts AS (
    SELECT vr.cluster_id AS cluster_record_id, count(*) AS vm_records
    FROM vm_record vr
    JOIN clusters c ON c.cluster_record_id = vr.cluster_id
    GROUP BY vr.cluster_id
),
host_perf_counts AS (
    SELECT hr.cluster_id AS cluster_record_id, count(hp.id) AS host_perf_rows
    FROM host_record hr
    JOIN clusters c ON c.cluster_record_id = hr.cluster_id
    LEFT JOIN host_perf hp ON hp.host_id = hr.id
    GROUP BY hr.cluster_id
),
vm_perf_counts AS (
    SELECT vr.cluster_id AS cluster_record_id, count(vp.id) AS vm_perf_rows
    FROM vm_record vr
    JOIN clusters c ON c.cluster_record_id = vr.cluster_id
    LEFT JOIN vm_perf vp ON vp.v_m_id = vr.id
    GROUP BY vr.cluster_id
)
SELECT
    c.cluster_record_id,
    c.cluster_spr_id,
    c.cluster_name,
    c.vcenter,
    c.datacenter,
    c.cluster_record_date,
    COALESCE(hc.host_records, 0)    AS host_records,
    COALESCE(vc.vm_records, 0)      AS vm_records,
    COALESCE(hpc.host_perf_rows, 0) AS host_perf_rows,
    COALESCE(vpc.vm_perf_rows, 0)   AS vm_perf_rows
FROM clusters c
LEFT JOIN host_counts hc       ON hc.cluster_record_id = c.cluster_record_id
LEFT JOIN vm_counts vc         ON vc.cluster_record_id = c.cluster_record_id
LEFT JOIN host_perf_counts hpc ON hpc.cluster_record_id = c.cluster_record_id
LEFT JOIN vm_perf_counts vpc   ON vpc.cluster_record_id = c.cluster_record_id
ORDER BY c.cluster_name, c.cluster_record_id;
