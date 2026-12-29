package aiutils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testServer(handler http.HandlerFunc) (*httptest.Server, *Client) {
	ts := httptest.NewServer(handler)
	c := NewClient("ak-dev-test", WithBaseURL(ts.URL), WithMaxRetries(0))
	return ts, c
}

func jsonResponse(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

// ── Client Init ─────────────────────────────────────────────────

func TestNewClient_DefaultConfig(t *testing.T) {
	c := NewClient("ak-dev-test")
	if c.apiKey != "ak-dev-test" {
		t.Fatalf("got apiKey=%q, want ak-dev-test", c.apiKey)
	}
	if c.baseURL != defaultBaseURL {
		t.Fatalf("got baseURL=%q, want %q", c.baseURL, defaultBaseURL)
	}
	if c.maxRetries != 2 {
		t.Fatalf("got maxRetries=%d, want 2", c.maxRetries)
	}
}

func TestNewClient_CustomOptions(t *testing.T) {
	c := NewClient("ak-dev-test", WithBaseURL("http://localhost:9005"), WithMaxRetries(5))
	if c.baseURL != "http://localhost:9005" {
		t.Fatalf("got baseURL=%q", c.baseURL)
	}
	if c.maxRetries != 5 {
		t.Fatalf("got maxRetries=%d", c.maxRetries)
	}
}

func TestNewClient_AuthHeader(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer ak-dev-test" {
			t.Errorf("got auth=%q", auth)
		}
		ver := r.Header.Get("API-Version")
		if ver != apiVersion {
			t.Errorf("got api-version=%q", ver)
		}
		jsonResponse(w, 200, map[string]float64{"balance_dt": 100})
	})
	defer ts.Close()
	c.Wallet.Balance(context.Background())
}

func TestNewClient_AllNamespaces(t *testing.T) {
	c := NewClient("ak-dev-test")
	if c.Chat == nil || c.Audio == nil || c.Images == nil || c.Embeddings == nil || c.Generations == nil ||
		c.Models == nil || c.Wallet == nil || c.Billing == nil || c.Webhooks == nil ||
		c.Files == nil || c.Tools == nil || c.Batch == nil || c.Teams == nil ||
		c.Usage == nil || c.Referrals == nil || c.Account == nil ||
		c.Vault == nil || c.RAG == nil {
		t.Fatal("one or more namespaces is nil")
	}
}

func TestNewClient_StripTrailingSlash(t *testing.T) {
	c := NewClient("ak-dev-test", WithBaseURL("http://localhost:9005/"))
	if c.baseURL != "http://localhost:9005" {
		t.Fatalf("got baseURL=%q", c.baseURL)
	}
}

// ── Chat ────────────────────────────────────────────────────────

func TestChat_Create(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, ChatResponse{
			ID: "chat-1", Object: "chat.completion", Model: "gpt-4o", Provider: "openai",
			Usage:   ChatUsage{PromptTokens: 10, CompletionTokens: 50, TotalTokens: 60, DTConsumed: 2},
			Choices: []ChatChoice{{Index: 0, Message: ChatMessage{Role: "assistant", Content: "Hello!"}, FinishReason: "stop"}},
		})
	})
	defer ts.Close()
	resp, err := c.Chat.Create(context.Background(), ChatRequest{
		Model: "gpt-4o", Messages: []ChatMessage{{Role: "user", Content: "Hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Choices[0].Message.Content != "Hello!" {
		t.Errorf("got content=%q", resp.Choices[0].Message.Content)
	}
	if resp.Usage.DTConsumed != 2 {
		t.Errorf("got dt_consumed=%f", resp.Usage.DTConsumed)
	}
}

func TestChat_Create_WithParams(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var req ChatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Temperature == nil || *req.Temperature != 0.5 {
			t.Error("temperature not set")
		}
		if req.MaxTokens == nil || *req.MaxTokens != 2000 {
			t.Error("max_tokens not set")
		}
		jsonResponse(w, 200, ChatResponse{ID: "chat-2", Choices: []ChatChoice{{Message: ChatMessage{Content: "x"}}}})
	})
	defer ts.Close()
	temp := 0.5
	maxTok := 2000
	_, err := c.Chat.Create(context.Background(), ChatRequest{
		Model: "gpt-4o", Messages: []ChatMessage{{Role: "user", Content: "test"}},
		Temperature: &temp, MaxTokens: &maxTok,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestChat_Create_WithResponseFormat(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var req ChatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.ResponseFormat == nil || req.ResponseFormat.Type != "json_object" {
			t.Errorf("response_format not passed through: %+v", req.ResponseFormat)
		}
		jsonResponse(w, 200, ChatResponse{ID: "chat-rf", Choices: []ChatChoice{{Message: ChatMessage{Content: "{\"ok\":true}"}}}})
	})
	defer ts.Close()
	resp, err := c.Chat.Create(context.Background(), ChatRequest{
		Model:          "gpt-4o",
		Messages:       []ChatMessage{{Role: "user", Content: "Return JSON"}},
		ResponseFormat: &ResponseFormat{Type: "json_object"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Choices[0].Message.Content != "{\"ok\":true}" {
		t.Errorf("got content=%q", resp.Choices[0].Message.Content)
	}
}

func TestChat_Create_RejectsStream(t *testing.T) {
	calls := 0
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		calls++
		jsonResponse(w, 200, ChatResponse{ID: "chat-x", Choices: []ChatChoice{{Message: ChatMessage{Content: "x"}}}})
	})
	defer ts.Close()
	_, err := c.Chat.Create(context.Background(), ChatRequest{
		Model: "gpt-4o", Messages: []ChatMessage{{Role: "user", Content: "Hi"}}, Stream: true,
	})
	if err == nil {
		t.Fatal("expected error for stream=true, got nil")
	}
	if !strings.Contains(err.Error(), "Chat.Stream") {
		t.Errorf("got error=%q, want it to mention Chat.Stream", err.Error())
	}
	if calls != 0 {
		t.Errorf("got %d requests sent, want 0 (the guard must prevent the request)", calls)
	}
}

func TestChat_Create_AllowsOmittedOrFalseStream(t *testing.T) {
	calls := 0
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		calls++
		jsonResponse(w, 200, ChatResponse{ID: "chat-y", Choices: []ChatChoice{{Message: ChatMessage{Content: "ok"}}}})
	})
	defer ts.Close()
	// Stream omitted.
	if _, err := c.Chat.Create(context.Background(), ChatRequest{
		Model: "gpt-4o", Messages: []ChatMessage{{Role: "user", Content: "Hi"}},
	}); err != nil {
		t.Fatalf("stream omitted: unexpected error: %v", err)
	}
	// Stream explicitly false.
	if _, err := c.Chat.Create(context.Background(), ChatRequest{
		Model: "gpt-4o", Messages: []ChatMessage{{Role: "user", Content: "Hi"}}, Stream: false,
	}); err != nil {
		t.Fatalf("stream=false: unexpected error: %v", err)
	}
	if calls != 2 {
		t.Errorf("got %d requests sent, want 2", calls)
	}
}

func TestChat_Stream(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions/stream" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		fmt.Fprint(w, "data: {\"id\":\"s1\",\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"id\":\"s1\",\"choices\":[{\"delta\":{\"content\":\" world\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	})
	defer ts.Close()
	reader, err := c.Chat.Stream(context.Background(), ChatRequest{
		Model: "gpt-4o", Messages: []ChatMessage{{Role: "user", Content: "Hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var contents []string
	for {
		chunk, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(chunk.Choices) > 0 {
			contents = append(contents, chunk.Choices[0].Delta.Content)
		}
	}
	got := strings.Join(contents, "")
	if got != "Hello world" {
		t.Errorf("got %q, want 'Hello world'", got)
	}
}

// ── Audio ───────────────────────────────────────────────────────

func TestAudio_Transcribe(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/audio/transcriptions" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var req TranscriptionRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "fal/speech-to-text" {
			t.Errorf("got model=%q", req.Model)
		}
		if req.AudioURL == "" {
			t.Error("audio_url not set")
		}
		if req.Language != "en" {
			t.Errorf("got language=%q", req.Language)
		}
		jsonResponse(w, 200, TranscriptionResponse{
			ID: "asr-abc", Object: "audio.transcription", Text: "Hello world",
			Model: "fal/speech-to-text", DTConsumed: 1, CreatedAt: 1234.5,
		})
	})
	defer ts.Close()
	resp, err := c.Audio.Transcribe(context.Background(), TranscriptionRequest{
		Model: "fal/speech-to-text", AudioURL: "https://cdn.example.com/a.mp3", Language: "en",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "Hello world" {
		t.Errorf("got text=%q", resp.Text)
	}
	if resp.DTConsumed != 1 {
		t.Errorf("got dt_consumed=%f", resp.DTConsumed)
	}
}

// ── Images ──────────────────────────────────────────────────────

func TestImages_Generate(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/generations" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, ImageResponse{
			Created: 1721234567, Data: []ImageData{{URL: "https://cdn.aiutils.io/img.png"}},
		})
	})
	defer ts.Close()
	resp, err := c.Images.Generate(context.Background(), ImageRequest{Model: "dall-e-3", Prompt: "A cat"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("got %d images", len(resp.Data))
	}
	if resp.Data[0].URL != "https://cdn.aiutils.io/img.png" {
		t.Errorf("got url=%q", resp.Data[0].URL)
	}
}

func TestImages_GenerateWithSize(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var req ImageRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Size != "1024x1024" {
			t.Errorf("got size=%q", req.Size)
		}
		jsonResponse(w, 200, ImageResponse{Data: []ImageData{{URL: "x"}}})
	})
	defer ts.Close()
	c.Images.Generate(context.Background(), ImageRequest{Model: "dall-e-3", Prompt: "A cat", Size: "1024x1024", N: 1})
}

// ── Embeddings ──────────────────────────────────────────────────

func TestEmbeddings_Create(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, EmbeddingResponse{
			Object: "list", Model: "text-embedding-3-small",
			Data:  []EmbeddingData{{Object: "embedding", Index: 0, Embedding: []float64{0.1, 0.2, 0.3}}},
			Usage: EmbeddingUsage{PromptTokens: 5, TotalTokens: 5},
		})
	})
	defer ts.Close()
	resp, err := c.Embeddings.Create(context.Background(), EmbeddingRequest{Input: "Hello world"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data[0].Embedding) != 3 {
		t.Errorf("got %d dims", len(resp.Data[0].Embedding))
	}
}

func TestEmbeddings_CreateArray(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, EmbeddingResponse{
			Data: []EmbeddingData{
				{Index: 0, Embedding: []float64{0.1}},
				{Index: 1, Embedding: []float64{0.2}},
			},
		})
	})
	defer ts.Close()
	resp, err := c.Embeddings.Create(context.Background(), EmbeddingRequest{Input: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 2 {
		t.Errorf("got %d embeddings", len(resp.Data))
	}
}

// ── Generations ─────────────────────────────────────────────────

func TestGenerations_Create(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		dtc := 5.0
		jsonResponse(w, 200, GenerationResponse{
			ID: "gen-1", Status: "completed", Model: "elidia-2:flux/dev",
			DownloadURLs: []string{"https://cdn.aiutils.io/img.png"}, DTConsumed: &dtc,
		})
	})
	defer ts.Close()
	resp, err := c.Generations.Create(context.Background(), GenerationRequest{
		Model: "elidia-2:flux/dev", Parameters: map[string]interface{}{"prompt": "Sunset"},
		WaitForCompletion: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "completed" {
		t.Errorf("got status=%q", resp.Status)
	}
	if *resp.DTConsumed != 5 {
		t.Errorf("got dt_consumed=%f", *resp.DTConsumed)
	}
}

func TestGenerations_Get(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/generations/gen-1" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, GenerationResponse{ID: "gen-1", Status: "completed"})
	})
	defer ts.Close()
	resp, err := c.Generations.Get(context.Background(), "gen-1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "gen-1" {
		t.Errorf("got id=%q", resp.ID)
	}
}

func TestGenerations_CreateNoWait(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		dtr := 50.0
		jsonResponse(w, 200, GenerationResponse{
			ID: "gen-2", Status: "processing", Model: "kling-video", DTReserved: &dtr,
		})
	})
	defer ts.Close()
	resp, err := c.Generations.Create(context.Background(), GenerationRequest{
		Model: "kling-video", Parameters: map[string]interface{}{"prompt": "Ocean"},
		WaitForCompletion: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "processing" {
		t.Errorf("got status=%q", resp.Status)
	}
	if *resp.DTReserved != 50 {
		t.Errorf("got dt_reserved=%f", *resp.DTReserved)
	}
}

func TestGenerations_Stream(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/generations/gen-1/stream" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		fmt.Fprint(w, "data: {\"status\":\"processing\",\"elapsed_s\":3}\n\n")
		fmt.Fprint(w, "data: {\"status\":\"completed\",\"elapsed_s\":10}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	})
	defer ts.Close()
	reader, err := c.Generations.Stream(context.Background(), "gen-1")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	events := 0
	for {
		event, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		events++
		if events == 2 {
			if event["status"] != "completed" {
				t.Errorf("expected completed, got %v", event["status"])
			}
		}
	}
	if events != 2 {
		t.Errorf("got %d events, want 2", events)
	}
}

// TestGenerationResponse_FullWireRecord exercises the full GET
// /v1/generations/{id} wire record (E4 contract): every field parses,
// including the {code,message} error OBJECT (never a bare string), the
// null-able dt_reserved/dt_consumed, ISO-8601 created_at/completed_at (never
// numeric epochs), and the last-measured progress kept on a failed record.
func TestGenerationResponse_FullWireRecord(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/generations/gen-fail" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		// Raw JSON, exactly the wire shape the gateway returns for a failed
		// generation: error is an object, progress keeps the last measured
		// value, dt_consumed is 0 (reserve refunded), timestamps are ISO-8601.
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"id": "gen-fail",
			"status": "failed",
			"model": "elidia-2:flux/dev",
			"progress": 42,
			"step": "failed",
			"output": {"url": "https://cdn.aiutils.io/partial.png"},
			"download_urls": ["https://cdn.aiutils.io/partial.png"],
			"dt_reserved": 50,
			"dt_consumed": 0,
			"error": {"code": "provider_error", "message": "Upstream 502"},
			"webhook_url": "https://example.com/hook",
			"created_at": "2026-12-27T03:41:00Z",
			"completed_at": "2026-12-27T03:42:00Z"
		}`)
	})
	defer ts.Close()

	resp, err := c.Generations.Get(context.Background(), "gen-fail")
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "gen-fail" {
		t.Errorf("id = %q", resp.ID)
	}
	if resp.Status != "failed" {
		t.Errorf("status = %q", resp.Status)
	}
	if resp.Model != "elidia-2:flux/dev" {
		t.Errorf("model = %q", resp.Model)
	}
	if resp.Progress != 42 {
		t.Errorf("progress = %d, want 42 (kept on failure)", resp.Progress)
	}
	if resp.Step == nil || *resp.Step != "failed" {
		t.Errorf("step = %v, want \"failed\"", resp.Step)
	}
	if resp.Output == nil {
		t.Error("output = nil, want object")
	} else if resp.Output["url"] != "https://cdn.aiutils.io/partial.png" {
		t.Errorf("output.url = %v", resp.Output["url"])
	}
	if len(resp.DownloadURLs) != 1 || resp.DownloadURLs[0] != "https://cdn.aiutils.io/partial.png" {
		t.Errorf("download_urls = %v", resp.DownloadURLs)
	}
	if resp.DTReserved == nil || *resp.DTReserved != 50 {
		t.Errorf("dt_reserved = %v, want 50", resp.DTReserved)
	}
	if resp.DTConsumed == nil || *resp.DTConsumed != 0 {
		t.Errorf("dt_consumed = %v, want 0 (refunded)", resp.DTConsumed)
	}
	if resp.Error == nil {
		t.Fatal("error = nil, want {code,message} object")
	}
	if resp.Error.Code != "provider_error" {
		t.Errorf("error.code = %q", resp.Error.Code)
	}
	if resp.Error.Message != "Upstream 502" {
		t.Errorf("error.message = %q", resp.Error.Message)
	}
	if resp.WebhookURL != "https://example.com/hook" {
		t.Errorf("webhook_url = %q", resp.WebhookURL)
	}
	if resp.CreatedAt != "2026-12-27T03:41:00Z" {
		t.Errorf("created_at = %q, want ISO-8601 string", resp.CreatedAt)
	}
	if resp.CompletedAt == nil || *resp.CompletedAt != "2026-12-27T03:42:00Z" {
		t.Errorf("completed_at = %v, want ISO-8601 string", resp.CompletedAt)
	}
}

// TestGenerations_CreateAsyncQueued verifies that a POST with
// wait_for_completion=false returns the queued record immediately — status
// "queued", dt_reserved set, dt_consumed null, progress 0, step "queued" — and
// an id the caller can poll, with no poll (GET) issued by the SDK.
func TestGenerations_CreateAsyncQueued(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/generations" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		step := "queued"
		dtr := 50.0
		jsonResponse(w, 200, GenerationResponse{
			ID: "gen-q", Status: "queued", Model: "kling-video", Progress: 0,
			Step: &step, DTReserved: &dtr, CreatedAt: "2026-12-27T03:41:00Z",
		})
	})
	defer ts.Close()

	resp, err := c.Generations.Create(context.Background(), GenerationRequest{
		Model: "kling-video", Parameters: map[string]interface{}{"prompt": "Ocean"},
		WaitForCompletion: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "gen-q" {
		t.Errorf("id = %q, want the pollable id gen-q", resp.ID)
	}
	if resp.Status != "queued" {
		t.Errorf("status = %q, want queued", resp.Status)
	}
	if resp.DTReserved == nil || *resp.DTReserved != 50 {
		t.Errorf("dt_reserved = %v, want 50", resp.DTReserved)
	}
	if resp.DTConsumed != nil {
		t.Errorf("dt_consumed = %v, want null until settled", resp.DTConsumed)
	}
	if resp.Progress != 0 {
		t.Errorf("progress = %d, want 0", resp.Progress)
	}
	if resp.Step == nil || *resp.Step != "queued" {
		t.Errorf("step = %v, want queued", resp.Step)
	}
}

// TestGenerations_FailedKeepsProgressAndError verifies a failed record keeps its
// last measured progress and carries the {code,message} error object (never a
// bare string) with dt_consumed 0 (reserve refunded). The failed status is
// terminal, so a wait_for_completion=true submit returns it without polling.
func TestGenerations_FailedKeepsProgressAndError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/generations" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		dtc := 0.0
		step := "failed"
		doneAt := "2026-12-27T03:42:00Z"
		jsonResponse(w, 200, GenerationResponse{
			ID: "gen-fail2", Status: "failed", Model: "elidia-2:flux/dev",
			Progress: 42, Step: &step, DTConsumed: &dtc,
			Error:       &GenerationError{Code: "provider_error", Message: "Upstream 502"},
			CreatedAt:   "2026-12-27T03:41:00Z",
			CompletedAt: &doneAt,
		})
	})
	defer ts.Close()

	resp, err := c.Generations.Create(context.Background(), GenerationRequest{
		Model: "elidia-2:flux/dev", Parameters: map[string]interface{}{"prompt": "x"},
		WaitForCompletion: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "failed" {
		t.Errorf("status = %q", resp.Status)
	}
	if resp.Progress != 42 {
		t.Errorf("progress = %d, want 42 (last measured kept on failure)", resp.Progress)
	}
	if resp.Error == nil {
		t.Fatal("error = nil, want {code,message} object")
	}
	if resp.Error.Code != "provider_error" {
		t.Errorf("error.code = %q", resp.Error.Code)
	}
	if resp.Error.Message != "Upstream 502" {
		t.Errorf("error.message = %q", resp.Error.Message)
	}
	if resp.DTConsumed == nil || *resp.DTConsumed != 0 {
		t.Errorf("dt_consumed = %v, want 0 (refunded)", resp.DTConsumed)
	}
	if resp.CompletedAt == nil || *resp.CompletedAt != "2026-12-27T03:42:00Z" {
		t.Errorf("completed_at = %v, want ISO-8601 string", resp.CompletedAt)
	}
}

// TestGenerationInflight_StatusMatrix is the poll loop's decision function: it
// keeps waiting on queued/running/processing (the pre-E4 alias) and stops on
// every terminal status (completed, failed, timeout, cancelled) plus unknown.
func TestGenerationInflight_StatusMatrix(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{"queued", true},
		{"running", true},
		{"processing", true}, // pre-E4 alias, still in-flight
		{"completed", false},
		{"failed", false},
		{"timeout", false},
		{"cancelled", false},
		{"unknown", false}, // unknown status -> stop (client cannot make progress)
	}
	for _, tc := range cases {
		if got := generationInflight(tc.status); got != tc.want {
			t.Errorf("generationInflight(%q) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

// TestGenerations_CreatePollLoop_RespectsCancellation proves that a
// wait_for_completion=true submit on an in-flight ("queued") record enters the
// poll loop and yields to context cancellation rather than blocking on the
// 3-second poll interval. This exercises the loop's start/stop behaviour
// without a >1s test sleep: ctx cancels long before the first 3s poll.
func TestGenerations_CreatePollLoop_RespectsCancellation(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/generations" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, GenerationResponse{
			ID: "gen-poll", Status: "queued", Model: "elidia-2:flux/dev",
			Progress: 0, CreatedAt: "2026-12-27T03:41:00Z",
		})
	})
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_, err := c.Generations.Create(ctx, GenerationRequest{
		Model: "elidia-2:flux/dev", Parameters: map[string]interface{}{"prompt": "x"},
		WaitForCompletion: true,
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded (loop entered and respected ctx cancellation)", err)
	}
}

// ── Models ──────────────────────────────────────────────────────

func TestModels_List(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("category") != "image" {
			t.Errorf("got category=%q", r.URL.Query().Get("category"))
		}
		jsonResponse(w, 200, ModelListResponse{
			Models: []ModelInfo{{ID: "elidia-2:flux/dev", Label: "FLUX.1"}},
			Total:  1, Page: 1, PageSize: 50,
		})
	})
	defer ts.Close()
	resp, err := c.Models.List(context.Background(), &ModelListParams{Category: "image"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 1 {
		t.Errorf("got total=%d", resp.Total)
	}
}

func TestModels_Get(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, ModelDetailResponse{
			Model:       ModelInfo{ID: "elidia-2:flux/dev"},
			InputSchema: map[string]interface{}{"prompt": "string"},
		})
	})
	defer ts.Close()
	resp, err := c.Models.Get(context.Background(), "elidia-2:flux/dev")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Model.ID != "elidia-2:flux/dev" {
		t.Errorf("got id=%q", resp.Model.ID)
	}
}

func TestModels_Pricing(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, PricingEstimate{
			Model: "gpt-4o", EstimatedDT: 3, EstimatedUS: 0.003, Unit: "1M tokens",
			Breakdown: &PricingBreakdown{ProviderCostUSD: 0.0028, PlatformFeeUSD: 0.0002, PlatformFeePct: 8},
		})
	})
	defer ts.Close()
	resp, err := c.Models.Pricing(context.Background(), "gpt-4o", map[string]interface{}{"max_tokens": 2000})
	if err != nil {
		t.Fatal(err)
	}
	if resp.EstimatedDT != 3 {
		t.Errorf("got estimated_dt=%f", resp.EstimatedDT)
	}
	if resp.Breakdown.PlatformFeePct != 8 {
		t.Errorf("got fee_pct=%f", resp.Breakdown.PlatformFeePct)
	}
}

func TestModels_GetPricing(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("got method=%s, want GET", r.Method)
		}
		if r.URL.Path != "/v1/models/gpt-4o/pricing" {
			t.Errorf("got path=%q, want /v1/models/gpt-4o/pricing", r.URL.Path)
		}
		credits := 2.5
		dtCost := 75.0
		jsonResponse(w, 200, ModelCatalogPricing{
			ModelID: "gpt-4o",
			Pricing: ModelPricing{Credits: &credits, DTCost: &dtCost, Unit: "1M tokens", Free: false},
			USDtoDT: 300,
		})
	})
	defer ts.Close()
	resp, err := c.Models.GetPricing(context.Background(), "gpt-4o")
	if err != nil {
		t.Fatal(err)
	}
	if resp.ModelID != "gpt-4o" {
		t.Errorf("got model_id=%q", resp.ModelID)
	}
	if resp.Pricing.Credits == nil || *resp.Pricing.Credits != 2.5 {
		t.Errorf("got credits=%v", resp.Pricing.Credits)
	}
	if resp.USDtoDT != 300 {
		t.Errorf("got usd_to_dt=%f", resp.USDtoDT)
	}
}

func TestModels_ListNoParams(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, ModelListResponse{Models: []ModelInfo{}, Total: 0})
	})
	defer ts.Close()
	resp, err := c.Models.List(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 0 {
		t.Errorf("got total=%d", resp.Total)
	}
}

// ── Wallet ──────────────────────────────────────────────────────

func TestWallet_Balance(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, WalletBalance{BalanceDT: 5000, DailyDTUsed: 120})
	})
	defer ts.Close()
	resp, err := c.Wallet.Balance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.BalanceDT != 5000 {
		t.Errorf("got balance=%f", resp.BalanceDT)
	}
}

func TestWallet_Transactions(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, TransactionList{
			Transactions: []Transaction{{ID: "tx-1", AmountDT: -5, Type: "api_usage"}},
			HasMore:      false,
		})
	})
	defer ts.Close()
	resp, err := c.Wallet.Transactions(context.Background(), &TransactionParams{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Transactions) != 1 {
		t.Errorf("got %d txns", len(resp.Transactions))
	}
}

func TestWallet_TransactionsAutoPaginate(t *testing.T) {
	call := 0
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		call++
		if call == 1 {
			jsonResponse(w, 200, TransactionList{
				Transactions: []Transaction{{ID: "tx-1", CreatedAt: "2026-08-01T10:00:00Z"}},
				HasMore:      true,
			})
		} else {
			jsonResponse(w, 200, TransactionList{
				Transactions: []Transaction{{ID: "tx-2", CreatedAt: "2026-08-01T09:00:00Z"}},
				HasMore:      false,
			})
		}
	})
	defer ts.Close()
	resp, err := c.Wallet.Transactions(context.Background(), &TransactionParams{AutoPaginate: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Transactions) != 2 {
		t.Errorf("got %d txns, want 2", len(resp.Transactions))
	}
	if resp.HasMore {
		t.Error("expected has_more=false")
	}
}

func TestWallet_SetAlertThreshold(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/wallet/alert-threshold" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["threshold_dt"] != float64(500) {
			t.Errorf("got threshold=%v", body["threshold_dt"])
		}
		jsonResponse(w, 200, map[string]interface{}{"status": "updated", "threshold_dt": 500})
	})
	defer ts.Close()
	err := c.Wallet.SetAlertThreshold(context.Background(), 500)
	if err != nil {
		t.Fatal(err)
	}
}

func TestWallet_EstimateCost(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, PricingEstimate{Model: "gpt-4o", EstimatedDT: 3})
	})
	defer ts.Close()
	resp, err := c.Wallet.EstimateCost(context.Background(), "gpt-4o", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.EstimatedDT != 3 {
		t.Errorf("got dt=%f", resp.EstimatedDT)
	}
}

// ── Billing ─────────────────────────────────────────────────────

func TestBilling_ListPacks(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{
			"packs": []BillingPack{{Slug: "pack-2000", Name: "Starter", DTAmount: 2000, TotalINR: 229}},
		})
	})
	defer ts.Close()
	packs, err := c.Billing.ListPacks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 1 {
		t.Fatalf("got %d packs", len(packs))
	}
	if packs[0].Slug != "pack-2000" {
		t.Errorf("got slug=%q", packs[0].Slug)
	}
}

func TestBilling_Checkout(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["pack_slug"] != "pack-2000" {
			t.Errorf("got pack_slug=%q", body["pack_slug"])
		}
		jsonResponse(w, 200, CheckoutResponse{CheckoutURL: "https://pay.cashfree.com/x", DTAmount: 2000})
	})
	defer ts.Close()
	resp, err := c.Billing.Checkout(context.Background(), "pack-2000")
	if err != nil {
		t.Fatal(err)
	}
	if resp.DTAmount != 2000 {
		t.Errorf("got dt_amount=%d", resp.DTAmount)
	}
}

func TestBilling_ReconcileCheckouts(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/billing/checkout/reconcile" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, ReconcileResult{
			Checked: 1, Completed: []string{"ord-1"}, DTCredited: 2000,
		})
	})
	defer ts.Close()
	resp, err := c.Billing.ReconcileCheckouts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Checked != 1 {
		t.Errorf("got checked=%d", resp.Checked)
	}
	if len(resp.Completed) != 1 || resp.Completed[0] != "ord-1" {
		t.Errorf("got completed=%v", resp.Completed)
	}
	if resp.DTCredited != 2000 {
		t.Errorf("got dt_credited=%f", resp.DTCredited)
	}
}

func TestBilling_GetInvoice(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/billing/invoice/tx-1" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(200)
		w.Write([]byte("PDF-content"))
	})
	defer ts.Close()
	data, err := c.Billing.GetInvoice(context.Background(), "tx-1")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "PDF-content" {
		t.Errorf("got %q", string(data))
	}
}

func TestBilling_GetInvoiceEmpty(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte{})
	})
	defer ts.Close()
	data, err := c.Billing.GetInvoice(context.Background(), "tx-empty")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 0 {
		t.Errorf("expected empty, got %d bytes", len(data))
	}
}

// ── Webhooks ────────────────────────────────────────────────────

func TestWebhooks_GetConfig(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		url := "https://myserver.com/hook"
		jsonResponse(w, 200, WebhookConfig{URL: &url, Events: []string{"generation.completed"}, IsActive: true})
	})
	defer ts.Close()
	cfg, err := c.Webhooks.GetConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.IsActive {
		t.Error("expected is_active=true")
	}
}

func TestWebhooks_SetConfig(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("got method=%s", r.Method)
		}
		url := "https://new.com/hook"
		jsonResponse(w, 200, WebhookConfig{URL: &url, IsActive: true})
	})
	defer ts.Close()
	cfg, err := c.Webhooks.SetConfig(context.Background(), SetWebhookParams{
		URL: "https://new.com/hook", Events: []string{"generation.completed"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if *cfg.URL != "https://new.com/hook" {
		t.Errorf("got url=%q", *cfg.URL)
	}
}

func TestWebhooks_DeleteConfig(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("got method=%s", r.Method)
		}
		jsonResponse(w, 200, map[string]string{"status": "deleted"})
	})
	defer ts.Close()
	err := c.Webhooks.DeleteConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}

func TestWebhooks_ListDeliveries(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, WebhookDeliveryList{
			Deliveries: []WebhookDelivery{{ID: "del-1", Event: "generation.completed", Status: "delivered"}},
			HasMore:    false,
		})
	})
	defer ts.Close()
	resp, err := c.Webhooks.ListDeliveries(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Deliveries) != 1 {
		t.Errorf("got %d deliveries", len(resp.Deliveries))
	}
}

func TestWebhooks_ListDeliveriesAutoPaginate(t *testing.T) {
	call := 0
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		call++
		if call == 1 {
			jsonResponse(w, 200, WebhookDeliveryList{
				Deliveries: []WebhookDelivery{{ID: "del-1", CreatedAt: "2026-08-01T10:00:00Z"}},
				HasMore:    true,
			})
		} else {
			jsonResponse(w, 200, WebhookDeliveryList{
				Deliveries: []WebhookDelivery{{ID: "del-2", CreatedAt: "2026-08-01T09:00:00Z"}},
				HasMore:    false,
			})
		}
	})
	defer ts.Close()
	resp, err := c.Webhooks.ListDeliveries(context.Background(), &DeliveryParams{AutoPaginate: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Deliveries) != 2 {
		t.Errorf("got %d deliveries, want 2", len(resp.Deliveries))
	}
}

// ── Files ───────────────────────────────────────────────────────

func TestFiles_List(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{
			"files": []FileObject{{ID: "file-1", Filename: "doc.pdf", Bytes: 1024}},
		})
	})
	defer ts.Close()
	files, err := c.Files.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("got %d files", len(files))
	}
	if files[0].Filename != "doc.pdf" {
		t.Errorf("got filename=%q", files[0].Filename)
	}
}

func TestFiles_Upload(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/files" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		ct := r.Header.Get("Content-Type")
		if !strings.Contains(ct, "multipart/form-data") {
			t.Errorf("got content-type=%q", ct)
		}
		r.ParseMultipartForm(1 << 20)
		purpose := r.FormValue("purpose")
		if purpose != "assistants" {
			t.Errorf("got purpose=%q", purpose)
		}
		jsonResponse(w, 200, FileObject{ID: "file-up-1", Filename: "test.txt", Purpose: "assistants", Bytes: 11})
	})
	defer ts.Close()

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(tmpFile, []byte("hello world"), 0644)

	file, err := c.Files.Upload(context.Background(), tmpFile, "assistants")
	if err != nil {
		t.Fatal(err)
	}
	if file.ID != "file-up-1" {
		t.Errorf("got id=%q", file.ID)
	}
}

func TestFiles_UploadMissingFile(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach server")
	})
	defer ts.Close()
	_, err := c.Files.Upload(context.Background(), "/nonexistent/file.txt", "assistants")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

// ── Tools ───────────────────────────────────────────────────────

func TestTools_Genres(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{
			"genres": []ToolGenre{{Slug: "writing", Name: "Writing", Tools: []ToolInfo{{Slug: "content-gen", Name: "Content Generator"}}}},
		})
	})
	defer ts.Close()
	genres, err := c.Tools.Genres(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(genres) != 1 {
		t.Fatalf("got %d genres", len(genres))
	}
	if genres[0].Tools[0].Slug != "content-gen" {
		t.Errorf("got slug=%q", genres[0].Tools[0].Slug)
	}
}

func TestTools_Execute(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/tools/content-gen/execute" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, ToolExecutionResult{Status: "completed", Output: map[string]interface{}{"text": "result"}})
	})
	defer ts.Close()
	result, err := c.Tools.Execute(context.Background(), "content-gen", map[string]interface{}{"prompt": "Write"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "completed" {
		t.Errorf("got status=%q", result.Status)
	}
}

func TestTools_ExecuteNilInputs(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		inputs := body["inputs"].(map[string]interface{})
		if len(inputs) != 0 {
			t.Errorf("expected empty inputs, got %v", inputs)
		}
		jsonResponse(w, 200, ToolExecutionResult{Status: "completed"})
	})
	defer ts.Close()
	c.Tools.Execute(context.Background(), "tool-x", nil)
}

// ── Batch ───────────────────────────────────────────────────────

func TestBatch_Create(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, BatchResponse{BatchID: "batch-1", Status: "processing"})
	})
	defer ts.Close()
	resp, err := c.Batch.Create(context.Background(), []BatchRequestItem{
		{Method: "POST", Path: "/v1/chat/completions", Body: map[string]interface{}{"model": "gpt-4o"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.BatchID != "batch-1" {
		t.Errorf("got batch_id=%q", resp.BatchID)
	}
}

func TestBatch_Status(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/batch/batch-1" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, BatchResponse{
			BatchID: "batch-1", Status: "completed",
			Results: []BatchResultItem{{Status: 200, Body: map[string]interface{}{"id": "chat-1"}}},
		})
	})
	defer ts.Close()
	resp, err := c.Batch.Status(context.Background(), "batch-1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "completed" {
		t.Errorf("got status=%q", resp.Status)
	}
	if len(resp.Results) != 1 {
		t.Errorf("got %d results", len(resp.Results))
	}
}

func TestBatch_CreateMultiple(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		reqs := body["requests"].([]interface{})
		if len(reqs) != 3 {
			t.Errorf("got %d requests, want 3", len(reqs))
		}
		jsonResponse(w, 200, BatchResponse{BatchID: "batch-2", Status: "processing"})
	})
	defer ts.Close()
	c.Batch.Create(context.Background(), []BatchRequestItem{
		{Method: "POST", Path: "/v1/chat/completions"},
		{Method: "POST", Path: "/v1/chat/completions"},
		{Method: "POST", Path: "/v1/chat/completions"},
	})
}

// ── Teams ───────────────────────────────────────────────────────

func TestTeams_Create(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, Team{ID: "team-1", Name: "Engineering"})
	})
	defer ts.Close()
	team, err := c.Teams.Create(context.Background(), "Engineering")
	if err != nil {
		t.Fatal(err)
	}
	if team.Name != "Engineering" {
		t.Errorf("got name=%q", team.Name)
	}
}

func TestTeams_List(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{
			"teams": []Team{{ID: "team-1", Name: "Eng"}},
		})
	})
	defer ts.Close()
	teams, err := c.Teams.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(teams) != 1 {
		t.Fatalf("got %d teams", len(teams))
	}
}

func TestTeams_Get(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/teams/team-2" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, Team{ID: "team-2", Name: "Design", Members: []TeamMember{{DeveloperID: "dev-1", Role: "admin"}}})
	})
	defer ts.Close()
	team, err := c.Teams.Get(context.Background(), "team-2")
	if err != nil {
		t.Fatal(err)
	}
	if len(team.Members) != 1 {
		t.Errorf("got %d members", len(team.Members))
	}
}

func TestTeams_AddMember(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/teams/team-1/members" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["role"] != "admin" {
			t.Errorf("got role=%q", body["role"])
		}
		jsonResponse(w, 200, map[string]string{"status": "added"})
	})
	defer ts.Close()
	err := c.Teams.AddMember(context.Background(), "team-1", "dev-3", "admin")
	if err != nil {
		t.Fatal(err)
	}
}

func TestTeams_RemoveMember(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/teams/team-1/members/dev-3" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]string{"status": "removed"})
	})
	defer ts.Close()
	err := c.Teams.RemoveMember(context.Background(), "team-1", "dev-3")
	if err != nil {
		t.Fatal(err)
	}
}

func TestTeams_AssignKey(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["key_id"] != "key-1" || body["team_id"] != "team-1" {
			t.Errorf("got body=%v", body)
		}
		jsonResponse(w, 200, map[string]string{"status": "assigned"})
	})
	defer ts.Close()
	err := c.Teams.AssignKey(context.Background(), "key-1", "team-1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestTeams_ListKeys(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/teams/team-1/keys" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"keys": []TeamKey{{KeyID: "key-1", Prefix: "ak-dev-ab", Scopes: []string{"v1/chat:write"}}},
		})
	})
	defer ts.Close()
	keys, err := c.Teams.ListKeys(context.Background(), "team-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 {
		t.Fatalf("got %d keys", len(keys))
	}
	if keys[0].Prefix != "ak-dev-ab" {
		t.Errorf("got prefix=%q", keys[0].Prefix)
	}
}

// ── Usage ───────────────────────────────────────────────────────

func TestUsage_Requests(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("model") != "gpt-4o" {
			t.Errorf("got model=%q", r.URL.Query().Get("model"))
		}
		jsonResponse(w, 200, UsageRequestList{
			Requests: []UsageRequestEntry{{ID: "req-1", DTConsumed: 3, LatencyMs: 450}},
			HasMore:  false,
		})
	})
	defer ts.Close()
	resp, err := c.Usage.Requests(context.Background(), &UsageRequestParams{Limit: 10, Model: "gpt-4o"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Requests) != 1 {
		t.Errorf("got %d requests", len(resp.Requests))
	}
}

func TestUsage_ByKey(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("days") != "30" {
			t.Errorf("got days=%q", r.URL.Query().Get("days"))
		}
		jsonResponse(w, 200, KeyUsageReport{
			Keys:       []KeyUsage{{KeyID: "k-1", RequestCount: 150, DTConsumed: 500}},
			PeriodDays: 30,
		})
	})
	defer ts.Close()
	resp, err := c.Usage.ByKey(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if resp.PeriodDays != 30 {
		t.Errorf("got period_days=%d", resp.PeriodDays)
	}
}

func TestUsage_AnalyticsDaily(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{"days": []interface{}{map[string]interface{}{"date": "2026-08-01", "dt": 50}}})
	})
	defer ts.Close()
	result, err := c.Usage.AnalyticsDaily(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if result["days"] == nil {
		t.Error("expected days key")
	}
}

func TestUsage_AnalyticsByModel(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{"models": []interface{}{}})
	})
	defer ts.Close()
	result, err := c.Usage.AnalyticsByModel(context.Background(), 14)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestUsage_AnalyticsByProvider(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{"providers": []interface{}{}})
	})
	defer ts.Close()
	result, err := c.Usage.AnalyticsByProvider(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestUsage_AnalyticsTopEndpoints(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("got limit=%q", r.URL.Query().Get("limit"))
		}
		jsonResponse(w, 200, map[string]interface{}{"endpoints": []interface{}{}})
	})
	defer ts.Close()
	result, err := c.Usage.AnalyticsTopEndpoints(context.Background(), 30, 5)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ── Referrals ───────────────────────────────────────────────────

func TestReferrals_Status(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/referrals" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		jsonResponse(w, 200, ReferralStatus{
			ReferralCode: "AIUT-ABCD1234", RewardDT: 100, TotalReferrals: 3,
		})
	})
	defer ts.Close()
	status, err := c.Referrals.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.ReferralCode != "AIUT-ABCD1234" {
		t.Errorf("got code=%q", status.ReferralCode)
	}
}

func TestReferrals_Enroll(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/referrals/enroll" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, ReferralEnrollResult{Status: "enrolled", ReferralCode: "AIUT-EFGH5678"})
	})
	defer ts.Close()
	result, err := c.Referrals.Enroll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "enrolled" {
		t.Errorf("got status=%q", result.Status)
	}
}

func TestReferrals_Claim(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["referral_code"] != "AIUT-ABCD1234" {
			t.Errorf("got code=%q", body["referral_code"])
		}
		jsonResponse(w, 200, ReferralClaimResult{Status: "claimed", RewardDT: 100, ReferralCode: "AIUT-ABCD1234"})
	})
	defer ts.Close()
	result, err := c.Referrals.Claim(context.Background(), "AIUT-ABCD1234")
	if err != nil {
		t.Fatal(err)
	}
	if result.RewardDT != 100 {
		t.Errorf("got reward_dt=%d", result.RewardDT)
	}
}

// ── Error Handling ──────────────────────────────────────────────

func TestError_401_AuthenticationError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 401, map[string]string{"detail": "Invalid key"})
	})
	defer ts.Close()
	_, err := c.Wallet.Balance(context.Background())
	if _, ok := err.(*AuthenticationError); !ok {
		t.Fatalf("expected AuthenticationError, got %T: %v", err, err)
	}
}

func TestError_402_InsufficientDTError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 402, map[string]string{"detail": "Insufficient DT"})
	})
	defer ts.Close()
	_, err := c.Chat.Create(context.Background(), ChatRequest{Model: "x", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	if _, ok := err.(*InsufficientDTError); !ok {
		t.Fatalf("expected InsufficientDTError, got %T", err)
	}
}

func TestError_403_ForbiddenError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 403, map[string]string{"detail": "Missing scope"})
	})
	defer ts.Close()
	_, err := c.Teams.List(context.Background())
	if _, ok := err.(*ForbiddenError); !ok {
		t.Fatalf("expected ForbiddenError, got %T", err)
	}
}

func TestError_429_RateLimitError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		jsonResponse(w, 429, map[string]string{"detail": "Rate limit exceeded"})
	})
	defer ts.Close()
	_, err := c.Chat.Create(context.Background(), ChatRequest{Model: "x", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	rle, ok := err.(*RateLimitError)
	if !ok {
		t.Fatalf("expected RateLimitError, got %T", err)
	}
	if rle.RetryAfter != "60" {
		t.Errorf("got retry_after=%q", rle.RetryAfter)
	}
}

func TestError_502_ProviderError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 502, map[string]string{"detail": "Provider down"})
	})
	defer ts.Close()
	_, err := c.Chat.Create(context.Background(), ChatRequest{Model: "x", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	if _, ok := err.(*ProviderError); !ok {
		t.Fatalf("expected ProviderError, got %T", err)
	}
}

func TestError_503_ProviderError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 503, map[string]string{"detail": "Service unavailable"})
	})
	defer ts.Close()
	_, err := c.Chat.Create(context.Background(), ChatRequest{Model: "x", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	if _, ok := err.(*ProviderError); !ok {
		t.Fatalf("expected ProviderError, got %T", err)
	}
}

func TestError_422_APIError(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 422, map[string]interface{}{"error": map[string]string{"message": "Validation error"}})
	})
	defer ts.Close()
	_, err := c.Chat.Create(context.Background(), ChatRequest{Model: "x", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.StatusCode != 422 {
		t.Errorf("got status=%d", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Message, "Validation error") {
		t.Errorf("got message=%q", apiErr.Message)
	}
}

func TestError_ErrorMessage(t *testing.T) {
	err := &AuthenticationError{AiUtilsError{Message: "Invalid key", StatusCode: 401}}
	s := err.Error()
	if !strings.Contains(s, "Invalid key") || !strings.Contains(s, "401") {
		t.Errorf("got error=%q", s)
	}
}

// ── SSE Parser ──────────────────────────────────────────────────

func TestSSEReader_ParsesEvents(t *testing.T) {
	body := io.NopCloser(strings.NewReader(
		": comment\n" +
			"data: {\"id\":\"1\"}\n\n" +
			"data: {\"id\":\"2\"}\n\n" +
			"data: [DONE]\n\n",
	))
	reader := NewSSEReader(body)
	defer reader.Close()

	ev1, err := reader.Next()
	if err != nil {
		t.Fatal(err)
	}
	if ev1.Data != `{"id":"1"}` {
		t.Errorf("got data=%q", ev1.Data)
	}

	ev2, err := reader.Next()
	if err != nil {
		t.Fatal(err)
	}
	if ev2.Data != `{"id":"2"}` {
		t.Errorf("got data=%q", ev2.Data)
	}

	ev3, err := reader.Next()
	if err != nil {
		t.Fatal(err)
	}
	if !ev3.Done {
		t.Error("expected done=true")
	}
}

func TestSSEReader_SkipsComments(t *testing.T) {
	body := io.NopCloser(strings.NewReader(
		": keep-alive\n" +
			": another comment\n" +
			"data: {\"x\":1}\n\n" +
			"data: [DONE]\n\n",
	))
	reader := NewSSEReader(body)
	defer reader.Close()

	ev, err := reader.Next()
	if err != nil {
		t.Fatal(err)
	}
	if ev.Data != `{"x":1}` {
		t.Errorf("got data=%q", ev.Data)
	}
}
