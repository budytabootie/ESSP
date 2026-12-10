package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

// ParseUUID parses a UUID string and returns an error if invalid
func ParseUUID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	return id, err
}

// MustParseUUID parses a UUID string, panics if invalid (use only for known-good values)
func MustParseUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		panic("invalid UUID: " + s)
	}
	return id
}

// WriteSuccess writes a successful JSON response
func WriteSuccess(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

// WriteError writes an error JSON response
func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}