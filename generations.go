package aiutils

import (
	"context"
	"fmt"
	"time"
)

const defaultGenerationTimeout = 300

// generationInflight reports whether a generation status is still in progress.
// The gateway vocabulary is "queued" / "running"; "processing" is the pre-E4
// alias and is accepted so a client polling an older gateway keeps working.
func generationInflight(status string) bool {
	switch status {
	case "queued", "running", "processing":
		return true
	}
	return false
}

// GenerationService provides access to the async media generation API.
type GenerationService struct {
	client *Client
}

// Create starts a generation and, if WaitForCompletion is set, polls until
// the generation reaches a terminal state ("completed", "failed", "timeout",
// "cancelled") or the timeout elapses.
func (s *GenerationService) Create(ctx context.Context, req GenerationRequest) (*GenerationResponse, error) {
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = defaultGenerationTimeout
	}
	req.Timeout = timeout

	var result GenerationResponse
	if err := s.client.do(ctx, "POST", "/v1/generations", req, &result); err != nil {
		return nil, err
	}

	if req.WaitForCompletion && generationInflight(result.Status) {
		deadline := time.Now().Add(time.Duration(timeout) * time.Second)
		for time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return &result, ctx.Err()
			case <-time.After(3 * time.Second):
			}

			polled, err := s.Get(ctx, result.ID)
			if err != nil {
				return nil, err
			}
			result = *polled
			if !generationInflight(result.Status) {
				break
			}
		}
	}

	return &result, nil
}

// Get fetches the current state of a generation by ID.
func (s *GenerationService) Get(ctx context.Context, id string) (*GenerationResponse, error) {
	var result GenerationResponse
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/v1/generations/%s", id), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Stream opens an SSE stream of progress events for a generation.
func (s *GenerationService) Stream(ctx context.Context, id string) (*GenerationStreamReader, error) {
	resp, err := s.client.doStream(ctx, "GET", fmt.Sprintf("/v1/generations/%s/stream", id), nil)
	if err != nil {
		return nil, err
	}
	return &GenerationStreamReader{sse: NewSSEReader(resp.Body)}, nil
}
