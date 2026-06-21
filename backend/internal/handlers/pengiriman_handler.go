package handlers

import (
	"backend/pkg/utils"
	"fmt"
	"net/http"

	"backend/internal/config"
	"backend/internal/models"

	"github.com/gin-gonic/gin"
)

type UpdateStatusInput struct {
	Status string `json:"status" binding:"required"`
}

type SelesaikanPengirimanInput struct {
	OTP       string  `json:"otp" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
}

type EvaluasiInput struct {
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Catatan string `json:"catatan"`
}

func GetManifest(c *gin.Context) {
	userIDFloat, _ := c.Get("user_id")
	roleFloat, _ := c.Get("role")

	userID := uint(userIDFloat.(float64))
	role := int(roleFloat.(float64))

	var pengiriman []models.Pengiriman

	query := config.DB.Preload("Sekolah").Preload("Vendor").Preload("Kurir")

	switch role {
	case 1:
		query.Find(&pengiriman)
	case 2:
		query.Where("vendor_id = ?", userID).Find(&pengiriman)
	case 3:
		var sekolah models.Sekolah
		config.DB.Where("user_id = ?", userID).First(&sekolah)
		query.Where("sekolah_id = ?", sekolah.ID).Find(&pengiriman)
	case 4:
		query.Where("kurir_id = ?", userID).Find(&pengiriman)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": pengiriman,
	})
}

func UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var input UpdateStatusInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	var pengiriman models.Pengiriman
	if err := config.DB.First(&pengiriman, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
		return
	}

	pengiriman.Status = input.Status
	if err := config.DB.Save(&pengiriman).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status berhasil diperbarui menjadi " + input.Status,
		"data":    pengiriman,
	})
}

func SelesaikanPengiriman(c *gin.Context) {
	id := c.Param("id")
	var input SelesaikanPengirimanInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	var pengiriman models.Pengiriman
	if err := config.DB.Preload("Sekolah").First(&pengiriman, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
		return
	}

	if pengiriman.TokenRahasia != input.OTP {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Kode OTP tidak valid!"})
		return
	}

	jarak := utils.CalculateDistance(
		input.Latitude, input.Longitude,
		pengiriman.Sekolah.Latitude, pengiriman.Sekolah.Longitude,
	)

	if jarak > 50.0 {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Anda berada di luar radius sekolah. Jarak saat ini: " + fmt.Sprintf("%.2f", jarak) + " meter.",
		})
		return
	}

	pengiriman.Status = "SELESAI"

	if err := config.DB.Save(&pengiriman).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Pengiriman sukses diverifikasi!",
		"jarak":   jarak,
	})
}

func SubmitEvaluasi(c *gin.Context) {
	id := c.Param("id")
	var input EvaluasiInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format rating tidak valid"})
		return
	}

	var pengiriman models.Pengiriman
	if err := config.DB.First(&pengiriman, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
		return
	}

	if pengiriman.Status != "SELESAI" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Pengiriman belum selesai, tidak dapat dievaluasi"})
		return
	}

	pengiriman.Rating = input.Rating
	pengiriman.Catatan = input.Catatan

	if err := config.DB.Save(&pengiriman).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan evaluasi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Evaluasi berhasil disimpan!"})
}
