package aiutils

import "context"

// EmbeddingService provides access to the embeddings API.
type EmbeddingService struct {
	client *Client
}

// Create generates embeddings for the given input.
func (s *EmbeddingService) Create(ctx context.Context, req EmbeddingRequest) (*EmbeddingResponse, error) {
	var result EmbeddingResponse
	if err := s.client.do(ctx, "POST", "/v1/embeddings", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
