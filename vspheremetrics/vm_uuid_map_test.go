package vspheremetrics

import "testing"

func TestVMPointMatchesInstance(t *testing.T) {
	vm := &VMPoint{InstanceUUID: "inst-1"}
	if !vmPointMatchesInstance(vm, "inst-1") || !vmPointMatchesInstance(vm, "") {
		t.Fatal("совпадающий Instance UUID и историческая запись должны считаться той же ВМ")
	}
	if vmPointMatchesInstance(vm, "inst-2") {
		t.Fatal("другой Instance UUID не должен считаться той же ВМ")
	}
	old := &VMPoint{}
	if !vmPointMatchesInstance(old, "inst-1") {
		t.Fatal("старая запись без Instance UUID должна допускать legacy fallback")
	}
}
