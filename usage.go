package aiutils

import (
	"context"
	"net/url"
	"strconv"
)

// UsageService provides access to the usage and analytics API.
type UsageService struct {
	client *Client
}

// UsageRequestParams filters the request log returned by Requests.
type UsageRequestParams struct {
	Limit  int
	Model  string
	Status string
	After  string
}

// Requests returns a page of individual API request log entries.
func (s *UsageService) Requests(ctx context.Context, params *UsageRequestParams) (*UsageRequestList, error) {
	q := url.Values{}
	if params != nil {
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Model != "" {
			q.Set("model", params.Model)
		}
		if params.Status != "" {
			q.Set("status", params.Status)
		}
		if params.After != "" {
			q.Set("after", params.After)
		}
	}

	var result UsageRequestList
	if err := s.client.doWithQuery(ctx, "/v1/usage/requests", q, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ByKey returns per-key usage totals over the given number of days (default 30).
func (s *UsageService) ByKey(ctx context.Context, days int) (*KeyUsageReport, error) {
	if days <= 0 {
		days = 30
	}
	q := url.Values{}
	q.Set("days", strconv.Itoa(days))

	var result KeyUsageReport
	if err := s.client.doWithQuery(ctx, "/v1/usage/by-key", q, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AnalyticsDaily returns daily usage analytics over the given number of days (default 30).
func (s *UsageService) AnalyticsDaily(ctx context.Context, days int) (map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}
	q := url.Values{}
	q.Set("days", strconv.Itoa(days))

	var result map[string]interface{}
	if err := s.client.doWithQuery(ctx, "/v1/usage/analytics/daily", q, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AnalyticsByModel returns usage analytics grouped by model over the given number of days (default 30).
func (s *UsageService) AnalyticsByModel(ctx context.Context, days int) (map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}
	q := url.Values{}
	q.Set("days", strconv.Itoa(days))

	var result map[string]interface{}
	if err := s.client.doWithQuery(ctx, "/v1/usage/analytics/by-model", q, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AnalyticsByProvider returns usage analytics grouped by provider over the given number of days (default 30).
func (s *UsageService) AnalyticsByProvider(ctx context.Context, days int) (map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}
	q := url.Values{}
	q.Set("days", strconv.Itoa(days))

	var result map[string]interface{}
	if err := s.client.doWithQuery(ctx, "/v1/usage/analytics/by-provider", q, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AnalyticsTopEndpoints returns the top endpoints by usage over the given number of days (default 30, limit default 10).
func (s *UsageService) AnalyticsTopEndpoints(ctx context.Context, days int, limit int) (map[string]interface{}, error) {
	if days <= 0 {
		days = 30
	}
	if limit <= 0 {
		limit = 10
	}
	q := url.Values{}
	q.Set("days", strconv.Itoa(days))
	q.Set("limit", strconv.Itoa(limit))

	var result map[string]interface{}
	if err := s.client.doWithQuery(ctx, "/v1/usage/analytics/top-endpoints", q, &result); err != nil {
		return nil, err
	}
	return result, nil
}
