# 🥇 Backend API - Toko Emas Digital

Repositori ini berisi *source code backend* (REST API) untuk aplikasi **Toko Emas Digital (Gold Century Pro Max)**. Dibangun menggunakan bahasa pemrograman **Golang** dengan *framework* **GIN**, aplikasi ini dirancang untuk memiliki performa tinggi, struktur modular (*Microservices-ready*), dan keamanan setara sistem industri *Fintech*.

🔗 **Repositori Frontend (Flutter):** [Toko Emas Digital Mobile App](https://github.com/Fajri2301/uts_1123150166_tokoemasdigital)

---

## ⚡ Fitur Utama (Core Features)

- 🔒 **Otentikasi & Otorisasi:** Sistem Login/Register berbasis Token JWT (JSON Web Token) dengan pemisahan *Role* (User vs Admin).
- 💰 **Transaksi *Real-time*:** Endpoint khusus untuk memproses Jual/Beli Emas Digital, _Checkout_ Emas Fisik, dan Penarikan Tunai (_Withdraw_).
- 📈 **Dynamic Gold Pricing:** Endpoint khusus untuk mengatur dan mengambil histori harga emas secara dinamis.
- 🔔 **Push Notifications (FCM):** Integrasi langsung dengan Firebase Admin SDK. Setiap transaksi berhasil akan otomatis mengirim *Push Notification* ke ponsel pengguna.
- 📣 **Mass Broadcast System:** *Script* mandiri (CLI) untuk mengirimkan notifikasi massal ke seluruh pengguna.
- 🗄️ **Auto-Migrate Database:** Memanfaatkan **GORM** untuk mengonfigurasi skema *database* (Tabel User, Produk, Transaksi, Saldo, Notifikasi) secara otomatis saat server dinyalakan.

---

## 📂 Struktur Folder (REST API Architecture)

Proyek ini mengadopsi standar arsitektur REST API yang bersih (*Clean Architecture*):

```text
be-tokoemas/
├── cmd/
│   └── broadcast_greet/      # Script CLI untuk menembakkan notifikasi massal
├── handlers/                 # (Controller) Logika bisnis untuk setiap endpoint (Auth, Transaksi, Admin)
├── middleware/               # Keamanan API (Contoh: Autentikasi JWT/CORS)
├── models/                   # Skema struktur Database GORM (User, Product, Transaction, dll)
├── routes/                   # Routing endpoint API (v1)
├── services/                 # Layanan pihak ke-3 (Firebase Cloud Messaging, Webhook)
├── .env                      # Variabel Lingkungan (PORT, Konfigurasi DB)
├── firebase_key.json         # (Wajib ada) Kredensial Firebase Admin SDK
├── main.go                   # Pintu masuk utama aplikasi server
└── go.mod / go.sum           # Manajemen dependensi Golang
```

---

## 🚀 Panduan Setup & Instalasi

### 1. Persiapan Kredensial (Firebase)
Agar fitur notifikasi berjalan, Anda wajib memiliki *Service Account Key* dari Firebase:
1. Buka [Firebase Console](https://console.firebase.google.com/).
2. Masuk ke **Project Settings > Service Accounts**.
3. Klik **Generate new private key** (akan terunduh file JSON).
4. Pindahkan dan ubah nama file tersebut menjadi `firebase_key.json` di *root* folder repositori ini (sejajar dengan `main.go`).

### 2. Persiapan Environment Variables
Buat sebuah file bernama `.env` di *root* folder, lalu isi dengan konfigurasi dasar (sesuaikan jika Anda memakai PostgreSQL/MySQL, secara *default* bisa menggunakan SQLite):

```env
PORT=8081
DB_DRIVER=sqlite
DB_NAME=tokoemas.db
WEBHOOK_SECRET_KEY=RAHASIA_NEGARA_123
```

### 3. Menjalankan Server Utama
Buka terminal di dalam folder repositori ini, lalu jalankan perintah:

```bash
# Mengunduh semua dependensi
go mod tidy

# Menjalankan Server Golang
go run main.go
```
Jika berhasil, terminal akan menampilkan log dari GIN bahwa server berjalan di `http://0.0.0.0:8081` (atau *port* yang Anda tentukan). Database SQLite akan otomatis terbuat (`tokoemas.db`).

### 4. Menjalankan Script Broadcast (Opsional)
Jika Anda (sebagai Admin) ingin menyapa seluruh pengguna aplikasi secara massal lewat Notifikasi HP, buka tab terminal baru dan jalankan skrip khusus ini:

```bash
go run cmd/broadcast_greet/main.go
```

---

## 🛠️ Teknologi & Dependensi (Tech Stack)
- **Bahasa:** [Golang (Go)](https://go.dev/)
- **Framework API:** [Gin Web Framework](https://gin-gonic.com/)
- **ORM Database:** [GORM](https://gorm.io/)
- **Notifikasi:** [Firebase Admin SDK for Go](https://firebase.google.com/docs/admin/setup)
- **Environment Parser:** [Joho/godotenv](https://github.com/joho/godotenv)
- **Kriptografi:** Golang x/crypto (Bcrypt)

---
<div align="center">
  Dibuat dengan ❤️ oleh <b>Fajri Khaerullah</b> (NIM: 1123150166)
</div>
