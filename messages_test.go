package aiutils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestNewClient_MessagesNamespace(t *testing.T) {
	c := NewClient("ak-dev-test")
	if c.Messages == nil {
		t.Fatal("Messages namespace is nil")
	}
}

func TestMessages_Create(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/messages" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "claude-haiku-4-5" {
			t.Errorf("got model=%q", req.Model)
		}
		if req.MaxTokens != 256 {
			t.Errorf("got max_tokens=%d", req.MaxTokens)
		}
		if len(req.Messages) != 1 || req.Messages[0].Role != "user" {
			t.Errorf("got messages=%+v", req.Messages)
		}
		if content, ok := req.Messages[0].Content.(string); !ok || content != "Tell me a story" {
			t.Errorf("got content=%T %v", req.Messages[0].Content, req.Messages[0].Content)
		}
		stop := "end_turn"
		jsonResponse(w, 200, Message{
			ID: "msg-1", Type: "message", Role: "assistant", Model: "claude-haiku-4-5",
			Content:    []MessageContentBlock{{Type: "text", Text: "Hello!"}},
			StopReason: &stop,
			Usage:      MessageUsage{InputTokens: 10, OutputTokens: 5},
		})
	})
	defer ts.Close()

	resp, err := c.Messages.Create(context.Background(), MessageRequest{
		Model:     "claude-haiku-4-5",
		MaxTokens: 256,
		Messages:  []MessageParam{{Role: "user", Content: "Tell me a story"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "msg-1" {
		t.Errorf("got id=%q", resp.ID)
	}
	if resp.Type != "message" || resp.Role != "assistant" {
		t.Errorf("got type=%q role=%q", resp.Type, resp.Role)
	}
	if len(resp.Content) != 1 || resp.Content[0].Type != "text" || resp.Content[0].Text != "Hello!" {
		t.Errorf("got content=%+v", resp.Content)
	}
	if resp.StopReason == nil || *resp.StopReason != "end_turn" {
		t.Errorf("got stop_reason=%v", resp.StopReason)
	}
	if resp.Usage.InputTokens != 10 || resp.Usage.OutputTokens != 5 {
		t.Errorf("got usage=%+v", resp.Usage)
	}
}

func TestMessages_Create_WithParams(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.System == nil || *req.System != "You are a helpful assistant." {
			t.Errorf("got system=%v", req.System)
		}
		if req.Temperature == nil || *req.Temperature != 0.5 {
			t.Errorf("got temperature=%v", req.Temperature)
		}
		if req.TopK == nil || *req.TopK != 40 {
			t.Errorf("got top_k=%v", req.TopK)
		}
		if len(req.StopSequences) != 1 || req.StopSequences[0] != "\n\n" {
			t.Errorf("got stop_sequences=%v", req.StopSequences)
		}
		jsonResponse(w, 200, Message{ID: "msg-2", Type: "message", Role: "assistant", Model: "claude-haiku-4-5", Content: []MessageContentBlock{{Type: "text", Text: "ok"}}})
	})
	defer ts.Close()

	system := "You are a helpful assistant."
	temp := 0.5
	topK := 40
	_, err := c.Messages.Create(context.Background(), MessageRequest{
		Model:         "claude-haiku-4-5",
		MaxTokens:     128,
		Messages:      []MessageParam{{Role: "user", Content: "Hi"}},
		System:        &system,
		Temperature:   &temp,
		TopK:          &topK,
		StopSequences: []string{"\n\n"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMessages_Create_ContentBlocks(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		blocks, ok := req.Messages[0].Content.([]interface{})
		if !ok {
			t.Fatalf("expected []interface{} content, got %T", req.Messages[0].Content)
		}
		first, _ := blocks[0].(map[string]interface{})
		if first["type"] != "text" || first["text"] != "Hi" {
			t.Errorf("got block=%+v", first)
		}
		jsonResponse(w, 200, Message{ID: "msg-3", Type: "message", Role: "assistant", Model: "claude-haiku-4-5", Content: []MessageContentBlock{{Type: "text", Text: "ok"}}})
	})
	defer ts.Close()

	_, err := c.Messages.Create(context.Background(), MessageRequest{
		Model:     "claude-haiku-4-5",
		MaxTokens: 100,
		Messages:  []MessageParam{{Role: "user", Content: []MessageContentBlock{{Type: "text", Text: "Hi"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMessages_Stream(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages/stream" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		var req MessageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if !req.Stream {
			t.Error("stream flag not set on request body")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		fmt.Fprint(w, "event: message_start\n")
		fmt.Fprint(w, "data: {\"type\":\"message_start\",\"message\":{\"id\":\"msg-s1\"}}\n\n")
		fmt.Fprint(w, "event: content_block_start\n")
		fmt.Fprint(w, "data: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\n")
		fmt.Fprint(w, "data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"Hello\"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\n")
		fmt.Fprint(w, "data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\" world\"}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\n")
		fmt.Fprint(w, "data: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
		fmt.Fprint(w, "event: message_delta\n")
		fmt.Fprint(w, "data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":5}}\n\n")
		fmt.Fprint(w, "event: message_stop\n")
		fmt.Fprint(w, "data: {\"type\":\"message_stop\"}\n\n")
	})
	defer ts.Close()

	reader, err := c.Messages.Stream(context.Background(), MessageRequest{
		Model:     "claude-haiku-4-5",
		MaxTokens: 256,
		Messages:  []MessageParam{{Role: "user", Content: "Tell me a story"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	var gotEvents []string
	var text strings.Builder
	var outputTokens float64
	for {
		ev, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		gotEvents = append(gotEvents, ev.Event)
		if ev.Event == "content_block_delta" {
			delta, _ := ev.Data["delta"].(map[string]interface{})
			if txt, ok := delta["text"].(string); ok {
				text.WriteString(txt)
			}
		}
		if ev.Event == "message_delta" {
			usage, _ := ev.Data["usage"].(map[string]interface{})
			outputTokens, _ = usage["output_tokens"].(float64)
		}
	}

	want := []string{
		"message_start", "content_block_start",
		"content_block_delta", "content_block_delta",
		"content_block_stop", "message_delta", "message_stop",
	}
	if strings.Join(gotEvents, ",") != strings.Join(want, ",") {
		t.Errorf("got events=%v, want %v", gotEvents, want)
	}
	if text.String() != "Hello world" {
		t.Errorf("got text=%q, want %q", text.String(), "Hello world")
	}
	if outputTokens != 5 {
		t.Errorf("got output_tokens=%v, want 5", outputTokens)
	}
}
