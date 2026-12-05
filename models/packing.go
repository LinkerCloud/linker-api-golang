package models

// Container is a Linker Cloud API resource.
type Container struct {
	Products []*ContainerProduct `json:"products,omitempty"`
}

// ContainerProduct is a product within a packing [Container].
type ContainerProduct struct {
	SKU      string `json:"sku,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
}

// PackingContainer represents a packing container from the WMS.
// Only the most commonly needed fields are mapped; the full server
// entity has 30+ fields.
// PackingContainer is a packed container (parcel, box, pallet) of an order,
// as returned by PackingService.GetContainers.
type PackingContainer struct {
	ID                  string                 `json:"id,omitempty"`
	UUID                string                 `json:"uuid,omitempty"`
	Reference           string                 `json:"reference,omitempty"`
	AdditionalReference string                 `json:"additional_reference,omitempty"`
	Number              string                 `json:"number,omitempty"`
	ExternalNumber      string                 `json:"external_number,omitempty"`
	ExternalID          string                 `json:"external_id,omitempty"`
	Status              string                 `json:"status,omitempty"`
	Items               []*ContainerItem       `json:"items,omitempty"`
	Tags                []*PackingContainerTag `json:"tags,omitempty"`
	TrackingNumber      string                 `json:"tracking_number,omitempty"`
	PackageOperator     string                 `json:"package_operator,omitempty"`
	PackageID           string                 `json:"package_id,omitempty"`
	PackageType         string                 `json:"package_type,omitempty"`
	Weight              *float64               `json:"weight,omitempty"`
	WeightUnit          string                 `json:"weight_unit,omitempty"`
	Width               *float64               `json:"width,omitempty"`
	Height              *float64               `json:"height,omitempty"`
	Depth               *float64               `json:"depth,omitempty"`
	DimensionsUnit      string                 `json:"dimensions_unit,omitempty"`
	LabelIndex          *int64                 `json:"label_index,omitempty"`
	CreatingProcess     string                 `json:"creating_process,omitempty"`
	Repacked            *bool                  `json:"repacked,omitempty"`
	Processed           *bool                  `json:"processed,omitempty"`
	CustomProperties    JSONObject             `json:"custom_properties,omitempty"`
	LocationSymbol      string                 `json:"location_symbol,omitempty"`
	DispatchDate        string                 `json:"dispatch_date,omitempty"`
	DepotID             *int64                 `json:"depot_id,omitempty"`
	CreatedBy           string                 `json:"created_by,omitempty"`
	UpdatedBy           string                 `json:"updated_by,omitempty"`
	CreatedAt           string                 `json:"created_at,omitempty"`
}

// ContainerItem is one item packed in a [PackingContainer].
type ContainerItem struct {
	ID                        string   `json:"id,omitempty"`
	Name                      string   `json:"name,omitempty"`
	SKU                       string   `json:"sku,omitempty"`
	Quantity                  *int64   `json:"quantity,omitempty"`
	OkQuantity                *int64   `json:"ok_quantity,omitempty"`
	DamagedQuantity           *int64   `json:"damaged_quantity,omitempty"`
	MissingQuantity           *int64   `json:"missing_quantity,omitempty"`
	ReorderedQuantity         *int64   `json:"reordered_quantity,omitempty"`
	ConfirmedQuantity         *int64   `json:"confirmed_quantity,omitempty"`
	SerialNumbers             []any    `json:"serial_numbers,omitempty"`
	LotNumber                 string   `json:"lot_number,omitempty"`
	ExpirationDate            string   `json:"expiration_date,omitempty"`
	CustomProperties          []any    `json:"custom_properties,omitempty"`
	Weight                    *float64 `json:"weight,omitempty"`
	SingleItemWeight          *float64 `json:"single_item_weight,omitempty"`
	Invoiced                  *bool    `json:"invoiced,omitempty"`
	ProcessedInExternalSystem *bool    `json:"processed_in_external_system,omitempty"`
	IsPromotionalItem         *bool    `json:"is_promotional_item,omitempty"`
}

// PackingContainerTag is a tag attached to a [PackingContainer].
type PackingContainerTag struct {
	ID        string `json:"id,omitempty"`
	Tag       string `json:"tag,omitempty"`
	CreatedBy string `json:"created_by,omitempty"`
	UpdatedBy string `json:"updated_by,omitempty"`
}

// PickupRequest is the request body for POST /pickups.
type PickupRequest struct {
	// PickupDate is the requested pickup date in YYYY-MM-DD format (required).
	PickupDate string `json:"pickupDate"`
	// Provider is the delivery provider name, e.g. "POCZTA_POLSKA" (required).
	Provider string `json:"provider"`
	// Notify sends an email report to configured recipients when true.
	Notify bool `json:"notify"`
	// ForcePickup forces report generation when true.
	ForcePickup bool `json:"forcePickup"`
}

// PackingSuggestion is a Linker Cloud API resource.
type PackingSuggestion struct {
	Reference   string       `json:"reference,omitempty"`
	Status      string       `json:"status,omitempty"`
	RequestedAt string       `json:"requested_at,omitempty"`
	FulfilledAt string       `json:"fulfilled_at,omitempty"`
	FulfilledBy string       `json:"fulfilled_by,omitempty"`
	Containers  []*Container `json:"containers,omitempty"`
}
