package services

import (
	"regexp"

	"github.com/ory/viper"
)

type BaseService struct{}

func (b *BaseService) isValidPhone(phone string) bool {
	pattern := viper.GetString("WHITE_LIST_REGEX_PHONE")
	if match, err := regexp.MatchString(pattern, phone); !match || err != nil {
		return false
	}
	return true
}
