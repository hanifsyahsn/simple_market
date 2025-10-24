package main

import (
	"database/sql"
	"log"
	"time"

	"github.com/hanifsyahsn/simple_market/api"
	db "github.com/hanifsyahsn/simple_market/db/sqlc"
	"github.com/hanifsyahsn/simple_market/util"
	_ "github.com/lib/pq"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	conn, err := sql.Open(config.DbDriver, config.DbSource)
	if err != nil {
		log.Fatal("Couldn't connect to database")
	}

	conn.SetMaxOpenConns(50)
	conn.SetMaxIdleConns(25)
	conn.SetConnMaxLifetime(5 * time.Minute)

	store := db.NewStore(conn)
	server := api.NewServer(store, config)

	err = server.Start(config.Address)
	if err != nil {
		log.Fatal("Couldn't start server: ", err)
	}
}
