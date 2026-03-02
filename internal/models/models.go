package models

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type DBModel struct {
	Order OrderModel
}

// Call this function to initialize the database
// When to call: when the server starts, usually in main.go
func InitDB(dataSourceName string) (*DBModel, error) {
	db, err := gorm.Open(sqlite.Open(dataSourceName), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	// Create tables from Order and OrderItem models
	if err := db.AutoMigrate(&Order{}, &OrderItem{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}
	return &DBModel{
		Order: OrderModel{DB: db},
	}, nil
}
