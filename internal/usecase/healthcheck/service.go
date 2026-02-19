package healthcheck

import "context"

type Service interface {
	HealthCheck(ctx context.Context, echo any) (*HealthCheckResponse, error)
}
