package model

import (
	"time"
)

type ReviewStatus string
type ReviewAction string

const (
	ReviewStatusPending  ReviewStatus = "PENDING"
	ReviewStatusApproved ReviewStatus = "APPROVED"
	ReviewStatusRejected ReviewStatus = "REJECTED"
	ReviewStatusExpired  ReviewStatus = "EXPIRED"

	ActionStatusChange ReviewAction = "STATUS_CHANGE"
	ActionDispense     ReviewAction = "DISPENSE"
	ActionReturn       ReviewAction = "RETURN"
	ActionDispose      ReviewAction = "DISPOSE"
)

type ReviewRecord struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ReviewID        string         `gorm:"uniqueIndex;size:64;not null" json:"review_id"`
	ChemicalID      string         `gorm:"index;size:64;not null" json:"chemical_id"`
	Action          ReviewAction   `gorm:"size:32;not null" json:"action"`
	TargetStatus    ChemicalStatus `gorm:"size:32" json:"target_status"`
	FirstReviewer   string         `gorm:"size:64" json:"first_reviewer"`
	FirstReviewAt   *time.Time     `json:"first_review_at"`
	SecondReviewer  string         `gorm:"size:64" json:"second_reviewer"`
	SecondReviewAt  *time.Time     `json:"second_review_at"`
	Status          ReviewStatus   `gorm:"size:32;default:PENDING;not null" json:"status"`
	RejectReason    string         `gorm:"size:512" json:"reject_reason"`
	ExpireAt        time.Time      `gorm:"not null" json:"expire_at"`
	OperatorRemarks string         `gorm:"size:512" json:"operator_remarks"`
	CreatedAt       time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"not null" json:"updated_at"`
}

func (ReviewRecord) TableName() string {
	return "review_records"
}

func (r *ReviewRecord) IsComplete() bool {
	return r.Status == ReviewStatusApproved || r.Status == ReviewStatusRejected || r.Status == ReviewStatusExpired
}

func (r *ReviewRecord) CanReview(userID string) bool {
	if r.IsComplete() {
		return false
	}
	if time.Now().After(r.ExpireAt) {
		return false
	}
	if r.FirstReviewer == userID {
		return false
	}
	return true
}

func (r *ReviewRecord) IsFullyApproved() bool {
	return r.FirstReviewer != "" && r.SecondReviewer != "" && r.Status == ReviewStatusApproved
}
