package mongo

import (
	"context"
	"time"

	"templateweb/internal/config"

	"github.com/labstack/gommon/color"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
)

// NewPlainMongo returns a db handler that uses the go.mongodb.org/mongo-driver/mongo
// as the driver
func NewPlainMongo(cfg config.MongoDB) *mongo.Database {
	conn, err := connstring.Parse(cfg.URI)
	if err != nil {
		panic(err)
	}

	if cfg.TargetDB == "" {
		panic("mongo target db is empty")
	}

	options := options.Client().
		ApplyURI(conn.String()).
		SetMaxPoolSize(uint64(cfg.MaxPoolSize)).
		SetMinPoolSize(uint64(cfg.MinPoolSize)).
		SetMaxConnIdleTime(cfg.MaxConnIdleTime * time.Minute)

	client, err := mongo.Connect(context.Background(), options)
	if err != nil {
		panic(err)
	}

	err = client.Ping(context.Background(), nil)
	if err != nil {
		panic(err)
	}

	color.Println(color.Green("⇨ connected to mongodb: " + cfg.TargetDB))

	return client.Database(cfg.TargetDB)
}
