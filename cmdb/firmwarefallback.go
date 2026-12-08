package cmdb

import (
	"strings"

	oneview "github.com/spa-nsk/oneview2"
	models "loadmon/models"
)

// firmwareVersionByName ищет версию прошивки в списке OneView по именам
// компонентов (например, "System ROM", "iLO 5"): именно эти данные OneView
// отдаёт в Server.Firmware, даже когда identity.RomVersion/MpFirmwareVersion
// пусты.
func firmwareVersionByName(list []oneview.FirmwareComponent, patterns ...string) string {
	for _, f := range list {
		name := strings.ToLower(strings.TrimSpace(f.Name))
		if name == "" {
			continue
		}
		for _, p := range patterns {
			if strings.Contains(name, p) {
				if v := strings.TrimSpace(f.Version); v != "" {
					return v
				}
			}
		}
	}
	return ""
}

// applyFirmwareFallback заполняет версии BIOS/iLO из списка компонентов
// прошивки OneView, если identity-поля пусты. 2026-12-08: на части серверов
// (в т.ч. Gen10/Gen11) OneView не заполняет identity.RomVersion/
// mpFirmwareVersion, но отдаёт System ROM/iLO в /server-hardware/{id}/firmware.
func applyFirmwareFallback(h *models.ServerHardware, srv *oneview.Server) {
	if h == nil || srv == nil || len(srv.Firmware) == 0 {
		return
	}
	if strings.TrimSpace(h.RomVersion) == "" {
		if v := firmwareVersionByName(srv.Firmware, "system rom", "bios"); v != "" {
			h.RomVersion = v
		}
	}
	if strings.TrimSpace(h.MpFirmwareVersion) == "" {
		if v := firmwareVersionByName(srv.Firmware, "ilo", "management processor", "integrated management"); v != "" {
			h.MpFirmwareVersion = v
		}
	}
}
