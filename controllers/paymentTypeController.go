package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"github.com/infradigitaledukasi/ms_maja_usk/services"
)

type PaymentTypeController struct {
	service services.PaymentTypeService
}

func NewPaymentTypeController(service services.PaymentTypeService) *PaymentTypeController {
	return &PaymentTypeController{service}
}

func (c *PaymentTypeController) SetupRoutes(router *gin.RouterGroup) {
	mobileRouter := router.Group("/maja")
	mobileRouter.POST("/payment-types", c.CreatePaymentType)
	mobileRouter.GET("/payment-types/:id", c.GetPaymentTypeByID)
	mobileRouter.GET("/payment-types", c.GetAllPaymentTypes)
	mobileRouter.PATCH("/payment-types/:id", c.UpdatePaymentType)
	mobileRouter.DELETE("/payment-types/:id", c.DeletePaymentType)
}

func (c *PaymentTypeController) CreatePaymentType(ctx *gin.Context) {
	var paymentType models.PaymentType
	var response helpers.Response

	clientID, exists := ctx.Get("client_id")
	if !exists {
		response = helpers.FormatResponse(false, "Client ID tidak ditemukan di context", "", helpers.SetEmptyObject())
		ctx.JSON(http.StatusUnauthorized, response)
		return
	}

	// Type assertion and conversion
	clientIDPtr, ok := clientID.(*string)
	if !ok {
		response = helpers.FormatResponse(false, "Client ID tidak valid", "", helpers.SetEmptyObject())
		ctx.JSON(http.StatusUnauthorized, response)
		return
	}

	clientIDStr := *clientIDPtr

	paymentType.ClientID = clientIDStr
	paymentType.CreatedBy = clientIDStr

	if err := ctx.ShouldBindJSON(&paymentType); err != nil {
		response = helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}
	if err := c.service.CreatePaymentType(&paymentType); err != nil {
		response = helpers.FormatResponse(false, "Gagal menambahkan tipe pembayaran.", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	response = helpers.FormatResponse(true, "Berhasil menambahkan tipe pembayaran.", "", paymentType)
	ctx.JSON(http.StatusCreated, response)
}

func (c *PaymentTypeController) GetPaymentTypeByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response := helpers.FormatResponse(false, "ID tidak valid", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	paymentType, err := c.service.GetPaymentTypeByID(uint(id))
	if err != nil {
		response := helpers.FormatResponse(false, "PaymentType tidak ditemukan", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusNotFound, response)
		return
	}

	response := helpers.FormatResponse(true, "Berhasil mendapatkan tipe pembayaran.", "", paymentType)
	ctx.JSON(http.StatusOK, response)
}

func (c *PaymentTypeController) GetAllPaymentTypes(ctx *gin.Context) {
	paymentTypes, err := c.service.GetAllPaymentTypes()
	if err != nil {
		response := helpers.FormatResponse(false, "Gagal mendapatkan daftar PaymentTypes", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	response := helpers.FormatResponse(true, "Berhasil mendapatkan daftar tipe pembayaran.", "", paymentTypes)
	ctx.JSON(http.StatusOK, response)
}

func (c *PaymentTypeController) UpdatePaymentType(ctx *gin.Context) {
	var paymentType models.PaymentType
	var response helpers.Response

	clientID, exists := ctx.Get("client_id")
	if !exists {
		response = helpers.FormatResponse(false, "Client ID tidak ditemukan di context", "", helpers.SetEmptyObject())
		ctx.JSON(http.StatusUnauthorized, response)
		return
	}

	// Type assertion and conversion to string
	clientIDStr, ok := clientID.(string)
	if !ok {
		response = helpers.FormatResponse(false, "Client ID tidak valid", "", helpers.SetEmptyObject())
		ctx.JSON(http.StatusUnauthorized, response)
		return
	}

	paymentType.ClientID = clientIDStr
	paymentType.CreatedBy = clientIDStr

	if err := ctx.ShouldBindJSON(&paymentType); err != nil {
		response := helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	if err := c.service.UpdatePaymentType(&paymentType); err != nil {
		response := helpers.FormatResponse(false, "Gagal memperbarui tipe pembayaran.", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	response = helpers.FormatResponse(true, "Berhasil memperbarui tipe pembayaran.", "", paymentType)
	ctx.JSON(http.StatusOK, response)
}

func (c *PaymentTypeController) DeletePaymentType(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response := helpers.FormatResponse(false, "ID tidak valid", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	if err := c.service.DeletePaymentType(uint(id)); err != nil {
		response := helpers.FormatResponse(false, "Gagal menghapus tipe pembayaran.", err.Error(), helpers.SetEmptyObject())
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	response := helpers.FormatResponse(true, "Berhasil menghapus tipe pembayaran.", "", helpers.SetEmptyObject())
	ctx.JSON(http.StatusNoContent, response)
}
