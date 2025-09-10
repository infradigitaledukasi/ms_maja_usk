package controllers

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
)

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (dc *Controller) SetupRoutes(router *gin.RouterGroup) {
	router.GET("/ping", dc.Ping)
}

func (fc *Controller) Ping(c *gin.Context) {
	response := helpers.FormatResponse(true, "Koneksi Berhasil", "", helpers.SetEmptyObject())
	c.JSON(http.StatusOK, response)
}

func (dc *Controller) Homepage(c *gin.Context) {
	tmpl := template.Must(template.ParseFiles("templates/homepage.html"))
	tmpl.Execute(c.Writer, nil)
}
