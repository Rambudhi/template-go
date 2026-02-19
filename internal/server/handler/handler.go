package handler

import (
	"templateweb/internal/infrastructure/container"
)

type Handler struct {
	healthCheckHandler *healthCheckHandler
}

func SetupHandler(container *container.Container) *Handler {
	return &Handler{
		healthCheckHandler: NewHealthCheckHandler().SetHealthCheckService(container.HealthCheckService).Validate(),
	}
}

func (h *Handler) Validate() *Handler {
	if h.healthCheckHandler == nil {
		panic("healthCheckHandler is nil")
	}
	return h
}
