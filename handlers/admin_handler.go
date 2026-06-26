package handlers

import (
	"net/http"
	"tokoemas-api/models"
	"tokoemas-api/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db       *gorm.DB
	notifSvc *services.NotificationService
}

func NewAdminHandler(db *gorm.DB, notifSvc *services.NotificationService) *AdminHandler {
	return &AdminHandler{db: db, notifSvc: notifSvc}
}

// ---- GOLD PRICE ----

func (h *AdminHandler) GetGoldPrice(c *gin.Context) {
	var price models.GoldPrice
	if err := h.db.Order("created_at desc").First(&price).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"price_per_gram": 2655000.0}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": price})
}

func (h *AdminHandler) GetGoldPriceHistory(c *gin.Context) {
	var prices []models.GoldPrice
	if err := h.db.Order("created_at desc").Limit(20).Find(&prices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch price history"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": prices})
}

type UpdateGoldPriceReq struct {
	PricePerGram float64 `json:"price_per_gram" binding:"required"`
}

func (h *AdminHandler) UpdateGoldPrice(c *gin.Context) {
	var req UpdateGoldPriceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	price := models.GoldPrice{PricePerGram: req.PricePerGram}
	h.db.Create(&price)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Harga emas berhasil diupdate"})
}

// ---- CATEGORIES ----

func (h *AdminHandler) GetCategories(c *gin.Context) {
	var categories []models.Category
	h.db.Find(&categories)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": categories})
}

type CategoryReq struct {
	Name string `json:"name" binding:"required"`
}

func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var req CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	cat := models.Category{Name: req.Name}
	if err := h.db.Create(&cat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal membuat kategori"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Kategori berhasil dibuat", "data": cat})
}

func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var req CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var cat models.Category
	if err := h.db.First(&cat, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Kategori tidak ditemukan"})
		return
	}

	cat.Name = req.Name
	h.db.Save(&cat)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Kategori berhasil diupdate"})
}

func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	if err := h.db.Delete(&models.Category{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus kategori"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Kategori berhasil dihapus"})
}

// ---- PRODUCTS ----

type ProductUpdateReq struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	Stock       int     `json:"stock"`
	Category    string  `json:"category"`
	Weight      float64 `json:"weight"`
	Karat       int     `json:"karat"`
}

func (h *AdminHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var req ProductUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var product models.Product
	if err := h.db.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Produk tidak ditemukan"})
		return
	}

	h.db.Model(&product).Updates(req)
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Produk berhasil diupdate"})
}

func (h *AdminHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if err := h.db.Delete(&models.Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus produk"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Produk berhasil dihapus"})
}

// ---- TRANSACTIONS ----

func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	var trxs []models.Transaction
	h.db.Order("created_at desc").Find(&trxs)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": trxs})
}

type UpdateTrxStatusReq struct {
	Status string `json:"status" binding:"required"`
}

func (h *AdminHandler) UpdateTransactionStatus(c *gin.Context) {
	id := c.Param("id")
	var req UpdateTrxStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var trx models.Transaction
	if err := h.db.First(&trx, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Transaksi tidak ditemukan"})
		return
	}

	trx.Status = req.Status
	h.db.Save(&trx)

	// Send notification
	var user models.User
	if err := h.db.First(&user, trx.UserID).Error; err == nil {
		title := "Status Pesanan Diperbarui"
		body := "Status transaksi Anda kini: " + req.Status
		if req.Status == "dikirim" {
			body = "Pesanan Anda sedang dalam pengiriman."
		}

		notif := models.Notification{
			UserID: user.ID,
			Title:  title,
			Body:   body,
			Type:   "transaction",
		}
		h.db.Create(&notif)

		if user.FCMToken != "" {
			h.notifSvc.SendPushNotification(user.FCMToken, title, body, "transaction")
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Status transaksi diupdate"})
}

// ---- NOTIFICATION ----

type BroadcastNotificationReq struct {
	Title string `json:"title" binding:"required"`
	Body  string `json:"body" binding:"required"`
}

func (h *AdminHandler) BroadcastNotification(c *gin.Context) {
	var req BroadcastNotificationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	// Fetch all users with FCM tokens
	var users []models.User
	h.db.Where("fcm_token != ''").Find(&users)

	successCount := 0
	for _, u := range users {
		// Save notification to DB
		notif := models.Notification{
			UserID: u.ID,
			Title:  req.Title,
			Body:   req.Body,
			Type:   "promo",
		}
		h.db.Create(&notif)

		// Send FCM
		err := h.notifSvc.SendPushNotification(u.FCMToken, req.Title, req.Body, "promo")
		if err == nil {
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Broadcast sent",
		"data": gin.H{
			"total_sent": successCount,
		},
	})
}

// ---- USERS ----

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	var users []models.User
	h.db.Find(&users)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": users})
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := h.db.Delete(&models.User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Gagal menghapus user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "User berhasil dihapus"})
}

// ---- DASHBOARD STATS ----
func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	var productsCount int64
	var trxCount int64
	var usersCount int64

	h.db.Model(&models.Product{}).Count(&productsCount)
	h.db.Model(&models.Transaction{}).Count(&trxCount)
	h.db.Model(&models.User{}).Count(&usersCount)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"products":     productsCount,
			"transactions": trxCount,
			"users":        usersCount,
		},
	})
}
