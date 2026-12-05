package models

import (
	"encoding/json"
	"sort"
	"testing"
)

// Request field names must match the server exactly: Symfony forms and the
// JMS body converter match keys case-sensitively, and unknown keys are
// silently dropped (allow_extra_fields). Expected names below are taken from
// tim-integration (2026-12): PublicApiBundle/Form/OrderType.php,
// PublicApiBundle/Form/OrderItemType.php, OrderBundle/Form/SupplierOrderItemType.php,
// OrderBundle/Model/Request/OrderReturn/*.php (JMS snake_case naming) and
// PaymentItemRequest (@SerializedName).

func keysOf(t *testing.T, v any) map[string]json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func requireKeys(t *testing.T, got map[string]json.RawMessage, want ...string) {
	t.Helper()
	for _, k := range want {
		if _, ok := got[k]; !ok {
			names := make([]string, 0, len(got))
			for n := range got {
				names = append(names, n)
			}
			sort.Strings(names)
			t.Errorf("missing key %q; body has %v", k, names)
		}
	}
}

func TestWire_OrderTypeFieldNames(t *testing.T) {
	got := keysOf(t, OrderInput{
		DeliveryPointID:      "PL-WAW01",
		BillingVATId:         "PL1234567890",
		PaymentTransactionID: "tx-1",
	})
	requireKeys(t, got, "deliveryPointId", "billingVatId", "paymentTransactionId")
}

func TestWire_OrderItemTypeFieldNames(t *testing.T) {
	requireKeys(t, keysOf(t, OrderItemInput{ProductExternalID: "p-1"}), "productExternalId")
}

func TestWire_SupplierOrderItemTypeFieldNames(t *testing.T) {
	requireKeys(t, keysOf(t, SupplierOrderItemInput{ProductExternalID: "p-1", VariantExternalID: "v-1"}),
		"productExternalId", "variantExternalId")
}

func TestWire_PaymentItemRequestFieldNames(t *testing.T) {
	requireKeys(t, keysOf(t, PaymentItemRequest{PaymentTransactionID: "tx-1"}), "paymentTransactionId")
}

func TestWire_OrderReturnTypeFieldNames(t *testing.T) {
	depot := int64(7)
	got := keysOf(t, OrderReturnInput{
		OrderNumber:       "N-1",
		ClientOrderNumber: "C-1",
		ReturnType:        "RETURN",
		IsAccepted:        true,
		DepotID:           &depot,
		Carrier:           "dpd",
		TrackingNumber:    "T-1",
		ReturnReason:      "size",
		DeliveryCountry:   "PL",
		DeliveryPostCode:  "00-001",
		DeliveryCity:      "Warszawa",
		DeliveryStreet:    "Prosta 1",
		DeliveryCompany:   "ACME",
		DeliveryRecipient: "Jan Kowalski",
		DeliveryPhone:     "+48111222333",
		DeliveryEmail:     "jan@example.com",
		CustomProperties:  map[string]any{"a": 1},
		Items:             []OrderReturnItemInput{{SKU: "S", Quantity: 1, QuantityByCondition: map[string]int{"new": 1}}},
	})
	requireKeys(t, got, "order_number", "client_order_number", "return_type", "is_accepted", "depot_id",
		"carrier", "tracking_number", "return_reason", "delivery_country", "delivery_post_code",
		"delivery_city", "delivery_street", "delivery_company", "delivery_recipient", "delivery_phone",
		"delivery_email", "custom_properties", "items")

	var items []map[string]json.RawMessage
	if err := json.Unmarshal(got["items"], &items); err != nil {
		t.Fatal(err)
	}
	requireKeys(t, items[0], "sku", "quantity", "quantity_by_condition")
}

// POST /products upserts by SKU with PATCH semantics; a null collection
// would empty the stored one.
func TestWire_ProductTypeOmitsUnsetCollections(t *testing.T) {
	got := keysOf(t, ProductInput{SKU: "S", Name: "N"})
	for _, k := range []string{"storageUnits", "nameAliases", "images", "additionalCodes"} {
		if _, ok := got[k]; ok {
			t.Errorf("unset %s sent: %s", k, got[k])
		}
	}
	requireKeys(t, keysOf(t, ProductInput{Images: []string{"a.png"}}), "images")
}

// Money fields are scalar MoneyType fields on the server: an object is
// rejected with 400 ("expected to be text or number, array given").
func TestWire_moneyFieldsAreScalars(t *testing.T) {
	got := keysOf(t, OrderInput{CodAmount: "23.32", ShipmentPrice: "4.50", ShipmentPriceNet: "3.66", Discount: "0"})
	for k, want := range map[string]string{"codAmount": `"23.32"`, "shipmentPrice": `"4.50"`, "shipmentPriceNet": `"3.66"`, "discount": `"0"`} {
		if string(got[k]) != want {
			t.Errorf("%s: got %s, want %s", k, got[k], want)
		}
	}
	so := keysOf(t, SupplierOrderInput{PriceGross: "100.00", PriceNet: "81.30"})
	if string(so["priceGross"]) != `"100.00"` || string(so["priceNet"]) != `"81.30"` {
		t.Errorf("supplier order money: %s %s", so["priceGross"], so["priceNet"])
	}
	if _, ok := keysOf(t, SupplierOrderInput{})["priceGross"]; ok {
		t.Error("unset priceGross sent")
	}
}

// POST /products on an existing SKU has PATCH semantics: a flag sent as
// false clears it, so unset flags must not be sent.
func TestWire_ProductTypeFlagsOnlyWhenSet(t *testing.T) {
	got := keysOf(t, ProductInput{SKU: "S"})
	for _, k := range []string{"ignore_in_wms", "has_batch_number", "is_expirable", "is_fragile"} {
		if _, ok := got[k]; ok {
			t.Errorf("unset flag %s sent", k)
		}
	}
	got = keysOf(t, ProductInput{SKU: "S", IsExpirable: Bool(false), HasBatchNumber: Bool(true)})
	if string(got["is_expirable"]) != "false" || string(got["has_batch_number"]) != "true" {
		t.Errorf("explicit flags: %s %s", got["is_expirable"], got["has_batch_number"])
	}
}
