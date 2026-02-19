package rds

import (
	"context"
	"time"

	"templateweb/internal/config"

	"github.com/labstack/gommon/color"
	"github.com/redis/go-redis/v9"
)

func NewClient(conf config.Redis) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:            conf.Host,
		Username:        conf.Username,
		Password:        conf.Password,
		PoolFIFO:        false,
		PoolSize:        conf.MaxPoolSize,
		PoolTimeout:     conf.Timeout,
		MinIdleConns:    conf.MinIdleConns,
		MaxIdleConns:    conf.MaxIdleConns,
		ConnMaxIdleTime: conf.MaxConnIdleTime * time.Second,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		color.Println(color.Red("⇨ Failed to connect to redis"))
		panic(err)
	}

	color.Println(color.Green("⇨ connected to redis: " + conf.Host))
	return rdb
}
