package handlers

import (
	"context"
	"net/http"
	"strings"

	"tokoemas-api/models"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	app *firebase.App
}

func NewAuthHandler(db *gorm.DB, app *firebase.App) *AuthHandler {
	return &AuthHandler{db: db, app: app}
}

type SyncUserRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required"`
}

func (h *AuthHandler) SyncUser(c *gin.Context) {
	var req SyncUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Missing Authorization header"})
		return
	}

	idToken := strings.Replace(authHeader, "Bearer ", "", 1)
	
	client, err := h.app.Auth(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Firebase auth error"})
		return
	}

	token, err := client.VerifyIDToken(context.Background(), idToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid token"})
		return
	}

	var user models.User
	if err := h.db.Where("firebase_uid = ?", token.UID).First(&user).Error; err != nil {
		// Create new user
		user = models.User{
			FirebaseUID: token.UID,
			Name:        req.Name,
			Email:       req.Email,
			Role:        "user", // default role
		}
		
		// If it's the first user, make them admin
		var count int64
		h.db.Model(&models.User{}).Count(&count)
		if count == 0 {
			user.Role = "admin"
		}

		if err := h.db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to create user"})
			return
		}
	} else {
		// Update user info if needed
		if user.Name != req.Name || user.Email != req.Email {
			user.Name = req.Name
			user.Email = req.Email
			h.db.Save(&user)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "User synchronized",
		"data":    user,
	})
}
