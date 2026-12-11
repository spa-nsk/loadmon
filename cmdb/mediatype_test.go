package cmdb

import (
	"testing"

	"loadmon/models"
)

func TestNormalizeMediaType(t *testing.T) {
	cases := map[string]string{
		"SSD":                            MediaSSD,
		"SAS SSD":                        MediaSSD,
		"SAS (HDD)":                      MediaSAS,
		"NL-SAS (HDD)":                   MediaNLSAS,
		"NVMe SSD":                       MediaNVMe,
		"SATA (HDD)":                     MediaHDD,
		"FC (HDD Fibre Channel)":         MediaHDD,
		"Смешанный":                      "",
		"Код 19":                         "",
		"":                               "",
		models.HuaweiDiskTypeLabel("3"):  MediaSSD,
		models.HuaweiDiskTypeLabel("4"):  MediaNLSAS,
		models.HuaweiDiskTypeLabel("14"): MediaNVMe,
	}
	for in, want := range cases {
		if got := NormalizeMediaType(in); got != want {
			t.Errorf("NormalizeMediaType(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestMediaTypeFromName(t *testing.T) {
	cases := map[string]string{
		"UNITY-01_SSD_01":    MediaSSD,
		"UNITY-01_NL-SAS_01": MediaNLSAS,
		"UNITY-01_NLSAS_01":  MediaNLSAS,
		"UNITY-01_NVMe_01":   MediaNVMe,
		"UNITY-01_SAS_01":    MediaSAS,
		"UNITY-01_HDD_01":    MediaHDD,
		"SAS_SSD_LUN":        MediaSSD,
		"LUN_DORADO-01_01":   "",
		"DORADO-01":          "",
	}
	for in, want := range cases {
		if got := MediaTypeFromName(in); got != want {
			t.Errorf("MediaTypeFromName(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestMediaTypeForVolumePoolPriority(t *testing.T) {
	poolMedia := map[string]string{"1|lenovo:pool:vg1": MediaSSD}
	v := &models.StorageVolumes{StorageSystemsId: 1, PoolExternalKey: "lenovo:pool:vg1", StorageName: "POOL_SAS_LUN"}
	if got := mediaTypeForVolume(v, poolMedia); got != MediaSSD {
		t.Fatalf("pool priority: got %q", got)
	}
	v.PoolExternalKey = "lenovo:pool:unknown"
	if got := mediaTypeForVolume(v, poolMedia); got != MediaSAS {
		t.Fatalf("name fallback: got %q", got)
	}
}

func TestUnityMediaComposition(t *testing.T) {
	mt, comp := unityMediaComposition([]int64{700, 300, 0}, []int{0, 1, 2})
	if mt != MediaSSD || comp != "SSD 70% / SAS 30%" {
		t.Fatalf("mixed: got %q / %q", mt, comp)
	}
	mt, comp = unityMediaComposition([]int64{100}, []int{2})
	if mt != MediaNLSAS || comp != "NL-SAS 100%" {
		t.Fatalf("single: got %q / %q", mt, comp)
	}
	mt, comp = unityMediaComposition([]int64{0, 0}, []int{0, 1})
	if mt != "" || comp != "" {
		t.Fatalf("empty: got %q / %q", mt, comp)
	}
	mt, comp = unityMediaComposition([]int64{500, 500}, []int{1, 2})
	if mt != MediaSAS || comp != "SAS 50% / NL-SAS 50%" {
		t.Fatalf("tie: got %q / %q", mt, comp)
	}
}

func TestMediaTypeForVolumeDiskTypeFallback(t *testing.T) {
	v := &models.StorageVolumes{StorageName: "LUN_01", VirtualName: "LUN_01", DiskType: "SSD"}
	if got := mediaTypeForVolume(v, nil); got != MediaSSD {
		t.Fatalf("disk_type fallback: got %q", got)
	}
	v.DiskType = "VMFS"
	if got := mediaTypeForVolume(v, nil); got != "" {
		t.Fatalf("datastore type must not map: got %q", got)
	}
}
