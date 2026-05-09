package config

import (
	"kazuki/web-public-api/models"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Global variable untuk instance database
var DB *gorm.DB

func ConnectDatabase() {
	// Ambil URL koneksi dari .env
	dsn := os.Getenv("DB_DSN") 
	
	// Buka koneksi ke database
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi ke database:", err)
	}

	// ---------------------------------------------------------
	// PEMBUATAN TABEL (MIGRATION) TERJADI DI SINI
	// GORM akan otomatis membuat tabel "albums" dan "roles"
	// berdasarkan struktur data di model.
	// ---------------------------------------------------------
	err = database.AutoMigrate(
		&models.Album{}, 
		&models.Role{}, // Penamaan menggunakan konvensi singular
	)
	
	if err != nil {
		log.Fatal("Gagal menjalankan auto-migrate:", err)
	}

	DB = database
	log.Println("Database terkoneksi dan migrasi berhasil!")
}