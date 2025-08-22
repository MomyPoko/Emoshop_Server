package config

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectUserDB(dsn string) (*gorm.DB, error) {
	fmt.Printf("host=localhost user=%s password=%s dbname=%s port=5432 sslmode=disable", os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"),)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	return db, err
}