package linkercloud

// Page is the pagination envelope returned by all Linker Cloud list endpoints.
// The API always wraps collection responses in this structure rather than
// returning a bare JSON array.
type Page[T any] struct {
	// Items contains the records for the current page.
	Items []T `json:"items"`
	// RecordsTotal is a record count whose meaning depends on the endpoint
	// (server behaviour as of 2026-12): records matching the filters for
	// orders and products; all records of the account for supplier orders;
	// only the number of items on this page for order returns.
	RecordsTotal int `json:"recordsTotal"`
	// RecordsFiltered is the number of records matching the filters for
	// orders, products and supplier orders, and the number of items on this
	// page for order returns.
	RecordsFiltered int `json:"recordsFiltered"`
}
