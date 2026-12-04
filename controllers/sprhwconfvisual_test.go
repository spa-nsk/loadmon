package controllers

import (
	"testing"

	"loadmon/models"
)

// TestHwIsAcceleratorCPU: GPU-акселераторы, попавшие в Type=11 (DL380 Gen11 +
// NVIDIA L4), не должны считаться процессорами в 3D-виде (2026-12-04).
func TestHwIsAcceleratorCPU(t *testing.T) {
	cases := []struct {
		name string
		c    models.ServerHardwareComponents
		want bool
	}{
		{
			name: "GPU-запись с пустым сокетом",
			c: models.ServerHardwareComponents{
				Type:  11,
				Slot:  "Сокет",
				Model: "900-2G193-0000-000 (0 ядер/0 потоков, 0 МГц)",
			},
			want: true,
		},
		{
			name: "реальный процессор",
			c: models.ServerHardwareComponents{
				Type:  11,
				Slot:  "Сокет Proc 1",
				Model: "INTEL(R) XEON(R) GOLD 6548N (32 ядер/64 потоков, 2800 МГц)",
			},
			want: false,
		},
		{
			name: "процессор с пустым сокетом, но с ядрами",
			c: models.ServerHardwareComponents{
				Type:  11,
				Slot:  "Сокет",
				Model: "Intel Xeon Gold 5218R (20 ядер/40 потоков, 2100 МГц)",
			},
			want: false,
		},
	}
	for _, c := range cases {
		if got := hwIsAcceleratorCPU(c.c); got != c.want {
			t.Errorf("%s: hwIsAcceleratorCPU() = %v, ожидалось %v", c.name, got, c.want)
		}
	}
}
