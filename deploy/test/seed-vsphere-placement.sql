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
FROM cmdb_datacenter_site s
CROSS JOIN (VALUES
    ('R01-03', 'A-03'), ('R02-02', 'B-02'), ('R02-03', 'B-03'),
    ('R03-01', 'C-01'), ('R03-02', 'C-02'), ('R03-03', 'C-03')
) AS v(name, alt_name)
WHERE s.alt_name IN ('DC-NORTH', 'DC-EAST', 'DC-SOUTH')
  AND NOT EXISTS (
      SELECT 1 FROM cmdb_rack_cabinet rc
      WHERE rc.datacenter_site_id = s.id AND rc.name = v.name
  );

-- Пересоздаём только синтетические записи vcsim.
DELETE FROM server_spr_records
WHERE serial_number LIKE 'VCSIM-%'
  AND name ~ '^DC[0-9]+_C[0-9]+-esx-[0-9]+$';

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
          AND hr.name ~ '^DC[0-9]+_C[0-9]+-esx-[0-9]+$'
        ORDER BY hr.datacenter, hr.cluster, hr.name
    LOOP
        prefix := CASE r.datacenter
            WHEN 'DC0' THEN 'R01'
            WHEN 'DC1' THEN 'R02'
            WHEN 'DC2' THEN 'R03'
            ELSE NULL
        END;
        IF prefix IS NULL THEN
            CONTINUE;
        END IF;

        site_id := CASE r.datacenter
            WHEN 'DC0' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-NORTH')
            WHEN 'DC1' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-EAST')
            WHEN 'DC2' THEN (SELECT id FROM cmdb_datacenter_site WHERE alt_name = 'DC-SOUTH')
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
