package translator

import (
	"chat-app-webrtc/middlewares"

	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func T(c echo.Context, messageKey string, param map[string]any) string {
	msg := &i18n.Message{
		ID: messageKey,
	}
	// TODO Check c.Get
	lz, ok := c.Get(middlewares.LocalizerContext).(*i18n.Localizer)
	if !ok {
		return messageKey
	}
	str, err := lz.Localize(&i18n.LocalizeConfig{
		DefaultMessage: msg,
		TemplateData:   param,
	})
	if err != nil {
		return messageKey
	}
	return str
}
