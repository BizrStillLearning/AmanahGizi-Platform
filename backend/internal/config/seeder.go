package config

import (
	"log"

	"backend/internal/models"
	"backend/pkg/utils"
)

func SeedUsers() {
	var count int64
	DB.Model(&models.User{}).Count(&count)

	if count > 0 {
		return
	}

	log.Println("Tabel users kosong. Menjalankan proses Seeding data awal...")

	hashedPassword, err := utils.HashPassword("password123")
	if err != nil {
		log.Fatalf("Gagal melakukan hashing password: %v", err)
	}

	users := []models.User{
		{Username: "admin", PasswordHash: hashedPassword, Role: 1},
		{Username: "vendor", PasswordHash: hashedPassword, Role: 2},
		{Username: "sekolah", PasswordHash: hashedPassword, Role: 3},
		{Username: "kurir", PasswordHash: hashedPassword, Role: 4},
	}

	if err := DB.Create(&users).Error; err != nil {
		log.Fatalf("Gagal menyuntikkan data seeder: %v", err)
	}

	log.Println("Seeding selesai! 4 akun default (admin, vendor, sekolah, kurir) berhasil dibuat dengan password: password123")

	var countSekolah int64
	DB.Model(&models.Sekolah{}).Count(&countSekolah)

	if countSekolah == 0 {
		sekolahDummy := models.Sekolah{
			NamaSekolah: "SDN Ketabang 1 Surabaya",
			Latitude:    -2.733056,
			Longitude:   112.742778,
			UserID:      3,
		}
		DB.Create(&sekolahDummy)
		log.Println("Data Sekolah (Geofence Target) berhasil disuntikkan.")

		pengirimanDummy := models.Pengiriman{
			VendorID:     2,
			SekolahID:    1,
			KurirID:      4,
			TokenRahasia: "889922",
			Status:       "PROSES_MASAK",
			SkorGiziAi:   95,
		}
		DB.Create(&pengirimanDummy)
		log.Println("Data Manifes Pengiriman berhasil disuntikkan.")
	}
}
