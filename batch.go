package aiutils

import "context"

// BatchService provides access to the batch API.
type BatchService struct {
	client *Client
}

// Create submits a batch of requests for asynchronous processing.
func (s *BatchService) Create(ctx context.Context, requests []BatchRequestItem) (*BatchResponse, error) {
	body := map[string]interface{}{"requests": requests}

	var result BatchResponse
	if err := s.client.do(ctx, "POST", "/v1/batch", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Status fetches the current status and results of a batch.
func (s *BatchService) Status(ctx context.Context, batchID string) (*BatchResponse, error) {
	var result BatchResponse
	if err := s.client.do(ctx, "GET", "/v1/batch/"+batchID, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
