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

// Server writes status-history time as microtime(true) since 2026-05;
// older entries are integers.
func TestDecode_orderStatusHistoryTime(t *testing.T) {
	var o Order
	loadFixture(t, "order_get.json", &o)
	want := []struct {
		time   float64
		status string
	}{{1716800000, "N"}, {1793024643.10513, "V"}, {1793024700.5, "Y"}}
	if len(o.StatusHistory) != len(want) {
		t.Fatalf("statusHistory: got %d entries", len(o.StatusHistory))
	}
	for i, w := range want {
		if o.StatusHistory[i].Time != w.time || o.StatusHistory[i].Status != w.status {
			t.Errorf("entry %d: got %+v, want %+v", i, *o.StatusHistory[i], w)
		}
	}
	at := o.StatusHistory[2].At()
	if at.Unix() != 1793024700 || at.Nanosecond() != 500000000 {
		t.Errorf("At(): got %v", at)
	}
}

// operators_data.extra is an associative array on the server: a JSON object,
// or [] when empty.
func TestDecode_operatorsDataExtra(t *testing.T) {
	var o Order
	if err := json.Unmarshal([]byte(`{"externalDeliveryIds":[{"id":"D","operators_data":[
		{"package_id":"P1","extra":{"pickupDate":"2026-12-01","is_return":false}},
		{"package_id":"P2","extra":[]}]}]}`), &o); err != nil {
		t.Fatal(err)
	}
	ops := o.ExternalDeliveryIds[0].OperatorsData
	if ops[0].Extra["pickupDate"] != "2026-12-01" || ops[0].PackageID != "P1" {
		t.Errorf("object extra: %+v", *ops[0])
	}
	if ops[1].Extra == nil || len(ops[1].Extra) != 0 {
		t.Errorf("empty-array extra: %#v", ops[1].Extra)
	}
}

// availableTransitions are Symfony Workflow Transition objects.
func TestDecode_availableTransitions(t *testing.T) {
	var r OrderTransitionsResponse
	loadFixture(t, "order_transitions.json", &r)
	if len(r.AvailableTransitions) != 2 || r.AvailableTransitions[0].Name != "to_verified" ||
		r.AvailableTransitions[1].Tos[0] != "A" || r.Initial != "N" || len(r.Transitions) != 2 {
		t.Errorf("transitions: %+v", r)
	}
}

// Parcel wmsId is an integer on the server.
func TestDecode_parcelWMSId(t *testing.T) {
	var parcels []ParcelType
	if err := json.Unmarshal([]byte(`[{"packageId":"P1","wmsId":123456},{"packageId":"P2"}]`), &parcels); err != nil {
		t.Fatal(err)
	}
	if parcels[0].WMSId == nil || *parcels[0].WMSId != 123456 || parcels[1].WMSId != nil {
		t.Errorf("wmsId: %+v", parcels)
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
