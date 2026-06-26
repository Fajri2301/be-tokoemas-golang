package routes

import (
	"tokoemas-api/handlers"
	"tokoemas-api/middleware"
	"tokoemas-api/services"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB, app *firebase.App) {
	// Initialize services
	notifSvc := services.NewNotificationService(app)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, app)
	productHandler := handlers.NewProductHandler(db)
	trxHandler := handlers.NewTransactionHandler(db, notifSvc)
	adminHandler := handlers.NewAdminHandler(db, notifSvc)
	userHandler := handlers.NewUserHandler(db)

	v1 := r.Group("/v1")
	{
		// Public
		v1.GET("/products", productHandler.GetProducts)
		v1.GET("/gold-price", adminHandler.GetGoldPrice)
		v1.GET("/gold-price/history", adminHandler.GetGoldPriceHistory)

		// Auth sync (Verify Firebase token manually and create user)
		v1.POST("/auth/sync", authHandler.SyncUser)

		// Public Webhook (S2S)
		v1.POST("/webhook/payment-success", trxHandler.WebhookPaymentSuccess)

		// Protected routes
		protected := v1.Group("/")
		protected.Use(middleware.FirebaseAuthMiddleware(app, db))
		{
			// Profile & User Settings
			protected.GET("/user/profile", userHandler.GetProfile)
			protected.POST("/user/pin", userHandler.UpdatePIN)
			protected.POST("/user/pin/verify", userHandler.VerifyPIN)
			protected.POST("/user/bank", userHandler.UpdateBank)
			protected.POST("/user/kyc", userHandler.VerifyKYC)
			protected.POST("/user/fcm-token", userHandler.UpdateFCMToken)
			protected.GET("/user/notifications", userHandler.GetNotifications)
			protected.POST("/user/notifications/read", userHandler.MarkNotificationsAsRead)

			// Digital Gold
			protected.GET("/gold/balance", trxHandler.GetBalance)
			protected.POST("/gold/buy", trxHandler.BuyDigitalGold)
			protected.POST("/gold/sell", trxHandler.SellDigitalGold)
			protected.POST("/wallet/withdraw", trxHandler.WithdrawCash)
			
			// Portfolio
			protected.GET("/user/portfolio", trxHandler.GetPortfolio)
			
			// Transactions
			protected.GET("/transactions", trxHandler.GetTransactions)

			// Checkout
			protected.POST("/checkout/physical", trxHandler.CheckoutPhysicalGold)

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				admin.POST("/notifications/broadcast", adminHandler.BroadcastNotification)
				admin.GET("/dashboard", adminHandler.GetDashboardStats)

				admin.POST("/products", productHandler.CreateProduct)
				admin.PUT("/products/:id", adminHandler.UpdateProduct)
				admin.DELETE("/products/:id", adminHandler.DeleteProduct)

				admin.GET("/transactions", adminHandler.GetAllTransactions)
				admin.PUT("/transactions/:id/status", adminHandler.UpdateTransactionStatus)

				admin.GET("/users", adminHandler.GetAllUsers)
				admin.DELETE("/users/:id", adminHandler.DeleteUser)

				admin.GET("/categories", adminHandler.GetCategories)
				admin.POST("/categories", adminHandler.CreateCategory)
				admin.PUT("/categories/:id", adminHandler.UpdateCategory)
				admin.DELETE("/categories/:id", adminHandler.DeleteCategory)

				admin.GET("/gold-price", adminHandler.GetGoldPrice)
				admin.POST("/gold-price", adminHandler.UpdateGoldPrice)
			}
		}
	}
}
