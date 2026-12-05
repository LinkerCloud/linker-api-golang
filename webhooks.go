package linkercloud

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// WebhooksService handles communication with the Integration Webhook endpoints
// of the Linker Cloud API.
type WebhooksService struct {
	client *Client
}

// Webhook actions the server acts on. The server compares the action
// case-sensitively and accepts any other value without doing anything.
const (
	WebhookFulfilled = "fulfilled"
	WebhookCancelled = "cancelled"
	WebhookDeleted   = "deleted"
	WebhookUpdated   = "updated"
)

// Trigger fires the webhook for the given action (one of WebhookFulfilled,
// WebhookCancelled, WebhookDeleted, WebhookUpdated) and integration.
// The body structure is integration-specific — consult the documentation for
// your integration adapter. It typically contains order identification fields
// (external_id or client_order_number) and action-specific data.
func (s *WebhooksService) Trigger(ctx context.Context, action, integrationName string, body any) error {
	path := fmt.Sprintf("/public-api/v1/integrationwebhooks/%s/webhooks/%s", url.PathEscape(action), url.PathEscape(integrationName))
	return s.client.doRequest(ctx, http.MethodPost, path, nil, body, nil)
}
