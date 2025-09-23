package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/infradigitaledukasi/ms_maja_usk/config"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"gorm.io/gorm"
)

// Struct untuk menyimpan token API
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// Mutex untuk menghindari race condition dalam pengambilan token
var tokenMutex sync.Mutex

// Worker Pool untuk logging API
const (
	workerCount = 5
	batchSize   = 20
)

var (
	logQueue = make(chan *models.LogApi, 50) // Buffer lebih kecil agar tidak membebani memori
	wg       sync.WaitGroup
)

// StartWorkers harus dipanggil setelah database siap
func StartWorkers(db *gorm.DB) {
	if db == nil {
		log.Fatal("❌ Database connection is nil. Cannot start workers!")
	}

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go logWorker(db)
	}
}

// Worker function untuk menyimpan log dalam batch
func logWorker(db *gorm.DB) {
	defer wg.Done()
	var logBatch []*models.LogApi
	ticker := time.NewTicker(2 * time.Second) // Interval lebih besar untuk efisiensi batch insert
	defer ticker.Stop()

	for {
		select {
		case logData, ok := <-logQueue:
			if !ok {
				if len(logBatch) > 0 {
					saveLogBatch(db, logBatch)
				}
				return
			}

			logBatch = append(logBatch, logData)

			if len(logBatch) >= batchSize {
				saveLogBatch(db, logBatch)
				logBatch = nil
			}

		case <-ticker.C:
			if len(logBatch) > 0 {
				saveLogBatch(db, logBatch)
				logBatch = nil
			}
		}
	}
}

// Batch insert log ke database
func saveLogBatch(db *gorm.DB, logs []*models.LogApi) {
	if len(logs) == 0 {
		return
	}

	if err := db.Create(&logs).Error; err != nil {
		log.Println("❌ Gagal batch insert log:", err)
	}
}

// GetTokenMaja - Mengambil token dari Redis atau API secara concurrency-safe
func GetTokenMaja(clientID string) (string, error) {
	const redisKey = "maja_access_token"
	ctx := context.Background()

	if config.RedisClient != nil {
		token, err := config.RedisClient.Get(ctx, redisKey).Result()
		if err == nil {
			fmt.Println("🔹 Token diambil dari Redis")
			return token, nil
		}
		log.Println("⚠️ Redis tidak memiliki token, mengambil dari API...")
	}

	tokenMutex.Lock()
	defer tokenMutex.Unlock()

	// Double-check setelah mendapatkan lock untuk menghindari race condition
	if config.RedisClient != nil {
		token, err := config.RedisClient.Get(ctx, redisKey).Result()
		if err == nil {
			fmt.Println("🔹 Token dari Redis (double-check setelah lock)")
			return token, nil
		}
	}

	tokenResp, err := fetchTokenFromAPI(clientID)
	if err != nil {
		return "", err
	}

	expiration := time.Duration(tokenResp.ExpiresIn-150) * time.Second // Perbaikan: harus dalam detik
	if config.RedisClient != nil {
		err := config.RedisClient.Set(ctx, redisKey, tokenResp.AccessToken, expiration).Err()
		if err != nil {
			log.Println("❌ Gagal menyimpan token di Redis:", err)
		} else {
			log.Println("✅ Token berhasil disimpan di Redis dengan TTL:", expiration)
		}
	}

	return tokenResp.AccessToken, nil
}

func GetTokenMajaXBTNS(clientID string) (string, error) {
	const redisKey = "majaxbtns_access_token"
	ctx := context.Background()

	if config.RedisClient != nil {
		token, err := config.RedisClient.Get(ctx, redisKey).Result()
		if err == nil {
			fmt.Println("🔹 Token diambil dari Redis")
			return token, nil
		}
		log.Println("⚠️ Redis tidak memiliki token, mengambil dari API...")
	}

	tokenMutex.Lock()
	defer tokenMutex.Unlock()

	// Double-check setelah mendapatkan lock untuk menghindari race condition
	if config.RedisClient != nil {
		token, err := config.RedisClient.Get(ctx, redisKey).Result()
		if err == nil {
			fmt.Println("🔹 Token dari Redis (double-check setelah lock)")
			return token, nil
		}
	}

	tokenResp, err := fetchTokenFromAPIBTNS(clientID)
	if err != nil {
		return "", err
	}

	expiration := time.Duration(tokenResp.ExpiresIn-150) * time.Second // Perbaikan: harus dalam detik
	if config.RedisClient != nil {
		err := config.RedisClient.Set(ctx, redisKey, tokenResp.AccessToken, expiration).Err()
		if err != nil {
			log.Println("❌ Gagal menyimpan token di Redis:", err)
		} else {
			log.Println("✅ Token berhasil disimpan di Redis dengan TTL:", expiration)
		}
	}

	return tokenResp.AccessToken, nil
}

// fetchTokenFromAPI - Mengambil token dari API Keycloak dengan logging async
func fetchTokenFromAPI(updateBy string) (*TokenResponse, error) {
	url := os.Getenv("IDE_MAJA_TOKEN_HOST") + "/protocol/openid-connect/token"
	clientID := os.Getenv("IDE_MAJA_CLIENT_ID")
	clientSecret := os.Getenv("IDE_MAJA_CLIENT_SECRET")
	grantType := "password"
	username := os.Getenv("IDE_MAJA_USERNAME")
	password := os.Getenv("IDE_MAJA_PASSWORD")

	client := resty.New()
	resp, err := client.R().
		SetFormData(map[string]string{
			"client_id":     clientID,
			"client_secret": clientSecret,
			"grant_type":    grantType,
			"username":      username,
			"password":      password,
		}).
		Post(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("gagal mendapatkan token, status code: %d", resp.StatusCode())
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(resp.Body(), &tokenResp); err != nil {
		return nil, err
	}

	// Logging async
	saveLogAsync(url, clientID, grantType, string(resp.Body()), updateBy)
	fmt.Println("✅ Token baru diperoleh")
	return &tokenResp, nil
}

func fetchTokenFromAPIBTNS(updateBy string) (*TokenResponse, error) {
	url := os.Getenv("IDE_MAJAXBTNS_TOKEN_HOST") + "/protocol/openid-connect/token"
	clientID := os.Getenv("IDE_MAJAXBTNS_CLIENT_ID")
	clientSecret := os.Getenv("IDE_MAJAXBTNS_CLIENT_SECRET")
	grantType := "password"
	username := os.Getenv("IDE_MAJAXBTNS_USERNAME")
	password := os.Getenv("IDE_MAJAXBTNS_PASSWORD")

	client := resty.New()
	resp, err := client.R().
		SetFormData(map[string]string{
			"client_id":     clientID,
			"client_secret": clientSecret,
			"grant_type":    grantType,
			"username":      username,
			"password":      password,
		}).
		Post(url)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("gagal mendapatkan token, status code: %d", resp.StatusCode())
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(resp.Body(), &tokenResp); err != nil {
		return nil, err
	}

	// Logging async
	saveLogAsync(url, clientID, grantType, string(resp.Body()), updateBy)
	fmt.Println("✅ Token baru diperoleh")
	return &tokenResp, nil
}

// saveLogAsync - Tambahkan log ke queue dengan batch insert
func saveLogAsync(url, clientID, grantType, response, updateBy string) {
	logData := &models.LogApi{
		Name:         "Get Token Maja",
		Url:          url,
		Method:       "POST",
		Header:       `{"Content-Type": "application/x-www-form-urlencoded"}`,
		RequestParam: fmt.Sprintf(`{"client_id":"%s","grant_type":"%s"}`, clientID, grantType),
		Response:     response,
		CreatedBy:    updateBy,
		CreatedAt:    new(time.Time),
	}
	*logData.CreatedAt = time.Now()

	select {
	case logQueue <- logData:
	default:
		log.Println("⚠️ Queue log penuh, log akan diabaikan untuk menghindari bottleneck")
	}
}

// ShutdownWorkers memastikan semua worker berhenti dengan aman
func ShutdownWorkers() {
	close(logQueue)
	wg.Wait()
	fmt.Println("✅ Semua log telah tersimpan, aplikasi akan berhenti.")
}
