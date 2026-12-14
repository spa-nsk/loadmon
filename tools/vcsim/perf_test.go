package main

import "testing"

func TestCounterNamesForVMIops(t *testing.T) {
	if got := counterName(171); got != "virtualDisk.numberReadAveraged.average" {
		t.Fatalf("counter 171 = %q", got)
	}
	if got := counterName(172); got != "virtualDisk.numberWriteAveraged.average" {
		t.Fatalf("counter 172 = %q", got)
	}
}
