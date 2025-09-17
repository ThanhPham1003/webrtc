package middlewares

import (
	"crypto/subtle"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/ory/viper"
)

func BasicAuthMiddleware() echo.MiddlewareFunc {
	return middleware.BasicAuth(func(username, password string, c echo.Context) (bool, error) {
		if subtle.ConstantTimeCompare([]byte(username), []byte(viper.GetString("BASIC_AUTH_USER"))) == 1 &&
			subtle.ConstantTimeCompare([]byte(password), []byte(viper.GetString("BASIC_AUTH_SECRET"))) == 1 {
			return true, nil
		}
		return false, nil
	})
}
