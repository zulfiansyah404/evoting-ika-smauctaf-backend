package main

import (
	"evoting-ika-smauctaf-backend/internal/database"
	"evoting-ika-smauctaf-backend/internal/routes"
	"fmt"
)

func main() {
	// 1. Inisialisasi koneksi infrastruktur
	db := database.InitDB()
	rdb := database.InitRedis()

	// 2. Setup router dan masukkan dependensi
	r := routes.SetupRouter(db, rdb)

	// 3. Jalankan server
	fmt.Println("REST API Berjalan di port 8080...")
	r.Run(":8080")
}
