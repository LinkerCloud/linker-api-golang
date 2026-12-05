package linkercloud

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/linkercloud/linker-api-golang/internal/testutil"
	"github.com/linkercloud/linker-api-golang/models"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := testutil.NewServer(t, handler)
	return New(srv.URL, "test-key"), srv
}

func TestOrdersService_Get(t *testing.T) {
	want := models.Order{ID: "42", Number: "ORD-001"}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/orders/42")
		testutil.AssertHeader(t, r, headerAPIKey, "test-key")
		testutil.RespondJSON(t, w, http.StatusOK, want)
	})

	got, err := c.Orders.Get(context.Background(), "42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != want.ID || got.Number != want.Number {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOrdersService_Get_notFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.RespondError(w, http.StatusNotFound, "not found")
	})

	_, err := c.Orders.Get(context.Background(), "999")
	if !IsNotFound(err) {
		t.Fatalf("expected IsNotFound, got: %v", err)
	}
}

func TestOrdersService_List(t *testing.T) {
	want := Page[models.Order]{
		Items:        []models.Order{{ID: "1"}, {ID: "2"}},
		RecordsTotal: 2,
	}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/orders")
		testutil.AssertQuery(t, r, "limit", "10")
		testutil.AssertQuery(t, r, "sortDir", "ASC")
		testutil.RespondJSON(t, w, http.StatusOK, want)
	})

	got, err := c.Orders.List(context.Background(), ListOrdersOptions{Limit: 10, SortDir: "ASC"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Items) != len(want.Items) {
		t.Errorf("len(Items): got %d, want %d", len(got.Items), len(want.Items))
	}
	if got.RecordsTotal != want.RecordsTotal {
		t.Errorf("RecordsTotal: got %d, want %d", got.RecordsTotal, want.RecordsTotal)
	}
}

func TestOrdersService_List_withFilters(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertQuery(t, r, "filters[order_date]", "15.11.2021")
		testutil.RespondJSON(t, w, http.StatusOK, Page[models.Order]{})
	})

	_, err := c.Orders.List(context.Background(), ListOrdersOptions{
		Filters: map[string]string{"order_date": "15.11.2021"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOrdersService_Create(t *testing.T) {
	req := models.OrderInput{ClientOrderNumber: "EXT-001"}
	want := models.Order{ID: "000000000000000000000009", Number: "EXT-001"}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPost)
		testutil.AssertPath(t, r, "/public-api/v1/orders")

		var body models.OrderInput
		testutil.DecodeBody(t, r, &body)
		if body.ClientOrderNumber != req.ClientOrderNumber {
			t.Errorf("clientOrderNumber: got %q, want %q", body.ClientOrderNumber, req.ClientOrderNumber)
		}

		testutil.RespondJSON(t, w, http.StatusCreated, want)
	})

	got, err := c.Orders.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Number != want.Number || got.ID != want.ID {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOrdersService_Cancel(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPut)
		testutil.AssertPath(t, r, "/public-api/v1/orders/77/cancel")
		w.WriteHeader(http.StatusOK)
	})

	if err := c.Orders.Cancel(context.Background(), "77"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOrdersService_UpdatePaymentStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPut)
		testutil.AssertPath(t, r, "/public-api/v1/payment-status")

		var body map[string]any
		testutil.DecodeBody(t, r, &body)

		w.WriteHeader(http.StatusAccepted)
	})

	req := models.PaymentRequest{}
	if err := c.Orders.UpdatePaymentStatus(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOrdersService_ConfirmPicking(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPut)
		testutil.AssertPath(t, r, "/public-api/v1/order/pickingconfirmation")
		w.WriteHeader(http.StatusCreated)
	})

	if err := c.Orders.ConfirmPicking(context.Background(), models.PickingConfirmation{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOrdersService_GetOriginalItems(t *testing.T) {
	body := readFixture(t, "order_original_items.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertPath(t, r, "/public-api/v1/orders/5/original/items")
		w.Write(body)
	})

	got, err := c.Orders.GetOriginalItems(context.Background(), "5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].SKU != "SKU-A" || got[0].PriceGross == nil || *got[0].PriceGross != 12.3 ||
		got[0].VATCode != "23" || got[0].ExternalID == nil || *got[0].ExternalID != 17 {
		t.Errorf("decoded items: %+v", got)
	}
}

// Create, Update and Patch return the order in the camelCase shape of Get.
func TestOrdersService_writeMethodsReturnGetShape(t *testing.T) {
	// Same class as GET, but delivery statuses are the raw stored values.
	body := readFixture(t, "order_write.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write(body)
	})
	ctx := context.Background()
	for name, call := range map[string]func() (*models.Order, error){
		"Create": func() (*models.Order, error) { return c.Orders.Create(ctx, models.OrderInput{}) },
		"Update": func() (*models.Order, error) { return c.Orders.Update(ctx, "1", models.OrderInput{}) },
		"Patch":  func() (*models.Order, error) { return c.Orders.Patch(ctx, "1", models.OrderInput{}) },
	} {
		o, err := call()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if o.ID != "000000000000000000000001" || o.ClientOrderNumber != "SYN-1" {
			t.Errorf("%s: id/clientOrderNumber not decoded: %+v", name, o)
		}
		if len(o.ExternalDeliveryIds) != 1 || o.ExternalDeliveryIds[0].Status != "8" {
			t.Errorf("%s: numeric delivery status not decoded: %+v", name, o.ExternalDeliveryIds)
		}
	}
}

// MarkPicked returns the snake_case entity (OrderEntity).
func TestOrdersService_MarkPicked_entityShape(t *testing.T) {
	body := readFixture(t, "order_entity.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertPath(t, r, "/public-api/v1/order/picked")
		w.Write(body)
	})
	o, err := c.Orders.MarkPicked(context.Background(), models.MarkPickedRequest{Number: "SYN-1"})
	if err != nil {
		t.Fatalf("MarkPicked: %v", err)
	}
	if o.ID != "000000000000000000000001" || o.UUID != "00000000-0000-4000-8000-000000000001" ||
		o.ExternalID != "EXT-SYN-1" || o.InternalState != "PROCESSING" || o.Status != "NEW" || o.ClientOrderNumber != "SYN-1" {
		t.Errorf("decoded entity: %+v", o)
	}
	if len(o.ExternalDeliveryIds) != 2 || o.ExternalDeliveryIds[0].Status != "8" || o.ExternalDeliveryIds[1].Status != "CREATED" {
		t.Errorf("delivery statuses: %+v", o.ExternalDeliveryIds)
	}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("models/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestOrdersService_errorCases(t *testing.T) {
	cases := []struct {
		name     string
		code     int
		checkErr func(error) bool
	}{
		{"unauthorized", 401, IsUnauthorized},
		{"forbidden", 403, IsForbidden},
		{"conflict", 409, IsConflict},
		{"too_many_requests", 429, IsTooManyRequests},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, tc.name, tc.code)
			})

			_, err := c.Orders.Get(context.Background(), "1")
			if !tc.checkErr(err) {
				t.Errorf("expected error check to pass for code %d, got: %v", tc.code, err)
			}
		})
	}
}

// Ensure the JSON tags round-trip correctly for a key Order field.
func TestOrderType_jsonRoundTrip(t *testing.T) {
	orig := models.OrderInput{
		ClientOrderNumber: "TEST-123",
	}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded models.OrderInput
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.ClientOrderNumber != orig.ClientOrderNumber {
		t.Errorf("round-trip: got %q, want %q", decoded.ClientOrderNumber, orig.ClientOrderNumber)
	}
}

// PATCH must send only the fields the caller set. The server applies every
// present key; a null collection empties it (items, tags, custom properties).
func TestOrdersService_Patch_sendsOnlySetFields(t *testing.T) {
	var raw map[string]json.RawMessage
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPatch)
		testutil.DecodeBody(t, r, &raw)
		testutil.RespondJSON(t, w, http.StatusCreated, map[string]any{})
	})
	if _, err := c.Orders.Patch(context.Background(), "1", models.OrderInput{DeliveryCity: "Kraków"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(raw) != 1 || string(raw["deliveryCity"]) != `"Kraków"` {
		t.Errorf("PATCH body: want only deliveryCity, got %v", raw)
	}
}

func TestOrderItemType_omitsUnsetCollections(t *testing.T) {
	b, err := json.Marshal(models.OrderItemInput{SKU: "S"})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"serial_numbers", "custom_properties", "source_data", "batch_numbers"} {
		if strings.Contains(string(b), `"`+k+`"`) {
			t.Errorf("item body contains unset %s: %s", k, b)
		}
	}
}

// End to end with a server-shaped body: since 2026-05 the server sends
// status-history time as a float; Orders.Get used to fail to decode.
func TestOrdersService_Get_serverShapedOrder(t *testing.T) {
	body := readFixture(t, "order_get.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
	o, err := c.Orders.Get(context.Background(), "000000000000000000000001")
	if err != nil {
		t.Fatalf("Orders.Get: %v", err)
	}
	if o.ClientOrderNumber != "SYN-1" || len(o.StatusHistory) != 3 || o.StatusHistory[1].Time != 1793024643.10513 {
		t.Errorf("decoded order: %+v", o)
	}
}

// The server iterates pickedContainers as a list of containers, each a list
// of items.
func TestOrdersService_MarkPicked_containerShape(t *testing.T) {
	var raw struct {
		PickedContainers [][]map[string]any `json:"pickedContainers"`
	}
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.DecodeBody(t, r, &raw)
		w.Write([]byte(`{}`))
	})
	_, err := c.Orders.MarkPicked(context.Background(), models.MarkPickedRequest{
		Number: "SYN-1",
		PickedContainers: []models.PickedContainer{
			{{SKU: "SKU-A", Quantity: 2}, {SKU: "SKU-B", Quantity: 1}},
			{{SKU: "SKU-C", Quantity: 5, Name: "box"}},
		},
	})
	if err != nil {
		t.Fatalf("MarkPicked: %v", err)
	}
	if len(raw.PickedContainers) != 2 || len(raw.PickedContainers[0]) != 2 || raw.PickedContainers[1][0]["sku"] != "SKU-C" {
		t.Errorf("pickedContainers sent: %+v", raw.PickedContainers)
	}
}
