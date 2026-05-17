package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Vocabulary là một mục từ vựng cho một ngôn ngữ mục tiêu (en/ja/zh).
// Các trường meaning_* lưu nghĩa dịch theo từng ngôn ngữ UI hỗ trợ.
type Vocabulary struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Language  string    `gorm:"size:8;index;not null" json:"language"` // en | ja | zh
	Word      string    `gorm:"not null" json:"word"`
	Reading   string    `json:"reading,omitempty"` // kana / pinyin
	Category  string    `gorm:"size:64;index" json:"category,omitempty"`
	MeaningVI string    `json:"meaning_vi,omitempty"`
	MeaningEN string    `json:"meaning_en,omitempty"`
	MeaningJA string    `json:"meaning_ja,omitempty"`
	MeaningZH string    `json:"meaning_zh,omitempty"`
	Example   string    `json:"example,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (v *Vocabulary) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}
