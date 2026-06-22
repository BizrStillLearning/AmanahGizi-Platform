package handlers

import (
	"backend/internal/config"
	"backend/internal/models"
	"backend/pkg/utils"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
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

type BuatPengirimanInput struct {
	SekolahID uint `json:"sekolah_id" binding:"required"`
	KurirID   uint `json:"kurir_id" binding:"required"`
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

func AuditGizi(c *gin.Context) {
	idPengiriman := c.Param("id")

	file, header, err := c.Request.FormFile("foto_makanan")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Foto makanan tidak ditemukan"})
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca file gambar"})
		return
	}

	ctx := context.Background()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "API Key Gemini belum dikonfigurasi"})
		return
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menginisialisasi AI client"})
		return
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-1.5-flash")
	prompt := genai.Text(`Anda adalah AI Ahli Gizi. Analisis foto makanan ini.
Evaluasi kelengkapan gizi makro (Karbohidrat, Protein, Sayur/Serat).
Berikan nilai skor gizi keseluruhan dari 1 hingga 100.
PENTING: Balasan Anda HARUS diakhiri dengan baris persis seperti ini: "SKOR: [angka]".`)

	imgData := genai.ImageData(header.Header.Get("Content-Type"), fileBytes)

	resp, err := model.GenerateContent(ctx, imgData, prompt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses gambar melalui AI: " + err.Error()})
		return
	}

	var aiResponseText string
	if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
		aiResponseText = fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])
	}

	re := regexp.MustCompile(`SKOR:\s*(\d+)`)
	matches := re.FindStringSubmatch(aiResponseText)
	skorGizi := 80

	if len(matches) > 1 {
		skorGizi, _ = strconv.Atoi(matches[1])
	}

	if err := config.DB.Model(&models.Pengiriman{}).Where("id = ?", idPengiriman).Update("skor_gizi_ai", skorGizi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan skor ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Audit gizi berhasil diselesaikan",
		"skor":    skorGizi,
		"detail":  aiResponseText,
	})
}

func CreatePengiriman(c *gin.Context) {
	userIDFloat, _ := c.Get("user_id")
	vendorID := uint(userIDFloat.(float64))

	var input BuatPengirimanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pilihan sekolah atau kurir tidak valid"})
		return
	}

	tokenAcak := utils.GenerateRandomOTP()

	pengiriman := models.Pengiriman{
		Status:       "PROSES_MASAK",
		SkorGiziAi:   0,
		Rating:       0,
		TokenRahasia: tokenAcak,
		VendorID:     vendorID,
		SekolahID:    input.SekolahID,
		KurirID:      input.KurirID,
	}

	if err := config.DB.Create(&pengiriman).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat penugasan armada"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Penugasan kurir berhasil didaftarkan ke database!", "data": pengiriman})
}

func GetPetaKontrol(c *gin.Context) {
	var pengirimans []models.Pengiriman

	err := config.DB.Preload("Sekolah").Find(&pengirimans).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data spasial"})
		return
	}

	var responseData []map[string]interface{}
	for _, p := range pengirimans {
		if p.Sekolah.ID != 0 {
			responseData = append(responseData, map[string]interface{}{
				"id":     p.ID,
				"nama":   p.Sekolah.NamaSekolah,
				"lat":    p.Sekolah.Latitude,
				"lng":    p.Sekolah.Longitude,
				"status": p.Status,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Data spasial berhasil diambil",
		"data":    responseData,
	})
}
