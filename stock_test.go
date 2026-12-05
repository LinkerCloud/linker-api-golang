package linkercloud

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/linkercloud/linker-api-golang/internal/testutil"
	"github.com/linkercloud/linker-api-golang/models"
)

func int64Ptr(v int64) *int64 { return &v }

func TestStockService_List(t *testing.T) {
	want := models.Stock{TotalCount: int64Ptr(2)}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/stocks")
		testutil.AssertQuery(t, r, "limit", "25")
		testutil.RespondJSON(t, w, http.StatusOK, want)
	})

	got, err := c.Stock.List(context.Background(), ListStocksOptions{Limit: 25})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TotalCount == nil || *got.TotalCount != *want.TotalCount {
		t.Errorf("TotalCount: got %v, want %v", got.TotalCount, want.TotalCount)
	}
}

func TestStockService_List_hideIgnoredInWMS(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertQuery(t, r, "hideIgnoredInWMS", "true")
		testutil.RespondJSON(t, w, http.StatusOK, models.Stock{})
	})

	_, err := c.Stock.List(context.Background(), ListStocksOptions{HideIgnoredInWMS: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStockService_GenerateReport(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPost)
		testutil.AssertPath(t, r, "/public-api/v1/generate-wms-stock-report")
		testutil.AssertQuery(t, r, "sku", "MY-SKU")
		testutil.RespondJSON(t, w, http.StatusCreated, map[string]string{"uuid": "abc-123"})
	})

	uuid, err := c.Stock.GenerateReport(context.Background(), GenerateWMSStockReportOptions{SKU: "MY-SKU"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if uuid != "abc-123" {
		t.Errorf("uuid: got %q, want %q", uuid, "abc-123")
	}
}

func TestStockService_GetReport(t *testing.T) {
	want := models.Stock{TotalCount: int64Ptr(100)}

	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/wms-stock-report/some-uuid")
		testutil.RespondJSON(t, w, http.StatusOK, want)
	})

	got, err := c.Stock.GetReport(context.Background(), "some-uuid", GetReportOptions{Limit: 50})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TotalCount == nil || *got.TotalCount != 100 {
		t.Errorf("TotalCount: got %v, want 100", got.TotalCount)
	}
}

// Bodies below are the shapes StockController::getWmsStockReportAction
// returns (tim-integration, 2026-12).
func TestStockService_GetReport_pending(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.RespondJSON(t, w, http.StatusAccepted, map[string]string{
			"uuid":    "u1",
			"message": "Stock report is being generated (processing)",
		})
	})

	got, err := c.Stock.GetReport(context.Background(), "u1", GetReportOptions{})
	if got != nil {
		t.Errorf("expected nil report while pending, got %+v", got)
	}
	if !IsReportPending(err) {
		t.Fatalf("expected IsReportPending, got: %v", err)
	}
	if IsReportFailed(err) {
		t.Error("pending report must not be IsReportFailed")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusAccepted {
		t.Errorf("expected *APIError with 202, got %v", err)
	}
}

func TestStockService_GetReport_failed(t *testing.T) {
	for _, msg := range []string{
		"Stock report generation has failed: WMS timeout",
		"Stock report generation has failed",
	} {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			testutil.RespondJSON(t, w, http.StatusAccepted, map[string]string{"uuid": "u1", "message": msg})
		})
		_, err := c.Stock.GetReport(context.Background(), "u1", GetReportOptions{})
		if !IsReportFailed(err) {
			t.Errorf("%q: expected IsReportFailed, got: %v", msg, err)
		}
		if IsReportPending(err) {
			t.Errorf("%q: failed report must not be IsReportPending (callers would poll forever)", msg)
		}
	}
}

func TestStockService_GetReport_expired(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.RespondJSON(t, w, http.StatusNotFound, map[string]string{"uuid": "u1", "message": "Stock report has expired"})
	})
	_, err := c.Stock.GetReport(context.Background(), "u1", GetReportOptions{})
	if !IsNotFound(err) || IsReportPending(err) || IsReportFailed(err) {
		t.Errorf("expected plain 404, got: %v", err)
	}
}

func TestIsReportPending_otherErrors(t *testing.T) {
	if IsReportPending(nil) || IsReportFailed(nil) {
		t.Error("nil error")
	}
	if IsReportPending(&APIError{StatusCode: 500}) {
		t.Error("500 is not pending")
	}
}

func TestStockService_UpdateProductStocks(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPut)
		testutil.AssertPath(t, r, "/public-api/v1/products-stocks")
		w.WriteHeader(http.StatusAccepted)
	})

	if err := c.Stock.UpdateProductStocks(context.Background(), models.StockUpdateRequest{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
