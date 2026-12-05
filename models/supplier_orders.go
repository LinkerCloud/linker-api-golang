package models

import "encoding/json"

// Supplier is a Linker Cloud API resource.
type Supplier struct {
	ID         string `json:"id,omitempty"`
	ExternalID *int64 `json:"external_id,omitempty"`
	Code       string `json:"code,omitempty"`
	Name       string `json:"name,omitempty"`
	Email      string `json:"email,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Country    string `json:"country,omitempty"`
	FullName   string `json:"full_name,omitempty"`
	Nip        string `json:"nip,omitempty"`
	Regon      string `json:"regon,omitempty"`
	PostCode   string `json:"post_code,omitempty"`
	City       string `json:"city,omitempty"`
	Street     string `json:"street,omitempty"`
	DepotID    *int64 `json:"depot_id,omitempty"`
	WMSId      string `json:"wms_id,omitempty"`
}

// SupplierOrder is a Linker Cloud API resource.
type SupplierOrder struct {
	ID                          string                `json:"id,omitempty"`
	UUID                        string                `json:"uuid,omitempty"`
	Supplier                    *int64                `json:"supplier,omitempty"`
	SupplierID                  string                `json:"supplier_id,omitempty"`
	Items                       []*SupplierOrderItem  `json:"items,omitempty"`
	ExternalID                  StringOrNumber        `json:"external_id,omitempty"`
	Number                      string                `json:"number,omitempty"`
	DepotID                     *int64                `json:"depot_id,omitempty"`
	OrderDate                   string                `json:"order_date,omitempty"`
	ExecutionDate               string                `json:"execution_date,omitempty"`
	Installment                 *Number               `json:"installment,omitempty"`
	Priority                    *Number               `json:"priority,omitempty"`
	ClientOrderNumber           string                `json:"client_order_number,omitempty"`
	Type                        *Number               `json:"type,omitempty"`
	AutoNumber                  *Number               `json:"auto_number,omitempty"`
	PriceGross                  *Number               `json:"price_gross,omitempty"`
	PriceNet                    *Number               `json:"price_net,omitempty"`
	PriceGrossInForeignCurrency *Number               `json:"price_gross_in_foreign_currency,omitempty"`
	PriceNetInForeignCurrency   *Number               `json:"price_net_in_foreign_currency,omitempty"`
	ExchangeRate                *Number               `json:"exchange_rate,omitempty"`
	CurrencySymbol              string                `json:"currency_symbol,omitempty"`
	DocumentInForeignCurrency   *bool                 `json:"document_in_foreign_currency,omitempty"`
	ExchangeRateDate            string                `json:"exchange_rate_date,omitempty"`
	OrderStatus                 string                `json:"order_status,omitempty"`
	InternalState               string                `json:"internal_state,omitempty"`
	Comments                    string                `json:"comments,omitempty"`
	Discount                    *Number               `json:"discount,omitempty"`
	ExportedToWMS               *bool                 `json:"exported_to_w_m_s,omitempty"`
	ExportedAt                  string                `json:"exported_at,omitempty"`
	SupplierObject              *Supplier             `json:"supplierObject,omitempty"`
	IsReturn                    *bool                 `json:"is_return,omitempty"`
	IsConsistent                *bool                 `json:"is_consistent,omitempty"`
	ReturnNumber                string                `json:"returnNumber,omitempty"`
	OrderNumber                 string                `json:"orderNumber,omitempty"`
	StatusHistory               []*StatusHistoryEntry `json:"status_history,omitempty"`
	WMSId                       StringOrNumber        `json:"wms_id,omitempty"`
	NumberOfParcels             *Number               `json:"number_of_parcels,omitempty"`
	NumberOfPallets             *Number               `json:"number_of_pallets,omitempty"`
	NumberOfContainers          *Number               `json:"number_of_containers,omitempty"`
	CreatedBy                   string                `json:"created_by,omitempty"`
	CreatedAt                   string                `json:"createdAt,omitempty"`
	UpdatedAt                   string                `json:"updatedAt,omitempty"`
	IntegrationClientName       string                `json:"integration_client_name,omitempty"`
	RejectionReason             string                `json:"rejection_reason,omitempty"`
	IsVerified                  *bool                 `json:"is_verified,omitempty"`
	CustomProperties            []any                 `json:"custom_properties,omitempty"`
	AssignedFulfillmentSite     string                `json:"assigned_fulfillment_site,omitempty"`
	IsPartial                   *bool                 `json:"is_partial,omitempty"`
}

// SupplierOrderItem is a Linker Cloud API resource.
type SupplierOrderItem struct {
	ID                          string         `json:"id,omitempty"`
	Order                       *SupplierOrder `json:"order,omitempty"`
	ExternalID                  StringOrNumber `json:"external_id,omitempty"`
	ProductExternalID           StringOrNumber `json:"product_external_id,omitempty"`
	VariantExternalID           StringOrNumber `json:"variant_external_id,omitempty"`
	SKU                         string         `json:"sku,omitempty"`
	EAN                         string         `json:"ean,omitempty"`
	VATCode                     string         `json:"vat_code,omitempty"`
	Ordered                     *Number        `json:"ordered,omitempty"`
	Realized                    *Number        `json:"realized,omitempty"`
	ToBook                      *Number        `json:"to_book,omitempty"`
	ToAchieve                   *Number        `json:"to_achieve,omitempty"`
	PriceGross                  *Number        `json:"price_gross,omitempty"`
	PriceNet                    *Number        `json:"price_net,omitempty"`
	PriceGrossInForeignCurrency *Number        `json:"price_gross_in_foreign_currency,omitempty"`
	PriceNetInForeignCurrency   *Number        `json:"price_net_in_foreign_currency,omitempty"`
	Converter                   *Number        `json:"converter,omitempty"`
	Unit                        string         `json:"unit,omitempty"`
	Margin                      *Number        `json:"margin,omitempty"`
	Description                 string         `json:"description,omitempty"`
	Weight                      *Number        `json:"weight,omitempty"`
	Width                       *Number        `json:"width,omitempty"`
	Length                      *Number        `json:"length,omitempty"`
	Depth                       *Number        `json:"depth,omitempty"`
	Category                    string         `json:"category,omitempty"`
	CreatedAt                   string         `json:"created_at,omitempty"`
	UpdatedAt                   string         `json:"updated_at,omitempty"`
	LotNumber                   string         `json:"lot_number,omitempty"`
	ExpirationDate              string         `json:"expiration_date,omitempty"`
	NetPurchasePrice            *Number        `json:"net_purchase_price,omitempty"`
	GrossPurchasePrice          *Number        `json:"gross_purchase_price,omitempty"`
	Sources                     any            `json:"sources,omitempty"`
	ShippedQuantity             *Number        `json:"shipped_quantity,omitempty"`
	DamagedQuantity             *Number        `json:"damaged_quantity,omitempty"`
	SingleBoxQuantity           *Number        `json:"single_box_quantity,omitempty"`
	BoxNumber                   string         `json:"box_number,omitempty"`
	IsExpirable                 *bool          `json:"is_expirable,omitempty"`
	HasBatchNumber              *bool          `json:"has_batch_number,omitempty"`
	IsBio                       *bool          `json:"is_bio,omitempty"`
	IsFood                      *bool          `json:"is_food,omitempty"`
	IsInsert                    *bool          `json:"is_insert,omitempty"`
	IsFragile                   *bool          `json:"is_fragile,omitempty"`
	ProductType                 string         `json:"product_type,omitempty"`
}

// SupplierOrderItemInput is a Linker Cloud API resource.
type SupplierOrderItemInput struct {
	ID                 string   `json:"id,omitempty"`
	ExternalID         string   `json:"externalId,omitempty"`
	ProductExternalID  string   `json:"productExternalId,omitempty"`
	VariantExternalID  string   `json:"variantExternalId,omitempty"`
	VATCode            string   `json:"vatCode,omitempty"`
	Ordered            int64    `json:"ordered"`
	PriceGross         *float64 `json:"priceGross,omitempty"`
	PriceNet           *float64 `json:"priceNet,omitempty"`
	Converter          string   `json:"converter,omitempty"`
	Unit               string   `json:"unit,omitempty"`
	Margin             *float64 `json:"margin,omitempty"`
	Description        string   `json:"description,omitempty"`
	SKU                string   `json:"sku,omitempty"`
	EAN                string   `json:"ean,omitempty"`
	Weight             string   `json:"weight,omitempty"`
	Width              string   `json:"width,omitempty"`
	Length             string   `json:"length,omitempty"`
	Depth              string   `json:"depth,omitempty"`
	Category           string   `json:"category,omitempty"`
	ExpirationDate     string   `json:"expirationDate,omitempty"`
	NetPurchasePrice   string   `json:"netPurchasePrice,omitempty"`
	GrossPurchasePrice string   `json:"grossPurchasePrice,omitempty"`
	LotNumber          string   `json:"lotNumber,omitempty"`
	DamagedQuantity    string   `json:"damagedQuantity,omitempty"`
	ShippedQuantity    string   `json:"shippedQuantity,omitempty"`
	SingleBoxQuantity  int64    `json:"singleBoxQuantity"`
	BoxNumber          string   `json:"boxNumber,omitempty"`
	IsExpirable        string   `json:"is_expirable,omitempty"`
	HasBatchNumber     string   `json:"has_batch_number,omitempty"`
	IsBio              string   `json:"isBio,omitempty"`
	IsFood             string   `json:"isFood,omitempty"`
	IsInsert           string   `json:"isInsert,omitempty"`
	IsFragile          string   `json:"isFragile,omitempty"`
}

// SupplierOrderInput is a Linker Cloud API resource.
type SupplierOrderInput struct {
	DepotID *int64 `json:"depotId,omitempty"`
	// Order date, Y-m-d H:i:s
	OrderDate string `json:"orderDate"`
	// Date when order is expected by warehouse
	ExecutionDate string `json:"executionDate"`
	Installment   string `json:"installment,omitempty"`
	Priority      string `json:"priority,omitempty"`
	AutoNumber    string `json:"autoNumber,omitempty"`
	// Order total gross price
	PriceGross string `json:"priceGross,omitempty"`
	// Order total net price
	PriceNet string `json:"priceNet,omitempty"`
	// Order currency specified as ISO 4217, eg. USD, EUR, PLN.
	CurrencySymbol string `json:"currencySymbol,omitempty"`
	// Order comments
	Comments string `json:"comments,omitempty"`
	// Linker Supplier ID if existing
	Supplier       int64          `json:"supplier,omitempty"`
	SupplierObject *SupplierInput `json:"supplierObject"`
	// Is Inbound Order based on return?
	IsReturn *bool `json:"isReturn,omitempty"`
	// Order number in source system
	ClientOrderNumber string `json:"clientOrderNumber,omitempty"`
	// Expected quantity of pallets
	NumberOfPallets string `json:"numberOfPallets,omitempty"`
	// Expected quantity of parcels
	NumberOfParcels string `json:"numberOfParcels,omitempty"`
	// Expected quantity of containers
	NumberOfContainers string `json:"numberOfContainers,omitempty"`
	// Order items
	Items []*SupplierOrderItemInput `json:"items"`
	// Custom properties
	CustomProperties []*UnstructuredType `json:"customProperties"`
	IsConsistent     string              `json:"isConsistent,omitempty"`
	IsVerified       string              `json:"isVerified,omitempty"`
	// Fulfillment Site ID
	AssignedFulfillmentSite string `json:"assignedFulfillmentSite,omitempty"`
	// Supplier ID
	SupplierID string `json:"supplierId,omitempty"`
}

// SupplierInput is the supplier embedded in a [SupplierOrderInput].
type SupplierInput struct {
	// Supplier ID in external system
	ExternalID string `json:"externalId,omitempty"`
	// Supplier code
	Code string `json:"code,omitempty"`
	// Supplier name
	Name string `json:"name,omitempty"`
	// Supplier contact email
	Email string `json:"email,omitempty"`
	// Supplier full name
	FullName string `json:"fullName,omitempty"`
	// Supplier tax ID
	Nip string `json:"nip,omitempty"`
	// Supplier post code
	PostCode string `json:"postCode,omitempty"`
	// Supplier city
	City string `json:"city,omitempty"`
	// Supplier street
	Street string `json:"street,omitempty"`
	// Country code
	Country string `json:"country"`
}

// SupplierOrderConfirmation is the request body of
// POST /public-api/v1/supplierorders/confirms (SupplierOrdersService.Confirm).
type SupplierOrderConfirmation struct {
	// OrderNumber is the Linker number of the supplier order (required).
	OrderNumber string `json:"orderNumber"`
	// MultiDeliveryDocuments allows another delivery document for a supplier
	// order that already has one.
	MultiDeliveryDocuments bool `json:"multiDeliveryDocuments,omitempty"`
	// Items are the received items.
	Items []SupplierOrderConfirmationItem `json:"items,omitempty"`
}

// SupplierOrderConfirmationItem is one received item in a
// [SupplierOrderConfirmation].
type SupplierOrderConfirmationItem struct {
	SKU              string   `json:"sku"`
	QuantityReceived float64  `json:"quantityReceived"`
	QuantityDamaged  float64  `json:"quantityDamaged,omitempty"`
	QuantityShipped  float64  `json:"quantityShipped,omitempty"`
	LotNumber        string   `json:"lotNumber,omitempty"`
	SerialNumbers    []string `json:"serialNumbers,omitempty"`
	// ExpirationDate of the lot, as the WMS expects it (passed through).
	ExpirationDate string `json:"expirationDate,omitempty"`
}

// DeliveryDocument is a delivery document (goods received note) for a
// supplier order, as returned by SupplierOrdersService.Confirm.
type DeliveryDocument struct {
	ID             string                  `json:"id,omitempty"`
	RequestID      string                  `json:"request_id,omitempty"`
	DocumentID     string                  `json:"document_id,omitempty"`
	ShipFromID     *int64                  `json:"ship_from_id,omitempty"`
	ShipToID       *int64                  `json:"ship_to_id,omitempty"`
	DepotID        *int64                  `json:"depot_id,omitempty"`
	FulfilmentSite string                  `json:"fulfilment_site,omitempty"`
	Items          []*DeliveryDocumentItem `json:"items,omitempty"`
	CreatedAt      string                  `json:"created_at,omitempty"`
	UpdatedAt      string                  `json:"updated_at,omitempty"`
}

// DeliveryDocumentItem is one item of a [DeliveryDocument].
type DeliveryDocumentItem struct {
	SKU                 string   `json:"sku,omitempty"`
	Quantity            *float64 `json:"quantity,omitempty"`
	ShippedQuantity     *float64 `json:"shipped_quantity,omitempty"`
	DamagedQuantity     *float64 `json:"damaged_quantity,omitempty"`
	Unit                string   `json:"unit,omitempty"`
	ShippedUnit         string   `json:"shipped_unit,omitempty"`
	PurchaseDocument    string   `json:"purchase_document,omitempty"`
	DocumentReference   string   `json:"document_reference,omitempty"`
	Note                string   `json:"note,omitempty"`
	Price               *float64 `json:"price,omitempty"`
	Barcode             string   `json:"barcode,omitempty"`
	Surplus             *float64 `json:"surplus,omitempty"`
	Currency            string   `json:"currency,omitempty"`
	BatchNumber         string   `json:"batch_number,omitempty"`
	ReceivedBatchNumber string   `json:"received_batch_number,omitempty"`
	ExpiryDate          string   `json:"expiry_date,omitempty"`
	SerialNumbers       []string `json:"serial_numbers,omitempty"`
}

// UnmarshalJSON decodes both shapes the server uses for a supplier order:
// Create and Update return the serialized entity (createdAt, updatedAt,
// returnNumber, orderNumber, exported_to_w_m_s), while Get and List return
// the stored document (created_at, updated_at, return_number, order_number,
// exported_to_wms).
func (o *SupplierOrder) UnmarshalJSON(data []byte) error {
	type plain SupplierOrder
	var aux struct {
		plain
		CreatedAtDoc     string `json:"created_at"`
		UpdatedAtDoc     string `json:"updated_at"`
		ReturnNumberDoc  string `json:"return_number"`
		OrderNumberDoc   string `json:"order_number"`
		ExportedToWMSDoc *bool  `json:"exported_to_wms"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*o = SupplierOrder(aux.plain)
	if o.CreatedAt == "" {
		o.CreatedAt = aux.CreatedAtDoc
	}
	if o.UpdatedAt == "" {
		o.UpdatedAt = aux.UpdatedAtDoc
	}
	if o.ReturnNumber == "" {
		o.ReturnNumber = aux.ReturnNumberDoc
	}
	if o.OrderNumber == "" {
		o.OrderNumber = aux.OrderNumberDoc
	}
	if o.ExportedToWMS == nil {
		o.ExportedToWMS = aux.ExportedToWMSDoc
	}
	return nil
}
