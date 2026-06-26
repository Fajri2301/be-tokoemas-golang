package main

import (
	"log"

	"tokoemas-api/config"
	"tokoemas-api/models"
	"tokoemas-api/services"
)

func main() {
	log.Println("Memulai pengiriman notifikasi sapaan massal (Broadcast)...")

	// 1. Muat Konfigurasi & Database
	cfg := config.LoadConfig()
	db := config.ConnectDatabase(cfg)
	app := config.ConnectFirebase(cfg)

	if app == nil {
		log.Fatal("Gagal menginisialisasi Firebase Admin SDK. Pastikan firebase_key.json valid.")
	}

	notifSvc := services.NewNotificationService(app)

	// 2. Ambil semua User yang memiliki FCM Token
	var users []models.User
	if err := db.Where("fcm_token != ''").Find(&users).Error; err != nil {
		log.Fatalf("Gagal mengambil data pengguna: %v", err)
	}

	if len(users) == 0 {
		log.Println("Tidak ada pengguna dengan FCM Token yang valid.")
		return
	}

	// 3. Tentukan Judul dan Isi Sapaan
	title := "Halo dari Toko Emas Digital! 👋"
	body := "Selamat berinvestasi hari ini. Cek grafik harga emas terbaru dan raih keuntunganmu!"
	notifType := "promo"

	// 4. Looping untuk Mengirim ke Setiap Pengguna
	successCount := 0
	for _, u := range users {
		// Simpan Notifikasi ke Database
		notif := models.Notification{
			UserID: u.ID,
			Title:  title,
			Body:   body,
			Type:   notifType,
		}
		if err := db.Create(&notif).Error; err != nil {
			log.Printf("Gagal menyimpan notifikasi ke DB untuk user %s: %v", u.Name, err)
			continue
		}

		// Tembakkan Push Notification (Firebase Cloud Messaging)
		err := notifSvc.SendPushNotification(u.FCMToken, title, body, notifType)
		if err == nil {
			successCount++
			log.Printf("Sukses mengirim ke: %s (%s)", u.Name, u.Email)
		} else {
			log.Printf("Gagal mengirim ke %s: %v", u.Name, err)
		}
	}

	log.Printf("🔥 Broadcast Selesai! Berhasil terkirim ke %d dari %d pengguna.", successCount, len(users))
}
