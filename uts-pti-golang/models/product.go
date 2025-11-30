package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Price       int64  `json:"price"`
	Category    string `json:"category"`
	Inventory   int64  `json:"inventory"`
	Image       string `json:"image"`
	Description string `json:"description"`
}
