package config

import (
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var GormDB *gorm.DB

func InitDB() *gorm.DB {
	if GormDB != nil {
		return GormDB // Gunakan koneksi yang sudah ada
	}

	var err error
	host := os.Getenv("DB_HOST")
	username := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	databaseName := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		host, username, password, databaseName, port)

	// Konfigurasi GORM
	GormDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt: true,                                // Meningkatkan performa query dengan prepared statements
		Logger:      logger.Default.LogMode(logger.Warn), // Mengurangi log untuk performa
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	// Mendapatkan koneksi SQL dari GORM
	sqlDB, err := GormDB.DB()
	if err != nil {
		panic(fmt.Sprintf("Failed to get SQL DB from GORM: %v", err))
	}

	// Konfigurasi Connection Pooling
	sqlDB.SetMaxOpenConns(50)                 // Maksimal 50 koneksi terbuka
	sqlDB.SetMaxIdleConns(25)                 // Maksimal 25 koneksi idle
	sqlDB.SetConnMaxLifetime(5 * time.Minute) // Batasi umur koneksi untuk mencegah memory leak

	fmt.Println("Database connected successfully with optimized settings.")

	return GormDB
}
