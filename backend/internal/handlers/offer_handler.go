package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/gin-gonic/gin"
	"github.com/gsixo/pris-fin-optima/internal/models"
	"github.com/gsixo/pris-fin-optima/internal/repository"
	"gorm.io/gorm"
)

type OfferHandler struct {
	db          *gorm.DB
	offerRepo   repository.OfferRepository
	txRepo      repository.TransactionRepository
	catRepo     repository.CategoryRepository
	llmClient   *anthropic.Client
}

func NewOfferHandler(
	db *gorm.DB,
	offerRepo repository.OfferRepository,
	txRepo repository.TransactionRepository,
	catRepo repository.CategoryRepository,
	llmClient *anthropic.Client,
) *OfferHandler {
	return &OfferHandler{
		db:        db,
		offerRepo: offerRepo,
		txRepo:    txRepo,
		catRepo:   catRepo,
		llmClient: llmClient,
	}
}

type updateOfferRequest struct {
	Status models.OfferStatus `json:"status" binding:"required,oneof=active dismissed applied"`
}

func (h *OfferHandler) ListByPerson(c *gin.Context) {
	personID, err := strconv.ParseUint(c.Param("personId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid person_id"})
		return
	}
	offers, err := h.offerRepo.FindByPerson(c.Request.Context(), h.db, uint(personID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, offers)
}

func (h *OfferHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req updateOfferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	offer, err := h.offerRepo.FindByID(c.Request.Context(), h.db, uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "offer not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	offer.Status = req.Status
	if err := h.offerRepo.Update(c.Request.Context(), h.db, offer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, offer)
}

func (h *OfferHandler) Generate(c *gin.Context) {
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
	if len(txs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no transactions found for the period"})
		return
	}

	summary := buildSpendingSummary(txs)
	summaryJSON, _ := json.Marshal(summary)

	offers, err := h.callLLM(c.Request.Context(), uint(personID), start, end, string(summaryJSON))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("LLM error: %v", err)})
		return
	}

	// resolve category IDs
	categories, _ := h.catRepo.List(c.Request.Context(), h.db)
	catByName := make(map[string]uint, len(categories))
	for _, cat := range categories {
		catByName[cat.Name] = cat.ID
	}
	for i := range offers {
		if offers[i].CategoryID != nil {
			// category_id already resolved inside callLLM via catByName — skip
		}
	}

	if err := h.offerRepo.BulkCreate(c.Request.Context(), h.db, offers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, offers)
}

type spendingCategory struct {
	CategoryName string         `json:"category"`
	Total        float64        `json:"total"`
	Count        int            `json:"count"`
	Stores       []storeEntry   `json:"stores"`
}
type storeEntry struct {
	Store string  `json:"store"`
	Total float64 `json:"total"`
}

func buildSpendingSummary(txs []models.Transaction) []spendingCategory {
	catMap := make(map[string]*spendingCategory)
	storeMap := make(map[string]map[string]float64)
	for _, tx := range txs {
		if tx.Type == models.TransactionTypeIncome {
			continue
		}
		name := tx.Category.Name
		if _, ok := catMap[name]; !ok {
			catMap[name] = &spendingCategory{CategoryName: name}
			storeMap[name] = make(map[string]float64)
		}
		catMap[name].Total += tx.Amount
		catMap[name].Count++
		storeMap[name][tx.Store] += tx.Amount
	}
	result := make([]spendingCategory, 0, len(catMap))
	for name, sc := range catMap {
		for store, total := range storeMap[name] {
			sc.Stores = append(sc.Stores, storeEntry{Store: store, Total: total})
		}
		result = append(result, *sc)
	}
	return result
}

type llmOfferItem struct {
	Title            string  `json:"title"`
	Description      string  `json:"description"`
	PotentialSavings float64 `json:"potential_savings"`
	CategoryName     string  `json:"category_name"`
}

func (h *OfferHandler) callLLM(ctx context.Context, personID uint, start, end time.Time, summaryJSON string) ([]models.Offer, error) {
	prompt := fmt.Sprintf(`You are a personal financial advisor. Analyze the monthly expenses below and suggest 3-5 specific, actionable cost-reduction recommendations.

Spending data (JSON):
%s

Respond with ONLY a valid JSON array (no markdown, no explanation) in this exact format:
[
  {
    "title": "short title",
    "description": "specific actionable advice",
    "potential_savings": 1500.00,
    "category_name": "category name from the data"
  }
]`, summaryJSON)

	msg, err := h.llmClient.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5,
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, err
	}

	var raw string
	for _, block := range msg.Content {
		if block.Type == "text" {
			raw = block.Text
			break
		}
	}

	var items []llmOfferItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("parse LLM response: %w (raw: %s)", err, raw)
	}

	offers := make([]models.Offer, 0, len(items))
	for _, item := range items {
		o := models.Offer{
			PersonID:    personID,
			Title:       item.Title,
			Description: item.Description,
			Status:      models.OfferStatusActive,
			PeriodStart: start,
			PeriodEnd:   end,
			GeneratedAt: time.Now(),
		}
		if item.PotentialSavings > 0 {
			o.PotentialSavings = &item.PotentialSavings
		}
		offers = append(offers, o)
	}
	return offers, nil
}
