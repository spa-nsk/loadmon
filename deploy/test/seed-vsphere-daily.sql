-- ТОЛЬКО ДЛЯ ТЕСТОВОЙ БД. Тестовое заполнение суточных записей vSphere
-- для /sprsrv/utilization.
-- Нужно потому, что отчёт читает cluster_record/host_record, а штатная
-- ночная агрегация SaveMetricData выполняется только в 23:59:59.
-- Запуск: psql ... -f deploy/test/seed-vsphere-daily.sql
-- Повторный запуск безопасен: сначала удаляются сегодняшние synthetic-записи.

BEGIN;

DELETE FROM host_record
WHERE date >= date_trunc('day', now()) - interval '2 days'
  AND server_id >= 900000;

DELETE FROM cluster_record
WHERE date >= date_trunc('day', now()) - interval '2 days'
  AND cluster_id IN (SELECT id FROM cluster_spr_records WHERE stat = 1);

INSERT INTO cluster_record (
    cluster_id, date, vcenter, datacenter, name,
    cpu_mhz_avg, all_num_cpu_pkgs, all_num_cpu_cores, all_num_cpu_threads,
    all_memory_size_g_b, all_capacity_gb, all_free_space_gb, all_percent_used,
    cpu_usage_maximum, cpu_usage_average, cpu_usage_minimum,
    mem_usage_maximum, mem_usage_average, mem_usage_minimum,
    disk_usage_maximum, disk_usage_average, disk_usage_minimum,
    disk_read_average, disk_write_average, net_usage_average,
    host_count, v_m_count, storage_count
)
SELECT
    id, date_trunc('day', now()), vcenter, datacenter, name,
    24000, 2, 32, 64,
    2048, 100000 + id * 1000, 60000 + id * 500, 40 + (id * 11) % 40,
    55 + (id * 7) % 35, 25 + (id * 13) % 45, 5 + (id * 3) % 15,
    70 + (id * 5) % 25, 45 + (id * 17) % 40, 20 + (id * 3) % 20,
    150 + (id * 9) % 250, 80 + (id * 7) % 120, 20 + (id * 5) % 50,
    40 + (id * 3) % 80, 25 + (id * 5) % 60, 15 + (id * 2) % 40,
    6, 30, 4
FROM cluster_spr_records
WHERE stat = 1;

INSERT INTO host_record (
    server_id, cluster_id, date, vcenter, datacenter, cluster, name,
    vendor, model, cpu_model, cpu_mhz, num_cpu_pkgs, num_cpu_cores,
    num_cpu_threads, num_nics, ip_address, num_h_b_as, memory_size_g_b,
    host_max_virtual_disk_capacity,
    cpu_usage_maximum, cpu_usage_average, cpu_usage_minimum,
    mem_usage_maximum, mem_usage_average, mem_usage_minimum,
    disk_usage_maximum, disk_usage_average, disk_usage_minimum,
    disk_read_average, disk_write_average, net_usage_average
)
SELECT
    900000 + row_number() OVER (ORDER BY c.id, g),
    c.id, c.date, c.vcenter, c.datacenter, c.name,
    split_part(c.name, '-', 1) || '-esx-' || substr(c.name, strpos(c.name, '-') + 1) || '-' || lpad(g::text, 2, '0'),
    'VMware', 'ESXi', 'Xeon', 2400, 2, 32, 64, 2,
    '10.0.' || (c.id % 250) || '.' || (10 + g), 2, 512, 100000,
    55 + (c.id * 7 + g * 3) % 35, 25 + (c.id * 13 + g * 5) % 45, 5 + (g * 2) % 15,
    70 + (c.id * 5 + g) % 25, 45 + (c.id * 17 + g * 3) % 40, 20 + (g * 3) % 20,
    80 + (c.id * 9 + g * 7) % 120, 40 + (c.id * 11 + g * 5) % 80, 10 + (g * 3) % 30,
    20 + (c.id * 2 + g * 3) % 60, 15 + (c.id * 3 + g * 2) % 40, 8 + (c.id + g * 2) % 25
FROM cluster_record c
CROSS JOIN generate_series(1, 6) AS g
WHERE c.date = date_trunc('day', now())
  AND c.cluster_id IN (SELECT id FROM cluster_spr_records WHERE stat = 1);

COMMIT;
