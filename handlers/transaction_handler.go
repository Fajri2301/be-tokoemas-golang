package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"tokoemas-api/models"
	"tokoemas-api/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TransactionHandler struct {
	db       *gorm.DB
	notifSvc *services.NotificationService
}

func NewTransactionHandler(db *gorm.DB, notifSvc *services.NotificationService) *TransactionHandler {
	return &TransactionHandler{db: db, notifSvc: notifSvc}
}

func (h *TransactionHandler) sendTransactionNotif(userID uint, title, body string) {
	var u models.User
	if err := h.db.First(&u, userID).Error; err == nil {
		notif := models.Notification{
			UserID: u.ID,
			Title:  title,
			Body:   body,
			Type:   "transaction",
		}
		h.db.Create(&notif)
		if u.FCMToken != "" {
			h.notifSvc.SendPushNotification(u.FCMToken, title, body, "transaction")
		}
	}
}

type CheckoutRequest struct {
	ProductID     uint    `json:"product_id" binding:"required"`
	Price         float64 `json:"price" binding:"required,gt=0"`
	Address       string  `json:"address" binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
}

func (h *TransactionHandler) CheckoutPhysicalGold(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var req CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	// Verify product exists
	var product models.Product
	if err := h.db.First(&product, req.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Product not found"})
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		// If payment is Digital Gold (Physical checkout only), deduct grams
		if req.PaymentMethod == "Saldo Emas Digital" {
			var balance models.DigitalGoldBalance
			if err := tx.Where("user_id = ?", user.ID).First(&balance).Error; err != nil {
				return err // Not enough balance
			}

			// Simple conversion: 1 gram = Rp 1.230.000 for purchasing physical gold
			gramsNeeded := req.Price / 1230000.0
			if balance.Grams < gramsNeeded {
				return gorm.ErrRecordNotFound // Or any error to indicate insufficient funds
			}

			balance.Grams -= gramsNeeded
			if err := tx.Save(&balance).Error; err != nil {
				return err
			}
		} else if req.PaymentMethod == "Saldo Tunai Aplikasi" {
			// Deduct Rupiah
			var balance models.DigitalGoldBalance
			if err := tx.Where("user_id = ?", user.ID).First(&balance).Error; err != nil {
				return err 
			}

			if balance.RupiahBalance < req.Price {
				return gorm.ErrRecordNotFound
			}

			balance.RupiahBalance -= req.Price
			if err := tx.Save(&balance).Error; err != nil {
				return err
			}
		}

		// Create transaction
		trx := models.Transaction{
			UserID:        user.ID,
			ProductID:     &req.ProductID,
			Type:          "physical_checkout",
			TotalPrice:    req.Price,
			Status:        "pending",
			PaymentMethod: req.PaymentMethod,
			Address:       req.Address,
		}

		if err := tx.Create(&trx).Error; err != nil {
			return err
		}

		// Send notification
		h.sendTransactionNotif(user.ID, "Pesanan Emas Fisik Berhasil", "Pesanan Anda sedang diproses dan menunggu konfirmasi.")

		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Checkout successful",
			"data":    trx,
		})
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Checkout failed: " + err.Error()})
		return
	}
}

func (h *TransactionHandler) SellDigitalGold(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var req BuyDigitalGoldRequest // Reuse same struct
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var price models.GoldPrice
	if err := h.db.Order("created_at desc").First(&price).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gold price not set"})
		return
	}

	totalPrice := req.GramAmount * price.PricePerGram

	err := h.db.Transaction(func(tx *gorm.DB) error {
		var balance models.DigitalGoldBalance
		if err := tx.Where("user_id = ?", user.ID).First(&balance).Error; err != nil {
			return err
		}

		if balance.Grams < req.GramAmount {
			return gorm.ErrRecordNotFound // Insufficient grams
		}

		balance.Grams -= req.GramAmount
		balance.RupiahBalance += totalPrice // ADD TO CASH WALLET!
		if err := tx.Save(&balance).Error; err != nil {
			return err
		}

		trx := models.Transaction{
			UserID:        user.ID,
			Type:          "sell_digital",
			Grams:         req.GramAmount,
			TotalPrice:    totalPrice,
			Status:        "success",
			PaymentMethod: "Saldo Tunai Aplikasi",
		}
		if err := tx.Create(&trx).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Transaction failed: insufficient gold or database error"})
		return
	}

	h.sendTransactionNotif(user.ID, "Penjualan Emas Digital Berhasil", "Saldo tunai Anda telah ditambahkan dari hasil penjualan.")

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Sell digital gold successful"})
}

func (h *TransactionHandler) GetBalance(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var balance models.DigitalGoldBalance
	if err := h.db.Where("user_id = ?", user.ID).First(&balance).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"grams": 0.0, "rupiah_balance": 0.0}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to get balance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": balance})
}

type WithdrawRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

func (h *TransactionHandler) WithdrawCash(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if user.BankName == "" || user.BankAccount == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Rekening bank belum diatur. Silakan atur di menu Profil."})
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		var balance models.DigitalGoldBalance
		if err := tx.Where("user_id = ?", user.ID).First(&balance).Error; err != nil {
			return err
		}

		if balance.RupiahBalance < req.Amount {
			return gorm.ErrRecordNotFound // Insufficient funds
		}

		// Panggil API Danantara Bank
		wehbookSecret := os.Getenv("WEBHOOK_SECRET_KEY")
		if wehbookSecret == "" {
			wehbookSecret = "RAHASIA_NEGARA_123"
		}
		payload := map[string]interface{}{
			"account_number": user.BankAccount,
			"amount":         req.Amount,
			"secret_key":     wehbookSecret,
		}
		jsonData, _ := json.Marshal(payload)
		resp, errHTTP := http.Post("http://localhost:8080/v1/webhook/deposit", "application/json", bytes.NewBuffer(jsonData))
		
		if errHTTP != nil {
			return gorm.ErrInvalidDB // Reuse error to abort tx
		}
		if resp.StatusCode != http.StatusOK {
			return gorm.ErrInvalidData // API ditolak
		}

		balance.RupiahBalance -= req.Amount
		if err := tx.Save(&balance).Error; err != nil {
			return err
		}

		trx := models.Transaction{
			UserID:        user.ID,
			Type:          "withdraw_cash",
			TotalPrice:    req.Amount,
			Status:        "success",
			PaymentMethod: user.BankName + " - " + user.BankAccount,
		}
		if err := tx.Create(&trx).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Withdraw failed: saldo tunai tidak mencukupi"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Withdraw failed: Gagal menghubungi Danantara Bank atau rekening salah"})
		return
	}

	h.sendTransactionNotif(user.ID, "Penarikan Tunai Berhasil", "Dana telah berhasil ditransfer ke rekening bank Anda.")

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Withdraw successful"})
}

type BuyDigitalGoldRequest struct {
	GramAmount    float64 `json:"gram_amount" binding:"required,gt=0"`
	PaymentMethod string  `json:"payment_method"`
}

func (h *TransactionHandler) BuyDigitalGold(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var req BuyDigitalGoldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var price models.GoldPrice
	if err := h.db.Order("created_at desc").First(&price).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gold price not set"})
		return
	}

	totalPrice := req.GramAmount * price.PricePerGram
	if req.PaymentMethod == "" {
		req.PaymentMethod = "E-Wallet"
	}

	var trxID uint

	err := h.db.Transaction(func(tx *gorm.DB) error {
		var balance models.DigitalGoldBalance
		err := tx.Where("user_id = ?", user.ID).First(&balance).Error
		
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		isNew := (err == gorm.ErrRecordNotFound)

		if req.PaymentMethod == "Saldo Tunai Aplikasi" {
			if isNew || balance.RupiahBalance < totalPrice {
				return gorm.ErrRecordNotFound // Insufficient cash
			}
			
			// Deduct cash and add gold atomically
			if err := tx.Exec("UPDATE digital_gold_balances SET rupiah_balance = rupiah_balance - ?, grams = grams + ? WHERE user_id = ? AND rupiah_balance >= ?", totalPrice, req.GramAmount, user.ID, totalPrice).Error; err != nil {
				return err
			}

			trx := models.Transaction{
				UserID:        user.ID,
				Type:          "buy_digital",
				Grams:         req.GramAmount,
				TotalPrice:    totalPrice,
				Status:        "success",
				PaymentMethod: req.PaymentMethod,
			}
			if err := tx.Create(&trx).Error; err != nil { return err }
			trxID = trx.ID
		} else {
			// External Payment -> Pending
			trx := models.Transaction{
				UserID:        user.ID,
				Type:          "buy_digital",
				Grams:         req.GramAmount,
				TotalPrice:    totalPrice,
				Status:        "pending",
				PaymentMethod: req.PaymentMethod,
			}
			if err := tx.Create(&trx).Error; err != nil { return err }
			trxID = trx.ID
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Transaction failed: Insufficient cash or DB error"})
		return
	}

	if req.PaymentMethod == "Saldo Tunai Aplikasi" {
		h.sendTransactionNotif(user.ID, "Pembelian Emas Digital Berhasil", "Saldo emas Anda telah ditambahkan.")
	} else {
		h.sendTransactionNotif(user.ID, "Menunggu Pembayaran", "Silakan selesaikan pembayaran pembelian emas Anda.")
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Buy digital gold processed", "transaction_id": trxID, "total_price": totalPrice})
}

type WebhookRequest struct {
	TransactionID uint    `json:"transaction_id"`
	SecretKey     string  `json:"secret_key"`
	Amount        float64 `json:"amount"`
}

func (h *TransactionHandler) WebhookPaymentSuccess(c *gin.Context) {
	var req WebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	webhookSecret := os.Getenv("WEBHOOK_SECRET_KEY")
	if webhookSecret == "" {
		webhookSecret = "RAHASIA_NEGARA_123" // fallback sementara
	}
	if req.SecretKey != webhookSecret {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid secret key"})
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		var trx models.Transaction
		if err := tx.First(&trx, req.TransactionID).Error; err != nil {
			log.Printf("Webhook Error: Transaction %d not found", req.TransactionID)
			return err
		}

		if trx.Status == "success" {
			log.Printf("Webhook: Transaction %d already success", req.TransactionID)
			return nil // Already processed
		}

		// Fix floating point comparison issue
		diff := trx.TotalPrice - req.Amount
		if diff < 0 { diff = -diff }
		if diff > 1.0 { // Allow up to 1 rupiah rounding difference
			log.Printf("Webhook Error: Amount mismatch for trx %d. Expected %f, got %f", req.TransactionID, trx.TotalPrice, req.Amount)
			return gorm.ErrInvalidData
		}

		trx.Status = "success"
		if err := tx.Save(&trx).Error; err != nil {
			log.Printf("Webhook Error: Failed to save trx %d status", req.TransactionID)
			return err
		}

		// If it's buying digital gold, add the grams
		if trx.Type == "buy_digital" {
			var balance models.DigitalGoldBalance
			if err := tx.Where("user_id = ?", trx.UserID).First(&balance).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					balance = models.DigitalGoldBalance{UserID: trx.UserID, Grams: trx.Grams}
					err = tx.Create(&balance).Error
					if err == nil {
						log.Printf("Webhook Success: Created new balance and added %f grams for user %d", trx.Grams, trx.UserID)
					}
					return err
				}
				return err
			}
			
			execErr := tx.Exec("UPDATE digital_gold_balances SET grams = grams + ? WHERE user_id = ?", trx.Grams, trx.UserID).Error
			if execErr == nil {
				log.Printf("Webhook Success: Added %f grams to user %d", trx.Grams, trx.UserID)
			}
			return execErr
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Webhook processing failed: " + err.Error()})
		return
	}

	// Fetch transaction to get UserID and details
	var trx models.Transaction
	if h.db.First(&trx, req.TransactionID).Error == nil {
		var user models.User
		if h.db.First(&user, trx.UserID).Error == nil {
			title := "Pembayaran Berhasil"
			body := "Pembayaran Anda telah berhasil diproses."
			if trx.Type == "buy_digital" {
				body = "Pembelian Emas Digital berhasil. Saldo Anda telah ditambahkan."
			}

			// Save notification
			notif := models.Notification{
				UserID: user.ID,
				Title:  title,
				Body:   body,
				Type:   "transaction",
			}
			h.db.Create(&notif)

			// Send FCM
			if user.FCMToken != "" {
				h.notifSvc.SendPushNotification(user.FCMToken, title, body, "transaction")
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Webhook processed successfully"})
}

func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var trxs []models.Transaction
	if err := h.db.Where("user_id = ?", user.ID).Order("created_at desc").Find(&trxs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to get transactions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": trxs})
}

func (h *TransactionHandler) GetPortfolio(c *gin.Context) {
	userObj, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userObj.(models.User)

	// Ambil saldo pengguna
	var balance models.DigitalGoldBalance
	if err := h.db.Where("user_id = ?", user.ID).First(&balance).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Jika belum punya saldo, kembalikan 0
			balance = models.DigitalGoldBalance{
				UserID:        user.ID,
				Grams:         0,
				RupiahBalance: 0,
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve balance"})
			return
		}
	}

	// Ambil harga emas saat ini
	var currentGoldPrice models.GoldPrice
	if err := h.db.Order("created_at desc").First(&currentGoldPrice).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get current gold price"})
		return
	}

	// Hitung total nilai aset (Rupiah) berdasarkan harga saat ini
	currentAssetValue := balance.Grams * currentGoldPrice.PricePerGram

	// Hitung ROI (Return on Investment) secara kasar
	roiPercentage := 0.0
	if balance.RupiahBalance > 0 {
		roiPercentage = ((currentAssetValue - balance.RupiahBalance) / balance.RupiahBalance) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"grams":               balance.Grams,
			"rupiah_balance":      balance.RupiahBalance, 
			"current_price":       currentGoldPrice.PricePerGram,
			"current_asset_value": currentAssetValue,
			"roi_percentage":      roiPercentage,
		},
	})
}

