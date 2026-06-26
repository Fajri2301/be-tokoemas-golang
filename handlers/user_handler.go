package handlers

import (
	"net/http"

	"tokoemas-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	db *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{db: db}
}

// GetProfile retrieves user profile with extra fields (Bank, KYC, PIN status)
func (h *UserHandler) GetProfile(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	var fullUser models.User
	if err := h.db.First(&fullUser, user.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":           fullUser.ID,
			"firebase_uid": fullUser.FirebaseUID,
			"name":         fullUser.Name,
			"email":        fullUser.Email,
			"role":         fullUser.Role,
			"has_pin":      fullUser.PIN != "",
			"bank_name":    fullUser.BankName,
			"bank_account": fullUser.BankAccount,
			"kyc_status":   fullUser.KYCStatus,
		},
	})
}

// UpdatePIN updates the user's PIN
func (h *UserHandler) UpdatePIN(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	var req struct {
		PIN string `json:"pin" binding:"required,len=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid PIN format. Must be 6 digits."})
		return
	}

	if err := h.db.Model(&user).Update("pin", req.PIN).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update PIN"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "PIN successfully updated"})
}

// UpdateBank updates the user's bank account
func (h *UserHandler) UpdateBank(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	var req struct {
		BankName    string `json:"bank_name" binding:"required"`
		BankAccount string `json:"bank_account" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.db.Model(&user).Updates(map[string]interface{}{
		"bank_name":    req.BankName,
		"bank_account": req.BankAccount,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update bank account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Bank account updated"})
}

// VerifyKYC simulates KYC verification
func (h *UserHandler) VerifyKYC(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	if err := h.db.Model(&user).Update("kyc_status", "verified").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify KYC"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "KYC successfully verified"})
}

// VerifyPIN verifies the user's PIN
func (h *UserHandler) VerifyPIN(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	var req struct {
		PIN string `json:"pin" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid PIN format"})
		return
	}

	if user.PIN == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PIN belum diatur"})
		return
	}

	if user.PIN != req.PIN {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "PIN salah"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "PIN benar"})
}

// UpdateFCMToken updates the user's FCM token
func (h *UserHandler) UpdateFCMToken(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	var req struct {
		Token string `json:"fcm_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token format"})
		return
	}

	if err := h.db.Model(&user).Update("fcm_token", req.Token).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update FCM token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "FCM token updated successfully"})
}

// GetNotifications retrieves user's notifications
func (h *UserHandler) GetNotifications(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	var notifications []models.Notification
	if err := h.db.Where("user_id = ?", user.ID).Order("created_at desc").Find(&notifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve notifications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    notifications,
	})
}

// MarkNotificationsAsRead marks all user's notifications as read
func (h *UserHandler) MarkNotificationsAsRead(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userVal.(models.User)

	if err := h.db.Model(&models.Notification{}).Where("user_id = ?", user.ID).Update("is_read", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notifications as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "All notifications marked as read"})
}
