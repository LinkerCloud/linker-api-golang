package linkercloud

import (
	"context"
	"net/http"
	"testing"

	"github.com/linkercloud/linker-api-golang/internal/testutil"
)

func TestPackingService_GetContainers(t *testing.T) {
	body := readFixture(t, "packing_containers.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/orders/ord-1/packingcontainers")
		w.Write(body)
	})

	got, err := c.Packing.GetContainers(context.Background(), "ord-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.RecordsTotal != 1 || len(got.Items) != 1 {
		t.Fatalf("page: %+v", got)
	}
	pc := got.Items[0]
	if pc.Number != "C-1" || pc.Status != "CLOSED" || pc.TrackingNumber != "TRK-1" || pc.PackageOperator != "synthetic" ||
		pc.DepotID == nil || *pc.DepotID != 1 || len(pc.Items) != 1 || pc.Items[0].SKU != "SKU-A" ||
		pc.Items[0].Quantity == nil || *pc.Items[0].Quantity != 2 || len(pc.Tags) != 1 || pc.CustomProperties == nil {
		t.Errorf("container: %+v", pc)
	}
	// ContainerItem uses camelCase names (@SerializedName) for these.
	it := pc.Items[0]
	if it.OkQuantity == nil || *it.OkQuantity != 2 || it.ConfirmedQuantity == nil || *it.ConfirmedQuantity != 2 ||
		it.DamagedQuantity == nil || it.MissingQuantity == nil || it.ReorderedQuantity == nil || it.SerialNumbers == nil ||
		it.LotNumber != "LOT-1" || it.ExpirationDate != "2027-12-31" || len(it.CustomProperties) != 1 ||
		it.SingleItemWeight == nil || *it.SingleItemWeight != 0.2 ||
		it.ProcessedInExternalSystem == nil || !*it.ProcessedInExternalSystem || it.IsPromotionalItem == nil {
		t.Errorf("container item: %+v", it)
	}
}

func TestPackingService_GetMaterials(t *testing.T) {
	body := readFixture(t, "packing_materials.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/orders/ord-1/packingmaterials")
		w.Write(body)
	})

	got, err := c.Packing.GetMaterials(context.Background(), "ord-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Items) != 1 || got.Items[0].ContainerReference != "C-1" || got.Items[0].Material["name"] != "Box S" {
		t.Errorf("materials: %+v", got)
	}
}
