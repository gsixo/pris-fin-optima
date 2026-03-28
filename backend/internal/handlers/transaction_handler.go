package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gsixo/pris-fin-optima/internal/models"
	"github.com/gsixo/pris-fin-optima/internal/repository"
	"gorm.io/gorm"
)

type TransactionHandler struct {
	db   *gorm.DB
	repo repository.TransactionRepository
}

func NewTransactionHandler(db *gorm.DB, repo repository.TransactionRepository) *TransactionHandler {
	return &TransactionHandler{db: db, repo: repo}
}

type createTransactionRequest struct {
	CategoryID      uint                    `json:"category_id" binding:"required"`
	Store           string                  `json:"store" binding:"required"`
	Amount          float64                 `json:"amount" binding:"required"`
	Type            models.TransactionType  `json:"type" binding:"required,oneof=income expense"`
	TransactionDate string                  `json:"transaction_date" binding:"required"`
	Description     string                  `json:"description"`
}

type bulkCreateRequest struct {
	Transactions []createTransactionRequest `json:"transactions" binding:"required,min=1"`
}

func (h *TransactionHandler) Create(c *gin.Context) {
	accountID, err := strconv.ParseUint(c.Param("accountId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	var req createTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	date, err := time.Parse("2006-01-02", req.TransactionDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "transaction_date must be YYYY-MM-DD"})
		return
	}
	tx := &models.Transaction{
		AccountID:       uint(accountID),
		CategoryID:      req.CategoryID,
		Store:           req.Store,
		Amount:          req.Amount,
		Type:            req.Type,
		TransactionDate: date,
		Description:     req.Description,
	}
	if err := h.repo.Create(c.Request.Context(), h.db, tx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, tx)
}

func (h *TransactionHandler) BulkCreate(c *gin.Context) {
	accountID, err := strconv.ParseUint(c.Param("accountId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}
	var req bulkCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	txs := make([]models.Transaction, 0, len(req.Transactions))
	for _, r := range req.Transactions {
		date, err := time.Parse("2006-01-02", r.TransactionDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "transaction_date must be YYYY-MM-DD"})
			return
		}
		txs = append(txs, models.Transaction{
			AccountID:       uint(accountID),
			CategoryID:      r.CategoryID,
			Store:           r.Store,
			Amount:          r.Amount,
			Type:            r.Type,
			TransactionDate: date,
			Description:     r.Description,
		})
	}
	if err := h.repo.BulkCreate(c.Request.Context(), h.db, txs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"created": len(txs)})
}

func (h *TransactionHandler) ListByAccount(c *gin.Context) {
	accountID, err := strconv.ParseUint(c.Param("accountId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
		return
	}

	filter := repository.TransactionFilter{
		SortBy:    c.Query("sort_by"),
		SortOrder: c.Query("sort_order"),
		TxType:    c.Query("type"),
	}
	if v := c.Query("category_id"); v != "" {
		id, _ := strconv.ParseUint(v, 10, 64)
		uid := uint(id)
		filter.CategoryID = &uid
	}
	if v := c.Query("month"); v != "" {
		m, _ := strconv.Atoi(v)
		filter.Month = &m
	}
	if v := c.Query("year"); v != "" {
		y, _ := strconv.Atoi(v)
		filter.Year = &y
	}
	if v := c.Query("start_date"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err == nil {
			filter.StartDate = &t
		}
	}
	if v := c.Query("end_date"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err == nil {
			filter.EndDate = &t
		}
	}
	if v := c.Query("page"); v != "" {
		filter.Page, _ = strconv.Atoi(v)
	}
	if v := c.Query("limit"); v != "" {
		filter.Limit, _ = strconv.Atoi(v)
	}

	txs, total, err := h.repo.FindByAccount(c.Request.Context(), h.db, uint(accountID), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": txs, "total": total})
}

func (h *TransactionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.Delete(c.Request.Context(), h.db, uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
