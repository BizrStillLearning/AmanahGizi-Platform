package models

import (
	"time"
)

type User struct {
	ID           uint      `gorm:"primaryKey"`
	Username     string    `gorm:"type:varchar(50);uniqueIndex;not null"`
	PasswordHash string    `gorm:"type:varchar(255);not null"`
	Role         int       `gorm:"not null"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

type Sekolah struct {
	ID          uint    `gorm:"primaryKey"`
	NamaSekolah string  `gorm:"type:varchar(100);not null"`
	Latitude    float64 `gorm:"type:numeric(10,8);not null"`
	Longitude   float64 `gorm:"type:numeric(11,8);not null"`
	UserID      uint
	User        User `gorm:"foreignKey:UserID"`
}

type Pengiriman struct {
	ID        uint `gorm:"primaryKey"`
	VendorID  uint
	Vendor    User `gorm:"foreignKey:VendorID"`
	SekolahID uint
	Sekolah   Sekolah `gorm:"foreignKey:SekolahID"`
	KurirID   uint
	Kurir     User `gorm:"foreignKey:KurirID"`

	ResepRencana        string `gorm:"type:text;not null"`
	SkorGiziRencana     int    `gorm:"type:int"`
	FotoSampelRealisasi string `gorm:"type:varchar(255)"`
	SkorGiziRealisasi   int    `gorm:"type:int"`
	IsEmergencyBypass   bool   `gorm:"default:false"`

	TokenRahasia  string    `gorm:"type:varchar(6);not null"`
	Status        string    `gorm:"type:varchar(20);default:'PERENCANAAN_H1'"`
	Rating        int       `gorm:"type:int;default:0"`
	Catatan       string    `gorm:"type:text"`
	WaktuDibuat   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	WaktuDiterima *time.Time
	ExpiredAt     *time.Time
}
