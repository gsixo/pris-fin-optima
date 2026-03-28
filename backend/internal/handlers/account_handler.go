package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gsixo/pris-fin-optima/internal/models"
	"github.com/gsixo/pris-fin-optima/internal/repository"
	"gorm.io/gorm"
)

type AccountHandler struct {
	db   *gorm.DB
	repo repository.AccountRepository
}

func NewAccountHandler(db *gorm.DB, repo repository.AccountRepository) *AccountHandler {
	return &AccountHandler{db: db, repo: repo}
}

type createAccountRequest struct {
	Name     string             `json:"name" binding:"required"`
	Type     models.AccountType `json:"type" binding:"required,oneof=checking savings credit cash"`
	Currency string             `json:"currency" binding:"required,len=3"`
}

type updateAccountRequest struct {
	Name     string             `json:"name"`
	Type     models.AccountType `json:"type" binding:"omitempty,oneof=checking savings credit cash"`
	Currency string             `json:"currency" binding:"omitempty,len=3"`
	Balance  *float64           `json:"balance"`
}

func (h *AccountHandler) Create(c *gin.Context) {
	personID, err := strconv.ParseUint(c.Param("personId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid person_id"})
		return
	}
	var req createAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a := &models.Account{
		PersonID: uint(personID),
		Name:     req.Name,
		Type:     req.Type,
		Currency: req.Currency,
	}
	if err := h.repo.Create(c.Request.Context(), h.db, a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, a)
}

func (h *AccountHandler) ListByPerson(c *gin.Context) {
	personID, err := strconv.ParseUint(c.Param("personId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid person_id"})
		return
	}
	accounts, err := h.repo.FindByPerson(c.Request.Context(), h.db, uint(personID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, accounts)
}

func (h *AccountHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	a, err := h.repo.FindByID(c.Request.Context(), h.db, uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AccountHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	a, err := h.repo.FindByID(c.Request.Context(), h.db, uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var req updateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name != "" {
		a.Name = req.Name
	}
	if req.Type != "" {
		a.Type = req.Type
	}
	if req.Currency != "" {
		a.Currency = req.Currency
	}
	if req.Balance != nil {
		a.Balance = *req.Balance
	}
	if err := h.repo.Update(c.Request.Context(), h.db, a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AccountHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.Delete(c.Request.Context(), h.db, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
