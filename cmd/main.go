package main

import (
	"flag"
	"log/slog"
	"os"

	"google.golang.org/grpc"

	"github.com/hetznercloud/csi-driver/internal/app"
	"github.com/hetznercloud/csi-driver/internal/driver"
	"github.com/hetznercloud/csi-driver/internal/metrics"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/metadata"
)

func main() {
	var controller, node bool

	logger := app.CreateLogger()

	flag.BoolVar(
		&controller,
		"controller",
		false,
		"Run the csi controller. Can be used with `-node` to run as an AIO binary (e.g., for docker swarm).",
	)

	flag.BoolVar(
		&node,
		"node",
		false,
		"Run the csi node driver. Can be used with `-controller` to run as an AIO binary (e.g., for docker swarm).",
	)
	flag.Parse()

	if !controller && !node {
		logger.Error("neither -controller nor -node was specified")
		flag.PrintDefaults()
		os.Exit(1)
	}

	logger.Info("starting csi-driver controller", "version", driver.PluginVersion)

	app.SetupCoverageSignalHandler(logger)

	m := app.CreateMetrics(logger)

	metadataClient := metadata.NewClient(metadata.WithInstrumentation(m.Registry()))

	listener, err := app.CreateListener()
	if err != nil {
		logger.Error("failed to create listener", "error", err)
		os.Exit(1)
	}

	grpcServer := app.CreateGRPCServer(
		logger.With("component", "grpc-server"),
		m.UnaryServerInterceptor(),
	)

	if err := setup(logger, controller, node, grpcServer, m, metadataClient); err != nil {
		logger.Error("failed to setup CSI driver", "error", err)
		os.Exit(1)
	}

	if err := grpcServer.Serve(listener); err != nil {
		logger.Error("failed to run CSI driver", "error", err)
		os.Exit(1)
	}
}

func setup(
	logger *slog.Logger,
	controller, node bool,
	grpcServer *grpc.Server,
	m *metrics.Metrics,
	metadataClient *metadata.Client,
) error {
	_ = "STUB: not implemented"
	return nil
}
