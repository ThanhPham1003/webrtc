package handlers

import (
	"chat-app-webrtc/dtos"
	"chat-app-webrtc/middlewares"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	log "github.com/sirupsen/logrus"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/ory/viper"
)

type BaseHandler struct {
	Validate *validator.Validate
}

func (b *BaseHandler) GetHTTPCode(code string) int {
	if len(code) < 3 {
		return http.StatusInternalServerError
	}

	switch {
	case strings.HasPrefix(code, "200"):
		return http.StatusOK
	case strings.HasPrefix(code, "400"):
		return http.StatusBadRequest
	case strings.HasPrefix(code, "403"):
		return http.StatusForbidden
	case strings.HasPrefix(code, "404"):
		return http.StatusNotFound
	case strings.HasPrefix(code, "500"):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func (b *BaseHandler) getClaims(c echo.Context) (*jwt.MapClaims, error) {
	k := viper.GetString("KEY_CLAIMS")
	if k == "" {
		k = "user"
	}

	if c.Get(k) == nil {
		return nil, dtos.ErrEmptyClaims
	}

	claims, ok := c.Get(k).(*jwt.MapClaims)
	if !ok {
		return nil, dtos.ErrEmptyClaims
	}

	return claims, nil
}

// TODO update to handle permission in KeyCloak
func (b *BaseHandler) GetUserClaims(c echo.Context) (*middlewares.UserClaims, error) {
	claimsObj, err := b.getClaims(c)
	if err != nil {
		return nil, err
	}

	if claimsObj == nil {
		return nil, dtos.ErrEmptyClaims
	}

	claims := &middlewares.UserClaims{}
	if email, ok := (*claimsObj)["email"].(string); ok {
		claims.Email = email
	}

	return claims, nil
}

// ValidatePermission validates if the current user has the required permission for a feature
// This is a placeholder method that should be overridden in specific handlers
// that have access to the authorization service
func (b *BaseHandler) ValidatePermission(c echo.Context, feature string, permission uint, storeID *uint) (bool, error) {
	// For backward compatibility, return true
	// Individual handlers should implement their own permission checking
	// using the authorization service
	return true, nil
}

// GetUserEmail extracts the user email from the JWT claims
func (b *BaseHandler) GetUserEmail(c echo.Context) (string, error) {
	claims, err := b.GetUserClaims(c)
	if err != nil {
		return "", err
	}

	if claims.Email == "" {
		return "", dtos.ErrEmptyClaims
	}

	return claims.Email, nil
}

// GetUserEmailFromClerk extracts the user email from Clerk JWT claims
func (b *BaseHandler) GetUserEmailFromClerk(c echo.Context) (string, error) {
	// Get email from context that was set by the Clerk middleware
	email, ok := c.Request().Context().Value("user_email").(string)
	if !ok || email == "" {
		return "", dtos.ErrEmptyClaims
	}

	return email, nil
}

func (b *BaseHandler) Error(c echo.Context, errorCode, errorMessage string) error {
	res := &dtos.BaseResponse[any]{}
	res.Meta = dtos.GetMeta(c, errorCode)
	res.Meta.Message = errorMessage
	return res.JSON(c)
}

func (b *BaseHandler) Success(c echo.Context, data any, page *dtos.Pagination) error {
	res := &dtos.BaseResponse[any]{}
	res.Meta = dtos.GetMeta(c, dtos.Success)
	if page != nil {
		res.Meta.Page = page.Page
		res.Meta.PageSize = page.PageSize
		res.Meta.Total = page.Total
	}
	res.Data = data
	return res.JSON(c)
}

func (b *BaseHandler) BindAndValidate(c echo.Context, i interface{}) error {
	if err := c.Bind(i); err != nil {
		return err
	}

	if b.Validate == nil {
		log.Warnf("validator is not initialized")
		return nil
	}

	// Get the value to validate - if it's a pointer, dereference it
	valueToValidate := i
	if reflect.TypeOf(i).Kind() == reflect.Ptr {
		valueToValidate = reflect.ValueOf(i).Elem().Interface()
	}

	if err := b.Validate.Struct(valueToValidate); err != nil {
		return err
	}
	return nil
}

// ParsePagination parses pagination from query params.
func (b *BaseHandler) ParsePagination(c echo.Context, defaultPageSize int) dtos.PaginationRequest {
	page := 1
	pageSize := defaultPageSize

	if pageParam := c.QueryParam("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeParam := c.QueryParam("pageSize"); pageSizeParam != "" {
		if ps, err := strconv.Atoi(pageSizeParam); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	return dtos.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	}
}

func (b *BaseHandler) ParseSearchRequest(c echo.Context, defaultPageSize int) (*dtos.SearchRequest, error) {
	filter, err := b.ParseFilter(c)
	if err != nil {
		return nil, err
	}

	return &dtos.SearchRequest{
		PaginationRequest: b.ParsePagination(c, defaultPageSize),
		Filter:            filter,
		Sort:              b.ParseSort(c),
	}, nil
}

func (b *BaseHandler) ParseSort(c echo.Context) *dtos.SortFields {
	var sortFields dtos.SortFields
	if sortParam := c.QueryParam("sort"); sortParam != "" {
		for _, sort := range strings.Split(sortParam, ",") {
			parts := strings.Split(sort, ":")
			if len(parts) == 2 {
				order := strings.ToUpper(parts[1])
				if order == string(dtos.ASC) || order == string(dtos.DESC) {
					sortFields = append(sortFields, dtos.SortField{
						Field: parts[0],
						Order: dtos.SortOrder(order),
					})
				}
			}
		}
	}

	if len(sortFields) == 0 {
		return nil
	}

	return &sortFields
}

func (b *BaseHandler) ParseFilter(c echo.Context) (*dtos.FilterGroup, error) {
	var filterGroup dtos.FilterGroup
	if filterParam := c.QueryParam("filter"); filterParam != "" {
		if err := json.Unmarshal([]byte(filterParam), &filterGroup); err != nil {
			return nil, errors.New("invalid filter format")
		}

		return &filterGroup, nil
	}
	return nil, nil
}
