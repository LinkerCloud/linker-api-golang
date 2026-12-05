package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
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

// StringOrNumber is a value the server sends as a JSON string in some
// responses and as a JSON number in others, because PHP passes the stored
// value through unchanged. A number is kept as its JSON literal, so 8
// becomes "8".
type StringOrNumber string

// UnmarshalJSON accepts a JSON string, a JSON number, or null.
func (s *StringOrNumber) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	switch {
	case bytes.Equal(data, []byte("null")):
		return nil
	case len(data) > 0 && data[0] == '"':
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*s = StringOrNumber(v)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("models: expected a JSON string or number, got %s", data)
	}
	*s = StringOrNumber(n)
	return nil
}

// Number is a numeric value that the server may send as a JSON number or
// as a numeric string, because some endpoints return stored documents
// whose numeric fields were saved as the strings a client submitted.
// It encodes as a JSON number.
type Number float64

// UnmarshalJSON accepts a JSON number, a numeric string (a decimal comma
// is accepted), an empty string (zero), or null.
func (n *Number) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*n = 0
			return nil
		}
		f, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
		if err != nil {
			return fmt.Errorf("models: expected a number, got string %q", s)
		}
		*n = Number(f)
		return nil
	}
	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("models: expected a number, got %s", data)
	}
	*n = Number(f)
	return nil
}
