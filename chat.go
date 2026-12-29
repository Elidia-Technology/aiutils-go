package aiutils

import (
	"context"
	"fmt"
)

// ChatService provides access to the chat completions API.
type ChatService struct {
	client *Client
}

// Create sends a chat completion request and returns the full response.
//
// req.Stream must stay false: the gateway answers POST /v1/chat/completions
// with SSE when stream is true, and Create parses a single JSON reply.
// Use Chat.Stream instead for streaming responses.
func (s *ChatService) Create(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if req.Stream {
		return nil, fmt.Errorf("aiutils: create(stream=true) is not supported: the gateway answers POST /v1/chat/completions with SSE when stream is true, and create() parses a single JSON reply. Call Chat.Stream(ctx, req) instead.")
	}
	var result ChatResponse
	if err := s.client.do(ctx, "POST", "/v1/chat/completions", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Stream sends a chat completion request and streams the response as SSE chunks.
func (s *ChatService) Stream(ctx context.Context, req ChatRequest) (*ChatStreamReader, error) {
	req.Stream = true
	resp, err := s.client.doStream(ctx, "POST", "/v1/chat/completions/stream", req)
	if err != nil {
		return nil, err
	}
	return &ChatStreamReader{sse: NewSSEReader(resp.Body)}, nil
}
