package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"github.com/infradigitaledukasi/ms_maja_usk/services"
)

type InvoiceController struct {
	invService         services.InvoiceService
	paymentTypeService services.PaymentTypeService
}

// SetupRoutes sets up the routes for the InvoiceController.
func (ctrl *InvoiceController) SetupRoutes(router *gin.RouterGroup) {
	mobileRouter := router.Group("/maja")
	mobileRouter.POST("/invoice/registration", ctrl.InvoiceRegistration)

	mobileBtnsRouter := router.Group("/majaxbtns")
	mobileBtnsRouter.POST("/invoice/registration", ctrl.InvoiceRegistrationBtns)
}

func NewInvoiceController(invoiceService services.InvoiceService, paymentTypeService services.PaymentTypeService) *InvoiceController {
	return &InvoiceController{
		invService:         invoiceService,
		paymentTypeService: paymentTypeService,
	}
}

func (ctrl *InvoiceController) InvoiceRegistration(c *gin.Context) {
	var req models.InvoiceRegistration
	var response helpers.Response

	if err := c.ShouldBind(&req); err != nil {
		response = helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai", err.Error(), helpers.SetEmptyObject())
		c.JSON(http.StatusBadRequest, response)
		return
	}

	// Fetching Client ID from context
	clientID, exists := c.Get("client_id")
	if !exists {
		response = helpers.FormatResponse(false, "Client ID tidak ditemukan di context", "", helpers.SetEmptyObject())
		c.JSON(http.StatusUnauthorized, response)
		return
	}

	// Type assertion and conversion
	clientIDPtr, ok := clientID.(*string)
	if !ok {
		response = helpers.FormatResponse(false, "Client ID tidak valid", "", helpers.SetEmptyObject())
		c.JSON(http.StatusUnauthorized, response)
		return
	}

	clientIDStr := *clientIDPtr

	req.ClientID = &clientIDStr
	req.CreatedBy = clientIDStr

	paymentType, err := ctrl.paymentTypeService.GetPaymentTypeByDescription(req.Type, clientIDStr)
	if err != nil {
		response = helpers.FormatResponse(false, "Type tidak ditemukan: "+err.Error(), "", helpers.SetEmptyObject())
		c.JSON(http.StatusBadRequest, response)
		return
	}

	if paymentType == nil {
		response = helpers.FormatResponse(false, "Type tidak ditemukan", "", helpers.SetEmptyObject())
		c.JSON(http.StatusNotFound, response)
		return
	}

	// Call the service to handle the business logic
	invResponse, err := ctrl.invService.RegisterInvoice(req)
	if err != nil {
		response = helpers.FormatResponse(false, "Terjadi kesalahan: "+err.Error(), "", helpers.SetEmptyObject())
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	response = helpers.FormatResponse(true, "Berhasil membuat pendaftaran invoice", "", invResponse)
	c.JSON(http.StatusCreated, response)
}

func (ctrl *InvoiceController) InvoiceRegistrationBtns(c *gin.Context) {
	var req models.InvoiceRegistration
	var response helpers.Response

	if err := c.ShouldBind(&req); err != nil {
		response = helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai", err.Error(), helpers.SetEmptyObject())
		c.JSON(http.StatusBadRequest, response)
		return
	}

	// Fetching Client ID from context
	clientID, exists := c.Get("client_id")
	if !exists {
		response = helpers.FormatResponse(false, "Client ID tidak ditemukan di context", "", helpers.SetEmptyObject())
		c.JSON(http.StatusUnauthorized, response)
		return
	}

	// Type assertion and conversion
	clientIDPtr, ok := clientID.(*string)
	if !ok {
		response = helpers.FormatResponse(false, "Client ID tidak valid", "", helpers.SetEmptyObject())
		c.JSON(http.StatusUnauthorized, response)
		return
	}

	clientIDStr := *clientIDPtr

	req.ClientID = &clientIDStr
	req.CreatedBy = clientIDStr

	paymentType, err := ctrl.paymentTypeService.GetPaymentTypeByDescription(req.Type, clientIDStr)
	if err != nil {
		response = helpers.FormatResponse(false, "Type tidak ditemukan: "+err.Error(), "", helpers.SetEmptyObject())
		c.JSON(http.StatusBadRequest, response)
		return
	}

	if paymentType == nil {
		response = helpers.FormatResponse(false, "Type tidak ditemukan", "", helpers.SetEmptyObject())
		c.JSON(http.StatusNotFound, response)
		return
	}

	// Call the service to handle the business logic
	invResponse, err := ctrl.invService.RegisterInvoiceBtns(req)
	if err != nil {
		response = helpers.FormatResponse(false, "Terjadi kesalahan: "+err.Error(), "", helpers.SetEmptyObject())
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	response = helpers.FormatResponse(true, "Berhasil membuat pendaftaran invoice", "", invResponse)
	c.JSON(http.StatusCreated, response)
}
