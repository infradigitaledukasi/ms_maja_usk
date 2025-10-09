package services

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"github.com/infradigitaledukasi/ms_maja_usk/repositories"
	"github.com/infradigitaledukasi/ms_maja_usk/response"
	"github.com/infradigitaledukasi/ms_maja_usk/utils"
)

type InvoiceService interface {
	RegisterInvoice(req models.InvoiceRegistration) (interface{}, error)
	RegisterInvoiceBtns(req models.InvoiceRegistration) (interface{}, error)
	GetInvoiceByVANumber(vaNumber string) (*models.InvoiceRegistration, error)
	UpdateInvoicePaymentCallback(vaNumber, callbackCode, callbackMessage string, createdBy string) error
}

type InvoiceServiceImpl struct {
	invRepo   repositories.InvoiceRepository
	worker    *WorkerPool
	logWorker *utils.LogWorkerPool
}

type WorkerPool struct {
	invRepo repositories.InvoiceRepository
	queue   chan models.InvoiceRegistration
}

var httpClient = resty.New().
	SetRetryCount(5). // Global retry untuk request yang gagal
	SetRetryWaitTime(500 * time.Millisecond).
	SetRetryMaxWaitTime(2 * time.Second).
	SetTransport(&http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 50,
		IdleConnTimeout:     30 * time.Second,
	})

func NewWorkerPool(repo repositories.InvoiceRepository, workerCount, queueSize int) *WorkerPool {
	wp := &WorkerPool{
		invRepo: repo,
		queue:   make(chan models.InvoiceRegistration, queueSize),
	}

	for i := 0; i < workerCount; i++ {
		go wp.worker()
	}

	return wp
}

func (wp *WorkerPool) worker() {
	for invoice := range wp.queue {
		if err := wp.invRepo.SaveInvoice(invoice); err != nil {
			fmt.Printf("Gagal menyimpan invoice: %v\n", err)
		}
	}
}

func (wp *WorkerPool) EnqueueInvoice(invoice models.InvoiceRegistration) {
	select {
	case wp.queue <- invoice:
	default:
		go wp.invRepo.SaveInvoice(invoice) // Jika penuh, langsung simpan
	}
}

func NewInvoiceService(repo repositories.InvoiceRepository) InvoiceService {
	workerPool := NewWorkerPool(repo, 20, 500) // 10 worker, queue 100
	logWorker := utils.NewLogWorkerPool(10, 200)
	return &InvoiceServiceImpl{
		invRepo:   repo,
		worker:    workerPool,
		logWorker: logWorker,
	}
}

func (is *InvoiceServiceImpl) RegisterInvoice(req models.InvoiceRegistration) (interface{}, error) {
	clientID := *req.ClientID

	// Ambil token dari Redis atau API
	majaToken, err := utils.GetTokenMaja(clientID)
	if err != nil {
		return nil, err
	}

	url := os.Getenv("IDE_MAJA_HOST") + "/api/v2/register"

	items := []map[string]interface{}{
		{"description": req.AmountDescription, "qty": 1, "unitPrice": req.Amount, "amount": req.Amount},
		{"description": req.AdminFeeDescription, "qty": 1, "unitPrice": req.AdminFee, "amount": req.AdminFee},
	}

	if req.ShippingFee > 0 {
		items = append(items, map[string]interface{}{
			"description": req.ShippingFeeDescription,
			"qty":         1,
			"unitPrice":   req.ShippingFee,
			"amount":      req.ShippingFee,
		})
	}

	requestBody := map[string]interface{}{
		"name":          req.Name,
		"email":         req.Email,
		"date":          time.Now().Format("2006-01-02"),
		"attributes":    []interface{}{},
		"attribute1":    req.Attribute1,
		"attribute2":    req.Attribute2,
		"amount":        req.Amount + req.AdminFee + req.ShippingFee,
		"items":         items,
		"paymentMethod": req.PaymentMethod,
	}

	resp, err := httpClient.R().
		SetHeader("Authorization", "Bearer "+majaToken).
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		Post(url)

	if err != nil {
		return nil, fmt.Errorf("request gagal: %v", err)
	}

	if resp != nil && resp.RawResponse != nil {
		defer resp.RawResponse.Body.Close()
	}

	if resp.StatusCode() != http.StatusCreated {
		return nil, fmt.Errorf("status code: %d, response: %s", resp.StatusCode(), resp.String())
	}

	// Decode response
	var invoiceResp response.InvoiceResponseFromMaja
	if err := json.Unmarshal(resp.Body(), &invoiceResp); err != nil {
		return nil, fmt.Errorf("gagal decode response: %v", err)
	}

	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi requestBody ke JSON: %v", err)
	}

	now := time.Now()
	logResponse := models.LogApi{
		Name:        "Register Invoice",
		Url:         url, // Gunakan "Url", bukan "Endpoint"
		Method:      "POST",
		Header:      fmt.Sprintf("Authorization: Bearer %s", majaToken),
		RequestBody: string(requestJSON), // Pastikan requestJSON sudah dikonversi ke string
		Response:    string(resp.Body()),
		CreatedBy:   clientID, // Pastikan clientID bertipe string, jika *string gunakan *clientID atau helper
		CreatedAt:   &now,
	}

	// Masukkan log ke worker pool
	is.logWorker.EnqueueLog(&logResponse) // Ubah jadi pointer

	vaNumber := invoiceResp.Data.VA
	amountTotal := req.Amount + req.AdminFee
	amountFormatted := helpers.FormatCurrency(int(math.Round(req.Amount)))
	adminFeeFormatted := helpers.FormatCurrency(int(math.Round(req.AdminFee)))
	amountTotalFormatted := helpers.FormatCurrency(int(math.Round(amountTotal)))

	var (
		vaNumberValue     *string
		vaNumberFormatted *string
		urlCCValue        string
		finalVaNumber     string
	)

	if invoiceResp.Data.PaymentMethod == "cc" {
		urlCCValue = vaNumber
	} else {
		vaNumberValue = &vaNumber
		formatted := helpers.Trim(helpers.ChunkSplit(vaNumber, 4, " "))
		vaNumberFormatted = &formatted
		finalVaNumber = vaNumber
	}

	invoice := models.InvoiceRegistration{
		ClientID:        &clientID,
		Name:            req.Name,
		Email:           req.Email,
		Amount:          req.Amount,
		AdminFee:        req.AdminFee,
		ShippingFee:     req.ShippingFee,
		AmountTotal:     &amountTotal,
		VaNumber:        finalVaNumber,
		InvoiceNumber:   invoiceResp.Data.Number,
		PaymentMethod:   invoiceResp.Data.PaymentMethod,
		LastPaymentDate: time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		UrlCC:           urlCCValue,
		Type:            req.Type,
		Version:         req.Version,
		DataInquiry:     req.DataInquiry,
		CreatedBy:       req.CreatedBy,
	}

	// Masukkan ke worker pool agar tidak blocking
	is.worker.EnqueueInvoice(invoice)

	// Format response
	lastPaymentTime, _ := time.Parse(time.RFC3339, invoice.LastPaymentDate)

	return response.ClientInvoiceResponse{
		ClientID:             *invoice.ClientID,
		Name:                 invoice.Name,
		Email:                invoice.Email,
		Amount:               int(invoice.Amount),
		AmountFormatted:      amountFormatted,
		AdminFee:             int(invoice.AdminFee),
		AdminFeeFormatted:    adminFeeFormatted,
		AmountTotal:          int(*invoice.AmountTotal),
		AmountTotalFormatted: amountTotalFormatted,
		InvoiceNumber:        invoice.InvoiceNumber,
		PaymentMethod:        invoice.PaymentMethod,
		CreatedDate:          time.Now().Format("2006-01-02 15:04:05"),
		LastPaymentDate:      &lastPaymentTime,
		Type:                 invoice.Type,
		Version:              invoice.Version,
		DataInquiry:          invoice.DataInquiry,
		VANumber:             vaNumberValue,
		VANumberFormatted:    vaNumberFormatted,
		URLCC:                &urlCCValue,
	}, nil
}

func (is *InvoiceServiceImpl) GetInvoiceByVANumber(vaNumber string) (*models.InvoiceRegistration, error) {
	return is.invRepo.GetInvoiceByVANumber(vaNumber)
}

func (is *InvoiceServiceImpl) UpdateInvoicePaymentCallback(vaNumber, callbackCode, callbackMessage string, createdBy string) error {
	return is.invRepo.UpdateInvoicePaymentCallback(vaNumber, callbackCode, callbackMessage, createdBy)
}

func (is *InvoiceServiceImpl) RegisterInvoiceBtns(req models.InvoiceRegistration) (interface{}, error) {
	clientID := *req.ClientID

	// Ambil token dari Redis atau API
	majaToken, err := utils.GetTokenMajaXBTNS(clientID)
	if err != nil {
		return nil, err
	}

	url := os.Getenv("IDE_MAJAXBTNS_HOST") + "/api/v2/register"

	items := []map[string]interface{}{
		{"description": req.AmountDescription, "qty": 1, "unitPrice": req.Amount, "amount": req.Amount},
		{"description": req.AdminFeeDescription, "qty": 1, "unitPrice": req.AdminFee, "amount": req.AdminFee},
	}

	if req.ShippingFee > 0 {
		items = append(items, map[string]interface{}{
			"description": req.ShippingFeeDescription,
			"qty":         1,
			"unitPrice":   req.ShippingFee,
			"amount":      req.ShippingFee,
		})
	}

	va, err := helpers.GenerateRandomVA(10)
	if err != nil {
		panic(err)
	}

	prefix := os.Getenv("IDE_MAJAXBTNS_KODEBAYAR")

	requestBody := map[string]interface{}{
		"name":       req.Name,
		"email":      req.Email,
		"date":       time.Now().Format("2006-01-02"),
		"attributes": []interface{}{},
		"attribute1": req.Attribute1,
		"attribute2": req.Attribute2,
		"amount":     req.Amount + req.AdminFee + req.ShippingFee,
		"items":      items,
		"va":         prefix + va,
	}

	resp, err := httpClient.R().
		SetHeader("Authorization", "Bearer "+majaToken).
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		Post(url)

	if err != nil {
		return nil, fmt.Errorf("request gagal: %v", err)
	}

	if resp != nil && resp.RawResponse != nil {
		defer resp.RawResponse.Body.Close()
	}

	if resp.StatusCode() != http.StatusCreated {
		return nil, fmt.Errorf("status code: %d, response: %s", resp.StatusCode(), resp.String())
	}

	// Decode response
	var invoiceResp response.InvoiceResponseFromMaja
	if err := json.Unmarshal(resp.Body(), &invoiceResp); err != nil {
		return nil, fmt.Errorf("gagal decode response: %v", err)
	}

	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("gagal mengonversi requestBody ke JSON: %v", err)
	}

	now := time.Now()
	logResponse := models.LogApi{
		Name:        "Register Invoice",
		Url:         url, // Gunakan "Url", bukan "Endpoint"
		Method:      "POST",
		Header:      fmt.Sprintf("Authorization: Bearer %s", majaToken),
		RequestBody: string(requestJSON), // Pastikan requestJSON sudah dikonversi ke string
		Response:    string(resp.Body()),
		CreatedBy:   clientID, // Pastikan clientID bertipe string, jika *string gunakan *clientID atau helper
		CreatedAt:   &now,
	}

	// Masukkan log ke worker pool
	is.logWorker.EnqueueLog(&logResponse) // Ubah jadi pointer

	vaNumber := invoiceResp.Data.VA
	amountTotal := req.Amount + req.AdminFee
	amountFormatted := helpers.FormatCurrency(int(math.Round(req.Amount)))
	adminFeeFormatted := helpers.FormatCurrency(int(math.Round(req.AdminFee)))
	amountTotalFormatted := helpers.FormatCurrency(int(math.Round(amountTotal)))

	var (
		vaNumberValue     *string
		vaNumberFormatted *string
		urlCCValue        string
		finalVaNumber     string
	)

	if invoiceResp.Data.PaymentMethod == "cc" {
		urlCCValue = vaNumber
	} else {
		value := "711117" + vaNumber
		vaNumberValue = &value

		formatted := helpers.Trim(helpers.ChunkSplit(value, 4, " "))
		vaNumberFormatted = &formatted
		finalVaNumber = value
	}

	invoice := models.InvoiceRegistration{
		ClientID:        &clientID,
		Name:            req.Name,
		Email:           req.Email,
		Amount:          req.Amount,
		AdminFee:        req.AdminFee,
		ShippingFee:     req.ShippingFee,
		AmountTotal:     &amountTotal,
		VaNumber:        finalVaNumber,
		InvoiceNumber:   invoiceResp.Data.Number,
		PaymentMethod:   invoiceResp.Data.PaymentMethod,
		LastPaymentDate: time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		UrlCC:           urlCCValue,
		Type:            req.Type,
		Version:         req.Version,
		DataInquiry:     req.DataInquiry,
		CreatedBy:       req.CreatedBy,
	}

	// Masukkan ke worker pool agar tidak blocking
	is.worker.EnqueueInvoice(invoice)

	// Format response
	lastPaymentTime, _ := time.Parse(time.RFC3339, invoice.LastPaymentDate)

	return response.ClientInvoiceResponse{
		ClientID:             *invoice.ClientID,
		Name:                 invoice.Name,
		Email:                invoice.Email,
		Amount:               int(invoice.Amount),
		AmountFormatted:      amountFormatted,
		AdminFee:             int(invoice.AdminFee),
		AdminFeeFormatted:    adminFeeFormatted,
		AmountTotal:          int(*invoice.AmountTotal),
		AmountTotalFormatted: amountTotalFormatted,
		InvoiceNumber:        invoice.InvoiceNumber,
		PaymentMethod:        invoice.PaymentMethod,
		CreatedDate:          time.Now().Format("2006-01-02 15:04:05"),
		LastPaymentDate:      &lastPaymentTime,
		Type:                 invoice.Type,
		Version:              invoice.Version,
		DataInquiry:          invoice.DataInquiry,
		VANumber:             vaNumberValue,
		VANumberFormatted:    vaNumberFormatted,
		URLCC:                &urlCCValue,
	}, nil
}
