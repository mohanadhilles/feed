package main

import (
	"feed/internal/mailer"
	"feed/internal/store"
)

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

type config struct {
	addr   string
	db     dbConfig
	mailer mailer.MailerConfig
}

type application struct {
	config config
	store  store.Storage
}