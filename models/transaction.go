package models

import "gorm.io/gorm"

type Transaction struct {
	gorm.Model
	Title       string  `json:"title"`
	Amount      float64 `json:"amount"`
	Type        string  `json:"type"` 
	Description string  `json:"description"`
}