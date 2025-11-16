package errors

import "github.com/gin-gonic/gin"

const (
	TEAM_EXISTS           = "TEAM_EXISTS"
	PR_EXISTS             = "PR_EXISTS"
	PR_MERGED             = "PR_MERGED"
	NOT_ASSIGNED          = "NOT_ASSIGNED"
	NO_CANDIDATE          = "NO_CANDIDATE"
	NOT_FOUND             = "NOT_FOUND"
	INVALID_REQUEST_BODY  = "INVALID_REQUEST_BODY"
	INTERNAL_SERVER_ERROR = "INTERNAL_SERVER_ERROR"
)

type errorRes struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Response(c *gin.Context, statusCode int, code, message string) {
	c.JSON(statusCode, gin.H{
		"error": errorRes{
			Code:    code,
			Message: message,
		},
	})
}
