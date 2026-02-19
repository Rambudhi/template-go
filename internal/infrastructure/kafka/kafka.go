package kafka

import (
	"context"
	"errors"
	"fmt"

	"templateweb/internal/config"
	"templateweb/internal/pkg/log"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/labstack/gommon/color"
)

// Kafka is the struct that holds all important kafka components
type Kafka struct {
	Publisher *kafka.Publisher
	Consumer  *kafka.Subscriber
	Config    config.Kafka
}

// NewPublisher instantiates Kafka connection as a publisher.
func NewPublisher(cfg config.Kafka) *kafka.Publisher {
	if len(cfg.Publisher.Broker) < 1 {
		panic("empty kafka broker in config")
	}

	kafkaConfig := kafka.PublisherConfig{
		Brokers: cfg.Publisher.Broker,
		Marshaler: kafka.NewWithPartitioningMarshaler(func(topic string, msg *message.Message) (string, error) {
			return msg.Metadata.Get("key"), nil
		}),
		OverwriteSaramaConfig: bootstrapSaramaConfig(cfg, "publisher"),
	}

	publisher, err := kafka.NewPublisher(kafkaConfig, NewKafkaLogger("KAFKA PRODUCER", cfg.DebugLog))
	if err != nil {
		panic(err)
	}

	color.Println(color.Green(fmt.Sprintf("⇨ init kafka publisher with broker: %v", cfg.Publisher.Broker)))
	return publisher
}

func NewSubscriber(cfg config.Kafka) *kafka.Subscriber {
	if len(cfg.Publisher.Broker) < 1 {
		panic("empty kafka broker in config")
	}
	if cfg.Consumer.Group == "" {
		panic("empty kafka consumer group in config")
	}

	kafkaConfig := kafka.SubscriberConfig{
		Brokers:               cfg.Publisher.Broker,
		Unmarshaler:           kafka.DefaultMarshaler{},
		ConsumerGroup:         cfg.Consumer.Group,
		OverwriteSaramaConfig: bootstrapSaramaConfig(cfg, "subscriber"),
	}

	subscriber, err := kafka.NewSubscriber(kafkaConfig, NewKafkaLogger("KAFKA SUBSCRIBER", cfg.DebugLog))
	if err != nil {
		panic(err)
	}

	color.Println(color.Green(fmt.Sprintf("⇨ init kafka subscriber with broker: %v", cfg.Publisher.Broker)))
	return subscriber
}

func bootstrapSaramaConfig(cfg config.Kafka, kafkaClientType string) *sarama.Config {
	var c *sarama.Config
	if kafkaClientType == "publisher" {
		c = kafka.DefaultSaramaSyncPublisherConfig()
		c.Producer.RequiredAcks = sarama.WaitForAll
		c.Producer.Return.Successes = true // XXX: possibly unused karena masuk ke channel
		c.Producer.Return.Errors = true    // XXX: possibly unused karena masuk ke channel
		c.Producer.Retry.Max = cfg.Publisher.RetryMax
		c.Producer.Retry.Backoff = cfg.Publisher.RetryBackoff
	} else {
		c = kafka.DefaultSaramaSubscriberConfig()
		c.Consumer.Group.Session.Timeout = cfg.Consumer.SessionTimeout
		c.Consumer.Group.Heartbeat.Interval = cfg.Consumer.HeartbeatInterval
		c.Consumer.Fetch.Min = int32(cfg.Consumer.FetchMinBytes)
		c.Consumer.Fetch.Default = int32(cfg.Consumer.FetchDefaultBytes) // 2MB
		c.Consumer.Fetch.Max = int32(cfg.Consumer.FetchMaxBytes)         // 5MB
	}
	c.ClientID = cfg.ClientID
	c.Net.MaxOpenRequests = cfg.MaxOpenRequests
	c.ChannelBufferSize = cfg.ChannelBufferSize
	c.Metadata.Retry.Max = cfg.MetadataRetry

	if cfg.User != "" && cfg.Password != "" {
		c.Net.SASL.Enable = true
		c.Net.SASL.User = cfg.User
		c.Net.SASL.Password = cfg.Password
		c.Net.SASL.SCRAMClientGeneratorFunc = scramClientGenerator
		switch cfg.AuthMechanism {
		case "sha256":
			c.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA256
		case "sha512":
			c.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA512
		default:
			c.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		}
	}
	return c
}

func Cleanup(pub *kafka.Publisher, sub *kafka.Subscriber) {
	var err1 error
	if pub != nil {
		err1 = pub.Close()
	}
	var err2 error
	if sub != nil {
		err2 = sub.Close()
	}
	if err := errors.Join(err1, err2); err != nil {
		log.Error(context.Background(), "Failed to cleanup kafka", err.Error())
	}
}
