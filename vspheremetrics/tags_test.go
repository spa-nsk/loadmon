package vspheremetrics

import (
	"context"
	"testing"

	"github.com/vmware/govmomi/vapi/tags"
)

func TestAttachedTagInfosDeduplicates(t *testing.T) {
	attached := []tags.AttachedTags{
		{Tags: []tags.Tag{
			{ID: "tag-1", Name: "PROD", Description: "Production", CategoryID: "cat-1"},
			{ID: "tag-2", Name: "SAP", Description: "SAP system", CategoryID: "cat-2"},
		}},
		{Tags: []tags.Tag{{ID: "tag-1", Name: "PROD", Description: "Production", CategoryID: "cat-1"}}},
	}
	got := attachedTagInfos(context.Background(), nil, attached, tagCategoryNames{"cat-1": "Environment", "cat-2": "Service"})
	if len(got) != 2 {
		t.Fatalf("len=%d, ожидали 2: %+v", len(got), got)
	}
	if got[0].ID != "tag-1" || got[0].Name != "PROD" || got[0].CategoryName != "Environment" {
		t.Fatalf("первый тег: %+v", got[0])
	}
	if got[1].CategoryName != "Service" || got[1].Description != "SAP system" {
		t.Fatalf("второй тег: %+v", got[1])
	}
	name, desc := firstTagFields(got)
	if name != "PROD" || desc != "Production" {
		t.Fatalf("firstTagFields=%q/%q", name, desc)
	}
	if len(attachedTagInfos(context.Background(), nil, nil, nil)) != 0 {
		t.Fatal("без тегов должен быть пустой результат")
	}
}

func TestAttachedTagsEqual(t *testing.T) {
	a := []tags.AttachedTags{{Tags: []tags.Tag{{ID: "1", Name: "A"}, {ID: "2", Name: "B"}}}}
	b := []tags.AttachedTags{{Tags: []tags.Tag{{ID: "1", Name: "A"}, {ID: "2", Name: "C"}}}}
	if attachedTagsEqual(a, a) != true {
		t.Fatal("одинаковые наборы должны быть равны")
	}
	if attachedTagsEqual(a, b) {
		t.Fatal("разные наборы не должны быть равны")
	}
	if attachedTagsEqual(nil, []tags.AttachedTags{}) != true {
		t.Fatal("пустые наборы должны быть равны")
	}
}
