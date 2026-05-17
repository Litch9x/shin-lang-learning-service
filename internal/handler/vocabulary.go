package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shin-lang/learning-service/internal/middleware"
	"github.com/shin-lang/learning-service/internal/model"
	"gorm.io/gorm"
)

type VocabularyHandler struct {
	db *gorm.DB
}

func NewVocabulary(db *gorm.DB) *VocabularyHandler {
	return &VocabularyHandler{db: db}
}

type vocabularyDTO struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Word     string `json:"word"`
	Reading  string `json:"reading,omitempty"`
	Category string `json:"category,omitempty"`
	Meaning  string `json:"meaning"`
	Example  string `json:"example,omitempty"`
}

type vocabularyUpsert struct {
	Language  string `json:"language" binding:"required,oneof=en ja zh"`
	Word      string `json:"word" binding:"required"`
	Reading   string `json:"reading"`
	Category  string `json:"category"`
	MeaningVI string `json:"meaning_vi"`
	MeaningEN string `json:"meaning_en"`
	MeaningJA string `json:"meaning_ja"`
	MeaningZH string `json:"meaning_zh"`
	Example   string `json:"example"`
}

// List GET /api/v1/vocabulary?learn=ja&category=greeting&page=1&page_size=20
func (h *VocabularyHandler) List(c *gin.Context) {
	learn := c.Query("learn")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	ui := middleware.UILang(c)

	q := h.db.Model(&model.Vocabulary{})
	if learn != "" {
		q = q.Where("language = ?", learn)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}

	var total int64
	q.Count(&total)

	var rows []model.Vocabulary
	if err := q.Order("created_at ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}

	items := make([]vocabularyDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toVocabDTO(r, ui))
	}
	c.JSON(http.StatusOK, gin.H{
		"message":   middleware.T(c, "vocabulary.list_success"),
		"ui_lang":   ui,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"items":     items,
	})
}

// Get GET /api/v1/vocabulary/:id
func (h *VocabularyHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_id")})
		return
	}
	var v model.Vocabulary
	if err := h.db.First(&v, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusOK, toVocabDTO(v, middleware.UILang(c)))
}

// Create POST /api/v1/vocabulary
func (h *VocabularyHandler) Create(c *gin.Context) {
	var req vocabularyUpsert
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_payload"), "detail": err.Error()})
		return
	}
	v := model.Vocabulary{
		Language: req.Language, Word: req.Word, Reading: req.Reading, Category: req.Category,
		MeaningVI: req.MeaningVI, MeaningEN: req.MeaningEN, MeaningJA: req.MeaningJA, MeaningZH: req.MeaningZH,
		Example: req.Example,
	}
	if err := h.db.Create(&v).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": middleware.T(c, "vocabulary.create_success"),
		"item":    toVocabDTO(v, middleware.UILang(c)),
	})
}

// Update PUT /api/v1/vocabulary/:id
func (h *VocabularyHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_id")})
		return
	}
	var req vocabularyUpsert
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_payload"), "detail": err.Error()})
		return
	}
	var v model.Vocabulary
	if err := h.db.First(&v, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	v.Language = req.Language
	v.Word = req.Word
	v.Reading = req.Reading
	v.Category = req.Category
	v.MeaningVI = req.MeaningVI
	v.MeaningEN = req.MeaningEN
	v.MeaningJA = req.MeaningJA
	v.MeaningZH = req.MeaningZH
	v.Example = req.Example
	if err := h.db.Save(&v).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": middleware.T(c, "vocabulary.update_success"),
		"item":    toVocabDTO(v, middleware.UILang(c)),
	})
}

// Delete DELETE /api/v1/vocabulary/:id
func (h *VocabularyHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_id")})
		return
	}
	res := h.db.Delete(&model.Vocabulary{}, "id = ?", id)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": middleware.T(c, "vocabulary.delete_success")})
}

func toVocabDTO(v model.Vocabulary, ui string) vocabularyDTO {
	return vocabularyDTO{
		ID:       v.ID.String(),
		Language: v.Language,
		Word:     v.Word,
		Reading:  v.Reading,
		Category: v.Category,
		Meaning:  pickMeaning(v, ui),
		Example:  v.Example,
	}
}

func pickMeaning(v model.Vocabulary, ui string) string {
	switch ui {
	case "en":
		return v.MeaningEN
	case "ja":
		return v.MeaningJA
	case "zh":
		return v.MeaningZH
	default:
		return v.MeaningVI
	}
}
