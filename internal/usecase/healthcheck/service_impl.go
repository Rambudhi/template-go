package healthcheck

import (
	"context"
	"time"

	"templateweb/internal/config"
)

type service struct {
	cfg *config.App
}

func NewService(cfg *config.App) *service {
	return &service{cfg: cfg}
}

func (s *service) Validate() Service {
	if s.cfg == nil {
		panic("healthcheck config is nil")
	}

	return s
}

func (s *service) HealthCheck(ctx context.Context, echo any) (*HealthCheckResponse, error) {
	res := &HealthCheckResponse{
		Message:    "App up and running",
		ServerTime: time.Now().Format(time.RFC1123),
		Version:    s.cfg.Version,
		Echo:       echo,
	}

	return res, nil
}
