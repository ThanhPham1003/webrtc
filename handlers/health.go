package handlers

import (
	"chat-app-webrtc/utils/translator"

	"github.com/labstack/echo/v4"
)

type Health struct {
	*BaseHandler
}

func ProvideHealthHandler() *Health {
	return &Health{}
}

func (h *Health) Get(c echo.Context) error {
	message := translator.T(c, "Test.Msg", nil)
	return h.Success(c, message, nil)
}
