package aiutils

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
)

// MessagesService provides access to the Anthropic-compatible Messages API
// (POST /v1/messages and POST /v1/messages/stream).
type MessagesService struct {
	client *Client
}

// MessageContentBlock is one content block in an Anthropic message. The
// gateway emits text blocks: {"type":"text","text":...}.
type MessageContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// MessageParam is one element of MessageRequest.Messages. Content is either a
// plain string or a []MessageContentBlock — the Anthropic wire format accepts
// both.
type MessageParam struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

// MessageRequest is the body of POST /v1/messages and POST /v1/messages/stream.
// MaxTokens is required by the Anthropic shape.
type MessageRequest struct {
	Model         string         `json:"model"`
	MaxTokens     int            `json:"max_tokens"`
	Messages      []MessageParam `json:"messages"`
	System        *string        `json:"system,omitempty"`
	Temperature   *float64       `json:"temperature,omitempty"`
	TopP          *float64       `json:"top_p,omitempty"`
	TopK          *int           `json:"top_k,omitempty"`
	StopSequences []string       `json:"stop_sequences,omitempty"`
	Stream        bool           `json:"stream,omitempty"`
}

// MessageUsage reports token consumption for a message.
type MessageUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Message is the Anthropic Message object returned by POST /v1/messages.
type Message struct {
	ID           string                `json:"id"`
	Type         string                `json:"type"`
	Role         string                `json:"role"`
	Model        string                `json:"model"`
	Content      []MessageContentBlock `json:"content"`
	StopReason   *string               `json:"stop_reason"`
	StopSequence *string               `json:"stop_sequence"`
	Usage        MessageUsage          `json:"usage"`
}

// Create sends a non-streaming Anthropic Messages request and returns the
// resulting Message object.
func (s *MessagesService) Create(ctx context.Context, req MessageRequest) (*Message, error) {
	var result Message
	if err := s.client.do(ctx, "POST", "/v1/messages", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Stream sends an Anthropic Messages request and parses the SSE event sequence
// (message_start, content_block_start, content_block_delta, content_block_stop,
// message_delta, message_stop). Each call to Next returns one event; io.EOF
// marks the end of the stream.
func (s *MessagesService) Stream(ctx context.Context, req MessageRequest) (*MessageStreamReader, error) {
	req.Stream = true
	resp, err := s.client.doStream(ctx, "POST", "/v1/messages/stream", req)
	if err != nil {
		return nil, err
	}
	return newMessageStreamReader(resp.Body), nil
}

// MessageStreamEvent is a single Anthropic SSE event: the event name plus its
// parsed JSON payload.
type MessageStreamEvent struct {
	Event string                 `json:"event"`
	Data  map[string]interface{} `json:"data"`
}

// MessageStreamReader iterates over Anthropic SSE events. Each event is emitted
// as an "event: <name>" line paired with a following "data: <json>" line, so
// unlike SSEReader it tracks the event name across lines.
type MessageStreamReader struct {
	scanner *bufio.Scanner
	body    io.ReadCloser
}

func newMessageStreamReader(body io.ReadCloser) *MessageStreamReader {
	return &MessageStreamReader{
		scanner: bufio.NewScanner(body),
		body:    body,
	}
}

// Next returns the next parsed SSE event. Returns io.EOF when the stream ends
// or a [DONE] marker is received.
func (r *MessageStreamReader) Next() (*MessageStreamEvent, error) {
	var eventName string
	for r.scanner.Scan() {
		line := r.scanner.Text()

		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		if strings.HasPrefix(line, "event: ") {
			eventName = strings.TrimSpace(line[7:])
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			data := line[6:]
			if data == "[DONE]" {
				return nil, io.EOF
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(data), &payload); err != nil {
				continue
			}
			// If the gateway omitted the "event:" line, derive the name from
			// the payload's own "type" field.
			if eventName == "" {
				if t, ok := payload["type"].(string); ok {
					eventName = t
				}
			}
			ev := &MessageStreamEvent{Event: eventName, Data: payload}
			eventName = ""
			return ev, nil
		}
	}

	if err := r.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

// Close releases the underlying stream.
func (r *MessageStreamReader) Close() error {
	return r.body.Close()
}
