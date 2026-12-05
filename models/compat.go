package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// This file holds custom JSON decoding for fields whose wire type differs
// from the Go type the client exposes. Each one keeps the public Go type
// unchanged and accepts what the server actually sends (tim-integration,
// 2026-12).

// UnmarshalJSON accepts the status-history time as an integer or as a
// floating-point number of Unix seconds. Since 2026-05 (PTS-2451) the server
// writes microtime(true), e.g. 1793024643.10513; before that it wrote
// integers. The fraction is truncated so Time stays whole Unix seconds.
func (e *StatusHistoryEntry) UnmarshalJSON(data []byte) error {
	var raw struct {
		Time   json.Number `json:"time"`
		Status string      `json:"status"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.Status = raw.Status
	e.Time = 0
	if raw.Time == "" {
		return nil
	}
	if n, err := raw.Time.Int64(); err == nil {
		e.Time = n
		return nil
	}
	f, err := raw.Time.Float64()
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f > math.MaxInt64 || f < math.MinInt64 {
		return fmt.Errorf("models: status history time %q is not a Unix timestamp", raw.Time)
	}
	e.Time = int64(f)
	return nil
}

// UnmarshalJSON accepts availableTransitions both as a list of names and as
// the list of transition objects ({name, froms, tos}) the server actually
// returns, and keeps only the names.
func (r *OrderTransitionsResponse) UnmarshalJSON(data []byte) error {
	type plain OrderTransitionsResponse
	var raw struct {
		plain
		AvailableTransitions []json.RawMessage `json:"availableTransitions"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*r = OrderTransitionsResponse(raw.plain)
	r.AvailableTransitions = nil
	for i, item := range raw.AvailableTransitions {
		name, err := transitionName(item)
		if err != nil {
			return fmt.Errorf("models: availableTransitions[%d]: %w", i, err)
		}
		r.AvailableTransitions = append(r.AvailableTransitions, name)
	}
	return nil
}

func transitionName(item json.RawMessage) (string, error) {
	var name string
	if err := json.Unmarshal(item, &name); err == nil {
		return name, nil
	}
	var obj struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(item, &obj); err != nil {
		return "", err
	}
	return obj.Name, nil
}

// UnmarshalJSON accepts wmsId as a string or a number; the server's Parcel
// model types it as an integer.
func (p *ParcelType) UnmarshalJSON(data []byte) error {
	type plain ParcelType
	var raw struct {
		plain
		WMSId json.RawMessage `json:"wmsId"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = ParcelType(raw.plain)
	s, err := stringOrNumber(raw.WMSId)
	if err != nil {
		return fmt.Errorf("models: parcel wmsId: %w", err)
	}
	p.WMSId = s
	return nil
}

// stringOrNumber returns a JSON string as is and a JSON number in its literal
// form; null or absent gives "".
func stringOrNumber(v json.RawMessage) (string, error) {
	v = bytes.TrimSpace(v)
	if len(v) == 0 || bytes.Equal(v, []byte("null")) {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		return s, nil
	}
	var n json.Number
	if err := json.Unmarshal(v, &n); err != nil {
		return "", fmt.Errorf("want string or number, got %s", v)
	}
	if _, err := strconv.ParseFloat(n.String(), 64); err != nil {
		return "", fmt.Errorf("want string or number, got %s", v)
	}
	return n.String(), nil
}

// UnmarshalJSON accepts extra as a JSON array or as a JSON object. The server
// writes an associative array (e.g. {"pickupDate": …, "is_return": …}),
// which arrives as an object; it is returned as a one-element slice holding
// a map[string]any.
func (o *OperatorsData) UnmarshalJSON(data []byte) error {
	type plain OperatorsData
	var raw struct {
		plain
		Extra json.RawMessage `json:"extra"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*o = OperatorsData(raw.plain)
	o.Extra = nil
	extra := bytes.TrimSpace(raw.Extra)
	switch {
	case len(extra) == 0, bytes.Equal(extra, []byte("null")):
	case extra[0] == '{':
		var m map[string]any
		if err := json.Unmarshal(extra, &m); err != nil {
			return fmt.Errorf("models: operators_data extra: %w", err)
		}
		o.Extra = []any{m}
	default:
		if err := json.Unmarshal(extra, &o.Extra); err != nil {
			return fmt.Errorf("models: operators_data extra: %w", err)
		}
	}
	return nil
}
