package volsrv

import (
	"github.com/hetznercloud/csi-driver/internal/csi"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func toDomainVolume(hcloudVolume *hcloud.Volume) *csi.Volume { _ = "STUB: not implemented"; return nil }

func toDomainServer(hcloudServer *hcloud.Server) *csi.Server { _ = "STUB: not implemented"; return nil }
