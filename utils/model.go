package utils

import (
	"chat-app-webrtc/dtos"
	"chat-app-webrtc/repositories/db"
	"reflect"
	"strings"
	"sync"
)

var (
	// Global cache for all model field mappings
	modelFieldsCache = make(map[string]map[string]dtos.FieldInfo)
	// Mutex to protect the cache during initialization
	cacheMutex sync.RWMutex
	// Track which models have been initialized
	initializedModels = make(map[string]bool)
)

// GetCachedFields returns cached field mappings for any model that embeds db.BaseModel
// It automatically extracts and caches field mappings on first call for each model type
func GetCachedFields(model interface{}) map[string]dtos.FieldInfo {
	modelType := reflect.TypeOf(model).String()

	// Fast path: check if already cached (read lock)
	cacheMutex.RLock()
	if fields, exists := modelFieldsCache[modelType]; exists {
		cacheMutex.RUnlock()
		// Return a copy to prevent external modifications
		result := make(map[string]dtos.FieldInfo, len(fields))
		for k, v := range fields {
			result[k] = v
		}
		return result
	}
	cacheMutex.RUnlock()

	// Slow path: initialize cache (write lock)
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	// Double-check pattern: another goroutine might have initialized it
	if fields, exists := modelFieldsCache[modelType]; exists {
		// Return a copy to prevent external modifications
		result := make(map[string]dtos.FieldInfo, len(fields))
		for k, v := range fields {
			result[k] = v
		}
		return result
	}

	// Initialize cache for this model type
	fields := make(map[string]dtos.FieldInfo)

	// Get base model fields (if the model embeds db.BaseModel)
	if baseModel, ok := getBaseModel(model); ok {
		baseFields := baseModel.GetFields()
		for k, v := range baseFields {
			fields[k] = v
		}
	}

	// Extract model-specific fields using reflection
	modelFields := ExtractFieldMappings(model)
	for jsonField, fieldInfo := range modelFields {
		fields[jsonField] = fieldInfo
	}

	// Store in cache
	modelFieldsCache[modelType] = fields
	initializedModels[modelType] = true

	// Return a copy to prevent external modifications
	result := make(map[string]dtos.FieldInfo, len(fields))
	for k, v := range fields {
		result[k] = v
	}
	return result
}

// getBaseModel attempts to extract the BaseModel from the given model
// This handles the case where the model embeds db.BaseModel
func getBaseModel(model interface{}) (db.BaseModel, bool) {
	modelValue := reflect.ValueOf(model)
	modelType := reflect.TypeOf(model)

	// Handle pointer types
	if modelType.Kind() == reflect.Ptr {
		if modelValue.IsNil() {
			return db.BaseModel{}, false
		}
		modelValue = modelValue.Elem()
		modelType = modelType.Elem()
	}

	// Look for embedded BaseModel field
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)
		if field.Type == reflect.TypeOf(db.BaseModel{}) {
			if modelValue.IsValid() && modelValue.Field(i).CanInterface() {
				baseModel := modelValue.Field(i).Interface().(db.BaseModel)
				return baseModel, true
			}
		}
	}

	return db.BaseModel{}, false
}

// ClearFieldCache clears the entire field cache (useful for testing)
func ClearFieldCache() {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	modelFieldsCache = make(map[string]map[string]dtos.FieldInfo)
	initializedModels = make(map[string]bool)
}

// GetFieldCacheStats returns statistics about the field cache
func GetFieldCacheStats() map[string]interface{} {
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	stats := make(map[string]interface{})
	stats["cached_models"] = len(modelFieldsCache)
	stats["model_types"] = make([]string, 0, len(modelFieldsCache))

	for modelType := range modelFieldsCache {
		stats["model_types"] = append(stats["model_types"].([]string), modelType)
	}

	return stats
}

// ExtractFieldMappings uses reflection to extract JSON to database column mappings
// from struct tags, making field mapping automatic and maintainable.
// This utility can be used by any model to automatically generate field mappings.
//
// Parameters:
//   - model: The struct instance to extract field mappings from
//
// Returns:
//   - map[string]string: A map where keys are JSON field names and values are database column names
//
// Example usage:
//
//	fields := utils.ExtractFieldMappings(MyModel{})
//	// Returns: {"jsonField": "db_column", "anotherField": "another_column"}
func ExtractFieldMappings(model interface{}) map[string]dtos.FieldInfo {
	fields := make(map[string]dtos.FieldInfo)
	modelType := reflect.TypeOf(model)

	// Handle pointer types
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	// Iterate through struct fields
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		// Skip embedded fields (like BaseModel)
		if field.Anonymous {
			continue
		}

		// Extract JSON tag
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		// Handle json tag options (e.g., "name,omitempty")
		jsonFieldName := strings.Split(jsonTag, ",")[0]
		if jsonFieldName == "" || jsonFieldName == "-" {
			continue
		}

		// Extract GORM column tag
		gormTag := field.Tag.Get("gorm")
		var dbColumnName string

		if gormTag != "" {
			// Parse gorm tag to find column name
			gormParts := strings.Split(gormTag, ";")
			for _, part := range gormParts {
				if strings.HasPrefix(part, "column:") {
					dbColumnName = strings.TrimPrefix(part, "column:")
					break
				}
			}
		}

		// If no explicit column name, use the JSON field name as default
		if dbColumnName == "" {
			dbColumnName = jsonFieldName
		}

		fields[jsonFieldName] = dtos.FieldInfo{
			Column: dbColumnName,
			Type:   field.Type,
		}
	}

	return fields
}
