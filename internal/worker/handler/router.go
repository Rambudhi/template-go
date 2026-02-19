package handler

import (
	"templateweb/internal/infrastructure/container"
	"templateweb/internal/pkg/constants"

	"github.com/ThreeDotsLabs/watermill/message"
)

func SetupRouter(r *message.Router, container *container.Container) *message.Router {
	cfg := container.Kafka.Config
	h := SetupHandler(container)

	// NOTE: setup topic handler --------------------------------
	healthCheckHandler := r.AddNoPublisherHandler(
		constants.GetKafkaTopicHealthCheck(),
		constants.GetKafkaTopicHealthCheck(),
		container.Kafka.Consumer,
		h.healthCheckHandler.HandleHealthCheck,
	)
	healthCheckHandler.AddMiddleware(
		AttachLoggingMetadata(container),
		LogEventProcessing(constants.GetKafkaTopicHealthCheck()),
		RetryHandlerMiddleware(cfg.Consumer.RetryBackoffs, container.Kafka.Publisher, constants.GetKafkaTopicHealthCheck(), constants.GetKafkaTopicHealthCheck_DLQ()),
	)

	// ----------------------------------------------------------

	// NOTE: setup DLQ handler ----------------------------------
	dlqHandlerHealthCheck := r.AddNoPublisherHandler(
		constants.GetKafkaTopicHealthCheck_DLQ(),
		constants.GetKafkaTopicHealthCheck_DLQ(),
		container.Kafka.Consumer,
		h.healthCheckHandler.HandleHealthCheck,
	)
	dlqHandlerHealthCheck.AddMiddleware(
		AttachLoggingMetadata(container),
		LogEventProcessing(constants.GetKafkaTopicHealthCheck_DLQ()),
	)
	// ----------------------------------------------------------

	return r
}
