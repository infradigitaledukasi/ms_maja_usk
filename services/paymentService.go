package services

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"github.com/infradigitaledukasi/ms_maja_usk/utils"
)

type PaymentService interface {
	PaymentNotification(code string, number string, url string, method string, paymentType string, clientID string, dataInquiry interface{}, message string) error
}

type PaymentServiceImpl struct{}

func NewPaymentService() PaymentService {
	return &PaymentServiceImpl{}
}

func (is *PaymentServiceImpl) PaymentNotification(code string, number string, url string, method string, paymentType string, clientID string, dataInquiry interface{}, message string) error {
	var apiResponse helpers.Response
	requestBody := map[string]interface{}{
		"partner_invoice_number":             number,
		"partner_payment_status":             code,
		"partner_payment_status_description": message,
	}

	if dataInquiry != nil || dataInquiry != "" {
		requestBody["data_inquiry"] = dataInquiry
	}

	jsonValue, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	logParams := &models.LogApi{
		Name:         "IDE MAJA " + paymentType + " Push Payment Notification",
		Url:          url,
		Method:       method,
		Header:       "",
		RequestParam: "",
		RequestBody:  string(jsonValue),
		CreatedBy:    clientID,
	}

	logID, err := utils.SaveLog(logParams)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(jsonValue))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	if err != nil {
		return err
	}

	responseJSON, err := json.Marshal(apiResponse)
	if err != nil {
		return err
	}

	updateLogParams := &models.LogApi{
		ID:        logID,
		Response:  string(responseJSON),
		UpdatedBy: &clientID,
	}

	if err := utils.UpdateLog(updateLogParams); err != nil {
		return err
	}

	return nil
}
