package volumes

import (
	"log/slog"
)

// StatsService get statistics about mounted volumes.
type StatsService interface {
	ByteFilesystemStats(volumePath string) (totalBytes int64, availableBytes int64, usedBytes int64, err error)
	INodeFilesystemStats(volumePath string) (total int64, used int64, free int64, err error)
}

// LinuxStatsService mounts volumes on a Linux system.
type LinuxStatsService struct {
	logger *slog.Logger
}

func NewLinuxStatsService(logger *slog.Logger) *LinuxStatsService {
	_ = "STUB: not implemented"
	return nil
}

func (l *LinuxStatsService) ByteFilesystemStats(volumePath string) (totalBytes int64, availableBytes int64, usedBytes int64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}

// golang.org/x/sys/unix returns a 32-bit integer on 32-bit systems (ARMv6)
// ensure it is converted to int64

func (l *LinuxStatsService) INodeFilesystemStats(volumePath string) (total int64, used int64, free int64, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, nil
}
