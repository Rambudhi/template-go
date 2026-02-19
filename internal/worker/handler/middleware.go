package handler

import (
	"encoding/hex"
	"fmt"
	"time"

	"templateweb/internal/infrastructure/container"
	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

func AttachLoggingMetadata(container *container.Container) message.HandlerMiddleware {
	return func(handler message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			ctx := msg.Context()
			threadID := hex.EncodeToString([]byte(utils.GenerateRandomString(16)))
			injectedContext := log.InjectLoggerMetadata(ctx, log.LoggerContext{
				AppName:    container.AppConfig.Name,
				AppVersion: container.AppConfig.Version,
				AppPort:    container.AppConfig.Port,
				ThreadID:   threadID,
				Tag:        container.AppTag,
			})

			msg.SetContext(injectedContext)

			return handler(msg)
		}
	}
}

func LogEventProcessing(sourceTopic string) message.HandlerMiddleware {
	return func(handler message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			loggerMetadata := log.ExtractLoggerMetadata(msg.Context())
			threadID := loggerMetadata.ThreadID
			if threadID == "" {
				threadID = hex.EncodeToString([]byte(utils.GenerateRandomString(16)))
			}

			msg.Metadata.Set("processId", threadID)
			msg.Metadata.Set("originalProcessId", threadID)
			logData := map[string]any{
				"metadata":    msg.Metadata,
				"lastRetryId": msg.Metadata.Get("lastRetryId"),
				"uuid":        msg.UUID,
				"processId":   threadID,
			}

			masked, err := utils.MaskJSONBytes(msg.Payload)
			if err != nil {
				log.Warn(msg.Context(), "LogEventProcessing: failed to mask payload data", err.Error())
			}

			logData["payload"] = masked

			log.Info(msg.Context(), "Received kafka message from topic: "+sourceTopic, logData)

			now := time.Now()
			handlerResult, handlerError := handler(msg)
			since := time.Since(now)

			logData["lag"] = fmt.Sprintf("%d ns", since.Nanoseconds())
			log.Info(msg.Context(), "Finished processing kafka message from topic: "+sourceTopic, logData)
			return handlerResult, handlerError
		}
	}
}

// RetryHandlerMiddleware attach a retry behaviour to this handler. The retry behaviour is defined
// a slice of time.Duration, which specifies:
//   - how many retries to execute before publishing to DLQ (dead-letter-queue)
//   - how long to wait between each retry
//
// The []time.Duration may be of different values, allowing for flexible behaviour. (ex: 5s, 10s, 15s)
//
// In each retry, the message handler will be called. If the handler fails in processing the
// message (returns an error), then it will wait for (depending on which index the current retry is) X amount of time,
// before retrying again.
//
// If all retries has been exhausted, then it will publish to DLQ topic specified in dlqTopic.
func RetryHandlerMiddleware(retryBackoffs []time.Duration, publisher message.Publisher, sourceTopic string, dlqTopic string) message.HandlerMiddleware {
	return func(handler message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			// placeholder for result from calling the handler.
			// Watermill only "pops" the processed message, leaving the rest untouched
			var messages []*message.Message
			var handlerError error
			ctx := msg.Context()

			for attempt := 0; attempt <= len(retryBackoffs); attempt++ {
				messages, handlerError = handler(msg)
				if handlerError == nil {
					return messages, nil
				}

				// wait before retrying again
				// if context is cancelled, then still retry
				if attempt < len(retryBackoffs) {
					wait := retryBackoffs[attempt]
					<-time.After(wait)

					// reset the process ID
					newProcessID := hex.EncodeToString([]byte(utils.GenerateRandomString(16)))

					log.Info(ctx, sourceTopic+": retrying message",
						map[string]any{
							"originalProcessId": msg.Metadata.Get("originalProcessId"),
							"currentProcessId":  msg.Metadata.Get("processId"),
							"retryId":           newProcessID,
						},
					)

					msg.Metadata.Set("lastRetryId", msg.Metadata.Get("processId"))
					msg.Metadata.Set("processId", newProcessID)
				}
			}

			dlqMsg := message.NewMessage(watermill.NewUUID(), msg.Payload)
			dlqMsg.Metadata = msg.Metadata
			dlqMsg.Metadata.Set("error", handlerError.Error())
			dlqMsg.Metadata.Set("from", sourceTopic)

			err := publisher.Publish(dlqTopic, dlqMsg)
			if err != nil {
				log.Error(ctx, "RetryHandlerMiddleware failed to publish DLQ", err.Error())
				return messages, nil
			}

			return messages, nil
		}
	}
}
