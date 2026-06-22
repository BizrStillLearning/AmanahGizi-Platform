package config

import (
	"backend/internal/models"
	"backend/pkg/utils"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func RunSeeder(db *gorm.DB) {
	log.Println("Memulai injeksi data (Seeding) ke PostgreSQL...")

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("rahasia123"), bcrypt.DefaultCost)
	pass := string(hashedPassword)

	users := []models.User{
		{ID: 1, Username: "auditor_dinas", PasswordHash: pass, Role: 1},
		{ID: 2, Username: "vendor_dapur", PasswordHash: pass, Role: 2},
		{ID: 3, Username: "sdn_ketabang1", PasswordHash: pass, Role: 3},
		{ID: 4, Username: "kurir_armada1", PasswordHash: pass, Role: 4},
	}

	for _, u := range users {
		var existingUser models.User
		if err := db.Where("username = ?", u.Username).First(&existingUser).Error; err == nil {
			db.Model(&existingUser).Updates(u)
		} else {
			db.Create(&u)
		}
	}

	sekolah := models.Sekolah{
		ID:          1,
		UserID:      3,
		NamaSekolah: "SDN Ketabang I",
		Latitude:    -7.258832,
		Longitude:   112.747125,
	}
	db.Save(&sekolah)

	pengiriman := models.Pengiriman{
		ID:           1,
		VendorID:     2,
		SekolahID:    sekolah.ID,
		KurirID:      4,
		Status:       "PROSES_MASAK",
		TokenRahasia: utils.GenerateRandomOTP(),
		SkorGiziAi:   0,
		Rating:       0,
	}
	db.Save(&pengiriman)

	log.Println("Injeksi data selesai. Semua relasi telah diperbarui.")
}
