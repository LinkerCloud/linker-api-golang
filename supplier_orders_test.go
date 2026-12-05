package linkercloud

import (
	"context"
	"net/http"
	"testing"

	"github.com/linkercloud/linker-api-golang/internal/testutil"
	"github.com/linkercloud/linker-api-golang/models"
)

func TestSupplierOrdersService_List(t *testing.T) {
	want := Page[models.SupplierOrder]{
		Items:        []models.SupplierOrder{{ID: "s1"}, {ID: "s2"}},
		RecordsTotal: 2,
	}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/supplierorders")
		testutil.RespondJSON(t, w, http.StatusOK, want)
	})

	got, err := c.SupplierOrders.List(context.Background(), ListSupplierOrdersOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Items) != 2 {
		t.Errorf("len(Items): got %d, want 2", len(got.Items))
	}
}

func TestSupplierOrdersService_Get(t *testing.T) {
	want := models.SupplierOrder{ID: "s42"}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertPath(t, r, "/public-api/v1/supplierorders/s42")
		testutil.RespondJSON(t, w, http.StatusOK, want)
	})

	got, err := c.SupplierOrders.Get(context.Background(), "s42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != "s42" {
		t.Errorf("ID: got %q, want %q", got.ID, "s42")
	}
}

func TestSupplierOrdersService_Create(t *testing.T) {
	body := readFixture(t, "supplier_order_entity.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPost)
		testutil.AssertPath(t, r, "/public-api/v1/supplierorders")
		w.WriteHeader(http.StatusCreated)
		w.Write(body)
	})

	// The server returns the saved entity: booleans, numbers and a string
	// internal_state that the old SupplierOrderType result could not decode.
	got, err := c.SupplierOrders.Create(context.Background(), models.SupplierOrderType{ClientOrderNumber: "SYN-IN-1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.ID != "000000000000000000000101" || got.ClientOrderNumber != "SYN-IN-1" || got.InternalState != "PROCESSING" ||
		got.Priority == nil || *got.Priority != 2 || len(got.Items) != 1 || got.Items[0].ProductExternalID != "P-900" ||
		len(got.StatusHistory) != 1 || got.SupplierObject == nil || got.CreatedAt != "2026-10-26T15:24:02+01:00" {
		t.Errorf("decoded supplier order: %+v", got)
	}
}

func TestSupplierOrdersService_Get_serverShape(t *testing.T) {
	body := readFixture(t, "supplier_order_get.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	})
	got, err := c.SupplierOrders.Get(context.Background(), "000000000000000000000101")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.InternalState != "OPEN" || len(got.StatusHistory) != 2 || got.StatusHistory[1].Time != 1793024643.5 || len(got.Items) != 1 {
		t.Errorf("decoded supplier order: %+v", got)
	}
	// Get returns the stored document: toArray() key spelling, and numbers
	// kept as the strings the form received.
	if got.CreatedAt != "2026-09-29T12:15:11+02:00" || got.UpdatedAt == "" || got.OrderNumber != "PO-77" ||
		got.ExportedToWMS == nil || !*got.ExportedToWMS || got.WMSId != "4711" {
		t.Errorf("document-shape keys: %+v", got)
	}
	if got.Installment == nil || *got.Installment != 1.5 || got.Priority == nil || *got.Priority != 2 ||
		got.NumberOfPallets == nil || *got.NumberOfPallets != 3 {
		t.Errorf("string numbers: %+v", got)
	}
	it := got.Items[0]
	if it.Weight == nil || *it.Weight != 13 || it.NetPurchasePrice == nil || *it.NetPurchasePrice != 8.2 ||
		it.DamagedQuantity == nil || *it.DamagedQuantity != 0 || it.ProductExternalID != "900" {
		t.Errorf("item string numbers: %+v", it)
	}
}

func TestSupplierOrdersService_Confirm(t *testing.T) {
	body := readFixture(t, "delivery_document.json")
	var sent map[string]any
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPost)
		testutil.AssertPath(t, r, "/public-api/v1/supplierorders/confirms")
		testutil.DecodeBody(t, r, &sent)
		w.WriteHeader(http.StatusCreated)
		w.Write(body)
	})

	got, err := c.SupplierOrders.Confirm(context.Background(), models.SupplierOrderConfirmation{
		OrderNumber: "0000101/TEST/26",
		Items: []models.SupplierOrderConfirmationItem{
			{SKU: "SKU-A", QuantityReceived: 58, QuantityDamaged: 2, LotNumber: "LOT-1", ExpirationDate: "2027-12-31"},
		},
	})
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	// The server requires orderNumber and reads these item keys.
	if sent["orderNumber"] != "0000101/TEST/26" {
		t.Errorf("orderNumber not sent: %v", sent)
	}
	item := sent["items"].([]any)[0].(map[string]any)
	for _, k := range []string{"sku", "quantityReceived", "quantityDamaged", "lotNumber", "expirationDate"} {
		if _, ok := item[k]; !ok {
			t.Errorf("item key %s not sent: %v", k, item)
		}
	}
	if got.DocumentID != "0000101/TEST/26" || len(got.Items) != 1 || got.Items[0].Quantity == nil || *got.Items[0].Quantity != 58 {
		t.Errorf("decoded delivery document: %+v", got)
	}
}

func TestSupplierOrdersService_Get_notFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.RespondError(w, http.StatusNotFound, "not found")
	})

	_, err := c.SupplierOrders.Get(context.Background(), "nope")
	if !IsNotFound(err) {
		t.Fatalf("expected IsNotFound, got: %v", err)
	}
}
