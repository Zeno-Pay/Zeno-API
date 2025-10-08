package db

import (
	"log"
	"github.com/sammyklan3/zeno/internal/db/models"
)

func AutoMigrate() {
	err := DB.AutoMigrate(&models.Merchant{}, &models.Payment{})
	if err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Println("Database migrated")
}
