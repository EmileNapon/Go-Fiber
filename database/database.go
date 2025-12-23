package database

import (
	"fmt"
	"log"

	"projet/config"
	"projet/models" // ✅ IMPORT du package models

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	cfg := config.LoadConfig()
	// dsn := "host=localhost user=postgres password=emile dbname=tp1fiber port=5432 sslmode=disable"
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Erreur connexion DB:", err)
	}

	fmt.Println("Connexion PostgreSQL réussie")
	DB = db

	// 🔥 MIGRATION AUTOMATIQUE
	db.AutoMigrate(&models.User{})
	fmt.Println("Migration User effectuée")
		// 🔥 MIGRATION AUTOMATIQUE
	db.AutoMigrate(&models.Message{})
	fmt.Println("Migration Message effectuée")
}
