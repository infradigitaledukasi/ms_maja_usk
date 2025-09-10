package middlewares

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/config"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"github.com/infradigitaledukasi/ms_maja_usk/models"
	"gopkg.in/oauth2.v3/server"
)

func ValidateCredentials(srv *server.Server) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, err := srv.ValidationBearerToken(c.Request)
		var oauthToken models.OauthToken
		authorizationHeader := c.GetHeader("Authorization")
		accessToken := strings.TrimPrefix(authorizationHeader, "Bearer ")
		currentTimestamp := time.Now().UTC()
		if err != nil {
			if err = config.GormDB.Where("expired_timestamp >= ? AND access_token = ?", currentTimestamp, accessToken).
				First(&oauthToken).Error; err != nil {
				response := helpers.FormatResponse(false, "invalid access token", "", helpers.SetEmptyObject())
				c.JSON(http.StatusUnauthorized, response)
				c.Abort()
				return
			}
		}

		environment := strings.ToUpper(os.Getenv("APP_ENV"))
		if environment != "LOCAL" {
			// currentTimestamp := time.Now().UTC()
			ideTimestamp := c.GetHeader("IDE-Timestamp")

			// Parse the string into a time.Time object
			parsedTime, err := time.Parse(time.RFC3339, ideTimestamp)
			if err != nil {
				response := helpers.FormatResponse(false, err.Error(), "", helpers.SetEmptyObject())
				c.JSON(http.StatusBadRequest, response)
				c.Abort()
				return
			}

			duration := int(currentTimestamp.Sub(parsedTime).Minutes())

			//check timestamp
			if duration > 2 {
				response := helpers.FormatResponse(false, "Timestamp sudah kedaluwarsa", "", helpers.SetEmptyObject())
				c.JSON(http.StatusUnauthorized, response)
				c.Abort()
				return
			}

			// check signature
			ideSignature := c.GetHeader("IDE-Signature")
			path := "/" + strings.Split(strings.Split(c.Request.URL.String(), "/api/")[1], "?")[0]
			method := c.Request.Method
			// accessToken := c.Query("access_token")

			body := ""
			if method == "GET" {
				body = ""
			} else {
				contentType := c.GetHeader("Content-Type")
				if strings.HasPrefix(contentType, "multipart/form-data") {
					body = "{}"
				} else {
					bodyBytes, err := ioutil.ReadAll(c.Request.Body)
					if err != nil {
						response := helpers.FormatResponse(false, err.Error(), "", helpers.SetEmptyObject())
						c.JSON(http.StatusInternalServerError, response)
						c.Abort()
						return
					}

					body = string(bodyBytes)
					c.Request.Body = ioutil.NopCloser(strings.NewReader(body))
				}
			}

			//get client secret
			clientID := ""
			clientSecret := ""
			ti, err := helpers.Oauth2Manager.LoadAccessToken(accessToken)
			if err != nil {
				// clientID = oauthToken.ClientId
				clientSecret = oauthToken.ClientSecret
			} else {
				// Get the client ID associated with the access token
				clientID = ti.GetClientID()
				client, err := helpers.ClientStore.GetByID(clientID)
				if err != nil {
					response := helpers.FormatResponse(false, err.Error(), "", helpers.SetEmptyObject())
					c.JSON(http.StatusUnauthorized, response)
					c.Abort()
					return
				}
				clientSecret = client.GetSecret()
			}

			//get payload
			payload := "path=" + path + "&verb=" + method + "&token=Bearer " + accessToken + "&timestamp=" + ideTimestamp +
				"&body=" + body

			//validate signature
			h := hmac.New(sha256.New, []byte(clientSecret))
			h.Write([]byte(payload))
			hashBytes := h.Sum(nil)
			signature := base64.StdEncoding.EncodeToString(hashBytes)

			if signature != ideSignature {
				response := helpers.FormatResponse(false, "Signature tidak sesuai", "", helpers.SetEmptyObject())
				c.JSON(http.StatusUnauthorized, response)
				c.Abort()
				return
			}
		}

		clientID, _ := helpers.GetClientIDFromToken(accessToken)
		c.Set("client_id", &clientID)
		c.Next()
	}
}
