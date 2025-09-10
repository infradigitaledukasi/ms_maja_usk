package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/services"
)

type AuthController struct {
	AuthService services.AuthService
}

func NewAuthController(authService services.AuthService) *AuthController {
	return &AuthController{
		AuthService: authService,
	}
}

func (ac *AuthController) SetupRoutes(router *gin.Engine) {
	oauthRouter := router.Group("/oauth")
	oauthRouter.GET("/credentials", ac.Oauth2GetCredential)
	oauthRouter.GET("/token", ac.Oauth2GetToken)
	oauthRouter.POST("/refresh-token", ac.Oauth2RefreshToken)
}

func (ac *AuthController) Oauth2GetCredential(c *gin.Context) {
	ac.AuthService.Oauth2GetCredential(c)
}

func (ac *AuthController) Oauth2GetToken(c *gin.Context) {
	ac.AuthService.Oauth2GetToken(c)
}

func (ac *AuthController) Oauth2RefreshToken(c *gin.Context) {
	var request struct {
		IDUser       uint   `json:"id_user" binding:"required"`
		RefreshToken string `json:"refresh_token" binding:"required"`
		ClientID     string `json:"client_id" binding:"required"`
		ClientSecret string `json:"client_secret" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		response := helpers.FormatResponse(false, "Data yang dikirim tidak lengkap atau tidak sesuai.", err.Error(), helpers.SetEmptyObject())
		c.JSON(http.StatusBadRequest, response)
		return
	}
	tokenRequest := &http.Request{
		Method: "POST",
		Header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
		Form: url.Values{
			"grant_type":    {"refresh_token"},
			"client_id":     {request.ClientID},
			"client_secret": {request.ClientSecret},
			"refresh_token": {request.RefreshToken},
		},
	}
	tokenResponse := httptest.NewRecorder()
	helpers.Srv.HandleTokenRequest(tokenResponse, tokenRequest)

	if tokenResponse.Code != http.StatusOK {
		response := helpers.FormatResponse(false, "Invalid refresh token", "", helpers.SetEmptyObject())
		c.JSON(tokenResponse.Code, response)
		return
	}

	var token map[string]interface{}
	err := json.NewDecoder(tokenResponse.Body).Decode(&token)
	if err != nil {
		response := helpers.FormatResponse(false, "Failed to decode token response", err.Error(), helpers.SetEmptyObject())
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	response := helpers.FormatResponse(true, "Berhasil mendapatkan token baru", "", token)
	c.JSON(http.StatusOK, response)
}
