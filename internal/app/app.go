package app

import (
	"context"
	"log/slog"
	"net"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"

	"github.com/hetznercloud/csi-driver/internal/metrics"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/metadata"
)

const APIClientTimeout = 15 * time.Second

func parseLogLevel(lvl string) slog.Level { _ = "STUB: not implemented"; return *new(slog.Level) }

func SetupCoverageSignalHandler(logger *slog.Logger) { _ = "STUB: not implemented"; return }

// CreateLogger prepares a logger according to LOG_LEVEL environment variable.
func CreateLogger() *slog.Logger { _ = "STUB: not implemented"; return nil }

// GetEnableProvidedByTopology parses the ENABLE_PROVIDED_BY_TOPOLOGY environment variable and returns false by default.
func GetEnableProvidedByTopology() bool { _ = "STUB: not implemented"; return false }

// CreateListener creates and binds the unix socket in location specified by the CSI_ENDPOINT environment variable.
func CreateListener() (net.Listener, error) {
	_ = "STUB: not implemented"
	return *new(net.Listener), nil
}

// strip unix://

//nolint:gosec // G703: endpoint is from a trusted env var, validated with unix:// prefix, and cleaned with filepath.Clean

// CreateMetrics prepares a metrics client pointing at METRICS_ENDPOINT environment variable (will fallback)
// It will start the metrics HTTP listener depending on the ENABLE_METRICS environment variable.
func CreateMetrics(logger *slog.Logger) *metrics.Metrics { _ = "STUB: not implemented"; return nil }

// Use a default endpoint

// Default to true to keep the old behavior of exporting them always. This is deprecated

// CreateHcloudClient creates a hcloud.Client using  various environment variables to guide configuration
func CreateHcloudClient(metricsRegistry *prometheus.Registry, logger *slog.Logger) (*hcloud.Client, error) {
	_ = "STUB: not implemented"
	// apiToken can be set via HCLOUD_TOKEN (preferred) or HCLOUD_TOKEN_FILE
	return nil, nil
}

// GetServerLocation retrieves the hcloud server the application is running on.
func GetServerLocation(
	ctx context.Context,
	logger *slog.Logger,
	metadataClient *metadata.Client,
	hcloudClient *hcloud.Client,
	isController bool,
) (string, error) {
	_ = "STUB: not implemented"
	// Set explicitly via environment variable
	return "", nil
}

// Get from HCLOUD_SERVER_ID env
// This env would be set explicitly by the user
// If this is set and location can not be found we do not want a fallback

// Get from node name and search server list
// This env is set by default via a fieldRef on spec.nodeName
// If this is set and server can not be found we fallback to the metadata fallback

// Metadata service as fallback

func getLocationByEnvID(ctx context.Context, logger *slog.Logger, hcloudClient *hcloud.Client) (bool, string, error) {
	_ = "STUB: not implemented"
	return false, "", nil
}

func getLocationByEnvNodeName(ctx context.Context, logger *slog.Logger, hcloudClient *hcloud.Client) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func GetLocationFromMetadata(ctx context.Context, logger *slog.Logger, metadataClient *metadata.Client) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func CreateGRPCServer(logger *slog.Logger, metricsInterceptor grpc.UnaryServerInterceptor) *grpc.Server {
	_ = "STUB: not implemented"
	return nil
}
