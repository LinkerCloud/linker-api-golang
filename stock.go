package linkercloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/linkercloud/linker-api-golang/models"
)

// StockService handles communication with the Stock endpoints of the Linker
// Cloud API.
type StockService struct {
	client *Client
}

// ListStocksOptions specifies the optional parameters for [StockService.List].
type ListStocksOptions struct {
	// Offset is the zero-based pagination offset.
	Offset int
	// Limit is the maximum number of records to return.
	Limit int
	// WmsID filters results to the given WMS ID.
	WmsID string
	// HideIgnoredInWMS excludes products that are ignored in WMS when true.
	HideIgnoredInWMS bool
	// Filters are arbitrary key/value pairs passed as filters[key]=value.
	Filters map[string]string
}

// List returns the current stock levels.
func (s *StockService) List(ctx context.Context, opts ListStocksOptions) (*models.Stock, error) {
	params := make(url.Values)
	if opts.Offset > 0 {
		params.Set("offset", strconv.Itoa(opts.Offset))
	}
	if opts.Limit > 0 {
		params.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.WmsID != "" {
		params.Set("wmsId", opts.WmsID)
	}
	if opts.HideIgnoredInWMS {
		params.Set("hideIgnoredInWMS", "true")
	}
	for k, v := range opts.Filters {
		params.Set("filters["+k+"]", v)
	}
	if len(params) == 0 {
		params = nil
	}

	var result models.Stock
	if err := s.client.doRequest(ctx, http.MethodGet, "/public-api/v1/stocks", params, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateWMSStockReportOptions specifies the optional parameters for
// [StockService.GenerateReport].
type GenerateWMSStockReportOptions struct {
	// WmsID restricts the report to a specific WMS ID.
	WmsID string
	// SKU restricts the report to a specific product SKU.
	SKU string
	// Group restricts the report to a specific product group.
	Group string
}

// GenerateReport triggers asynchronous generation of a WMS stock report and
// returns the UUID to be used with [StockService.GetReport].
func (s *StockService) GenerateReport(ctx context.Context, opts GenerateWMSStockReportOptions) (string, error) {
	params := make(url.Values)
	if opts.WmsID != "" {
		params.Set("wmsId", opts.WmsID)
	}
	if opts.SKU != "" {
		params.Set("sku", opts.SKU)
	}
	if opts.Group != "" {
		params.Set("group", opts.Group)
	}
	if len(params) == 0 {
		params = nil
	}
	var resp struct {
		UUID string `json:"uuid"`
	}
	if err := s.client.doRequest(ctx, http.MethodPost, "/public-api/v1/generate-wms-stock-report", params, nil, &resp); err != nil {
		return "", err
	}
	return resp.UUID, nil
}

// GetReportOptions specifies the optional parameters for [StockService.GetReport].
type GetReportOptions struct {
	// Offset is the zero-based pagination offset.
	Offset int
	// Limit is the maximum number of records to return.
	Limit int
}

// GetReport retrieves the WMS stock report identified by uuid.
//
// While the report is not ready the server answers 202 Accepted, and GetReport
// returns a nil report and an [*APIError] with StatusCode 202. The server
// uses the same 202 when generation has failed, so check the error with
// [IsReportPending] (keep polling) and [IsReportFailed] (stop and generate a
// new report). A report that has expired or was never created returns 404.
func (s *StockService) GetReport(ctx context.Context, uuid string, opts GetReportOptions) (*models.Stock, error) {
	params := make(url.Values)
	if opts.Offset > 0 {
		params.Set("offset", strconv.Itoa(opts.Offset))
	}
	if opts.Limit > 0 {
		params.Set("limit", strconv.Itoa(opts.Limit))
	}
	if len(params) == 0 {
		params = nil
	}

	path := fmt.Sprintf("/public-api/v1/wms-stock-report/%s", url.PathEscape(uuid))
	status, body, err := s.client.send(ctx, http.MethodGet, path, params, nil)
	if err != nil {
		return nil, err
	}
	if status == http.StatusAccepted {
		return nil, newAPIError(status, body)
	}
	var result models.Stock
	if err := decodeResult(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// reportFailedPrefix starts the message the server sends, with status 202,
// when WMS stock report generation has failed (StockController,
// getWmsStockReportAction). Pending and failed reports differ only in it.
const reportFailedPrefix = "Stock report generation has failed"

// IsReportPending reports whether err comes from [StockService.GetReport]
// for a report that is still being generated.
func IsReportPending(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusAccepted &&
		!strings.HasPrefix(apiErr.Message, reportFailedPrefix)
}

// IsReportFailed reports whether err comes from [StockService.GetReport] for
// a report whose generation has failed. Polling again will not help;
// generate a new report.
func IsReportFailed(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusAccepted &&
		strings.HasPrefix(apiErr.Message, reportFailedPrefix)
}

// UpdateProductStocks updates stock levels for one or more products.
func (s *StockService) UpdateProductStocks(ctx context.Context, req models.StockUpdateRequest) error {
	return s.client.doRequest(ctx, http.MethodPut, "/public-api/v1/products-stocks", nil, req, nil)
}
