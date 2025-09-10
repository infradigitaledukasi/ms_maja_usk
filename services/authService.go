package services

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/repositories"
	"gopkg.in/oauth2.v3/models"
)

type AuthService interface {
	Oauth2GetCredential(c *gin.Context)
	Oauth2GetToken(c *gin.Context)
}

type AuthServiceImpl struct {
	authRepo repositories.AuthRepository
}

func NewAuthService(authRepo repositories.AuthRepository) AuthService {
	return &AuthServiceImpl{
		authRepo: authRepo,
	}
}

func (as *AuthServiceImpl) Oauth2GetCredential(c *gin.Context) {
	clientId := uuid.New().String()[:36]
	clientSecret := uuid.New().String()[:36]

	clientInfo := &models.Client{
		ID:     clientId,
		Secret: clientSecret,
	}

	err := helpers.ClientStore.Create(clientInfo)
	if err != nil {
		fmt.Println(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create client"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"CLIENT_ID":     clientId,
		"CLIENT_SECRET": clientSecret,
	})
}

func (as *AuthServiceImpl) Oauth2GetToken(c *gin.Context) {
	helpers.Srv.HandleTokenRequest(c.Writer, c.Request)
}
