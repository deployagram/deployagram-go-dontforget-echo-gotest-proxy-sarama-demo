package dontforget

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// NewHandler serves the consumer's health endpoint, GET /DontForget/health, with Echo.
func NewHandler() http.Handler {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.GET("/DontForget/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	return e
}
