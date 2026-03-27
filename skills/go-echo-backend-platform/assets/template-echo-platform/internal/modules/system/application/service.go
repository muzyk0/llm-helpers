package application

import (
	"context"
	"net/http"

	sharedconfig "example.com/yourorg/yourservice/internal/shared/config"
	"example.com/yourorg/yourservice/internal/shared/health"
)

type Service struct {
	cfg         sharedconfig.Config
	health      *health.Service
	metricsHTTP http.Handler
}

type VersionInfo struct {
	Service     string `json:"service"`
	Environment string `json:"environment"`
	Version     string `json:"version"`
}

func NewService(cfg sharedconfig.Config, health *health.Service, metricsHTTP http.Handler) *Service {
	return &Service{
		cfg:         cfg,
		health:      health,
		metricsHTTP: metricsHTTP,
	}
}

func (s *Service) Health(_ context.Context) map[string]string {
	return map[string]string{"status": "ok"}
}

func (s *Service) Ready(ctx context.Context) health.Report {
	return s.health.Report(ctx)
}

func (s *Service) Version() VersionInfo {
	return VersionInfo{
		Service:     s.cfg.Service.Name,
		Environment: s.cfg.Service.Environment,
		Version:     s.cfg.Service.Version,
	}
}

func (s *Service) MetricsHandler() http.Handler {
	return s.metricsHTTP
}
