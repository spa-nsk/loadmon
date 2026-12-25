package grpcclient

import (
	pb "loadmon/protocol"
	vsphere "loadmon/vspheremetrics"
)

func messageTagsToVSphere(in []*pb.TagInfo) []vsphere.TagInfo {
	if len(in) == 0 {
		return nil
	}
	out := make([]vsphere.TagInfo, 0, len(in))
	for _, t := range in {
		if t == nil {
			continue
		}
		out = append(out, vsphere.TagInfo{
			ID: t.Id, Name: t.Name, Description: t.Description,
			CategoryID: t.CategoryId, CategoryName: t.CategoryName,
		})
	}
	return out
}
