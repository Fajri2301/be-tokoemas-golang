package workers

import (
	"log"
	"math/rand"
	"time"

	"tokoemas-api/models"
	"gorm.io/gorm"
)

func StartGoldPriceSimulator(db *gorm.DB) {
	go func() {
		for {
			time.Sleep(30 * time.Second)

			var currentPrice models.GoldPrice
			if err := db.Order("created_at desc").First(&currentPrice).Error; err != nil {
				continue
			}

			// Random fluctuation between -0.5% and +0.5%
			fluctuation := (rand.Float64() - 0.5) * 0.01
			newPriceValue := currentPrice.PricePerGram * (1.0 + fluctuation)

			newPrice := models.GoldPrice{
				PricePerGram: newPriceValue,
				CreatedAt:    time.Now(),
			}

			if err := db.Create(&newPrice).Error; err != nil {
				log.Println("Error simulating gold price:", err)
			} else {
				log.Printf("Gold price updated (simulation): %.2f", newPriceValue)
			}
		}
	}()
}
