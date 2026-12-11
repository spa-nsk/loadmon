package cmdb

import (
	"fmt"
	"sort"
	"strings"

	"loadmon/models"
)

// Единый словарь MediaType для справочника томов (StorageVolumes.MediaType):
// SSD, SAS, NL-SAS, HDD, NVMe. Добавлено 2026-12-10 по постановке
// пользователя: "тип дисков в таблице томов это MediaType
// (SSD/SAS/NL-SAS/HDD/NVMe) получать лучше из СХД, но если нет то искать в
// имени тома".
const (
	MediaSSD   = "SSD"
	MediaSAS   = "SAS"
	MediaNLSAS = "NL-SAS"
	MediaHDD   = "HDD"
	MediaNVMe  = "NVMe"
)

// NormalizeMediaType приводит произвольную строку вендора/имени к словарю
// MediaType. Возвращает "" для нераспознанных значений (в т.ч. "Код N").
// Порядок проверок важен: NVMe -> NL-SAS -> SSD -> SAS -> HDD, иначе
// "SAS SSD" стал бы SAS, а "NL-SAS" - SAS.
func NormalizeMediaType(s string) string {
	t := strings.ToUpper(strings.TrimSpace(s))
	if t == "" {
		return ""
	}
	switch {
	case strings.Contains(t, "NVME"):
		return MediaNVMe
	case strings.Contains(t, "NL-SAS"), strings.Contains(t, "NL_SAS"),
		strings.Contains(t, "NLSAS"), strings.Contains(t, "NL SAS"):
		return MediaNLSAS
	case strings.Contains(t, "SSD"), strings.Contains(t, "SCM"), strings.Contains(t, "FLASH"):
		return MediaSSD
	case strings.Contains(t, "SAS"):
		return MediaSAS
	case strings.Contains(t, "SATA"), strings.Contains(t, "HDD"):
		return MediaHDD
	}
	return ""
}

// MediaTypeFromName — резервное определение типа дисков по имени тома
// (используется, когда СХД не отдала тип пула/группы). Имя разбивается по
// разделителям, "NL-SAS"/"NL_SAS" распознаётся как два токена NL + SAS.
func MediaTypeFromName(name string) string {
	up := strings.ToUpper(name)
	repl := strings.NewReplacer("_", " ", "-", " ", ".", " ", "/", " ", "\\", " ")
	tokens := strings.Fields(repl.Replace(up))
	// Сначала "сильные" типы (NVMe/SSD/NL-SAS), чтобы имя вида "SAS_SSD"
	// не превратилось в SAS из-за порядка токенов.
	for i, t := range tokens {
		switch t {
		case "NVME":
			return MediaNVMe
		case "SSD", "FLASH", "SCM":
			return MediaSSD
		case "NLSAS":
			return MediaNLSAS
		case "NL":
			if i+1 < len(tokens) && tokens[i+1] == "SAS" {
				return MediaNLSAS
			}
		}
	}
	for _, t := range tokens {
		switch t {
		case "SAS":
			return MediaSAS
		case "HDD", "SATA":
			return MediaHDD
		}
	}
	return ""
}

// mediaTypeForVolume определяет MediaType тома: сначала по пулу СХД (если у
// тома есть PoolExternalKey и для пула известен тип дисков), затем по имени
// тома. poolMedia индексируется ключом "<StorageSystemsId>|<ExternalKey>".
func mediaTypeForVolume(v *models.StorageVolumes, poolMedia map[string]string) string {
	if v.PoolExternalKey != "" {
		key := fmt.Sprintf("%d|%s", v.StorageSystemsId, v.PoolExternalKey)
		if mt := poolMedia[key]; mt != "" {
			return mt
		}
	}
	if mt := MediaTypeFromName(v.StorageName); mt != "" {
		return mt
	}
	if mt := MediaTypeFromName(v.VirtualName); mt != "" {
		return mt
	}
	// Последний резерв — историческое DiskType: у части записей (импорт
	// Итиллиум/старые данные) там лежит читаемый тип диска (SSD/SAS/NL-SAS),
	// а не тип датастора. "VMFS"/"NFS" нормализация отбросит.
	return NormalizeMediaType(v.DiskType)
}

// unityTierMedia переводит TierTypeEnum пула Unity в MediaType.
// 0 ExtremePerformanceTier (SAS Flash) -> SSD, 1 PerformanceTier (SAS) -> SAS,
// 2 CapacityTier (NL-SAS) -> NL-SAS. Прочие (3/4 multi-tier) не представляют
// отдельный poolTier и здесь не ожидаются.
func unityTierMedia(tierType int) string {
	switch tierType {
	case 0:
		return MediaSSD
	case 1:
		return MediaSAS
	case 2:
		return MediaNLSAS
	}
	return ""
}

// unityMediaComposition считает состав тома Unity по perTierSizeUsed и
// упорядоченному списку тиров пула (pool.tiers[].tierType, порядок совпадает
// с perTierSizeUsed). Возвращает преобладающий MediaType и строку состава
// (например, "SSD 70% / SAS 30%"); для пустых/неизвестных данных — "".
func unityMediaComposition(perTierSizes []int64, tierTypes []int) (string, string) {
	type part struct {
		media string
		size  int64
	}
	byMedia := map[string]int64{}
	var order []string
	for i, sz := range perTierSizes {
		if sz <= 0 || i >= len(tierTypes) {
			continue
		}
		mt := unityTierMedia(tierTypes[i])
		if mt == "" {
			continue
		}
		if _, ok := byMedia[mt]; !ok {
			order = append(order, mt)
		}
		byMedia[mt] += sz
	}
	var total int64
	for _, sz := range byMedia {
		total += sz
	}
	if total <= 0 {
		return "", ""
	}
	parts := make([]part, 0, len(order))
	for _, mt := range order {
		parts = append(parts, part{media: mt, size: byMedia[mt]})
	}
	sort.SliceStable(parts, func(i, j int) bool { return parts[i].size > parts[j].size })

	pcts := make([]int, len(parts))
	sumPct := 0
	maxIdx := 0
	for i, p := range parts {
		pcts[i] = int(p.size * 100 / total)
		sumPct += pcts[i]
		if p.size > parts[maxIdx].size {
			maxIdx = i
		}
	}
	if diff := 100 - sumPct; diff != 0 {
		pcts[maxIdx] += diff // остаток от округления — крупнейшей доле
	}
	strs := make([]string, 0, len(parts))
	for i, p := range parts {
		strs = append(strs, fmt.Sprintf("%s %d%%", p.media, pcts[i]))
	}
	return parts[0].media, strings.Join(strs, " / ")
}
