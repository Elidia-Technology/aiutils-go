package aiutils

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
)

// SSEEvent represents a single server-sent event.
type SSEEvent struct {
	Data string
	Done bool
}

// SSEReader reads SSE events from a stream line by line.
type SSEReader struct {
	scanner *bufio.Scanner
	body    io.ReadCloser
}

// NewSSEReader wraps an io.ReadCloser (typically an HTTP response body) for SSE parsing.
func NewSSEReader(body io.ReadCloser) *SSEReader {
	return &SSEReader{
		scanner: bufio.NewScanner(body),
		body:    body,
	}
}

// Next returns the next parsed SSE event. Returns io.EOF when the stream ends.
func (r *SSEReader) Next() (SSEEvent, error) {
	for r.scanner.Scan() {
		line := r.scanner.Text()

		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			data := line[6:]
			if data == "[DONE]" {
				return SSEEvent{Done: true}, nil
			}
			return SSEEvent{Data: data}, nil
		}
	}

	if err := r.scanner.Err(); err != nil {
		return SSEEvent{}, err
	}
	return SSEEvent{}, io.EOF
}

// Close releases the underlying stream.
func (r *SSEReader) Close() error {
	return r.body.Close()
}

// ChatStreamReader iterates over SSE chat completion chunks.
type ChatStreamReader struct {
	sse *SSEReader
}

// Next returns the next ChatStreamChunk. Returns io.EOF when the stream ends or [DONE] is received.
func (r *ChatStreamReader) Next() (*ChatStreamChunk, error) {
	for {
		event, err := r.sse.Next()
		if err != nil {
			return nil, err
		}
		if event.Done {
			return nil, io.EOF
		}
		var chunk ChatStreamChunk
		if err := json.Unmarshal([]byte(event.Data), &chunk); err != nil {
			continue
		}
		return &chunk, nil
	}
}

// Close releases the underlying stream.
func (r *ChatStreamReader) Close() error {
	return r.sse.Close()
}

// GenerationStreamReader iterates over SSE generation progress events.
type GenerationStreamReader struct {
	sse *SSEReader
}

// Next returns the next generation event. Returns io.EOF when done.
func (r *GenerationStreamReader) Next() (map[string]interface{}, error) {
	for {
		event, err := r.sse.Next()
		if err != nil {
			return nil, err
		}
		if event.Done {
			return nil, io.EOF
		}
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(event.Data), &m); err != nil {
			continue
		}
		return m, nil
	}
}

// Close releases the underlying stream.
func (r *GenerationStreamReader) Close() error {
	return r.sse.Close()
}
