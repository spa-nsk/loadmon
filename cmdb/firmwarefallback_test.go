package cmdb

import (
	"testing"

	oneview "github.com/spa-nsk/oneview2"
	models "loadmon/models"
)

// TestApplyFirmwareFallback: если OneView не заполнил identity.RomVersion/
// MpFirmwareVersion, версии берутся из Server.Firmware (System ROM / iLO).
func TestApplyFirmwareFallback(t *testing.T) {
	srv := &oneview.Server{Firmware: []oneview.FirmwareComponent{
		{Name: "System ROM", Version: "U32 v2.76 (10/15/2024)"},
		{Name: "iLO 5", Version: "2.78"},
		{Name: "Smart Array P408i-a SR Gen10", Version: "5.61"},
	}}
	h := &models.ServerHardware{}
	applyFirmwareFallback(h, srv)
	if h.RomVersion != "U32 v2.76 (10/15/2024)" {
		t.Errorf("RomVersion = %q", h.RomVersion)
	}
	if h.MpFirmwareVersion != "2.78" {
		t.Errorf("MpFirmwareVersion = %q", h.MpFirmwareVersion)
	}

	// Уже заполненные значения не перетираются.
	h2 := &models.ServerHardware{RomVersion: "manual", MpFirmwareVersion: "9.99"}
	applyFirmwareFallback(h2, srv)
	if h2.RomVersion != "manual" || h2.MpFirmwareVersion != "9.99" {
		t.Errorf("ручные значения изменены: %q / %q", h2.RomVersion, h2.MpFirmwareVersion)
	}
}
