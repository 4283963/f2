package service

import (
	"errors"
	"f2-storage-gateway/internal/model"
	"f2-storage-gateway/internal/repository"
	"f2-storage-gateway/pkg/logger"
	"time"

	"github.com/google/uuid"
)

var (
	ErrChemicalNotFound      = errors.New("chemical not found")
	ErrUserNotFound        = errors.New("user not found")
	ErrReviewNotFound      = errors.New("review not found")
	ErrReviewNotPending      = errors.New("review is not pending")
	ErrReviewExpired       = errors.New("review expired")
	ErrSameReviewer        = errors.New("cannot review with same technician")
	ErrPermissionDenied    = errors.New("permission denied")
	ErrReviewNotComplete = errors.New("review not completed")
	ErrNoReviewRequired = errors.New("chemical does not require dual review")
)

type ReviewService struct {
	userRepo     *repository.UserRepository
	chemicalRepo *repository.ChemicalRepository
	reviewRepo   *repository.ReviewRecordRepository
}

func NewReviewService(
	userRepo *repository.UserRepository,
	chemicalRepo *repository.ChemicalRepository,
	reviewRepo *repository.ReviewRecordRepository,
) *ReviewService {
	return &ReviewService{
		userRepo:     userRepo,
		chemicalRepo: chemicalRepo,
		reviewRepo:   reviewRepo,
	}
}

type StartReviewRequest struct {
	ChemicalID string                 `json:"chemical_id"`
	Action     model.ReviewAction       `json:"action"`
	TargetStatus model.ChemicalStatus `json:"target_status"`
	Remarks    string                 `json:"remarks"`
}

func (s *ReviewService) StartReview(req *StartReviewRequest) (*model.ReviewRecord, error) {
	chemical, err := s.chemicalRepo.GetByChemicalID(req.ChemicalID)
	if err != nil {
		return nil, ErrChemicalNotFound
	}

	if !chemical.NeedsDualReview() {
		return nil, ErrNoReviewRequired
	}

	existing, _ := s.reviewRepo.GetPendingByChemical(req.ChemicalID)
	if existing != nil {
		return existing, nil
	}

	record := &model.ReviewRecord{
		ReviewID:        uuid.New().String(),
		ChemicalID:      req.ChemicalID,
		Action:          req.Action,
		TargetStatus:    req.TargetStatus,
		Status:          model.ReviewStatusPending,
		OperatorRemarks: req.Remarks,
		ExpireAt:        time.Now().Add(24 * time.Hour),
	}

	if err := s.reviewRepo.Create(record); err != nil {
		return nil, err
	}

	logger.Infof("Review started: reviewID=%s, chemicalID=%s, action=%s",
		record.ReviewID, record.ChemicalID, record.Action)
	return record, nil
}

type SubmitReviewRequest struct {
	ReviewID string `json:"review_id"`
	NFCID    string `json:"nfc_id"`
	IsReject bool   `json:"is_reject"`
	Reason   string `json:"reason"`
}

func (s *ReviewService) SubmitFirstReview(req *SubmitReviewRequest) (*model.ReviewRecord, error) {
	review, err := s.reviewRepo.GetByReviewID(req.ReviewID)
	if err != nil {
		return nil, ErrReviewNotFound
	}

	if review.Status != model.ReviewStatusPending {
		return nil, ErrReviewNotPending
	}

	if time.Now().After(review.ExpireAt) {
		return nil, ErrReviewExpired
	}

	if review.FirstReviewer != "" {
		return nil, errors.New("first review already submitted")
	}

	user, err := s.userRepo.ValidateTechnician(req.NFCID)
	if err != nil {
		return nil, ErrPermissionDenied
	}

	if req.IsReject {
		review.Status = model.ReviewStatusRejected
		review.RejectReason = req.Reason
		review.SecondReviewer = user.UserID
		now := time.Now()
		review.SecondReviewAt = &now
		if err := s.reviewRepo.Update(review); err != nil {
			return nil, err
		}
		logger.Infof("Review rejected at first step: reviewID=%s, user=%s", req.ReviewID, user.UserID)
		return review, nil
	}

	if err := s.reviewRepo.AddFirstReview(req.ReviewID, user.UserID); err != nil {
		return nil, err
	}

	logger.Infof("First review submitted: reviewID=%s, user=%s", req.ReviewID, user.UserID)
	return s.reviewRepo.GetByReviewID(req.ReviewID)
}

func (s *ReviewService) SubmitSecondReview(req *SubmitReviewRequest) (*model.ReviewRecord, error) {
	review, err := s.reviewRepo.GetByReviewID(req.ReviewID)
	if err != nil {
		return nil, ErrReviewNotFound
	}

	if review.Status != model.ReviewStatusPending {
		return nil, ErrReviewNotPending
	}

	if time.Now().After(review.ExpireAt) {
		return nil, ErrReviewExpired
	}

	if review.FirstReviewer == "" {
		return nil, errors.New("first review not submitted yet")
	}

	if review.SecondReviewer != "" {
		return nil, errors.New("second review already submitted")
	}

	user, err := s.userRepo.ValidateTechnician(req.NFCID)
	if err != nil {
		return nil, ErrPermissionDenied
	}

	if review.FirstReviewer == user.UserID {
		return nil, ErrSameReviewer
	}

	if req.IsReject {
		review.Status = model.ReviewStatusRejected
		review.RejectReason = req.Reason
		review.SecondReviewer = user.UserID
		now := time.Now()
		review.SecondReviewAt = &now
		if err := s.reviewRepo.Update(review); err != nil {
			return nil, err
		}
		logger.Infof("Review rejected at second step: reviewID=%s, user=%s", req.ReviewID, user.UserID)
		return review, nil
	}

	if err := s.reviewRepo.AddSecondReview(req.ReviewID, user.UserID); err != nil {
		return nil, err
	}

	review, err = s.reviewRepo.GetByReviewID(req.ReviewID)
	if err != nil {
		return nil, err
	}

	if review.IsFullyApproved() {
		if err := s.chemicalRepo.UpdateStatus(review.ChemicalID, review.TargetStatus); err != nil {
			logger.Errorf("Failed to update chemical status after review: %v", err)
		} else {
			logger.Infof("Chemical status updated: chemicalID=%s, status=%s", review.ChemicalID, review.TargetStatus)
		}
	}

	logger.Infof("Second review submitted: reviewID=%s, user=%s, status=%s", req.ReviewID, user.UserID, review.Status)
	return review, nil
}

func (s *ReviewService) GetReview(reviewID string) (*model.ReviewRecord, error) {
	return s.reviewRepo.GetByReviewID(reviewID)
}

func (s *ReviewService) GetReviews(chemicalID string, offset, limit int) ([]model.ReviewRecord, int64, error) {
	return s.reviewRepo.List(offset, limit, chemicalID)
}

func (s *ReviewService) ExecuteApprovedAction(reviewID string) error {
	review, err := s.reviewRepo.GetByReviewID(reviewID)
	if err != nil {
		return ErrReviewNotFound
	}

	if !review.IsFullyApproved() {
		return ErrReviewNotComplete
	}

	if review.TargetStatus == "" {
		return nil
	}

	return s.chemicalRepo.UpdateStatus(review.ChemicalID, review.TargetStatus)
}

func (s *ReviewService) CleanupExpired() (int64, error) {
	count, err := s.reviewRepo.ExpireOldRecords()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		logger.Infof("Expired %d old review records", count)
	}
	return count, nil
}

func (s *ReviewService) GetChemical(chemicalID string) (*model.Chemical, error) {
	return s.chemicalRepo.GetByChemicalID(chemicalID)
}

func (s *ReviewService) ListChemicals(offset, limit int, category string) ([]model.Chemical, int64, error) {
	return s.chemicalRepo.List(offset, limit, category)
}

func (s *ReviewService) CreateChemical(chemical *model.Chemical) error {
	if chemical.ChemicalID == "" {
		chemical.ChemicalID = uuid.New().String()
	}
	return s.chemicalRepo.Create(chemical)
}

func (s *ReviewService) CreateUser(user *model.User) error {
	if user.UserID == "" {
		user.UserID = uuid.New().String()
	}
	return s.userRepo.Create(user)
}

func (s *ReviewService) GetUserByNFC(nfcID string) (*model.User, error) {
	return s.userRepo.GetByNFCID(nfcID)
}

func (s *ReviewService) ListUsers(offset, limit int) ([]model.User, int64, error) {
	return s.userRepo.List(offset, limit)
}
