package models

import "testing"

// TestFirmwareFromComponentModel: разбор Model компонента Type=10 (формат
// "<Name> v<Version> (<State>)") для BIOS и iLO — 2026-12-08.
func TestFirmwareFromComponentModel(t *testing.T) {
	cases := []struct {
		model, kind, want string
	}{
		{"System ROM vU32 v2.76 (10/15/2024) (Current)", "bios", "U32 v2.76 (10/15/2024)"},
		{"System ROM vU32 v2.76 (10/15/2024)", "bios", "U32 v2.76 (10/15/2024)"},
		{"iLO 5 v2.78 (Current)", "ilo", "2.78"},
		{"iLO 5 v2.78", "ilo", "2.78"},
		{"Smart Array P408i-a SR Gen10 v5.61 (Current)", "bios", ""},
		{"Smart Array P408i-a SR Gen10 v5.61 (Current)", "ilo", ""},
		{"", "bios", ""},
	}
	for _, c := range cases {
		if got := firmwareFromComponentModel(c.model, c.kind); got != c.want {
			t.Errorf("firmwareFromComponentModel(%q, %q) = %q, ожидалось %q", c.model, c.kind, got, c.want)
		}
	}
}
