package middleware

import (
	apperrors "github.com/aaanger/pr-review-service/pkg/errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func AdminIdentity(adminToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")

		if header == "" {
			apperrors.Response(c, http.StatusUnauthorized, apperrors.NOT_FOUND, "resource not found")
			c.Abort()
			return
		}

		headerParts := strings.Split(header, " ")

		if len(headerParts) != 2 {
			apperrors.Response(c, http.StatusUnauthorized, apperrors.NOT_FOUND, "resource not found")
			c.Abort()
			return
		}

		if headerParts[1] != adminToken {
			apperrors.Response(c, http.StatusUnauthorized, apperrors.NOT_FOUND, "resource not found")
			c.Abort()
			return
		}
		c.Next()
	}
}

func UserOrAdminIdentity(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")

		if header == "" {
			apperrors.Response(c, http.StatusUnauthorized, apperrors.NOT_FOUND, "resource not found")
			c.Abort()
			return
		}

		headerParts := strings.Split(header, " ")

		if len(headerParts) != 2 {
			apperrors.Response(c, http.StatusUnauthorized, apperrors.NOT_FOUND, "resource not found")
			c.Abort()
			return
		}

		if headerParts[1] != token {
			apperrors.Response(c, http.StatusUnauthorized, apperrors.NOT_FOUND, "resource not found")
			c.Abort()
			return
		}
		c.Next()
	}
}
