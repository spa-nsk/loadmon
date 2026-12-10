package cmdb

import "testing"

func TestIsVCLSVM(t *testing.T) {
	cases := map[string]bool{
		"vCLS-1a2b3c":             true,
		"vcls-0000":               true,
		"  VCLS-xyz  ":            true,
		"vCLS":                    false,
		"vCLSfoo":                 false,
		"DC0_C0_RP0_VM0":          false,
		"my-vCLS-vm":              false,
		"":                        false,
		"vSphere Cluster Service": false,
	}
	for name, want := range cases {
		if got := IsVCLSVM(name); got != want {
			t.Errorf("IsVCLSVM(%q)=%v, ожидалось %v", name, got, want)
		}
	}
}
