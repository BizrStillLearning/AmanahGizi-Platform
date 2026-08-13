package routes

import (
	"backend/internal/handlers"
	"backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		v1.POST("/login", handlers.Login)

		protected := v1.Group("/")
		protected.Use(middleware.RequireAuth())
		{
			protected.GET("/pengiriman", handlers.GetManifest)
			protected.POST("/pengiriman/rencana", handlers.PreAuditRencanaMenu)
			protected.POST("/pengiriman/:id/audit-gizi", handlers.AuditGizi)
			protected.GET("/peta-kontrol", handlers.GetPetaKontrol)
			protected.PATCH("/pengiriman/:id/status", handlers.UpdateStatus)
			protected.POST("/pengiriman/:id/selesaikan", handlers.SelesaikanPengiriman)
			protected.POST("/pengiriman/:id/evaluasi", handlers.SubmitEvaluasi)

			protected.GET("/auditor/rekap", middleware.RequireRole(1), func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Selamat datang di ruang rahasia Auditor"})
			})

			protected.POST("/kurir/otp", middleware.RequireRole(4), func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Endpoint verifikasi OTP Kurir"})
			})

			protected.POST("/vendor/logistik", handlers.CreateLogistik)
			protected.GET("/vendor/logistik", handlers.GetLogistik)
		}
	}
}
