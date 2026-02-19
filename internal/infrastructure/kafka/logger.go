package kafka

import (
	"context"

	"templateweb/internal/pkg/log"

	"github.com/ThreeDotsLabs/watermill"
)

type kafkaLog struct {
	component string
	debug     bool
}

// NewKafkaLogger only log error messages
func NewKafkaLogger(component string, debug bool) watermill.LoggerAdapter {
	return &kafkaLog{debug: debug, component: component}
}

func (l *kafkaLog) Error(msg string, err error, fields watermill.LogFields) {
	fields = fields.Add(watermill.LogFields{
		"kafka_component": l.component,
	})

	if err != nil {
		fields = fields.Add(watermill.LogFields{
			"kafka_error": err.Error(),
		})
		log.Error(context.Background(), msg, fields)
	} else {
		log.Error(context.Background(), msg, fields)
	}
}

func (l *kafkaLog) With(fields watermill.LogFields) watermill.LoggerAdapter { return l }
func (l *kafkaLog) Info(msg string, fields watermill.LogFields) {
	fields = fields.Add(watermill.LogFields{
		"kafka_component": l.component,
	})

	if l.debug {
		log.Info(context.Background(), msg, fields)
	}
}

func (l *kafkaLog) Trace(msg string, fields watermill.LogFields) {
	fields = fields.Add(watermill.LogFields{
		"kafka_component": l.component,
	})

	if l.debug {
		log.Info(context.Background(), msg, fields)
	}
}

func (l *kafkaLog) Debug(msg string, fields watermill.LogFields) {
	fields = fields.Add(watermill.LogFields{
		"kafka_component": l.component,
	})

	if l.debug {
		log.Info(context.Background(), msg, fields)
	}
}
