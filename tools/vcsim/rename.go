package main

import (
	"log"
	"regexp"
	"strconv"

	"github.com/vmware/govmomi/simulator"
)

// Человекочитаемые имена тестового инвентаря vcsim. govmomi создаёт
// DC0_C0_H0 / DC0_C0_RP0_VM0 / DC0_C0; для демонстрационных отчётов такие
// имена выглядят неестественно, поэтому после Create() переименовываем
// объекты в формате «площадка-роль-номер».
var (
	vcsimDCRe      = regexp.MustCompile(`^DC(\d+)$`)
	vcsimClusterRe = regexp.MustCompile(`^DC(\d+)_C(\d+)$`)
	vcsimHostRe    = regexp.MustCompile(`^DC(\d+)_C(\d+)_H(\d+)$`)
	vcsimVMRe      = regexp.MustCompile(`^DC(\d+)_C(\d+)_RP\d+_VM(\d+)$`)
	vcsimStandVMRe = regexp.MustCompile(`^DC(\d+)_H(\d+)_VM(\d+)$`)
)

var vcsimSiteCodes = map[string]string{
	"0": "MSK",
	"1": "NSK",
	"2": "EKB",
}

var vcsimClusterRoles = []string{"PROD-01", "PROD-02", "TEST-01", "DEV-01", "SANDBOX-01"}

func siteCode(n string) string {
	if c, ok := vcsimSiteCodes[n]; ok {
		return c
	}
	return "SITE" + n
}

func clusterRole(n int) string {
	if n >= 0 && n < len(vcsimClusterRoles) {
		return vcsimClusterRoles[n]
	}
	return "CL-" + strconv.Itoa(n+1)
}

// renameInventory переименовывает датацентры, кластеры, хосты и VM после
// model.Create(). Имена остаются уникальными, а отчёты/3D показывают
// привычные площадке обозначения.
func renameInventory(model *simulator.Model) int {
	renamed := 0
	for _, e := range model.Map().All("") {
		switch o := e.(type) {
		case *simulator.Datacenter:
			if m := vcsimDCRe.FindStringSubmatch(o.Name); m != nil {
				o.Name = siteCode(m[1]) + "-DC01"
				renamed++
			}
		case *simulator.ClusterComputeResource:
			if m := vcsimClusterRe.FindStringSubmatch(o.Name); m != nil {
				ci, _ := strconv.Atoi(m[2])
				o.Name = siteCode(m[1]) + "-" + clusterRole(ci)
				renamed++
			}
		case *simulator.HostSystem:
			if m := vcsimHostRe.FindStringSubmatch(o.Name); m != nil {
				ci, _ := strconv.Atoi(m[2])
				hi, _ := strconv.Atoi(m[3])
				o.Name = siteCode(m[1]) + "-esx-" + clusterRole(ci) + "-" + pad2(hi+1)
				// HostInfo читает Name из Summary.Config.Name, а не из
				// Name объекта — без синхронизации loadmon видит DC*_C*_H*.
				o.Summary.Config.Name = o.Name
				renamed++
			}
		case *simulator.VirtualMachine:
			if m := vcsimVMRe.FindStringSubmatch(o.Name); m != nil {
				ci, _ := strconv.Atoi(m[2])
				vi, _ := strconv.Atoi(m[3])
				o.Name = "vm-" + siteCode(m[1]) + "-" + clusterRole(ci) + "-" + pad2(vi+1)
				// Seed ожидает 4 vCPU / 8 ГБ; сам VPX создаёт 0 vCPU/0 МБ.
				if o.Config != nil {
					o.Config.Hardware.NumCPU = 4
					o.Config.Hardware.MemoryMB = 7629 // 8 ГБ в десятичных единицах loadmon
				}
				o.Summary.Config.NumCpu = 4
				o.Summary.Config.MemorySizeMB = 7629
				renamed++
				continue
			}
			if m := vcsimStandVMRe.FindStringSubmatch(o.Name); m != nil {
				vi, _ := strconv.Atoi(m[3])
				o.Name = "vm-" + siteCode(m[1]) + "-standalone-" + pad2(vi+1)
				renamed++
			}
		}
	}
	log.Printf("переименовано объектов инвентаря: %d", renamed)
	return renamed
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
