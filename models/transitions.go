package models

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// OrderTransitionItem represents a single transition as returned by
// GET /public-api/v1/orders/{id}/transition.
type OrderTransitionItem struct {
	Name     string   `json:"name"`
	Froms    []string `json:"froms"`
	Tos      []string `json:"tos"`
	Metadata []any    `json:"metadata"`
}

// OrderTransitionsResponse is the envelope returned by
// GET /public-api/v1/orders/{id}/transition.
type OrderTransitionsResponse struct {
	Transitions []*OrderTransitionItem `json:"transitions"`
	// AvailableTransitions are the transitions that can be applied now.
	AvailableTransitions []*OrderTransitionItem `json:"availableTransitions"`
	Places               any                    `json:"places"`
	Initial              string                 `json:"initial"`
}

// UnmarshalJSON also accepts an empty JSON array, which the server returns
// for an order without a workflow; the result is an empty response.
func (r *OrderTransitionsResponse) UnmarshalJSON(data []byte) error {
	if t := bytes.TrimSpace(data); len(t) > 0 && t[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(t, &arr); err != nil {
			return err
		}
		if len(arr) != 0 {
			return fmt.Errorf("models: expected a transitions object, got a non-empty array")
		}
		*r = OrderTransitionsResponse{}
		return nil
	}
	type plain OrderTransitionsResponse
	return json.Unmarshal(data, (*plain)(r))
}
