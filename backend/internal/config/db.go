package config

import (
	"fmt"
	"log"
	"os"

	"backend/internal/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan")
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	DB = database
	log.Println("Koneksi ke PostgreSQL via Docker berhasil didirikan!")

	err = DB.Migrator().DropTable(&models.Pengiriman{}, &models.Sekolah{}, &models.User{})
	if err != nil {
		log.Println("Gagal menghapus tabel lama:", err)
	}

	err = DB.AutoMigrate(
		&models.User{},
		&models.Sekolah{},
		&models.Pengiriman{},
	)
	if err != nil {
		log.Fatal("Gagal melakukan auto-migrate database: ", err)
	}

	err = DB.AutoMigrate(&models.User{}, &models.Sekolah{}, &models.Pengiriman{}, &models.Logistik{})
	if err != nil {
		log.Fatalf("Gagal melakukan auto-migrate database: %v", err)
	}

	log.Println("Migrasi tabel ke PostgreSQL berhasil diselesaikan.")
}
