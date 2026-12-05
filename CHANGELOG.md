# Changelog

## Unreleased

Changes since `4e3ae1c` (March 2026). The library has no tagged releases yet; this section lists what a user of that revision has to change.

### Breaking changes

Renamed types (the old names came from the OpenAPI generator; request bodies are now `…Input` or `…Request`, and the snake_case order entity is `OrderEntity`). There are no aliases for the old names.
- `Order2` → `OrderEntity`
- `OrderItem2` → `OrderEntityItem`
- `Customer2` → `OrderEntityCustomer`
- `OrderType` → `OrderInput`
- `OrderItemType` → `OrderItemInput`
- `OrderReturnType` → `OrderReturnInput`
- `OrderReturnItemType` → `OrderReturnItemInput`
- `SupplierOrderType` → `SupplierOrderInput`
- `SupplierOrderItemType` → `SupplierOrderItemInput`
- `SupplierType` → `SupplierInput`
- `ProductType` → `ProductInput`
- `ProductType2` → `ProductInputV2`
- `ShipmentType` → `CreatePackagesRequest`
- `ShipmentPackageType` → `PackageInput`
- `ItemType` → `PackageItemInput`
- `ItemBatchNumberType` → `BatchNumberInput`
- `ParcelType` → `Parcel`
- `AttachmentType` → `AttachmentUpload`
- `AttachmentPrintType` → `PrintLabelsRequest`

Orders
- `Orders.Create`, `Update` and `Patch` return `*models.Order`, the same shape as `Orders.Get` (were the snake_case entity type, which decoded with an empty id).
- `Orders.GetOriginalItems` returns `[]models.OrderEntityItem` (snake_case entity items; was `[]models.OrderItem`).
- `models.OrderEntity.ExternalID` is a `string`; `models.OrderEntity.InternalState` and `Status` are strings. The types `models.InternalOrderState` and `models.OrderStatus` are removed.
- Money fields of `models.OrderInput` (`CodAmount`, `ShipmentPrice`, `ShipmentPriceNet`, `Discount`) and `models.SupplierOrderInput` (`PriceGross`, `PriceNet`) are decimal strings such as `"23.32"`. `models.Money` is removed; the order currency is `CurrencySymbol`.
- `models.MarkPickedRequest.PickedContainers` is a list of containers, each a list of `models.PickedItem`; `models.PickedContainer` is now `[]PickedItem`.
- `models.StatusHistoryEntry.Time` is a `float64` (Unix seconds with fraction). Use `At()` for a `time.Time`.
- `models.OrderTransitionsResponse.AvailableTransitions` is `[]*models.OrderTransitionItem`.
- `models.OperatorsData.Extra` is a `models.JSONObject`.
- `models.ExternalDeliveryID.Status` is a `models.StringOrNumber`: endpoints other than `Orders.Get`/`List` return the stored raw status, which can be a number.
- `models.OrderEntity` gains `ID` and `UUID`.

Supplier orders
- `SupplierOrders.Create` and `Update` return `*models.SupplierOrder` (were the request type).
- `SupplierOrders.Confirm` takes a `models.SupplierOrderConfirmation` and returns `*models.DeliveryDocument`.
- `models.SupplierOrder.InternalState` is a `string`; `models.InternalSupplierOrderState` is removed.
- Numeric fields of `models.SupplierOrder` (except `Supplier`, `DepotID`) and of `models.SupplierOrderItem` are `*models.Number`, because `Get` and `List` return stored strings such as `"2"` for orders submitted through the API.
- `models.SupplierOrder.ExternalID` and `WMSId`, and `models.SupplierOrderItem.ExternalID`, `ProductExternalID` and `VariantExternalID` are `models.StringOrNumber`.

Products, stock, shipments, packing
- The boolean flags of `models.ProductInput` are `*bool` (use `models.Bool`); unset flags are no longer sent as `false`.
- `models.StockUpdateRequest.PublishStocks` is a `*bool`.
- `models.CreateShipmentsResponse.Packages` is `[]*models.ExternalDeliveryID`.
- `models.Parcel.WMSId` is an `*int64`.
- `Packing.GetContainers` returns `*Page[models.PackingContainer]` and `Packing.GetMaterials` `*Page[models.OrderMaterial]`; both models use the server's field names (snake_case, except the camelCase ones of `models.ContainerItem`).
- `LabelFormat` constants are lower case (`"png"`, `"pdf"`, `"zpl"`).

Behaviour
- `Stock.GetReport` returns `(nil, *APIError{StatusCode: 202})` while a report is pending or after generation failed; tell them apart with `IsReportPending` and `IsReportFailed`.
- Plain `http://` base URLs are refused unless the host is loopback; use `WithInsecureHTTP()` on a trusted network.
- When the context ends during the 429 `Retry-After` wait, the error wraps both the context error and the `*APIError` (use `errors.As`, not a type assertion).
- Requests with an empty, `.` or `..` path segment (e.g. `Orders.Get(ctx, "")`) fail before being sent.
- Responses larger than the size limit fail with an explicit error; `WithMaxResponseSize` with zero or a negative value keeps the 10 MB default.

### Fixed

- The API key is sent only to the base URL's scheme and host, never to a redirect target on another host or over a downgrade to http.
- `WithHTTPClient` with a client whose `Transport` is nil no longer panics.
- `Orders.Patch` sends only the fields that are set; it used to fail with 400 or delete the order's items, tags and custom properties.
- `Products.Create` on an existing SKU no longer clears unset collections and flags.
- Request field names the server ignored: `deliveryPointId`, `billingVatId`, `paymentTransactionId`, item `productExternalId`, supplier item `productExternalId`/`variantExternalId`.
- `OrderReturns.Create` uses the server's snake_case field names (it always failed with 400) and gains `ClientOrderNumber`.
- `Shipments.GetLabels` without a parcel id no longer sends a trailing slash.
- `Webhooks.Trigger` documented upper-case actions (`FULFILLED`, …), which the server accepts and ignores; the actions are lower case, now available as `WebhookFulfilled`, `WebhookCancelled`, `WebhookDeleted` and `WebhookUpdated`.
- Responses that failed to decode: orders and supplier orders with a status history, `MarkPicked`, tracking-number calls, supplier-order create/update/get/list, `Shipments.Create`, transitions (including `[]` for an order without a workflow), packing.
- `SupplierOrders.Get`/`List`: `created_at`, `updated_at`, `exported_to_wms`, `return_number` and `order_number` were always empty.

### Added

- `IsReportPending`, `IsReportFailed`, `WithInsecureHTTP`, `WebhookFulfilled`/`WebhookCancelled`/`WebhookDeleted`/`WebhookUpdated`, `models.Bool`, `models.JSONObject`, `models.Number`, `models.StringOrNumber`, `models.SupplierOrderConfirmation`, `models.SupplierOrderConfirmationItem`, `models.DeliveryDocument`, `models.DeliveryDocumentItem`, `models.ContainerItem`, `models.PackingContainerTag`, `models.PickedItem`.
- `User-Agent: linker-api-golang[/<version>]` on every request.
- CI (gofmt, vet, race tests, staticcheck, govulncheck) and server-shaped test fixtures in `models/testdata`.
