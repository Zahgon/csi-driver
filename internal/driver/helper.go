package driver

import (
	proto "github.com/container-storage-interface/spec/lib/go/csi"
)

func parseVolumeID(id string) (int64, error) { _ = "STUB: not implemented"; return 0, nil }
func parseNodeID(id string) (int64, error)   { _ = "STUB: not implemented"; return 0, nil }

func volumeSizeFromCapacityRange(cr *proto.CapacityRange) (int, int, bool) {
	_ = "STUB: not implemented"
	return 0, 0, false
}

// ignore

func isCapabilitySupported(capability *proto.VolumeCapability) bool {
	_ = "STUB: not implemented"
	return false
}

func locationFromTopologyRequirement(tr *proto.TopologyRequirement) *string {
	_ = "STUB: not implemented"
	return nil
}
