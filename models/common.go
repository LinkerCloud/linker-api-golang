package models

// UnstructuredType represents an arbitrary key-value object in the Linker API.
// Fields using this type (serial_numbers, custom_properties, storage_units, etc.)
// accept any structure — the API validates them with allow_extra_fields: true.
type UnstructuredType map[string]any
