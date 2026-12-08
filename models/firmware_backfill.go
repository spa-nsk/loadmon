package models

import (
	"log"
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

// BackfillServerFirmwareVersions дозаполняет пустые ServerHardware.RomVersion/
// MpFirmwareVersion из уже сохранённых компонентов прошивки (Type=10),
// которые cmdb.SyncServerHardwareComponents пишет из OneView Server.Firmware.
//
// Зачем: на части серверов OneView не отдаёт identity.RomVersion/
// mpFirmwareVersion (поля пустые), но в /server-hardware/{id}/firmware есть
// System ROM и iLO. До 2026-12-08 такие серверы оставались с пустыми
// «BIOS/ROM» и «Прошивка контроллера» в карточке /sprsrv/hwconfedit-tab,
// хотя компоненты Type=10 в БД уже были.
//
// Идемпотентно: трогает только пустые поля; запускается при старте.
func BackfillServerFirmwareVersions() error {
	o := orm.NewOrm()
	var hws []*ServerHardware
	if _, err := o.QueryTable(new(ServerHardware)).All(&hws); err != nil {
		return err
	}
	var comps []*ServerHardwareComponents
	if _, err := o.QueryTable(new(ServerHardwareComponents)).Filter("Type", 10).All(&comps); err != nil {
		return err
	}
	byServer := make(map[int64][]*ServerHardwareComponents, len(comps))
	for _, c := range comps {
		if c != nil && c.ServerId > 0 {
			byServer[c.ServerId] = append(byServer[c.ServerId], c)
		}
	}
	updated := 0
	for _, h := range hws {
		if h == nil || (strings.TrimSpace(h.RomVersion) != "" && strings.TrimSpace(h.MpFirmwareVersion) != "") {
			continue
		}
		var bios, ilo string
		for _, c := range byServer[h.Id] {
			if c == nil {
				continue
			}
			if bios == "" {
				bios = firmwareFromComponentModel(c.Model, "bios")
			}
			if ilo == "" {
				ilo = firmwareFromComponentModel(c.Model, "ilo")
			}
		}
		changed := false
		if strings.TrimSpace(h.RomVersion) == "" && bios != "" {
			h.RomVersion = bios
			changed = true
		}
		if strings.TrimSpace(h.MpFirmwareVersion) == "" && ilo != "" {
			h.MpFirmwareVersion = ilo
			changed = true
		}
		if !changed {
			continue
		}
		if _, err := o.Update(h, "RomVersion", "MpFirmwareVersion"); err != nil {
			log.Printf("models.BackfillServerFirmwareVersions: server Id=%d: %v", h.Id, err)
			continue
		}
		updated++
	}
	if updated > 0 {
		log.Printf("models.BackfillServerFirmwareVersions: дозаполнено версий прошивки у %d серверов", updated)
	}
	return nil
}

// firmwareFromComponentModel извлекает версию из Model компонента Type=10.
// Model формируется как "<Name> v<Version> (<State>)" (см.
// cmdb/syncserverhardwarecomponents.go), например:
//
//	"System ROM vU32 v2.76 (10/15/2024) (Current)" -> "U32 v2.76 (10/15/2024)"
//	"iLO 5 v2.78 (Current)"                        -> "2.78"
func firmwareFromComponentModel(model, kind string) string {
	m := strings.TrimSpace(model)
	if m == "" {
		return ""
	}
	// Срезаем только завершающее состояние "(Current)"/"(Pending)"; дата в
	// версии System ROM тоже в скобках ("(10/15/2024)"), поэтому состояние
	// распознаём по отсутствию цифр и "/" внутри скобок.
	if strings.HasSuffix(m, ")") {
		if i := strings.LastIndex(m, " ("); i > 0 {
			state := strings.TrimSpace(m[i+2 : len(m)-1])
			if state != "" && !strings.ContainsAny(state, "0123456789/") {
				m = strings.TrimSpace(m[:i])
			}
		}
	}
	lower := strings.ToLower(m)
	switch kind {
	case "bios":
		const p = "system rom v"
		if strings.HasPrefix(lower, p) {
			return strings.TrimSpace(m[len(p):])
		}
	case "ilo":
		if strings.HasPrefix(lower, "ilo") {
			if i := strings.LastIndex(m, " v"); i >= 0 {
				return strings.TrimSpace(m[i+2:])
			}
		}
	}
	return ""
}
