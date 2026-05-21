package model

import (
	"time"
)

type ChemicalCategory string
type ChemicalStatus string

const (
	CategoryA ChemicalCategory = "A"
	CategoryB ChemicalCategory = "B"
	CategoryC ChemicalCategory = "C"

	StatusInStorage ChemicalStatus = "IN_STORAGE"
	StatusInUse     ChemicalStatus = "IN_USE"
	StatusReturned  ChemicalStatus = "RETURNED"
	StatusDisposed  ChemicalStatus = "DISPOSED"
)

type Chemical struct {
	ID             uint             `gorm:"primaryKey" json:"id"`
	ChemicalID     string           `gorm:"uniqueIndex;size:64;not null" json:"chemical_id"`
	Name           string           `gorm:"size:255;not null" json:"name"`
	CAS            string           `gorm:"size:32" json:"cas"`
	Category       ChemicalCategory `gorm:"size:4;not null" json:"category"`
	Status         ChemicalStatus   `gorm:"size:32;default:IN_STORAGE;not null" json:"status"`
	Location       string           `gorm:"size:128" json:"location"`
	Quantity       float64          `gorm:"not null" json:"quantity"`
	Unit           string           `gorm:"size:16;not null" json:"unit"`
	HazardLevel    string           `gorm:"size:32" json:"hazard_level"`
	ExpireDate     *time.Time       `json:"expire_date"`
	RequiresReview bool             `gorm:"default:false;not null" json:"requires_review"`
	CreatedAt      time.Time        `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time        `gorm:"not null" json:"updated_at"`
}

func (Chemical) TableName() string {
	return "chemicals"
}

func (c *Chemical) NeedsDualReview() bool {
	return c.Category == CategoryA || c.RequiresReview
}
