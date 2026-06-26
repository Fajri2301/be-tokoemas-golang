package middleware

import (
	"context"
	"net/http"
	"strings"

	"tokoemas-api/models"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func FirebaseAuthMiddleware(app *firebase.App, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if app == nil {
			// Bypass auth if firebase is not initialized (for local testing without credentials)
			// IN PRODUCTION: THIS SHOULD BE REMOVED
			var user models.User
			db.First(&user)
			if user.ID == 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Firebase not configured and no mock user found"})
				c.Abort()
				return
			}
			c.Set("user", user)
			c.Next()
			return
		}

		client, err := app.Auth(context.Background())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error getting Auth client"})
			c.Abort()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing Authorization header"})
			c.Abort()
			return
		}

		idToken := strings.Replace(authHeader, "Bearer ", "", 1)
		token, err := client.VerifyIDToken(context.Background(), idToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Ekstrak klaim dari token Firebase
		name, _ := token.Claims["name"].(string)
		email, _ := token.Claims["email"].(string)

		// Cari user di database
		var user models.User
		if err := db.Where("firebase_uid = ?", token.UID).First(&user).Error; err != nil {
			// User belum ada, auto-insert
			user = models.User{
				FirebaseUID: token.UID,
				Name:        name,
				Email:       email,
				Role:        "user", // Default
			}

			// Jadikan admin jika ini user pertama
			var count int64
			db.Model(&models.User{}).Count(&count)
			if count == 0 {
				user.Role = "admin"
			}

			// Simpan user baru
			if err := db.Create(&user).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to auto-register user"})
				c.Abort()
				return
			}
		} else {
			// User sudah ada, auto-update jika ada perubahan pada nama atau email dari Firebase
			updated := false
			if name != "" && user.Name != name {
				user.Name = name
				updated = true
			}
			if email != "" && user.Email != email {
				user.Email = email
				updated = true
			}
			if updated {
				db.Save(&user)
			}
		}

		// Set user ke context
		c.Set("user", user)
		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userObj, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
			c.Abort()
			return
		}

		user := userObj.(models.User)
		if user.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Require admin privileges"})
			c.Abort()
			return
		}

		c.Next()
	}
}
