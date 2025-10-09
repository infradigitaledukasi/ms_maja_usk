package controllers

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"github.com/infradigitaledukasi/ms_maja_usk/requests"
	"github.com/infradigitaledukasi/ms_maja_usk/services"
	"github.com/infradigitaledukasi/ms_maja_usk/utils"
)

type PaymentController struct {
	payService     services.PaymentService
	payTypeService services.PaymentTypeService
	invService     services.InvoiceService
}

func NewPaymentController(paymentService services.PaymentService, paymentTypeService services.PaymentTypeService, invoiceService services.InvoiceService) *PaymentController {
	return &PaymentController{
		payService:     paymentService,
		payTypeService: paymentTypeService,
		invService:     invoiceService,
	}
}

func (c *PaymentController) InvoicePayment(ctx *gin.Context) {
	var req requests.InvoicePaymentRequest
	var response helpers.Response

	if err := ctx.ShouldBind(&req); err != nil {
		response = helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	url := os.Getenv("APP_URL") + "/api/maja/payment/notification"
	reqBody, _ := json.Marshal(req)
	invoice, _ := c.invService.GetInvoiceByVANumber(req.VA)

	logParams := &models.LogApi{
		Name:         "IDE Maja Callback Payment Notification",
		Url:          url,
		Method:       "POST",
		Header:       "",
		RequestParam: "",
		RequestBody:  string(reqBody),
		CreatedBy:    *invoice.ClientID,
	}

	_, logErr := utils.SaveLog(logParams)
	if logErr != nil {
		return
	}

	paymentType, _ := c.payTypeService.GetPaymentTypeByDescription(invoice.Type, *invoice.ClientID)

	fullUrl := strings.TrimSpace(paymentType.Domain) + strings.TrimSpace(paymentType.Path) + "?static_token=" + os.Getenv("STATIC_TOKEN_CALLBACK")

	c.invService.UpdateInvoicePaymentCallback(req.VA, req.Code, req.Message, *invoice.ClientID)
	c.payService.PaymentNotification(req.Code, req.Number, fullUrl, paymentType.Method, invoice.Type, *invoice.ClientID, invoice.DataInquiry, req.Message)

	response = helpers.FormatResponse(true, "Berhasil", "", helpers.SetEmptyObject())
	ctx.JSON(http.StatusCreated, response)
}

func (c *PaymentController) InvoicePaymentBtns(ctx *gin.Context) {
	var req requests.InvoicePaymentRequest
	var response helpers.Response

	if err := ctx.ShouldBind(&req); err != nil {
		response = helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	url := os.Getenv("APP_URL") + "/api/majaxbtns/payment/notification"
	reqBody, _ := json.Marshal(req)
	invoice, _ := c.invService.GetInvoiceByVANumber("711117" + req.VA)

	logParams := &models.LogApi{
		Name:         "IDE Maja BTNS Callback Payment Notification",
		Url:          url,
		Method:       "POST",
		Header:       "",
		RequestParam: "",
		RequestBody:  string(reqBody),
		CreatedBy:    *invoice.ClientID,
	}

	_, logErr := utils.SaveLog(logParams)
	if logErr != nil {
		return
	}

	paymentType, _ := c.payTypeService.GetPaymentTypeByDescription(invoice.Type, *invoice.ClientID)

	fullUrl := strings.TrimSpace(paymentType.Domain) + strings.TrimSpace(paymentType.Path) + "?static_token=" + os.Getenv("STATIC_TOKEN_CALLBACK")

	c.invService.UpdateInvoicePaymentCallback(req.VA, req.Code, req.Message, *invoice.ClientID)
	c.payService.PaymentNotification(req.Code, req.Number, fullUrl, paymentType.Method, invoice.Type, *invoice.ClientID, invoice.DataInquiry, req.Message)

	response = helpers.FormatResponse(true, "Berhasil", "", helpers.SetEmptyObject())
	ctx.JSON(http.StatusCreated, response)
}
