package middleware

import (
	"errors"
	"iot-timescaledb-demo/config"
	"iot-timescaledb-demo/constants"
	"net/http"

	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func HandlePanic() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logrus.Errorf("recovered from panic: %v", r)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
				c.Abort()
			}
		}()
		c.Next()
	}
}

func RateLimiter(lmt *limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := tollbooth.LimitByRequest(lmt, c.Writer, c.Request)
		if err != nil {
			logrus.Errorf("rate limit exceeded: %v", err)
			c.Header("Content-Type", lmt.GetMessageContentType())
			c.String(err.StatusCode, err.Message)
			c.Abort()
		}
		c.Next()
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-SIGNATURE-KEY, x-signature-key")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func validateSignatureKey(c *gin.Context) error {
	signatureKey := c.GetHeader(constants.XSignatureKey)
	if signatureKey != config.Config.SignatureKey {
		return errors.New("invalid signature key")
	}

	return nil
}

func Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		err := validateSignatureKey(ctx)
		if err != nil {
			logrus.Errorf("authentication failed: %v", err)
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			ctx.Abort()
		}
		ctx.Next()
	}
}
