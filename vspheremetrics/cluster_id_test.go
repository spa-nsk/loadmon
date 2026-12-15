package vspheremetrics

import "testing"

func TestClusterRuntimeID(t *testing.T) {
	a := clusterRuntimeID("vc1:domain-c1")
	b := clusterRuntimeID("vc1:domain-c1")
	c := clusterRuntimeID("vc2:domain-c1")
	if a == 0 || b == 0 || c == 0 {
		t.Fatalf("id must be non-zero: %d %d %d", a, b, c)
	}
	if a != b {
		t.Fatalf("id must be stable: %d != %d", a, b)
	}
	if a == c {
		t.Fatalf("different clusters must have different ids: %d", a)
	}
}
