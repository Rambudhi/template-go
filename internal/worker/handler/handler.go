package handler

import (
	"sync"

	"templateweb/internal/infrastructure/container"

	"golang.org/x/sync/semaphore"
)

type Handler struct {
	healthCheckHandler *healthCheckHandler
}

var (
	sem  *semaphore.Weighted
	once sync.Once
)

func SetupHandler(ct *container.Container) *Handler {
	once.Do(func() {
		sem = semaphore.NewWeighted(int64(ct.Kafka.Config.WorkerPool))
	})
	return &Handler{}
}
