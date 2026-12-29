package aiutils

import "context"

// ImageService provides access to the image generation API.
type ImageService struct {
	client *Client
}

// Generate creates one or more images from a text prompt.
func (s *ImageService) Generate(ctx context.Context, req ImageRequest) (*ImageResponse, error) {
	var result ImageResponse
	if err := s.client.do(ctx, "POST", "/v1/images/generations", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
