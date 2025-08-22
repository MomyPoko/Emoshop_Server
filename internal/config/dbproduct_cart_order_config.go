package config

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectProductCartOrderDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	return db, err
}