package utils

import (
	"fmt"
	"time"

	"github.com/infradigitaledukasi/ms_maja_usk/config"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
)

// LogWorkerPool menangani penyimpanan log API secara async
type LogWorkerPool struct {
	logQueue chan *models.LogApi
}

// NewLogWorkerPool membuat worker pool untuk logging
func NewLogWorkerPool(workerCount, queueSize int) *LogWorkerPool {
	wp := &LogWorkerPool{
		logQueue: make(chan *models.LogApi, queueSize), // Ubah jadi pointer
	}

	// Jalankan worker sesuai jumlah workerCount
	for i := 0; i < workerCount; i++ {
		go wp.worker()
	}

	return wp
}

// Worker memproses log dari queue
func (wp *LogWorkerPool) worker() {
	for log := range wp.logQueue {
		if _, err := SaveLog(log); err != nil { // Sekarang menangkap dua return value
			fmt.Printf("Gagal menyimpan log: %v\n", err)
		}
	}
}

// EnqueueLog memasukkan log ke dalam queue
func (wp *LogWorkerPool) EnqueueLog(log *models.LogApi) {
	select {
	case wp.logQueue <- log:
	default:
		go SaveLog(log) // Jika queue penuh, simpan langsung
	}
}

// SaveLog menyimpan log API ke database
func SaveLog(log *models.LogApi) (uint, error) {
	now := time.Now()
	log.CreatedAt = &now // Assign current time
	if err := config.GormDB.Create(log).Error; err != nil {
		return 0, fmt.Errorf("failed to create log: %v", err)
	}
	return log.ID, nil
}

// UpdateLog updates an existing log entry with the API response
func UpdateLog(log *models.LogApi) error {
	existingLog, err := GetLogByID(log.ID)
	if err != nil {
		return err
	}
	now := time.Now()
	existingLog.Response = log.Response
	existingLog.UpdatedBy = log.UpdatedBy
	existingLog.UpdatedAt = &now // Assign the current time as a pointer
	return config.GormDB.Save(existingLog).Error
}

// GetLogByID retrieves a log by its ID
func GetLogByID(id uint) (*models.LogApi, error) {
	var log models.LogApi
	if err := config.GormDB.First(&log, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get log: %v", err)
	}
	return &log, nil
}

// DeleteLog deletes a log entry by its ID
func DeleteLog(id uint) error {
	if err := config.GormDB.Delete(&models.LogApi{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete log: %v", err)
	}
	return nil
}
