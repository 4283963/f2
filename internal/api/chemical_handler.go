package api

import (
	"f2-storage-gateway/internal/model"
	"f2-storage-gateway/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ChemicalHandler struct {
	reviewService *service.ReviewService
}

func NewChemicalHandler(reviewService *service.ReviewService) *ChemicalHandler {
	return &ChemicalHandler{reviewService: reviewService}
}

func (h *ChemicalHandler) RegisterRoutes(r *gin.RouterGroup) {
	chemicals := r.Group("/chemicals")
	{
		chemicals.POST("", h.CreateChemical)
		chemicals.GET("", h.ListChemicals)
		chemicals.GET("/:id", h.GetChemical)
		chemicals.PUT("/:id", h.UpdateChemical)
		chemicals.DELETE("/:id", h.DeleteChemical)
	}

	reviews := r.Group("/reviews")
	{
		reviews.POST("", h.StartReview)
		reviews.GET("", h.ListReviews)
		reviews.GET("/:id", h.GetReview)
		reviews.POST("/:id/first", h.SubmitFirstReview)
		reviews.POST("/:id/second", h.SubmitSecondReview)
	}

	users := r.Group("/users")
	{
		users.POST("", h.CreateUser)
		users.GET("", h.ListUsers)
		users.GET("/nfc/:nfc_id", h.GetUserByNFC)
	}

	r.POST("/nfc/scan", h.ScanNFC)
}

type CreateChemicalRequest struct {
	Name        string                 `json:"name" binding:"required"`
	CAS         string                 `json:"cas"`
	Category    model.ChemicalCategory `json:"category" binding:"required"`
	Location    string                 `json:"location"`
	Quantity    float64                `json:"quantity" binding:"required"`
	Unit        string                 `json:"unit" binding:"required"`
	HazardLevel string                 `json:"hazard_level"`
}

func (h *ChemicalHandler) CreateChemical(c *gin.Context) {
	var req CreateChemicalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chemical := &model.Chemical{
		Name:        req.Name,
		CAS:         req.CAS,
		Category:    req.Category,
		Status:      model.StatusInStorage,
		Location:    req.Location,
		Quantity:    req.Quantity,
		Unit:        req.Unit,
		HazardLevel: req.HazardLevel,
	}

	if err := h.reviewService.CreateChemical(chemical); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, chemical)
}

func (h *ChemicalHandler) ListChemicals(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	category := c.Query("category")

	chemicals, total, err := h.reviewService.ListChemicals(offset, limit, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"items": chemicals,
	})
}

func (h *ChemicalHandler) GetChemical(c *gin.Context) {
	id := c.Param("id")
	chemical, err := h.reviewService.GetChemical(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "chemical not found"})
		return
	}
	c.JSON(http.StatusOK, chemical)
}

func (h *ChemicalHandler) UpdateChemical(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "not implemented"})
}

func (h *ChemicalHandler) DeleteChemical(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "not implemented"})
}

type StartReviewRequest struct {
	ChemicalID   string                 `json:"chemical_id" binding:"required"`
	Action       model.ReviewAction     `json:"action" binding:"required"`
	TargetStatus model.ChemicalStatus   `json:"target_status"`
	Remarks      string                 `json:"remarks"`
}

func (h *ChemicalHandler) StartReview(c *gin.Context) {
	var req StartReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	review, err := h.reviewService.StartReview(&service.StartReviewRequest{
		ChemicalID:   req.ChemicalID,
		Action:       req.Action,
		TargetStatus: req.TargetStatus,
		Remarks:      req.Remarks,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, review)
}

func (h *ChemicalHandler) ListReviews(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	chemicalID := c.Query("chemical_id")

	reviews, total, err := h.reviewService.GetReviews(chemicalID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"items": reviews,
	})
}

func (h *ChemicalHandler) GetReview(c *gin.Context) {
	id := c.Param("id")
	review, err := h.reviewService.GetReview(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "review not found"})
		return
	}
	c.JSON(http.StatusOK, review)
}

type SubmitReviewRequest struct {
	NFCID    string `json:"nfc_id" binding:"required"`
	IsReject bool   `json:"is_reject"`
	Reason   string `json:"reason"`
}

func (h *ChemicalHandler) SubmitFirstReview(c *gin.Context) {
	reviewID := c.Param("id")
	var req SubmitReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	review, err := h.reviewService.SubmitFirstReview(&service.SubmitReviewRequest{
		ReviewID: reviewID,
		NFCID:    req.NFCID,
		IsReject: req.IsReject,
		Reason:   req.Reason,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, review)
}

func (h *ChemicalHandler) SubmitSecondReview(c *gin.Context) {
	reviewID := c.Param("id")
	var req SubmitReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	review, err := h.reviewService.SubmitSecondReview(&service.SubmitReviewRequest{
		ReviewID: reviewID,
		NFCID:    req.NFCID,
		IsReject: req.IsReject,
		Reason:   req.Reason,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, review)
}

type CreateUserRequest struct {
	Name       string         `json:"name" binding:"required"`
	NFCID      string         `json:"nfc_id" binding:"required"`
	Role       model.UserRole `json:"role" binding:"required"`
	Department string         `json:"department"`
	Phone      string         `json:"phone"`
}

func (h *ChemicalHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &model.User{
		Name:       req.Name,
		NFCID:      req.NFCID,
		Role:       req.Role,
		Department: req.Department,
		Phone:      req.Phone,
		IsActive:   true,
	}

	if err := h.reviewService.CreateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *ChemicalHandler) ListUsers(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	users, total, err := h.reviewService.ListUsers(offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"items": users,
	})
}

func (h *ChemicalHandler) GetUserByNFC(c *gin.Context) {
	nfcID := c.Param("nfc_id")
	user, err := h.reviewService.GetUserByNFC(nfcID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

type NFCScanRequest struct {
	NFCID string `json:"nfc_id" binding:"required"`
}

func (h *ChemicalHandler) ScanNFC(c *gin.Context) {
	var req NFCScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.reviewService.GetUserByNFC(req.NFCID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "invalid NFC ID", "valid": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
		"user":  user,
	})
}
