package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// APIError is the JSON shape returned to clients on failure.
type APIError struct {
	Message string `json:"message"`
}

// HTTPErrorHandler replaces Echo's default error handler so every error,
// whether an *echo.HTTPError or a plain error bubbled up from a handler,
// is rendered consistently and logged once.
func HTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	code := http.StatusInternalServerError
	message := "internal server error"

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		if msg, ok := he.Message.(string); ok {
			message = msg
		}
	}

	c.Logger().Error(err)

	if respErr := c.JSON(code, APIError{Message: message}); respErr != nil {
		c.Logger().Error(respErr)
	}
}
