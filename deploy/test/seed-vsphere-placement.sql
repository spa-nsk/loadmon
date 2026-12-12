-- ТОЛЬКО ДЛЯ ТЕСТОВОЙ БД.
-- Размещает тестовые гипервизоры vcsim (host_record.*_esx_*) в шкафах
-- трёх площадок: DC0 -> ЦОД «Север», DC1 -> ЦОД «Восток»,
-- DC2 -> ЦОД «Юг». По 24 хоста на площадку, по 8 хостов (2U) в шкафу.
-- Запуск: psql ... -f deploy/test/seed-vsphere-placement.sql

BEGIN;

-- Площадка для третьего датацентра vcsim.
INSERT INTO cmdb_datacenter_site (name, alt_name, is_datacenter, address, floor, room, code_jira, annotation)
SELECT 'ЦОД «Юг»', 'DC-SOUTH', true, 'г. Новосибирск, ул. Южная, 5', '1', 'Зал 1', 'DCS', 'Тестовая площадка vcsim DC2'
WHERE NOT EXISTS (SELECT 1 FROM cmdb_datacenter_site WHERE alt_name = 'DC-SOUTH');

-- По три шкафа на площадку.
INSERT INTO cmdb_rack_cabinet (datacenter_site_id, name, alt_name, model, u_height)
SELECT s.id, v.name, v.alt_name, 'APC NetShelter SX', 42
FROM (VALUES
    ('DC-NORTH', 'R01-03', 'A-03'),
    ('DC-EAST',  'R02-02', 'B-02'),
    ('DC-EAST',  'R02-03', 'B-03'),
    ('DC-SOUTH', 'R03-01', 'C-01'),
    ('DC-SOUTH', 'R03-02', 'C-02'),
    ('DC-SOUTH', 'R03-03', 'C-03')
) AS v(site_alt, name, alt_name)
JOIN cmdb_datacenter_site s ON s.alt_name = v.site_alt
WHERE NOT EXISTS (
    SELECT 1 FROM cmdb_rack_cabinet rc
    WHERE rc.datacenter_site_id = s.id AND rc.name = v.name
);

-- Пересоздаём только синтетические записи vcsim.
DELETE FROM server_spr_records
WHERE serial_number LIKE 'VCSIM-%'
  AND name ~ '.*-esx-[0-9]+$';

DELETE FROM server_hardware WHERE serial_num LIKE 'VCSIM-%';

DO $$
DECLARE
    r RECORD;
    site_id BIGINT;
    rack_id BIGINT;
    hw_id BIGINT;
    spr_id BIGINT;
    rack_name TEXT;
    prefix TEXT;
    rack_no INT;
    pos INT;
BEGIN
    FOR r IN
        SELECT hr.vcenter, hr.datacenter, hr.cluster, hr.name,
               row_number() OVER (PARTITION BY hr.datacenter ORDER BY hr.cluster, hr.name) AS rn
        FROM host_record hr
        WHERE hr.date = date_trunc('day', now())
          AND hr.name ~ '.*-esx-[0-9]+$'
        ORDER BY hr.datacenter, hr.cluster, hr.name
    LOOP
        prefix := CASE r.datacenter
            WHEN 'DC0' THEN 'R01'
            WHEN 'MSK-DC01' THEN 'R01'
            WHEN 'DC1' THEN 'R02'
            WHEN 'NSK-DC01' THEN 'R02'
            WHEN 'DC2' THEN 'R03'
            WHEN 'EKB-DC01' THEN 'R03'
            ELSE NULL
        END;
        IF prefix IS NULL THEN
            CONTINUE;
        END IF;

        site_id := CASE r.datacenter
            WHEN 'DC0' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-NORTH')
            WHEN 'MSK-DC01' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-NORTH')
            WHEN 'DC1' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-EAST')
            WHEN 'NSK-DC01' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-EAST')
            WHEN 'DC2' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-SOUTH')
            WHEN 'EKB-DC01' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-SOUTH')
        END;

        rack_no := ((r.rn - 1) / 8) + 1;
        pos := ((r.rn - 1) % 8) * 2 + 1;
        rack_name := prefix || '-' || lpad(rack_no::text, 2, '0');

        SELECT id INTO rack_id FROM cmdb_rack_cabinet
        WHERE datacenter_site_id = site_id AND name = rack_name;
        IF rack_id IS NULL THEN
            CONTINUE;
        END IF;

        INSERT INTO server_hardware (
            server_id, vendor, model, form_factor, serial_num, virtual_serial_num,
            c_p_u_model, c_p_u_count, core_per_c_p_u, core_m_hz, memory_mb,
            rack_cabinet_id, start_unit_pos, size_unit, active, power_state,
            source_update_type, time__mfy
        ) VALUES (
            0, 'VMware', 'ESXi', 1, 'VCSIM-' || r.name, 'VCSIM-' || r.name,
            'Xeon', 2, 16, 2400, 524288,
            rack_id, pos, 2, 1, 1, 2, now()
        ) RETURNING id INTO hw_id;

        INSERT INTO server_spr_records (
            type, serial_number, vcenter, datacenter, cluster, name, name_f_q_d_n,
            h_w_spr_id, type_work, critical_level, stat, power_state, active,
            source_update_type, time__mfy
        ) VALUES (
            2, 'VCSIM-' || r.name, r.vcenter, r.datacenter, r.cluster, r.name, r.name,
            hw_id, 1, 1, 1, 1, 1, 2, now()
        ) RETURNING id INTO spr_id;

        UPDATE server_hardware SET server_id = spr_id WHERE id = hw_id;

        -- HostRecord.ServerId должен ссылаться на ServerSprRecords.Id, иначе
        -- /sprsrv/utildatacenter не сможет пройти цепочку размещения
        -- HostRecord -> ServerSprRecords.HWSprId -> ServerHardware.RackCabinetId.
        UPDATE host_record
        SET server_id = spr_id
        WHERE name = r.name
          AND date = date_trunc('day', now());
    END LOOP;
END $$;

COMMIT;

-- Тестовые суточные записи ВМ для отчёта по площадкам: по 10 ВМ на кластер.
-- (VMRecord.ClusterId ссылается на ClusterRecord.Id.)
BEGIN;
DELETE FROM vm_record
WHERE date >= date_trunc('day', now()) - interval '2 days'
  AND v_m_spr_id IN (
      SELECT id FROM vm_spr_record
      WHERE vcenter = '127.0.0.1:8989'
        AND cluster ~ '^(DC[0-9]+_C[0-9]+|(MSK|NSK|EKB)-[A-Z0-9-]+)$'
  );

INSERT INTO vm_record (
    server_id, v_m_spr_id, cluster_id, date,
    vm__num_c_p_u, vm__num_cores, vm__memory_size_g_b,
    vm__esx_host, vm_name, vm__ip_address, vm__network, vm__num_ethernet_cards, vm__num_virtual_disks,
    vm__disk_committed_g_b, vm__disk_uncommitted_g_b,
    vm__capacity_gb, vm__free_space_gb, vm__percent_used,
    disk_read_average, disk_write_average, net_usage_average,
    disk_read_iops_average, disk_write_iops_average,
    cpu_usage_maximum, cpu_usage_average, cpu_usage_minimum,
    mem_usage_maximum, mem_usage_average, mem_usage_minimum,
    disk_usage_maximum, disk_usage_average, disk_usage_minimum
)
SELECT
    0, v.id, c.id, date_trunc('day', now()),
    2, 4, 8,
    h.name, 'vm-' || lower(v.cluster) || '-' || lpad(v.rn::text, 2, '0'),
    '10.20.' || (v.id % 250) || '.' || (v.id % 200 + 1), 'VLAN-100', 1, 2,
    100, 0, 200, 80, 60,
    10 + (v.id % 30), 5 + (v.id % 20), 2 + (v.id % 12),
    80 + (v.id % 80), 40 + (v.id % 40),
    70 + (v.id % 20), 40 + (v.id % 30), 10 + (v.id % 10),
    75 + (v.id % 20), 45 + (v.id % 30), 20 + (v.id % 10),
    80 + (v.id % 100), 30 + (v.id % 60), 10 + (v.id % 30)
FROM (
    SELECT id, cluster, vm__esx_host,
           row_number() OVER (PARTITION BY cluster ORDER BY id) AS rn
    FROM vm_spr_record
    WHERE vcenter = '127.0.0.1:8989'
      AND cluster ~ '^(DC[0-9]+_C[0-9]+|(MSK|NSK|EKB)-[A-Z0-9-]+)$'
) v
JOIN cluster_record c
  ON c.name = v.cluster
 AND c.date = date_trunc('day', now())
JOIN LATERAL (
    SELECT hr.name
    FROM host_record hr
    WHERE hr.date = date_trunc('day', now())
      AND hr.cluster = v.cluster
    ORDER BY hr.name
    OFFSET ((v.rn - 1) % 6)
    LIMIT 1
) h ON true
WHERE v.rn <= 10;
COMMIT;

-- Тестовое размещение СХД по площадкам (для колонок Storage* в /sprsrv/utildatacenter).
BEGIN;
DELETE FROM storage_system_placement
WHERE annotation = 'vcsim placement seed';

INSERT INTO storage_system_placement (
    storage_systems_id, rack_cabinet_id, datacenter_site_id,
    start_unit_pos, end_unit_pos, size_unit, is_primary, annotation, time__mfy
)
SELECT s.id, rc.id, rc.datacenter_site_id,
       30, 31, 2, true, 'vcsim placement seed', now()
FROM (VALUES
    ('DORADO-01', 'R01-01', 'DC-NORTH'),
    ('UNITY-01',  'R02-01', 'DC-EAST'),
    ('DE4000-01', 'R03-01', 'DC-SOUTH')
) AS v(short_name, rack_name, site_alt)
JOIN storage_systems s ON s.short_name = v.short_name
JOIN cmdb_datacenter_site site ON site.alt_name = v.site_alt
JOIN cmdb_rack_cabinet rc ON rc.name = v.rack_name AND rc.datacenter_site_id = site.id;
COMMIT;
