package postgres

import (
	"fmt"

	"templateweb/internal/config"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/gommon/color"
	_ "github.com/lib/pq"
)

type SQLDB struct {
	*sqlx.DB
}

func NewDB(cfg config.PostgreSQLDB) *SQLDB {
	db, err := sqlx.Connect("postgres", buildDatasourceName(cfg))
	if err != nil {
		panic(fmt.Sprintf("failed to connect to postgres: %v", err))
	}

	color.Println(color.Green(fmt.Sprintf("⇨ connected to postgres db on %s\n", cfg.DB)))
	return &SQLDB{db}
}

func buildDatasourceName(ds config.PostgreSQLDB) string {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s search_path=%s sslmode=disable",
		ds.Host,
		ds.Port,
		ds.Username,
		ds.Password,
		ds.DB,
		ds.Schema)
	return dsn
}
