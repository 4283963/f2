package repository

import (
	"f2-storage-gateway/internal/model"
	"time"

	"gorm.io/gorm"
)

type ReviewRecordRepository struct {
	db *gorm.DB
}

func NewReviewRecordRepository(db *gorm.DB) *ReviewRecordRepository {
	return &ReviewRecordRepository{db: db}
}

func (r *ReviewRecordRepository) Create(record *model.ReviewRecord) error {
	now := time.Now()
	record.CreatedAt = now
	record.UpdatedAt = now
	if record.ExpireAt.IsZero() {
		record.ExpireAt = now.Add(24 * time.Hour)
	}
	return r.db.Create(record).Error
}

func (r *ReviewRecordRepository) GetByReviewID(reviewID string) (*model.ReviewRecord, error) {
	var record model.ReviewRecord
	err := r.db.Where("review_id = ?", reviewID).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *ReviewRecordRepository) GetPendingByChemical(chemicalID string) (*model.ReviewRecord, error) {
	var record model.ReviewRecord
	err := r.db.Where("chemical_id = ? AND status = ?", chemicalID, model.ReviewStatusPending).
		Order("created_at DESC").
		First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *ReviewRecordRepository) Update(record *model.ReviewRecord) error {
	record.UpdatedAt = time.Now()
	return r.db.Save(record).Error
}

func (r *ReviewRecordRepository) AddFirstReview(reviewID, userID string) error {
	now := time.Now()
	return r.db.Model(&model.ReviewRecord{}).
		Where("review_id = ? AND status = ? AND first_reviewer IS NULL", reviewID, model.ReviewStatusPending).
		Updates(map[string]interface{}{
			"first_reviewer": userID,
			"first_review_at": now,
			"updated_at":      now,
		}).Error
}

func (r *ReviewRecordRepository) AddSecondReview(reviewID, userID string) error {
	now := time.Now()
	return r.db.Model(&model.ReviewRecord{}).
		Where("review_id = ? AND status = ? AND second_reviewer IS NULL", reviewID, model.ReviewStatusPending).
		Updates(map[string]interface{}{
			"second_reviewer": userID,
			"second_review_at": now,
			"status":           model.ReviewStatusApproved,
			"updated_at":       now,
		}).Error
}

func (r *ReviewRecordRepository) Reject(reviewID, userID, reason string) error {
	now := time.Now()
	return r.db.Model(&model.ReviewRecord{}).
		Where("review_id = ? AND status = ?", reviewID, model.ReviewStatusPending).
		Updates(map[string]interface{}{
			"second_reviewer": userID,
			"second_review_at": now,
			"status":           model.ReviewStatusRejected,
			"reject_reason":    reason,
			"updated_at":       now,
		}).Error
}

func (r *ReviewRecordRepository) ExpireOldRecords() (int64, error) {
	now := time.Now()
	result := r.db.Model(&model.ReviewRecord{}).
		Where("status = ? AND expire_at <= ?", model.ReviewStatusPending, now).
		Updates(map[string]interface{}{
			"status":     model.ReviewStatusExpired,
			"updated_at": now,
		})
	return result.RowsAffected, result.Error
}

func (r *ReviewRecordRepository) List(offset, limit int, chemicalID string) ([]model.ReviewRecord, int64, error) {
	var records []model.ReviewRecord
	var total int64

	query := r.db.Model(&model.ReviewRecord{})
	if chemicalID != "" {
		query = query.Where("chemical_id = ?", chemicalID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&records).Error
	return records, total, err
}
