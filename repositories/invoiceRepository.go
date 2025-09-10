package repositories

import (
	"time"

	"gorm.io/gorm"

	"github.com/infradigitaledukasi/ms_maja_usk/models"
)

type InvoiceRepository struct {
	db *gorm.DB
}

func NewInvoiceRepository(db *gorm.DB) InvoiceRepository {
	return InvoiceRepository{db}
}

func (repo *InvoiceRepository) SaveInvoice(invoice models.InvoiceRegistration) error {
	currentTime := time.Now()
	invoice.CreatedAt = &currentTime
	return repo.db.Create(&invoice).Error
}

func (repo *InvoiceRepository) GetInvoiceByID(id uint) (*models.InvoiceRegistration, error) {
	var invoice models.InvoiceRegistration
	if err := repo.db.First(&invoice, id).Error; err != nil {
		return nil, err
	}
	return &invoice, nil
}

func (repo *InvoiceRepository) GetAllInvoices() ([]models.InvoiceRegistration, error) {
	var invoices []models.InvoiceRegistration
	if err := repo.db.Find(&invoices).Error; err != nil {
		return nil, err
	}
	return invoices, nil
}

func (repo *InvoiceRepository) GetInvoiceByVANumber(vaNumber string) (*models.InvoiceRegistration, error) {
	var invoice models.InvoiceRegistration
	if err := repo.db.Where("va_number = ?", vaNumber).First(&invoice).Error; err != nil {
		return nil, err
	}
	return &invoice, nil
}

func (repo *InvoiceRepository) UpdateInvoicePaymentCallback(vaNumber, callbackCode, callbackMessage string, createdBy string) error {
	currentTime := time.Now()
	return repo.db.Model(&models.InvoiceRegistration{}).
		Where("va_number = ?", vaNumber).
		Updates(map[string]interface{}{
			"callback_code":    callbackCode,
			"callback_message": callbackMessage,
			"created_by":       createdBy,
			"updated_at":       currentTime,
		}).Error
}
