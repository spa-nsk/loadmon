package oneview

import "testing"

// TestApplyFirmwareToIdentity: identity.RomVersion/MpFirmwareVersion
// дозаполняются из /firmware, если OneView не отдал их в server-hardware
// (2026-12-08).
func TestApplyFirmwareToIdentity(t *testing.T) {
	exp := &ServerExport{Firmware: []FirmwareComponent{
		{Name: "System ROM", Version: "U32 v2.76 (10/15/2024)"},
		{Name: "iLO 5", Version: "2.78"},
		{Name: "Smart Array P408i-a SR Gen10", Version: "5.61"},
	}}
	applyFirmwareToIdentity(exp)
	if exp.Identity.RomVersion != "U32 v2.76 (10/15/2024)" {
		t.Errorf("RomVersion = %q", exp.Identity.RomVersion)
	}
	if exp.Identity.MpFirmwareVersion != "2.78" {
		t.Errorf("MpFirmwareVersion = %q", exp.Identity.MpFirmwareVersion)
	}

	// Заполненные значения не перетираются.
	exp2 := &ServerExport{Identity: ServerIdentity{RomVersion: "manual", MpFirmwareVersion: "9.99"},
		Firmware: []FirmwareComponent{{Name: "System ROM", Version: "x"}, {Name: "iLO", Version: "y"}}}
	applyFirmwareToIdentity(exp2)
	if exp2.Identity.RomVersion != "manual" || exp2.Identity.MpFirmwareVersion != "9.99" {
		t.Errorf("значения изменены: %+v", exp2.Identity)
	}
}
