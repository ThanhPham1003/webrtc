package dtos

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

type FieldInfo struct {
	Column string
	Type   reflect.Type
}

type FilterCondition string
type FilterLogic string

const (
	EQ   FilterCondition = "eq"
	NE   FilterCondition = "ne"
	LT   FilterCondition = "lt"
	LTE  FilterCondition = "lte"
	GT   FilterCondition = "gt"
	GTE  FilterCondition = "gte"
	LIKE FilterCondition = "like"
	IN   FilterCondition = "in"

	// CONTAINS is a custom condition that checks if a string contains another string
	CONTAINS FilterCondition = "contains"

	AND FilterLogic = "and"
	OR  FilterLogic = "or"
)

type Filter struct {
	Field     string          `json:"field"`
	Condition FilterCondition `json:"condition"`
	Value     interface{}     `json:"value"`
}

type FilterGroup struct {
	Logic   FilterLogic   `json:"logic"`   // "and" / "or"
	Filters []interface{} `json:"filters"` // Can contain Filter or FilterGroup
}

func (group *FilterGroup) BuildWhereClause(allowedFields map[string]FieldInfo) (string, []interface{}) {
	var clauses []string
	var args []interface{}

	if group.Logic == "" {
		group.Logic = AND
	}

	for _, raw := range group.Filters {
		switch v := raw.(type) {
		case map[string]interface{}:
			if _, ok := v["filters"]; ok {
				// Nested group
				subGroup := parseGroup(v)
				subClause, subArgs := subGroup.BuildWhereClause(allowedFields)
				if subClause != "" {
					clauses = append(clauses, fmt.Sprintf("(%s)", subClause))
					args = append(args, subArgs...)
				}
			} else {
				// Single filter
				filter := parseFilter(v)
				fieldInfo, exists := allowedFields[filter.Field]
				if !exists || fieldInfo.Column == "" {
					continue
				}
				op := map[FilterCondition]string{
					EQ: "=", NE: "<>", LT: "<", LTE: "<=", GT: ">", GTE: ">=",
					LIKE: "LIKE", IN: "IN", CONTAINS: "LIKE",
				}[filter.Condition]

				if op == "" {
					continue
				}

				if filter.Condition == IN {
					placeholders := "?"
					switch vv := filter.Value.(type) {
					case []interface{}:
						placeholders = strings.TrimRight(strings.Repeat("?,", len(vv)), ",")
						convertedValues := make([]interface{}, len(vv))
						for i, val := range vv {
							convertedValues[i] = convertValue(val, fieldInfo.Type)
						}
						args = append(args, convertedValues...)
					default:
						args = append(args, convertValue(filter.Value, fieldInfo.Type))
					}
					clauses = append(clauses, fmt.Sprintf("%s IN (%s)", fieldInfo.Column, placeholders))
				} else if filter.Condition == CONTAINS {
					clauses = append(clauses, fmt.Sprintf("%s %s CONCAT('%%', ?, '%%')", fieldInfo.Column, op))
					args = append(args, convertValue(filter.Value, fieldInfo.Type))
				} else {
					clauses = append(clauses, fmt.Sprintf("%s %s ?", fieldInfo.Column, op))
					args = append(args, convertValue(filter.Value, fieldInfo.Type))
				}
			}
		}
	}

	joiner := " AND "
	if group.Logic == OR {
		joiner = " OR "
	}

	return strings.Join(clauses, joiner), args
}

func parseGroup(data map[string]interface{}) FilterGroup {
	b, _ := json.Marshal(data)
	var group FilterGroup
	_ = json.Unmarshal(b, &group)
	return group
}

func parseFilter(data map[string]interface{}) Filter {
	b, _ := json.Marshal(data)
	var f Filter
	_ = json.Unmarshal(b, &f)
	return f
}

func convertValue(value interface{}, fieldType reflect.Type) interface{} {
	if fieldType.Kind() == reflect.Ptr {
		fieldType = fieldType.Elem()
	}

	if fieldType != reflect.TypeOf(false) {
		return value
	}

	switch v := value.(type) {
	case bool:
		return v
	case string:
		if strings.EqualFold(v, "true") || strings.EqualFold(v, "T") || v == "1" {
			return true
		}
		return false
	case int, int64:
		return v != 0
	case float64:
		return v != 0
	default:
		return value
	}
}
