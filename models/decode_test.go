package models

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func loadFixture(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
}

// Server writes status-history time as microtime(true) since 2026-05.
func TestDecode_orderStatusHistoryFloatTime(t *testing.T) {
	var o Order
	loadFixture(t, "order_get.json", &o)
	want := []struct {
		time   int64
		status string
	}{{1716800000, "N"}, {1793024643, "V"}, {1793024700, "Y"}}
	if len(o.StatusHistory) != len(want) {
		t.Fatalf("statusHistory: got %d entries", len(o.StatusHistory))
	}
	for i, w := range want {
		if o.StatusHistory[i].Time != w.time || o.StatusHistory[i].Status != w.status {
			t.Errorf("entry %d: got %+v, want %+v", i, *o.StatusHistory[i], w)
		}
	}
}

func TestDecode_statusHistoryRejectsNonNumbers(t *testing.T) {
	var e StatusHistoryEntry
	if err := json.Unmarshal([]byte(`{"time":"yesterday","status":"N"}`), &e); err == nil {
		t.Error("want error for non-numeric time")
	}
	if err := json.Unmarshal([]byte(`{"status":"N"}`), &e); err != nil || e.Time != 0 || e.Status != "N" {
		t.Errorf("missing time: got %+v, %v", e, err)
	}
}

// operators_data.extra is an associative array on the server (JSON object).
func TestDecode_operatorsDataExtraObjectOrArray(t *testing.T) {
	var o Order
	loadFixture(t, "order_get.json", &o)
	ops := o.ExternalDeliveryIds[0].OperatorsData
	m, ok := ops[0].Extra[0].(map[string]any)
	if len(ops[0].Extra) != 1 || !ok || m["pickupDate"] != "2026-12-01" {
		t.Errorf("object extra: got %#v", ops[0].Extra)
	}
	if ops[0].PackageID != "PKG-1" || ops[0].ParcelID != "PRC-1" {
		t.Errorf("other fields lost: %+v", *ops[0])
	}
	if len(ops[1].Extra) != 0 {
		t.Errorf("empty array extra: got %#v", ops[1].Extra)
	}
	if len(ops[2].Extra) != 2 {
		t.Errorf("array extra: got %#v", ops[2].Extra)
	}
}

// availableTransitions are Symfony Workflow Transition objects on the server.
func TestDecode_availableTransitionsObjects(t *testing.T) {
	var r OrderTransitionsResponse
	loadFixture(t, "order_transitions.json", &r)
	if len(r.AvailableTransitions) != 2 || r.AvailableTransitions[0] != "to_verified" || r.AvailableTransitions[1] != "to_cancelled" {
		t.Errorf("availableTransitions: got %v", r.AvailableTransitions)
	}
	if len(r.Transitions) != 2 || r.Initial != "N" || r.Transitions[1].Tos[0] != "A" {
		t.Errorf("other fields lost: %+v", r)
	}
	var s OrderTransitionsResponse
	if err := json.Unmarshal([]byte(`{"availableTransitions":["a","b"]}`), &s); err != nil || len(s.AvailableTransitions) != 2 {
		t.Errorf("string list: got %v, %v", s.AvailableTransitions, err)
	}
}

// Parcel wmsId is typed as an integer on the server.
func TestDecode_parcelWMSIdNumberOrString(t *testing.T) {
	var parcels []ParcelType
	loadFixture(t, "deliveries_packages.json", &parcels)
	want := []string{"123456", "789", ""}
	for i, w := range want {
		if parcels[i].WMSId != w {
			t.Errorf("parcel %d wmsId: got %q, want %q", i, parcels[i].WMSId, w)
		}
	}
	if parcels[0].TrackingNumber != "TRK-1" {
		t.Errorf("other fields lost: %+v", parcels[0])
	}
	var p ParcelType
	if err := json.Unmarshal([]byte(`{"wmsId":{"x":1}}`), &p); err == nil {
		t.Error("want error for object wmsId")
	}
}

func TestJSONObject(t *testing.T) {
	cases := map[string]int{`{"a":1}`: 1, `[]`: 0, `{}`: 0}
	for in, n := range cases {
		var o JSONObject
		if err := json.Unmarshal([]byte(in), &o); err != nil || len(o) != n || o == nil {
			t.Errorf("%s: got %v, %v", in, o, err)
		}
	}
	var o JSONObject
	if err := json.Unmarshal([]byte(`null`), &o); err != nil || o != nil {
		t.Errorf("null: got %v, %v", o, err)
	}
	if err := json.Unmarshal([]byte(`[1]`), &o); err == nil {
		t.Error("non-empty array: want error")
	}
}
