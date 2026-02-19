// Package container contains the main application soul, the instantiations itself.
// Define your initial setup here & call all initializations here.
package container

import (
	"context"
	"io"
	"os"
	"runtime/debug"
	"time"

	"templateweb/internal/domain/repositories"
	"templateweb/internal/infrastructure/kafka"

	"templateweb/internal/config"
	infMongo "templateweb/internal/infrastructure/mongo"
	"templateweb/internal/infrastructure/postgres"
	"templateweb/internal/infrastructure/rds"
	"templateweb/internal/pkg/constants"
	"templateweb/internal/pkg/log"
	"templateweb/internal/pkg/utils"
	"templateweb/internal/usecase/healthcheck"

	"github.com/labstack/gommon/color"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

type Container struct {
	AppTag             string
	AppConfig          *config.App
	DB                 *postgres.SQLDB
	HealthCheckService healthcheck.Service
	MongoDB            *mongo.Database
	Redis              *redis.Client
	Kafka              *kafka.Kafka

	onStart    map[string]func(context.Context)
	onShutdown map[string]func(context.Context)
}

func New(appContext context.Context, appTag string) *Container {
	config.Load(os.Getenv("ENV_FILE"))
	appTag = getAppContainerTag(appTag)

	// * logger config
	logWriter := io.Discard
	if config.GetBool("logger.stdout") {
		logWriter = os.Stdout
	}

	log.InitGlobal(log.Options{
		LogType:  log.LogType(config.GetString("logger.logType")),
		Writer:   logWriter,
		MinLevel: log.LogLevel(config.GetString("logger.minLevel")),
		UseFile: &log.FileOptions{
			Filename:   config.GetString("logger.fileLocation"),
			MaxSizeMB:  config.GetInt("logger.fileMaxSize"),
			MaxAge:     config.GetInt("logger.fileMaxAge"),
			MaxBackups: config.GetInt("logger.fileMaxBackupCount"),
		},
	})

	// * keys config
	// NOTE: enable this if you use a shared key
	// utils.JWTSetKey(config.GetString("jwt.key"))
	// utils.PasswordSetHashKey(config.GetString("password.hashkey"))

	// * application configurations
	appConfig := &config.App{
		Name:    config.GetString("app.name"),
		Version: config.GetString("app.version"),
		Address: config.GetString("app.address"),
		Port:    config.GetString("app.port"),
		Mode:    os.Getenv("MODE"),
	}

	postgreConfig := config.PostgreSQLDB{
		Username:           config.GetString("postgresql.username"),
		Password:           config.GetString("postgresql.password"),
		Schema:             config.GetString("postgresql.schema"),
		DB:                 config.GetString("postgresql.db"),
		Host:               config.GetString("postgresql.host"),
		Port:               config.GetInt("postgresql.port"),
		MinIdleConnections: config.GetInt("postgresql.minIdleConnections"),
		MaxOpenConnections: config.GetInt("postgresql.maxOpenConnections"),
		MaxLifetime:        config.GetInt("postgresql.maxLifetime"),
	}

	mongoDBCfg := config.MongoDB{
		URI:             config.GetString("mongodb.uri"),
		TargetDB:        config.GetString("mongodb.targetDB"),
		Timeout:         config.GetDuration("mongodb.timeout"),
		MaxPoolSize:     config.GetInt64("mongodb.maxPool"),
		MinPoolSize:     config.GetInt64("mongodb.minPoolSize"),
		MaxConnIdleTime: config.GetDuration("mongodb.maxConnIdleTime"),
	}

	rdsConfig := config.Redis{
		Username:        config.GetString("redis.username"),
		Password:        config.GetString("redis.password"),
		Host:            config.GetString("redis.uri"),
		Timeout:         config.GetDuration("redis.timeout"),
		MaxPoolSize:     config.GetInt("redis.maxPool"),
		MinIdleConns:    config.GetInt("redis.minIdleConns"),
		MaxIdleConns:    config.GetInt("redis.maxIdleConns"),
		MaxConnIdleTime: config.GetDuration("redis.maxConnIdleTime"),
	}

	kafkaConfig := config.Kafka{
		ClientID:          config.GetString("kafka.clientID"),
		User:              config.GetString("kafka.username"),
		Password:          config.GetString("kafka.password"),
		AuthMechanism:     config.GetString("kafka.authMechanism"),
		MaxOpenRequests:   config.GetInt("kafka.maxOpenRequests"),
		ChannelBufferSize: config.GetInt("kafka.channelBufferSize"),
		MetadataRetry:     config.GetInt("kafka.metadataRetry"),
		WorkerPool:        config.GetInt("kafka.worker.pool"),
		DebugLog:          config.GetBool("kafka.debugLog"),
	}
	kafkaConfig.Publisher.Broker = config.GetCommaSeparatedString("kafka.publisher.broker")
	kafkaConfig.Publisher.RetryMax = config.GetInt("kafka.publisher.retry.max")
	kafkaConfig.Publisher.RetryBackoff = config.GetDuration("kafka.publisher.retry.backoff")
	kafkaConfig.Consumer.Group = config.GetString("kafka.consumer.group")
	kafkaConfig.Consumer.SessionTimeout = config.GetDuration("kafka.consumer.group.sessionTimeout")
	kafkaConfig.Consumer.HeartbeatInterval = config.GetDuration("kafka.consumer.group.heartbeatInterval")
	kafkaConfig.Consumer.FetchMinBytes = config.GetInt("kafka.consumer.fetchMinBytes")
	kafkaConfig.Consumer.FetchDefaultBytes = config.GetInt("kafka.consumer.fetchDefaultBytes")
	kafkaConfig.Consumer.FetchMaxBytes = config.GetInt("kafka.consumer.fetchMaxBytes")
	kafkaConfig.Consumer.RetryBackoffs = config.GetDurationSlice("kafka.consumer.retryBackoffs")
	kafkaConfig.Topic.HealthCheck = config.GetString("kafka.topic.healthcheck")

	// * Infrastructure instantations
	postgreDB := postgres.NewDB(postgreConfig)
	mongoDB := infMongo.NewPlainMongo(mongoDBCfg)
	rdsCon := rds.NewClient(rdsConfig)
	kafkaPub := kafka.NewPublisher(kafkaConfig)
	kafkaSub := kafka.NewSubscriber(kafkaConfig)

	// * Kafka Topic Validations
	constants.SetKafkaTopicHealthCheck(kafkaConfig.Topic.HealthCheck)
	constants.ValidateKafkaTopics()

	// * Repositories Instantiations
	_ = repositories.NewUserRepository(postgreDB)

	// * Other Wrapper Instantions
	_ = utils.NewSQLTxWrapper(postgreDB)

	// * Services
	healthCheckService := healthcheck.NewService(appConfig).Validate()

	// * build container
	container := &Container{
		AppConfig:          appConfig,
		DB:                 postgreDB,
		HealthCheckService: healthCheckService,
		Redis:              rdsCon,
		MongoDB:            mongoDB,
		Kafka: &kafka.Kafka{
			Publisher: kafkaPub,
			Consumer:  kafkaSub,
			Config:    kafkaConfig,
		},
		AppTag:     appTag,
		onStart:    map[string]func(context.Context){},
		onShutdown: map[string]func(context.Context){},
	}
	container = container.validate()

	// * Application on start
	container.onStart["sample-log-on-start"] = func(ctx context.Context) {
		log.Info(ctx, "HELLO WORLD!")
	}

	// * Application on shutdown
	container.onShutdown["sample-log-on-shutdown"] = func(ctx context.Context) {
		log.Info(ctx, "GOOD BYE!")
	}

	container.onShutdown["disconnect-postgre"] = func(ctx context.Context) {
		err := postgreDB.Close()
		if err != nil {
			log.Error(ctx, "Failed to close postgre", err.Error())
		}
	}

	container.onShutdown["disconnect-mongo"] = func(ctx context.Context) {
		err := mongoDB.Client().Disconnect(ctx)
		if err != nil {
			log.Error(ctx, "Failed to close mongo", err.Error())
		}
	}

	container.onShutdown["close-kafka-worker"] = func(ctx context.Context) {
		log.Info(ctx, "worker close already handled by worker itself")
	}

	return container.executeOnstart(appContext)
}

func (c *Container) executeOnstart(ctx context.Context) *Container {
	for name, task := range c.onStart {
		log.Info(ctx, "CONTAINER: executing on start: "+name)
		task(ctx)
	}

	return c
}

func (c *Container) Cleanup(ctx context.Context) {
	for name, task := range c.onShutdown {
		log.Info(ctx, "CONTAINER: cleanup: "+name)
		task(ctx)
	}
}

func (c *Container) validate() *Container {
	if c.AppTag == "" {
		color.Println(color.Yellow("⇨ warning: no build tags detected. You will not be able to identify what revision this application is built upon"))
		c.AppTag = "UNKNOWN-" + time.Now().Format("2006-01-02")
	}
	if c.AppConfig == nil {
		panic("Config is nil")
	}
	if c.DB == nil {
		panic("DB is nil")
	}
	if c.HealthCheckService == nil {
		panic("HealthCheckService is nil")
	}
	if c.MongoDB == nil {
		panic("MongoDB is nil")
	}
	if c.Redis == nil {
		panic("Redis is nil")
	}
	if c.Kafka == nil {
		panic("Kafka is nil")
	}

	return c
}

// getAppContainerTag retreives the git revision tag / commit hash
// that is associated with this application build.
//
// it looks in 2 ways:
//
//   - using runtime/debug package. Golang automatically injects the build
//     information when running go build, IF the application is build inside a git
//     repository
//
//   - using build arguments. This is more relevant when using a docker build.
//     use a docker arguments and pass it inside as ldflags. This is the intended use case,
//     if you are not using this, it will default to runtime/debug
func getAppContainerTag(baseTag string) string {
	if baseTag != "" {
		return baseTag
	}

	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				return setting.Value
			}
		}
	}

	return ""
}
