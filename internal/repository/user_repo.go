package repository

import (
	"f2-storage-gateway/internal/model"
	"time"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByUserID(userID string) (*model.User, error) {
	var user model.User
	err := r.db.Where("user_id = ? AND is_active = ?", userID, true).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByNFCID(nfcID string) (*model.User, error) {
	var user model.User
	err := r.db.Where("nfc_id = ? AND is_active = ?", nfcID, true).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) List(offset, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64
	if err := r.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := r.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&users).Error
	return users, total, err
}

func (r *UserRepository) Update(user *model.User) error {
	user.UpdatedAt = time.Now()
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(userID string) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.User{}).Error
}

func (r *UserRepository) HasPermission(userID string, requiredRole model.UserRole) bool {
	user, err := r.GetByUserID(userID)
	if err != nil {
		return false
	}
	if requiredRole == model.RoleAdmin {
		return user.Role == model.RoleAdmin
	}
	return user.IsActive
}

func (r *UserRepository) ValidateTechnician(nfcID string) (*model.User, error) {
	user, err := r.GetByNFCID(nfcID)
	if err != nil {
		return nil, err
	}
	if user.Role != model.RoleTechnician && user.Role != model.RoleAdmin {
		return nil, ErrPermissionDenied
	}
	return user, nil
}

var ErrPermissionDenied = &PermissionError{Message: "permission denied"}

type PermissionError struct {
	Message string
}

func (e *PermissionError) Error() string {
	return e.Message
}
