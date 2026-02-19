package worker

import (
	"context"
	"fmt"
	"time"

	"templateweb/internal/infrastructure/container"
	"templateweb/internal/infrastructure/kafka"
	"templateweb/internal/pkg/log"
	"templateweb/internal/worker/handler"

	kafkaWm "github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/ThreeDotsLabs/watermill/message/router/plugin"
)

type Worker struct {
	container *container.Container
	pool      []*message.Router
}

// StartWorker starts the worker pool. It's the entry point for this package
func StartWorker(appContext context.Context, container *container.Container) *Worker {
	w := &Worker{container: container, pool: []*message.Router{}}
	for range container.Kafka.Config.WorkerPool {
		w.pool = append(w.pool, createWorker(container))
	}

	// start the router with a worker pool
	for i, worker := range w.pool {
		go func(workerID int) {
			go worker.Run(appContext)
			<-worker.Running()
			log.Info(appContext, fmt.Sprint("Worker started. worker ID:", workerID))
		}(i)
	}

	return w
}

func (w *Worker) Shutdown(ctx context.Context) {
	cleanupWorkerPool(w.pool)
	cleanupKafka(w.container.Kafka.Publisher, w.container.Kafka.Consumer)
	log.Info(context.Background(), "Done cleaning up kafka")
}

func createWorker(container *container.Container) *message.Router {
	logger := kafka.NewKafkaLogger("WORKER", container.Kafka.Config.DebugLog)
	router, err := message.NewRouter(message.RouterConfig{CloseTimeout: 30 * time.Second}, logger)
	if err != nil {
		panic("failed to setup worker:" + err.Error())
	}

	router.AddMiddleware(
		middleware.CorrelationID,
		middleware.Recoverer,
	)
	router.AddPlugin(plugin.SignalsHandler)

	router = handler.SetupRouter(router, container)
	return router
}

func cleanupWorkerPool(pool []*message.Router) {
	for id, worker := range pool {
		log.Info(context.Background(), fmt.Sprint("Closing worker. Worker ID:", id))
		if err := worker.Close(); err != nil {
			log.Warn(context.Background(), fmt.Sprint("Failed to close worker. Worker ID:", id))
		}
	}
}

func cleanupKafka(pub *kafkaWm.Publisher, sub *kafkaWm.Subscriber) {
	log.Info(context.Background(), "Closing kafka publisher")
	if err := pub.Close(); err != nil {
		log.Warn(context.Background(), "Failed to close worker publisher", err.Error())
	}

	log.Info(context.Background(), "Closing kafka consumer")
	if err := sub.Close(); err != nil {
		log.Warn(context.Background(), "Failed to close worker subscriber", err.Error())
	}
}
