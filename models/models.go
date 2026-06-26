package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	FirebaseUID string         `gorm:"uniqueIndex" json:"firebase_uid"`
	Name        string         `json:"name"`
	Email       string         `json:"email"`
	Role        string         `gorm:"default:'user'" json:"role"` // 'user' or 'admin'
	PIN         string         `json:"-"`                          // Store hashed or plain PIN temporarily
	BankName    string         `gorm:"default:'Danantara Bank'" json:"bank_name"`
	BankAccount string         `json:"bank_account"`
	KYCStatus   string         `gorm:"default:'unverified'" json:"kyc_status"` // 'unverified', 'pending', 'verified'
	FCMToken    string         `json:"fcm_token"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"uniqueIndex" json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Notification struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"index" json:"user_id"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Type      string         `json:"type"` // e.g., "promo", "transaction", "system"
	IsRead    bool           `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type GoldPrice struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	PricePerGram float64   `json:"price_per_gram"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Product struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Price       float64        `json:"price"`
	ImageURL    string         `gorm:"type:text" json:"image_url"`
	Stock       int            `json:"stock"`
	Category    string         `json:"category"` // 'physical' or 'digital'
	Weight      float64        `gorm:"type:decimal(10,4);default:1.0" json:"weight"`
	Karat       int            `gorm:"default:24" json:"karat"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type DigitalGoldBalance struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"uniqueIndex" json:"user_id"`
	Grams         float64        `gorm:"type:decimal(10,4);default:0" json:"grams"`
	RupiahBalance float64        `gorm:"type:decimal(15,2);default:0" json:"rupiah_balance"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Transaction struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `json:"user_id"`
	ProductID     *uint          `json:"product_id,omitempty"` // For physical gold
	Type          string         `json:"type"`                 // 'buy_digital', 'sell_digital', 'physical_checkout'
	Grams         float64        `gorm:"type:decimal(10,4)" json:"grams,omitempty"`
	TotalPrice    float64        `json:"total_price"`
	Status        string         `gorm:"default:'pending'" json:"status"` // 'pending', 'success', 'failed'
	PaymentMethod string         `json:"payment_method"`
	Address       string         `gorm:"type:text" json:"address,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}
