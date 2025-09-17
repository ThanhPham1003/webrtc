package dtos

import (
	"fmt"
	"strings"
)

type SortOrder string

const (
	ASC  SortOrder = "ASC"
	DESC SortOrder = "DESC"
)

type SortField struct {
	Field string    `json:"field"` // e.g. "createdAt"
	Order SortOrder `json:"order"` // "asc" or "desc"
}

type SortFields []SortField

func (sorts SortFields) BuildOrderClause(allowedFields map[string]FieldInfo) string {
	var clauses []string

	for _, s := range sorts {
		// Sanitize field
		if allowedFields[s.Field].Column == "" {
			continue
		}

		// Validate direction
		direction := ASC
		if strings.EqualFold(string(DESC), string(s.Order)) {
			direction = DESC
		}

		clauses = append(clauses, fmt.Sprintf("%s %s", allowedFields[s.Field].Column, direction))
	}

	if len(clauses) == 0 {
		return ""
	}

	return strings.Join(clauses, ", ")
}
