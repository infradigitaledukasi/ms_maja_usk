package middlewares

import (
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/infradigitaledukasi/ms_maja_usk/helpers"
	"golang.org/x/time/rate"
)

var userLimiters map[string]*rate.Limiter
var mutex sync.Mutex

func init() {
	userLimiters = make(map[string]*rate.Limiter)
}

func getUserLimiter(deviceCode string) *rate.Limiter {
	mutex.Lock()
	defer mutex.Unlock()

	limiter, ok := userLimiters[deviceCode]
	rateLimit, _ := strconv.Atoi(os.Getenv("THROTTLE_RATE"))
	burstLimit, _ := strconv.Atoi(os.Getenv("THROTTLE_BURST"))
	if !ok {
		limiter = rate.NewLimiter(rate.Limit(rateLimit), burstLimit) // Adjust rate and burst size as needed
		userLimiters[deviceCode] = limiter
	}
	return limiter
}

func RateLimitMiddleware(c *gin.Context) {
	identifier := c.GetHeader("Device-Code")

	//check if device-code exist
	if identifier == "" {
		identifier = c.ClientIP() //use IP instead
	}
	// userIP := c.ClientIP() // Extract IP address, ignoring any errors

	limiter := getUserLimiter(identifier)
	if allow := limiter.Allow(); !allow {
		response := helpers.FormatResponse(false, "Silahkan dicoba kembali karena kendala jaringan", "", helpers.SetEmptyObject())
		c.JSON(http.StatusTooManyRequests, response)
		c.Abort()
	}

	// Call the next handler in the chain
	c.Next()
}
