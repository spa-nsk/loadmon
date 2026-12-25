package grpcserver

import (
	pb "loadmon/protocol"
	vsphere "loadmon/vspheremetrics"
)

func vsphereTagsToMessage(in []vsphere.TagInfo) []*pb.TagInfo {
	if len(in) == 0 {
		return nil
	}
	out := make([]*pb.TagInfo, 0, len(in))
	for _, t := range in {
		out = append(out, &pb.TagInfo{
			Id: t.ID, Name: t.Name, Description: t.Description,
			CategoryId: t.CategoryID, CategoryName: t.CategoryName,
		})
	}
	return out
}
