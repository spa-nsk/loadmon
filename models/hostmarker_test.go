package models

import "testing"

func TestIsHostOutsideCluster(t *testing.T) {
	cases := []struct {
		name string
		rec  ServerSprRecords
		want bool
	}{
		{"hypervisor cluster", ServerSprRecords{Type: 2, Name: "esxi-1", Cluster: "CL-1"}, false},
		{"hypervisor empty cluster", ServerSprRecords{Type: 2, Name: "esxi-1"}, false},
		{"hypervisor cluster equals host", ServerSprRecords{Type: 2, Name: "esxi-1", Cluster: "esxi-1"}, true},
		{"hypervisor cluster equals fqdn short", ServerSprRecords{Type: 2, Name: "esxi-1", NameFQDN: "esxi-1.global.bcs", Cluster: "ESXI-1"}, true},
		{"physical with empty cluster", ServerSprRecords{Type: 0, Name: "srv-1"}, false},
		{"vm with cluster", ServerSprRecords{Type: 1, Name: "vm-1", Cluster: "CL-1"}, false},
	}
	for _, tc := range cases {
		if got := tc.rec.IsHostOutsideCluster(); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
