package models

import "gorm.io/gorm"

type Logistik struct {
	gorm.Model
	Komoditas string  `json:"komoditas" gorm:"type:varchar(100);not null"`
	Berat     string  `json:"berat" gorm:"type:varchar(50);not null"`
	Harga     float64 `json:"harga" gorm:"not null"`
	Supplier  string  `json:"supplier" gorm:"type:varchar(100);not null"`
	VendorID  uint    `json:"vendor_id" gorm:"not null"`
}
