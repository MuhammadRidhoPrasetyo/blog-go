package config

import (
	"blog-api/models"
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDatabase() *gorm.DB {
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("DB_DRIVER")))
	dsn := os.Getenv("DB_DSN")

	if dsn == "" {
		log.Fatal("DB_DSN wajib diisi!")
	}

	var dialector gorm.Dialector

	switch driver {
	case "postgres":
		dialector = postgres.Open(dsn)
	case "mysql":
		dialector = mysql.Open(dsn)
	default:
		log.Fatal("DB_DRIVER harus postgres atau mysql")
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		TranslateError: true,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})

	if err != nil {
		log.Fatal("Gagal terhubung ke database. periksaa driver, dsn, dan server")
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Session{},
		&models.Category{},
		&models.Tag{},
		&models.Article{},
	); err != nil {
		log.Fatal("Migrasi gagal:", err)
	}

	log.Printf("Database %s terhubung dan migrasi berhasil", driver)
	return db
}
