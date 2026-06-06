package main

import (
	conf "feed/config"
	"feed/database"
	"feed/internal/mailer"
	"feed/internal/store"
	"log"
)


func loadConfig() config {
	return config{
		addr: conf.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         conf.GetString("DB_ADDR", "postgres://root:password@localhost:5433/feed?sslmode=disable"),
			maxOpenConns: conf.GetInt("DB_MAX_OPEN_CONNS", 25),
			maxIdleConns: conf.GetInt("DB_MAX_IDLE_CONNS", 25),
			maxIdleTime:  conf.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		mailer: mailer.ExportMailerConfig(),
	}
}

func bootstrap() *application {
	cfg := loadConfig()

	dbConn, err := database.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	log.Println("Successfully connected to database")

	return &application{
		config: cfg,
		store:  store.ExportStorage(dbConn),
	}
}
