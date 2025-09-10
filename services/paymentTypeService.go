package services

import (
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"github.com/infradigitaledukasi/ms_maja_usk/repositories"
)

type PaymentTypeService interface {
	CreatePaymentType(paymentType *models.PaymentType) error
	GetPaymentTypeByID(id uint) (*models.PaymentType, error)
	GetAllPaymentTypes() ([]models.PaymentType, error)
	UpdatePaymentType(paymentType *models.PaymentType) error
	DeletePaymentType(id uint) error
	GetPaymentTypeByDescription(description string, clientID string) (*models.PaymentType, error) // New method
}

type paymentTypeService struct {
	repo repositories.PaymentTypeRepository
}

func NewPaymentTypeService(repo repositories.PaymentTypeRepository) PaymentTypeService {
	return &paymentTypeService{repo}
}

func (s *paymentTypeService) CreatePaymentType(paymentType *models.PaymentType) error {
	return s.repo.Create(paymentType)
}

func (s *paymentTypeService) GetPaymentTypeByID(id uint) (*models.PaymentType, error) {
	return s.repo.FindByID(id)
}

func (s *paymentTypeService) GetAllPaymentTypes() ([]models.PaymentType, error) {
	return s.repo.FindAll()
}

func (s *paymentTypeService) UpdatePaymentType(paymentType *models.PaymentType) error {
	return s.repo.Update(paymentType)
}

func (s *paymentTypeService) DeletePaymentType(id uint) error {
	return s.repo.Delete(id)
}

func (s *paymentTypeService) GetPaymentTypeByDescription(description string, clientID string) (*models.PaymentType, error) {
	return s.repo.FindByDescription(description, clientID)
}
