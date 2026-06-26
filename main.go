package main

import (
	"log"
	"time"

	"tokoemas-api/config"
	"tokoemas-api/models"
	"tokoemas-api/routes"
	"tokoemas-api/workers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	cfg := config.LoadConfig()

	// Init DB
	db := config.ConnectDatabase(cfg)

	// Auto Migrate DB
	err := db.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.DigitalGoldBalance{},
		&models.Transaction{},
		&models.Category{},
		&models.GoldPrice{},
		&models.Notification{},
	)
	if err != nil {
		log.Fatalf("Gagal melakukan migrasi database: %v", err)
	}

	// Seed products if empty
	var count int64
	db.Model(&models.Product{}).Count(&count)
	if count == 0 {
		db.Create(&models.Product{
			Name: "Cincin Emas 24K",
			Description: "Cincin emas murni berkualitas",
			Price: 1500000,
			Category: "physical",
			Stock: 10,
		})
	}

	var priceCount int64
	db.Model(&models.GoldPrice{}).Count(&priceCount)
	if priceCount == 0 {
		db.Create(&models.GoldPrice{
			PricePerGram: 2655000.0,
			CreatedAt:    time.Now(),
		})
	}

	// Start real-time gold price simulation
	workers.StartGoldPriceSimulator(db)

	var catCount int64
	db.Model(&models.Category{}).Count(&catCount)
	if catCount == 0 {
		db.Create(&models.Category{Name: "Cincin"})
		db.Create(&models.Category{Name: "Kalung"})
		db.Create(&models.Category{Name: "Logam Mulia"})
	}

	// Init Firebase
	app := config.ConnectFirebase(cfg)

	// Init Router
	r := gin.Default()

	// Setup Routes
	routes.SetupRoutes(r, db, app)

	// Run Server
	log.Printf("Server Toko Emas berjalan di port %s", cfg.Port)
	r.Run(":" + cfg.Port)
}
