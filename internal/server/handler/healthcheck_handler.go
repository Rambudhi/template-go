package handler

import (
	"net/http"

	"templateweb/internal/pkg/utils"
	"templateweb/internal/usecase/healthcheck"

	"github.com/gin-gonic/gin"
)

type healthCheckHandler struct {
	healthCheckService healthcheck.Service
}

func NewHealthCheckHandler() *healthCheckHandler {
	return &healthCheckHandler{}
}

func (h *healthCheckHandler) SetHealthCheckService(service healthcheck.Service) *healthCheckHandler {
	h.healthCheckService = service
	return h
}

func (h *healthCheckHandler) Validate() *healthCheckHandler {
	if h.healthCheckService == nil {
		panic("healthCheckService is nil")
	}

	return h
}

func (h *healthCheckHandler) HealthCheck(c *gin.Context) {
	var req any
	utils.Validate(c, &req)

	res, err := h.healthCheckService.HealthCheck(c, req)
	if err != nil {
		return
	}

	c.JSON(http.StatusOK, res)
}
