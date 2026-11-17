package main

import (
	"evoting-ika-smauctaf-backend/internal/config"
	"evoting-ika-smauctaf-backend/internal/database"
	"evoting-ika-smauctaf-backend/internal/routes"
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// 0. Validasi keamanan konfigurasi rahasia (Fail-Fast)
	if err := config.ValidateAPISecrets(); err != nil {
		log.Fatalf("[FATAL KEAMANAN] Konfigurasi server tidak aman: %v. Harap perbarui file .env dengan kunci minimal 32 karakter (Contoh generate: openssl rand -base64 32)", err)
	}

	// 1. Inisialisasi koneksi infrastruktur
	db := database.InitDB()
	rdb := database.InitRedis()

	// 2. Setup router dan masukkan dependensi
	r := routes.SetupRouter(db, rdb)

	// 3. Jalankan server
	fmt.Println("REST API Berjalan di port 8080...")
	r.Run(":8080")
}
