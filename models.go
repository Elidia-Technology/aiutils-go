package aiutils

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ModelService provides access to the model catalog and pricing APIs.
type ModelService struct {
	client *Client
}

// ModelListParams filters and paginates the model catalog listing.
type ModelListParams struct {
	Category string
	Vendor   string
	Search   string
	Page     int
	PageSize int
}

// List returns available models, optionally filtered and paginated.
func (s *ModelService) List(ctx context.Context, params *ModelListParams) (*ModelListResponse, error) {
	query := url.Values{}
	if params != nil {
		if params.Category != "" {
			query.Set("category", params.Category)
		}
		if params.Vendor != "" {
			query.Set("vendor", params.Vendor)
		}
		if params.Search != "" {
			query.Set("search", params.Search)
		}
		if params.Page != 0 {
			query.Set("page", strconv.Itoa(params.Page))
		}
		if params.PageSize != 0 {
			query.Set("page_size", strconv.Itoa(params.PageSize))
		}
	}

	var result ModelListResponse
	if err := s.client.doWithQuery(ctx, "/v1/models", query, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Get returns detailed information, including input/output schema, for a single model.
func (s *ModelService) Get(ctx context.Context, id string) (*ModelDetailResponse, error) {
	var result ModelDetailResponse
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/v1/models/%s", id), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Pricing estimates the DT/USD cost of running a model with the given parameters.
func (s *ModelService) Pricing(ctx context.Context, model string, parameters map[string]interface{}) (*PricingEstimate, error) {
	body := map[string]interface{}{
		"model":      model,
		"parameters": parameters,
	}
	var result PricingEstimate
	if err := s.client.do(ctx, "POST", "/v1/pricing/estimate", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPricing returns the per-unit catalog price card for one model from
// GET /v1/models/{model_id}/pricing. Unlike Pricing, which estimates DT for a
// specific request, this reads the model's catalog pricing directly and needs
// no request parameters.
func (s *ModelService) GetPricing(ctx context.Context, modelID string) (*ModelCatalogPricing, error) {
	var result ModelCatalogPricing
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/v1/models/%s/pricing", modelID), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
