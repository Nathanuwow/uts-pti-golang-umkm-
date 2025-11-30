package models

import "gorm.io/gorm"

type Cart struct {
	gorm.Model
	ID        uint `json:"id"`
	UserID    uint `json:"user_id"`
	ProductID uint `json:"product_id"`
	Qty       int  `json:"qty"`

	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}
