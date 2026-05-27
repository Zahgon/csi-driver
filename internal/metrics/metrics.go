package metrics

import (
	"log/slog"

	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
)

// Metrics wraps the prometheus metrics gathering and serving.
//
// It exposes gRPC and Go Runtime metrics.
type Metrics struct {
	logger      *slog.Logger
	addr        string
	reg         *prometheus.Registry
	grpcMetrics *grpcprom.ServerMetrics
	goMetrics   prometheus.Collector
}

func New(logger *slog.Logger, addr string) *Metrics { _ = "STUB: not implemented"; return nil }

// UnaryServerInterceptor returns an UnaryServerInterceptor that must be
// installed on the grpc.Server to gather metrics.
func (s *Metrics) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryServerInterceptor)
}

// InitializeMetrics initializes all metrics, with their appropriate null value,
// for all gRPC methods registered on a gRPC server.
// This is useful, to ensure that all metrics exist when collecting and querying.
func (s *Metrics) InitializeMetrics(server *grpc.Server) { _ = "STUB: not implemented"; return }

func (s *Metrics) Registry() *prometheus.Registry { _ = "STUB: not implemented"; return nil }

func (s *Metrics) Serve() { _ = "STUB: not implemented"; return }
