package config

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

// InitRedis menghubungkan ke Redis
func InitRedis() {
	redisAddr := os.Getenv("REDIS_HOST")
	if redisAddr == "" {
		redisAddr = "localhost:6379" // Default jika tidak ada ENV
	}

	redisPassword := os.Getenv("REDIS_PASSWORD") // Bisa dikosongkan jika Redis tanpa password

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword, // Gunakan password jika tersedia
		DB:       0,             // Gunakan DB default
	})

	// Coba ping Redis untuk cek koneksi
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		log.Println("❌ Redis connection failed:", err)
		RedisClient = nil // Hindari RedisClient tetap `nil` jika koneksi gagal
		return
	}

	log.Println("✅ Redis connected successfully at:", redisAddr)
}

// IsRedisAvailable mengecek apakah Redis terhubung sebelum digunakan
func IsRedisAvailable() bool {
	if RedisClient == nil {
		log.Println("⚠️ Redis is not available!")
		return false
	}
	return true
}
