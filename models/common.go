package models

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnstructuredType represents an arbitrary key-value object in the Linker API.
// Fields using this type (serial_numbers, custom_properties, storage_units, etc.)
// accept any structure — the API validates them with allow_extra_fields: true.
type UnstructuredType map[string]any

// JSONObject is a JSON object with arbitrary keys. The server is written in
// PHP, which encodes an empty associative array as [] instead of {}; a
// JSONObject decodes both (an empty array gives an empty map).
type JSONObject map[string]any

// UnmarshalJSON accepts a JSON object, null, or an empty JSON array.
func (o *JSONObject) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	switch {
	case bytes.Equal(data, []byte("null")):
		*o = nil
		return nil
	case len(data) > 0 && data[0] == '[':
		var arr []any
		if err := json.Unmarshal(data, &arr); err != nil {
			return err
		}
		if len(arr) != 0 {
			return fmt.Errorf("models: expected a JSON object, got a non-empty array")
		}
		*o = JSONObject{}
		return nil
	}
	m := map[string]any{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*o = m
	return nil
}
