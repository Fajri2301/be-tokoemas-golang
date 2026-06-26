package config

import (
	"context"
	"log"

	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

func ConnectFirebase(cfg *Config) *firebase.App {
	opt := option.WithCredentialsFile(cfg.FirebaseCredentialsPath)
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		// Log error tapi jangan fatal, jika credentials file tidak ada
		log.Printf("Peringatan: Gagal menginisialisasi Firebase Admin: %v\n", err)
		log.Println("Pastikan firebase_service_account.json ada di root folder jika ingin validasi token")
		return nil
	}
	log.Println("Berhasil menginisialisasi Firebase Admin")
	return app
}
