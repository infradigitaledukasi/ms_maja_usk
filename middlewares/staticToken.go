package middlewares

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"gopkg.in/oauth2.v3/server"
)

func ValidateStaticToken(srv *server.Server) gin.HandlerFunc {
	return func(c *gin.Context) {
		staticToken := c.Query("static_token")

		if staticToken != string(os.Getenv("STATIC_TOKEN")) {
			response := helpers.FormatResponse(false, "invalid access tokens", "", helpers.SetEmptyObject())
			c.JSON(http.StatusUnauthorized, response)
			c.Abort()
			return
		}

		c.Next()
	}
}
