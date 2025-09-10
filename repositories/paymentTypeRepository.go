package repositories

import (
	"time"

	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"gorm.io/gorm"
)

type PaymentTypeRepository interface {
	Create(paymentType *models.PaymentType) error
	FindByID(id uint) (*models.PaymentType, error)
	FindAll() ([]models.PaymentType, error)
	Update(paymentType *models.PaymentType) error
	Delete(id uint) error
	FindByDescription(description string, clientID string) (*models.PaymentType, error)
}

type paymentTypeRepository struct {
	db *gorm.DB
}

func NewPaymentTypeRepository(db *gorm.DB) PaymentTypeRepository {
	return &paymentTypeRepository{db}
}

func (r *paymentTypeRepository) Create(paymentType *models.PaymentType) error {
	currentTime := time.Now()
	paymentType.CreatedAt = &currentTime
	return r.db.Create(paymentType).Error
}

func (r *paymentTypeRepository) FindByID(id uint) (*models.PaymentType, error) {
	var paymentType models.PaymentType
	if err := r.db.First(&paymentType, id).Error; err != nil {
		return nil, err
	}
	return &paymentType, nil
}

func (r *paymentTypeRepository) FindAll() ([]models.PaymentType, error) {
	var paymentTypes []models.PaymentType
	if err := r.db.Find(&paymentTypes).Error; err != nil {
		return nil, err
	}
	return paymentTypes, nil
}

func (r *paymentTypeRepository) Update(paymentType *models.PaymentType) error {
	currentTime := time.Now()
	paymentType.UpdatedAt = &currentTime
	return r.db.Save(paymentType).Error
}

func (r *paymentTypeRepository) Delete(id uint) error {
	return r.db.Delete(&models.PaymentType{}, id).Error
}

func (r *paymentTypeRepository) FindByDescription(description string, clientID string) (*models.PaymentType, error) {
	var paymentType models.PaymentType
	if err := r.db.Where("description = ? AND client_id = ?", description, clientID).First(&paymentType).Error; err != nil {
		return nil, err
	}
	return &paymentType, nil
}
