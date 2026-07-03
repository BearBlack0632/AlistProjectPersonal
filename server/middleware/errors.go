package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type SuccessResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func RespondError(c *gin.Context, status int, message string) {
	c.JSON(status, ErrorResponse{
		Code:    status,
		Message: message,
	})
}

func RespondSuccess(c *gin.Context, data interface{}) {
	RespondJSON(c, http.StatusOK, SuccessResponse{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func RespondCreated(c *gin.Context, data interface{}) {
	RespondJSON(c, http.StatusCreated, SuccessResponse{
		Code:    0,
		Message: "created",
		Data:    data,
	})
}

func RespondNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// RespondJSON writes a JSON response using the standard encoding/json library.
// This avoids goccy/go-json's reflection issues with time.Time (unexported fields).
func RespondJSON(c *gin.Context, status int, data interface{}) {
	c.Status(status)
	c.Header("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(c.Writer)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(data); err != nil {
		_ = c.Error(err)
	}
}

// BindJSON decodes the request body using the standard encoding/json library,
// avoiding goccy/go-json's reflection panic on structs with time.Time fields.
func BindJSON(c *gin.Context, dst interface{}) error {
	if c.Request.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	return json.NewDecoder(c.Request.Body).Decode(dst)
}
