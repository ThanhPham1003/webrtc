package routes

import (
	"bytes"
	"io"

	"chat-app-webrtc/cmd/app/handlers"
	"chat-app-webrtc/middlewares"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/ory/viper"
	"github.com/sirupsen/logrus"
)

func logBodyMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		data, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		c.Request().Body = io.NopCloser(bytes.NewReader(data))
		c.Set("log_body", string(data))
		return next(c)
	}
}

func Router(appHandler *handlers.UserHandler) *echo.Echo {

	middlewares.LoadMessageFile(viper.GetString("LANGUAGE_CONFIG"))

	r := echo.New()
	r.Use(logBodyMiddleware)
	r.Use(middleware.RequestID())
	r.Use(middleware.Recover())
	r.Use(middlewares.I18n())
	r.Use(middlewares.CORS())
	r.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:       true,
		LogStatus:    true,
		LogLatency:   true,
		LogRequestID: true,
		LogUserAgent: true,
		LogMethod:    true,
		LogRemoteIP:  true,
		LogValuesFunc: func(c echo.Context, values middleware.RequestLoggerValues) error {
			//userLoginInfo := ""
			//if len(c.Request().Header["Authorization"]) > 0 {
			//	tmp := strings.Split(c.Request().Header["Authorization"][0], ".")
			//	if len(tmp) == 3 {
			//		sDesc, _ := base64.RawStdEncoding.DecodeString(tmp[1])
			//		userLoginInfo = string(sDesc)
			//	}
			//}
			//body := c.Get("log_body")
			//query := echo.Map{}
			//_ = (&echo.DefaultBinder{}).BindQueryParams(c, &query)
			//jsonQueryStr, _ := json.Marshal(query)
			//param := echo.Map{}
			//_ = (&echo.DefaultBinder{}).BindPathParams(c, &param)
			//jsonParamStr, _ := json.Marshal(param)

			logrus.WithFields(logrus.Fields{
				"uri":     values.URI,
				"ip":      values.RemoteIP,
				"status":  values.Status,
				"latency": values.Latency,
				"method":  values.Method,
				//"user_login": userLoginInfo,
				//"payload":    body,
				//"query":      string(jsonQueryStr),
				//"path_param": string(jsonParamStr),
			}).Info("Request")

			return nil
		},
	}))

	// Public routes
	publicGroup := r.Group("chat/v1")
	publicGroup.GET("/ping", appHandler.Ping)

	// Protected routes (require basic auth)
	protectedGroup := r.Group("chat/v1")
	protectedGroup.Use(middlewares.BasicAuthMiddleware())
	protectedGroup.POST("/register", appHandler.Register)

	return r
}
