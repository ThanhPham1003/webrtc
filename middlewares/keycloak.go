package middlewares

import (
	"context"
	"github.com/Nerzal/gocloak/v13"
	"github.com/labstack/echo/v4"
	"github.com/ory/viper"
	"net/http"
)

type KeyCloakClient struct {
	KC    *gocloak.GoCloak
	Realm string
}

func (client *KeyCloakClient) KeyCloakMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {

		return func(c echo.Context) error {
			token := c.Request().Header.Get("Authorization")
			if token == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Missing token"})
			}

			token = token[7:] // Remove "Bearer " prefix

			_, claims, err := client.KC.DecodeAccessToken(context.Background(), token, client.Realm)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
			}

			c.Set(viper.GetString("KEY_CLAIMS"), claims)
			return next(c)
		}
	}
}
