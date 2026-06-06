package database

import (
	"context"
	"time"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func New(addr string, maxOpenConns, maxIdleConns int, maxIdletime string) (*gorm.DB, error) {
	duration, err := time.ParseDuration(maxIdletime)
	if err != nil {
		return nil, err
	}

	gdb, err := gorm.Open(postgres.Open(addr), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxIdleTime(duration)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, err
	}

	return gdb, nil
}
