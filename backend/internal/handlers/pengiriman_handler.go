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

type RencanaMenuInput struct {
	SekolahID    uint   `json:"sekolah_id" binding:"required"`
	KurirID      uint   `json:"kurir_id" binding:"required"`
	ResepRencana string `json:"resep_rencana" binding:"required"`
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

	if input.Status == "SIAP_KIRIM" && pengiriman.SkorGiziRealisasi > 0 && pengiriman.SkorGiziRealisasi < 75 {
		pengiriman.IsEmergencyBypass = true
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

func PreAuditRencanaMenu(c *gin.Context) {
	userIDFloat, _ := c.Get("user_id")
	vendorID := uint(userIDFloat.(float64))

	var input RencanaMenuInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pilihan sekolah, kurir, atau resep tidak valid"})
		return
	}

	ctx := context.Background()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "API Key AI belum dikonfigurasi"})
		return
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menginisialisasi AI client"})
		return
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-1.5-flash")
	prompt := fmt.Sprintf(`Anda adalah AI Ahli Gizi. Lakukan Pre-Audit rancangan menu H-1 berikut:
"%s"
Analisis komponen makro (Karbohidrat, Protein, Serat). Berikan skor 1-100. (Minimal 75 layak).
PENTING: Balasan HARUS diakhiri dengan baris persis: "SKOR: [angka]".`, input.ResepRencana)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses resep melalui AI"})
		return
	}

	var aiResponseText string
	if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
		aiResponseText = fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])
	}

	re := regexp.MustCompile(`SKOR:\s*(\d+)`)
	matches := re.FindStringSubmatch(aiResponseText)
	skorRencana := 0
	if len(matches) > 1 {
		skorRencana, _ = strconv.Atoi(matches[1])
	}

	if skorRencana < 75 {
		c.JSON(http.StatusNotAcceptable, gin.H{
			"error":  "Resep ditolak karena gizi di bawah standar minimum (75).",
			"skor":   skorRencana,
			"detail": aiResponseText,
		})
		return
	}

	tokenAcak := utils.GenerateRandomOTP()
	pengiriman := models.Pengiriman{
		VendorID:        vendorID,
		SekolahID:       input.SekolahID,
		KurirID:         input.KurirID,
		ResepRencana:    input.ResepRencana,
		SkorGiziRencana: skorRencana,
		Status:          "PROSES_MASAK",
		TokenRahasia:    tokenAcak,
	}

	if err := config.DB.Create(&pengiriman).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan rencana"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Resep disetujui (APPROVED)!",
		"skor":    skorRencana,
		"detail":  aiResponseText,
		"data":    pengiriman,
	})
}

func AuditGizi(c *gin.Context) {
	idPengiriman := c.Param("id")

	var pengiriman models.Pengiriman
	if err := config.DB.First(&pengiriman, idPengiriman).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
		return
	}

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
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal inisialisasi AI"})
		return
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-1.5-flash")

	prompt := genai.Text(fmt.Sprintf(`Anda adalah AI Ahli Gizi. Lakukan komparasi visual.
Rencana menu H-1 adalah: "%s" (Skor Rencana: %d).
Bandingkan foto makanan aktual ini dengan rencana tersebut. 
Apakah realisasinya sesuai? Evaluasi kelengkapan gizinya dan berikan skor 1 hingga 100.
PENTING: Balasan Anda HARUS diakhiri dengan baris persis seperti ini: "SKOR: [angka]".`,
		pengiriman.ResepRencana, pengiriman.SkorGiziRencana))

	imgData := genai.ImageData(header.Header.Get("Content-Type"), fileBytes)

	resp, err := model.GenerateContent(ctx, imgData, prompt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI Gagal: " + err.Error()})
		return
	}

	var aiResponseText string
	if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
		aiResponseText = fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])
	}

	re := regexp.MustCompile(`SKOR:\s*(\d+)`)
	matches := re.FindStringSubmatch(aiResponseText)
	skorRealisasi := 80
	if len(matches) > 1 {
		skorRealisasi, _ = strconv.Atoi(matches[1])
	}

	pengiriman.SkorGiziRealisasi = skorRealisasi
	pengiriman.FotoSampelRealisasi = header.Filename

	if skorRealisasi >= 75 {
		pengiriman.Status = "SIAP_KIRIM"
	} else {
		pengiriman.Status = "BUTUH_REVISI"
	}

	if err := config.DB.Save(&pengiriman).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan skor realisasi ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Audit visual selesai",
		"skor":    skorRealisasi,
		"status":  pengiriman.Status,
		"detail":  aiResponseText,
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

	pengiriman.Status = "SUKSES"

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

	if pengiriman.Status != "SUKSES" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Pengiriman belum sukses, tidak dapat dievaluasi"})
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
