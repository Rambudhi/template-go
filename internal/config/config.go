package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/gommon/color"
	"github.com/spf13/cast"
	"github.com/spf13/viper"
)

type App struct {
	Name    string
	Version string
	Address string
	Port    string
	Mode    string
}

type PostgreSQLDB struct {
	Username           string
	Password           string
	Schema             string
	DB                 string
	Host               string
	Port               int
	MinIdleConnections int
	MaxOpenConnections int
	MaxLifetime        int
	LogMode            bool
}

type MongoDB struct {
	URI             string
	TargetDB        string
	Timeout         time.Duration
	MaxPoolSize     int64
	MinPoolSize     int64
	MaxConnIdleTime time.Duration
}

type Redis struct {
	Username        string
	Password        string
	Host            string
	Timeout         time.Duration
	MaxPoolSize     int
	MinIdleConns    int
	MaxIdleConns    int
	MaxConnIdleTime time.Duration
}

type Minio struct {
	Endpoint      string
	AccessKey     string
	SecretKey     string
	Region        string
	Ssl           bool
	Bucket        string
	ExpireSeconds int
}

type Kafka struct {
	Publisher struct {
		Broker       []string
		RetryMax     int
		RetryBackoff time.Duration
	}
	Consumer struct {
		Group             string
		SessionTimeout    time.Duration
		HeartbeatInterval time.Duration
		FetchMinBytes     int
		FetchMaxBytes     int
		FetchDefaultBytes int
		RetryBackoffs     []time.Duration
	}
	ClientID          string
	User              string
	Password          string
	AuthMechanism     string
	MaxOpenRequests   int
	ChannelBufferSize int
	MetadataRetry     int
	WorkerPool        int
	DebugLog          bool
	RetryBackoffs     []time.Duration

	Topic struct {
		HealthCheck string
	}
}

// v viper global variable
var v *viper.Viper

func init() {
	// initializing viper
	v = viper.New()
}

// Load load configuration from file
func Load(file string) {
	if file == "" {
		color.Println(color.Yellow("⇨ warning: empty ENV_FILE value, assuming default '.env' file. Run with 'ENV_FILE=.env go run .' to explicitly set the environment file"))
	} else {
		color.Println(color.Green("⇨ using " + file + " as the environment file"))
	}

	_, err := os.Open(file)
	if err != nil {
		color.Println(color.Yellow(fmt.Sprintf("⇨ warning: file %s not found. Using default .env instead", file)))
		file = ".env"
	}

	v.SetConfigType("")
	v.SetConfigFile(file)
	if err := v.ReadInConfig(); err != nil {
		color.Println(color.Red(fmt.Sprintf("⇨ error: file %s cannot be loaded", file)))
		panic(err)
	}
	color.Println(color.Green(fmt.Sprintf("⇨ loaded environment file. app=%s version=%s", GetString("app.name"), GetString("app.version"))))
}

// GetConfig gets the global Viper instance.
func GetConfig() *viper.Viper {
	return v
}

// Get returns an interface. For a specific value use one of the Get____ methods.
func Get(key string) any { return v.Get(key) }

// GetString returns the value associated with the key as an string.
func GetString(key string) string { return v.GetString(key) }

// GetBool returns the value associated with the key as a bool.
func GetBool(key string) bool { return v.GetBool(key) }

// GetInt returns the value associated with the key as an integer.
func GetInt(key string) int { return v.GetInt(key) }

// GetInt64 returns the value associated with the key as an integer.
func GetInt64(key string) int64 { return v.GetInt64(key) }

// GetFloat64 returns the value associated with the key as a float64.
func GetFloat64(key string) float64 { return v.GetFloat64(key) }

// GetDuration returns the value associated with the key as a duration.
func GetDuration(key string) time.Duration { return v.GetDuration(key) }

// GetStringSlice returns the value associated with the key as a slice of strings.
func GetStringSlice(key string) []string { return v.GetStringSlice(key) }

func GetStringUUID(key string) uuid.UUID {
	val := v.GetString(key)
	valUUID, _ := uuid.Parse(val)
	return valUUID
}

func GetCommaSeparatedString(key string) []string {
	configVal := v.GetString(key)
	if configVal == "" {
		return nil
	}

	values := strings.Split(configVal, ",")
	result := make([]string, 0, len(values))
	for _, v := range values {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func GetDurationSlice(key string) []time.Duration {
	res := GetCommaSeparatedString(key)
	durations := make([]time.Duration, len(res))
	for i := range res {
		durations[i] = cast.ToDuration(res[i])
	}
	return durations
}
