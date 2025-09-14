// Package persistence provides GORM DB setup, config reading, logging, and migration.
package persistence

import (
	"context"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Amrakk/RakStage-Server/interaction_server/config"
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/logger"
)

type Database struct {
	DB     *gorm.DB
	Logger logger.Interface
}

func NewDatabase(cfg *config.Config) (*Database, error) {
	log := logger.New(cfg.Log.Level)
	db, err := gorm.Open(postgres.Open(cfg.PG.URL), &gorm.Config{})
	if err != nil {
		log.Error("failed to connect to database: %v", err)
		return nil, err
	}

	// Placeholder: Model migration
	// TODO: Add all models to migrate here

	log.Info("[INIT] Database connection established")
	return &Database{DB: db, Logger: log}, nil
}

func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		d.Logger.Error("failed to get sqlDB: %v", err)
		return err
	}
	d.Logger.Info("Closing database connection")
	return sqlDB.Close()
}

func (d *Database) GetDB(ctx context.Context) *gorm.DB {
	return d.DB.WithContext(ctx)
}
