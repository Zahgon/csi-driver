package e2e

import (
	"sync"

	nomad "github.com/hashicorp/nomad/api"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

const InitialVolumeCapacity = 10737418240 // 10GiB

type Cluster struct {
	hcloudClient *hcloud.Client
	nomadClient  *nomad.Client

	volumesCreated map[string]struct{}
	lock           sync.Mutex
}

func NewCluster() (*Cluster, error) { _ = "STUB: not implemented"; return nil, nil }

func (cluster *Cluster) Cleanup() []error { _ = "STUB: not implemented"; return nil }

func (cluster *Cluster) CreateVolume(volReq *nomad.CSIVolume, w *nomad.WriteOptions) ([]*nomad.CSIVolume, *nomad.WriteMeta, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (cluster *Cluster) DeleteVolume(externalVolID string, w *nomad.WriteOptions) error {
	_ = "STUB: not implemented"
	return nil
}

func (cluster *Cluster) ExecInAlloc(alloc *nomad.Allocation, task string, command []string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (cluster *Cluster) WaitForRunningJob(jobID string) (*nomad.AllocationListStub, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func CreateVolumeSpec(id string) *nomad.CSIVolume { _ = "STUB: not implemented"; return nil }

func CreateBusyboxWithVolumeJobSpec(id string, volumeID string, mountPath string) *nomad.Job {
	_ = "STUB: not implemented"
	return nil
}

func backoffSleep(retry int) { _ = "STUB: not implemented"; return }
