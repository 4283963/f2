package repository

import (
	"f2-storage-gateway/internal/model"
	"time"

	"gorm.io/gorm"
)

type ChemicalRepository struct {
	db *gorm.DB
}

func NewChemicalRepository(db *gorm.DB) *ChemicalRepository {
	return &ChemicalRepository{db: db}
}

func (r *ChemicalRepository) Create(chemical *model.Chemical) error {
	now := time.Now()
	chemical.CreatedAt = now
	chemical.UpdatedAt = now
	if chemical.Category == model.CategoryA {
		chemical.RequiresReview = true
	}
	return r.db.Create(chemical).Error
}

func (r *ChemicalRepository) GetByChemicalID(chemicalID string) (*model.Chemical, error) {
	var chemical model.Chemical
	err := r.db.Where("chemical_id = ?", chemicalID).First(&chemical).Error
	if err != nil {
		return nil, err
	}
	return &chemical, nil
}

func (r *ChemicalRepository) Update(chemical *model.Chemical) error {
	chemical.UpdatedAt = time.Now()
	return r.db.Save(chemical).Error
}

func (r *ChemicalRepository) UpdateStatus(chemicalID string, status model.ChemicalStatus) error {
	return r.db.Model(&model.Chemical{}).
		Where("chemical_id = ?", chemicalID).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

func (r *ChemicalRepository) List(offset, limit int, category string) ([]model.Chemical, int64, error) {
	var chemicals []model.Chemical
	var total int64

	query := r.db.Model(&model.Chemical{})
	if category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&chemicals).Error
	return chemicals, total, err
}

func (r *ChemicalRepository) Delete(chemicalID string) error {
	return r.db.Where("chemical_id = ?", chemicalID).Delete(&model.Chemical{}).Error
}

func (r *ChemicalRepository) FindRequiresReview() ([]model.Chemical, error) {
	var chemicals []model.Chemical
	err := r.db.Where("requires_review = ? OR category = ?", true, model.CategoryA).
		Order("created_at DESC").
		Find(&chemicals).Error
	return chemicals, err
}
