package vspheremetrics

import (
	"context"
	"strings"

	"github.com/vmware/govmomi/vapi/tags"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
)

// tagCategoryNames кэширует имена категорий на время одного опроса, чтобы не
// запрашивать GetCategory для каждого тега каждого объекта.
type tagCategoryNames map[string]string

func (c tagCategoryNames) name(ctx context.Context, mgr *tags.Manager, id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	if n, ok := c[id]; ok {
		return n
	}
	if mgr == nil {
		return ""
	}
	name := ""
	if cat, err := mgr.GetCategory(ctx, id); err == nil && cat != nil {
		name = cat.Name
	}
	c[id] = name
	return name
}

// attachedTagInfos превращает ответ vSphere API в полный набор TagInfo
// (включая категории и без дублей по ID). Раньше сохранялся только первый
// тег в VMPoint.TagName/TagDescription.
func attachedTagInfos(ctx context.Context, mgr *tags.Manager, attached []tags.AttachedTags, cache tagCategoryNames) []TagInfo {
	if len(attached) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []TagInfo
	for _, a := range attached {
		for _, t := range a.Tags {
			key := strings.TrimSpace(t.ID)
			if key == "" {
				key = t.Name + "\x00" + t.CategoryID
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, TagInfo{
				ID:           strings.TrimSpace(t.ID),
				Name:         strings.TrimSpace(t.Name),
				Description:  strings.TrimSpace(t.Description),
				CategoryID:   strings.TrimSpace(t.CategoryID),
				CategoryName: cache.name(ctx, mgr, t.CategoryID),
			})
		}
	}
	return out
}

func firstTagFields(tagsInfo []TagInfo) (name, description string) {
	if len(tagsInfo) == 0 {
		return "", ""
	}
	return tagsInfo[0].Name, tagsInfo[0].Description
}

// fetchHostTagInfos загружает все теги для списка хостов одним API-вызовом.
func fetchHostTagInfos(ctx context.Context, mgr *tags.Manager, hostRefs []types.ManagedObjectReference) (map[string][]TagInfo, error) {
	out := map[string][]TagInfo{}
	if mgr == nil || len(hostRefs) == 0 {
		return out, nil
	}
	refs := make([]mo.Reference, 0, len(hostRefs))
	for _, r := range hostRefs {
		refs = append(refs, r)
	}
	attached, err := mgr.GetAttachedTagsOnObjects(ctx, refs)
	if err != nil {
		return out, err
	}
	cache := tagCategoryNames{}
	for _, a := range attached {
		if a.ObjectID == nil {
			continue
		}
		key := a.ObjectID.Reference().Value
		infos := attachedTagInfos(ctx, mgr, []tags.AttachedTags{a}, cache)
		if len(infos) > 0 {
			out[key] = infos
		}
	}
	return out, nil
}

// attachedTagsEqual сравнивает полный набор тегов объекта, чтобы обновлять
// TagsVM не только при смене первого тега.
func attachedTagsEqual(a, b []tags.AttachedTags) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i].Tags) != len(b[i].Tags) {
			return false
		}
		for j := range a[i].Tags {
			x, y := a[i].Tags[j], b[i].Tags[j]
			if x.ID != y.ID || x.Name != y.Name || x.Description != y.Description || x.CategoryID != y.CategoryID {
				return false
			}
		}
	}
	return true
}
