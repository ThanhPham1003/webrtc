package dtos

import (
	"fmt"
	"net/http"
	"strings"

	"chat-app-webrtc/utils/translator"

	"github.com/labstack/echo/v4"
)

type BaseResponse[T any] struct {
	Meta Meta `json:"meta"`
	Data T    `json:"data"`
}

func (b *BaseResponse[T]) JSON(ctx echo.Context) error {
	return ctx.JSON(b.Meta.HttpCode(), b)
}

type Meta struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"page_size,omitempty"`
	Total    int64  `json:"total,omitempty"`
}

func (m *Meta) HttpCode() int {
	const (
		lengthHTTPCode = 3
	)
	if len(m.Code) < lengthHTTPCode {
		return http.StatusInternalServerError
	}

	switch {
	case strings.HasPrefix(m.Code, "200"):
		return http.StatusOK
	case strings.HasPrefix(m.Code, "400"):
		return http.StatusBadRequest
	case strings.HasPrefix(m.Code, "403"):
		return http.StatusForbidden
	case strings.HasPrefix(m.Code, "404"):
		return http.StatusNotFound
	case strings.HasPrefix(m.Code, "500"):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

const (
	Success        = "200"
	BadRequest     = "400"
	Unauthorized   = "401"
	InvalidRequest = "422"
	InternalErr    = "500"
)

func GetMeta(c echo.Context, code string) Meta {
	return Meta{
		Code:    code,
		Message: translator.T(c, fmt.Sprintf("Code_%s", code), nil),
	}
}

func GetMetaPaging(c echo.Context, code string, pagination *Pagination) Meta {
	return Meta{
		Code:     code,
		Message:  translator.T(c, fmt.Sprintf("Code_%s", code), nil),
		PageSize: pagination.PageSize,
		Page:     pagination.Page,
		Total:    pagination.Total,
	}
}

func GetMetaWithParam(c echo.Context, code string, param map[string]any) *Meta {
	return &Meta{
		Code:    code,
		Message: translator.T(c, fmt.Sprintf("Code_%s", code), param),
	}
}
