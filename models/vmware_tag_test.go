package models

import "testing"

func TestVMwareTagTable(t *testing.T) {
	m := &VMwareTag{}
	if m.TableName() != "vmware_tags" {
		t.Fatalf("TableName=%q", m.TableName())
	}
	idx := m.TableIndex()
	found := false
	for _, group := range idx {
		if len(group) == 3 && group[0] == "ObjectType" && group[1] == "ServerId" && group[2] == "TagId" {
			found = true
		}
	}
	if !found {
		t.Fatalf("нет индекса (ObjectType, ServerId, TagId): %v", idx)
	}
}
