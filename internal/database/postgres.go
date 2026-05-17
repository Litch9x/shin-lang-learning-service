package database

import (
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/shin-lang/learning-service/internal/config"
	"github.com/shin-lang/learning-service/internal/model"
	"github.com/shin-lang/learning-service/migrations"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	driver, err := migratepg.WithInstance(sqlDB, &migratepg.Config{})
	if err != nil {
		return err
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Vocabulary{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	samples := []model.Vocabulary{
		{Language: "en", Word: "hello", Category: "greeting",
			MeaningVI: "xin chào", MeaningEN: "hello", MeaningJA: "こんにちは", MeaningZH: "你好",
			Example: "Hello, how are you?"},
		{Language: "ja", Word: "こんにちは", Reading: "konnichiwa", Category: "greeting",
			MeaningVI: "xin chào", MeaningEN: "hello", MeaningJA: "こんにちは", MeaningZH: "你好",
			Example: "こんにちは、田中さん。"},
		{Language: "ja", Word: "勉強", Reading: "benkyou", Category: "study",
			MeaningVI: "học tập", MeaningEN: "study", MeaningJA: "勉強する", MeaningZH: "学习",
			Example: "日本語の勉強は楽しいです。"},
		{Language: "zh", Word: "你好", Reading: "nǐ hǎo", Category: "greeting",
			MeaningVI: "xin chào", MeaningEN: "hello", MeaningJA: "こんにちは", MeaningZH: "你好",
			Example: "你好,很高兴认识你。"},
		{Language: "zh", Word: "学习", Reading: "xué xí", Category: "study",
			MeaningVI: "học tập", MeaningEN: "to study", MeaningJA: "勉強する", MeaningZH: "学习",
			Example: "我喜欢学习中文。"},
	}
	return db.Create(&samples).Error
}
