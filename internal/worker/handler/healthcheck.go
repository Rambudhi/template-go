package handler

import (
	"context"

	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"
	"templateweb/internal/usecase/healthcheck"

	"github.com/ThreeDotsLabs/watermill/message"
)

type healthCheckHandler struct {
	svc healthcheck.Service
}

func NewHealthCheckHandler() *healthCheckHandler {
	return &healthCheckHandler{}
}

func (h *healthCheckHandler) Setup(svc healthcheck.Service) *healthCheckHandler {
	h.svc = svc
	return h
}

func (h *healthCheckHandler) Validate() *healthCheckHandler {
	if h.svc == nil {
		panic("healthCheck is empty")
	}
	return h
}

func (h *healthCheckHandler) HandleHealthCheck(msg *message.Message) error {
	if sem.TryAcquire(1) {
		// Pool available, do processing in parallel
		msg.Ack()
		defer sem.Release(1)
		return h.processHealthCheck(msg)
	} else {
		// Pool full - sequential
		defer msg.Ack()
		return h.processHealthCheck(msg)
	}
}

func (h *healthCheckHandler) processHealthCheck(msg *message.Message) error {
	var message any
	if err := utils.ValidateMessage(msg, &message); err != nil {
		return err
	}

	// use background context because for some reason
	// watermill sometime cancels the context mid-flight
	msgContext := context.Background()
	resp, _ := h.svc.HealthCheck(msgContext, message)
	log.Info(msgContext, "healtCheck worker handler PING", map[string]any{
		"data": resp,
	})
	return nil
}
