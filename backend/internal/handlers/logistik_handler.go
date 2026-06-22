package handlers

import (
	"backend/internal/config"
	"backend/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogistikInput struct {
	Komoditas string  `json:"komoditas" binding:"required"`
	Berat     string  `json:"berat" binding:"required"`
	Harga     float64 `json:"harga" binding:"required,gt=0"`
	Supplier  string  `json:"supplier" binding:"required"`
}

func CreateLogistik(c *gin.Context) {
	userIDFloat, _ := c.Get("user_id")
	vendorID := uint(userIDFloat.(float64))

	var input LogistikInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data input tidak valid"})
		return
	}

	logistik := models.Logistik{
		Komoditas: input.Komoditas,
		Berat:     input.Berat,
		Harga:     input.Harga,
		Supplier:  input.Supplier,
		VendorID:  vendorID,
	}

	if err := config.DB.Create(&logistik).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan logistik ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaksi belanja berhasil dicatat!", "data": logistik})
}

func GetLogistik(c *gin.Context) {
	userIDFloat, _ := c.Get("user_id")
	vendorID := uint(userIDFloat.(float64))

	var listLogistik []models.Logistik
	config.DB.Where("vendor_id = ?", vendorID).Order("created_at desc").Find(&listLogistik)

	c.JSON(http.StatusOK, gin.H{"data": listLogistik})
}
