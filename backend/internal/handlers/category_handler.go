package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gsixo/pris-fin-optima/internal/models"
	"github.com/gsixo/pris-fin-optima/internal/repository"
	"gorm.io/gorm"
)

type CategoryHandler struct {
	db   *gorm.DB
	repo repository.CategoryRepository
}

func NewCategoryHandler(db *gorm.DB, repo repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{db: db, repo: repo}
}

type createCategoryRequest struct {
	Name  string `json:"name" binding:"required"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

func (h *CategoryHandler) List(c *gin.Context) {
	categories, err := h.repo.List(c.Request.Context(), h.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req createCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing, err := h.repo.FindByName(c.Request.Context(), h.db, req.Name)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "category already exists"})
		return
	}

	cat := &models.Category{Name: req.Name, Icon: req.Icon, Color: req.Color}
	if err := h.repo.Create(c.Request.Context(), h.db, cat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, cat)
}
