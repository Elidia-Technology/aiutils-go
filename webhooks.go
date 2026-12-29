package aiutils

import (
	"context"
	"net/url"
	"strconv"
)

// WebhookService provides access to the webhooks API.
type WebhookService struct {
	client *Client
}

// SetWebhookParams configures the developer's webhook endpoint.
type SetWebhookParams struct {
	URL    string   `json:"url"`
	Events []string `json:"events,omitempty"`
	Secret string   `json:"secret,omitempty"`
}

// DeliveryParams controls pagination when listing webhook deliveries.
type DeliveryParams struct {
	Limit        int
	After        string
	AutoPaginate bool
}

// GetConfig fetches the current webhook configuration.
func (s *WebhookService) GetConfig(ctx context.Context) (*WebhookConfig, error) {
	var result WebhookConfig
	if err := s.client.do(ctx, "GET", "/v1/webhooks/config", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetConfig creates or replaces the webhook configuration.
func (s *WebhookService) SetConfig(ctx context.Context, params SetWebhookParams) (*WebhookConfig, error) {
	var result WebhookConfig
	if err := s.client.do(ctx, "POST", "/v1/webhooks/config", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteConfig removes the webhook configuration.
func (s *WebhookService) DeleteConfig(ctx context.Context) error {
	return s.client.do(ctx, "DELETE", "/v1/webhooks/config", nil, nil)
}

// ListDeliveries lists webhook deliveries, optionally auto-paginating through all pages.
func (s *WebhookService) ListDeliveries(ctx context.Context, params *DeliveryParams) (*WebhookDeliveryList, error) {
	q := url.Values{}
	if params != nil {
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.After != "" {
			q.Set("after", params.After)
		}
	}

	var result WebhookDeliveryList
	if err := s.client.doWithQuery(ctx, "/v1/webhooks/deliveries", q, &result); err != nil {
		return nil, err
	}

	if params != nil && params.AutoPaginate {
		all := append([]WebhookDelivery{}, result.Deliveries...)
		hasMore := result.HasMore
		for hasMore && len(all) > 0 {
			cursor := all[len(all)-1].CreatedAt
			pq := url.Values{}
			if params.Limit > 0 {
				pq.Set("limit", strconv.Itoa(params.Limit))
			}
			pq.Set("after", cursor)

			var page WebhookDeliveryList
			if err := s.client.doWithQuery(ctx, "/v1/webhooks/deliveries", pq, &page); err != nil {
				return nil, err
			}
			if len(page.Deliveries) == 0 {
				break
			}
			all = append(all, page.Deliveries...)
			hasMore = page.HasMore
		}
		result.Deliveries = all
		result.HasMore = false
	}

	return &result, nil
}
