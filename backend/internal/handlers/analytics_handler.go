package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gsixo/pris-fin-optima/internal/repository"
	"gorm.io/gorm"
)

type AnalyticsHandler struct {
	db      *gorm.DB
	txRepo  repository.TransactionRepository
}

func NewAnalyticsHandler(db *gorm.DB, txRepo repository.TransactionRepository) *AnalyticsHandler {
	return &AnalyticsHandler{db: db, txRepo: txRepo}
}

type storeSummary struct {
	Store  string  `json:"store"`
	Total  float64 `json:"total"`
	Count  int64   `json:"count"`
}

type categorySummary struct {
	CategoryID   uint           `json:"category_id"`
	CategoryName string         `json:"category_name"`
	Color        string         `json:"color"`
	Icon         string         `json:"icon"`
	Total        float64        `json:"total"`
	Count        int64          `json:"count"`
	Stores       []storeSummary `json:"stores"`
}

func (h *AnalyticsHandler) MonthlySummary(c *gin.Context) {
	personID, err := strconv.ParseUint(c.Param("personId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid person_id"})
		return
	}

	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	if v := c.Query("year"); v != "" {
		year, _ = strconv.Atoi(v)
	}
	if v := c.Query("month"); v != "" {
		month, _ = strconv.Atoi(v)
	}

	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, -1)

	txs, err := h.txRepo.FindByPersonAndPeriod(c.Request.Context(), h.db, uint(personID), start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// aggregate by category
	type catKey struct{ id uint }
	catMap := make(map[uint]*categorySummary)
	storeMap := make(map[uint]map[string]*storeSummary)

	var totalIncome, totalExpense float64

	for _, tx := range txs {
		if tx.Type == "income" {
			totalIncome += tx.Amount
			continue
		}
		totalExpense += tx.Amount

		cs, ok := catMap[tx.CategoryID]
		if !ok {
			cs = &categorySummary{
				CategoryID:   tx.CategoryID,
				CategoryName: tx.Category.Name,
				Color:        tx.Category.Color,
				Icon:         tx.Category.Icon,
			}
			catMap[tx.CategoryID] = cs
			storeMap[tx.CategoryID] = make(map[string]*storeSummary)
		}
		cs.Total += tx.Amount
		cs.Count++

		sm := storeMap[tx.CategoryID]
		if _, ok := sm[tx.Store]; !ok {
			sm[tx.Store] = &storeSummary{Store: tx.Store}
		}
		sm[tx.Store].Total += tx.Amount
		sm[tx.Store].Count++
	}

	result := make([]categorySummary, 0, len(catMap))
	for id, cs := range catMap {
		for _, ss := range storeMap[id] {
			cs.Stores = append(cs.Stores, *ss)
		}
		result = append(result, *cs)
	}

	c.JSON(http.StatusOK, gin.H{
		"year":          year,
		"month":         month,
		"total_income":  totalIncome,
		"total_expense": totalExpense,
		"net":           totalIncome - totalExpense,
		"by_category":   result,
	})
}
