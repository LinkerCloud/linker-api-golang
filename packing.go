package linkercloud

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/linkercloud/linker-api-golang/models"
)

// PackingService handles communication with the Packing endpoints of the
// Linker Cloud API.
type PackingService struct {
	client *Client
}

// GetContainers returns the packing containers of the order identified by
// orderID (the order's MongoDB id).
func (s *PackingService) GetContainers(ctx context.Context, orderID string) (*Page[models.PackingContainer], error) {
	var result Page[models.PackingContainer]
	path := fmt.Sprintf("/public-api/v1/orders/%s/packingcontainers", url.PathEscape(orderID))
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetMaterials returns the packing materials used for the order identified by
// orderID (the order's MongoDB id).
func (s *PackingService) GetMaterials(ctx context.Context, orderID string) (*Page[models.OrderMaterial], error) {
	var result Page[models.OrderMaterial]
	path := fmt.Sprintf("/public-api/v1/orders/%s/packingmaterials", url.PathEscape(orderID))
	if err := s.client.doRequest(ctx, http.MethodGet, path, nil, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
