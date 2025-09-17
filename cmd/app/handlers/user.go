package handlers

import (
	"chat-app-webrtc/dtos"
	baseHandlers "chat-app-webrtc/handlers"
	"chat-app-webrtc/models"
	"chat-app-webrtc/services"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	baseHandlers.BaseHandler
	validator   *validator.Validate
	userService services.UserService
}

func ProvideUserHandler(validator *validator.Validate, userService services.UserService) *UserHandler {
	return &UserHandler{validator: validator, userService: userService}
}

func (h *UserHandler) Ping(c echo.Context) error {
	return h.Success(c, "pong", nil)
}

func (h *UserHandler) Register(c echo.Context) error {
	ctx := c.Request().Context()
	var userRequest dtos.RegisterRequest
	if err := h.BindAndValidate(c, &userRequest); err != nil {
		return h.Error(c, dtos.InvalidRequest, err.Error())
	}
	user := &models.User{
		UserEmail: userRequest.UserEmail,
		Password:  userRequest.Password,
	}
	err := h.userService.Register(ctx, user)
	if err != nil {
		return h.Error(c, dtos.InternalErr, err.Error())
	}
	return h.Success(c, user, nil)
}
