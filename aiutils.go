package aiutils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://developer-api.aiutils.io"
	defaultTimeout = 60 * time.Second
	apiVersion     = "2026-07-01"
	sdkVersion     = "1.0.0"
)

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets a custom API base URL.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient.Timeout = d }
}

// WithMaxRetries sets the maximum number of retries on 429/5xx (default 2).
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// WithHTTPClient sets a custom *http.Client for testing or proxy use.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// Client is the AiUtils API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int

	Chat        *ChatService
	Audio       *AudioService
	Images      *ImageService
	Embeddings  *EmbeddingService
	Generations *GenerationService
	Models      *ModelService
	Wallet      *WalletService
	Billing     *BillingService
	Webhooks    *WebhookService
	Files       *FileService
	Tools       *ToolService
	Batch       *BatchService
	Teams       *TeamService
	Usage       *UsageService
	Referrals   *ReferralService
	Account     *AccountService
	Vault       *VaultService
	RAG         *RAGService
	Messages    *MessagesService
	Quantum     *QuantumService
}

// NewClient creates a new AiUtils API client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
		maxRetries: 2,
	}
	for _, opt := range opts {
		opt(c)
	}

	c.Chat = &ChatService{client: c}
	c.Audio = &AudioService{client: c}
	c.Images = &ImageService{client: c}
	c.Embeddings = &EmbeddingService{client: c}
	c.Generations = &GenerationService{client: c}
	c.Models = &ModelService{client: c}
	c.Wallet = &WalletService{client: c}
	c.Billing = &BillingService{client: c}
	c.Webhooks = &WebhookService{client: c}
	c.Files = &FileService{client: c}
	c.Tools = &ToolService{client: c}
	c.Batch = &BatchService{client: c}
	c.Teams = &TeamService{client: c}
	c.Usage = &UsageService{client: c}
	c.Referrals = &ReferralService{client: c}
	c.Account = &AccountService{client: c}
	c.Vault = &VaultService{client: c}
	c.RAG = &RAGService{client: c}
	c.Messages = &MessagesService{client: c}
	c.Quantum = &QuantumService{client: c}

	return c
}

func (c *Client) newRequest(ctx context.Context, method, path string, body interface{}) (*http.Request, error) {
	u := c.baseURL + path

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("aiutils: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("API-Version", apiVersion)
	req.Header.Set("User-Agent", "aiutils-go/"+sdkVersion)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req, nil
}

func (c *Client) do(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := c.newRequest(ctx, method, path, body)
		if err != nil {
			return err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if result == nil {
				resp.Body.Close()
				return nil
			}
			defer resp.Body.Close()
			return json.NewDecoder(resp.Body).Decode(result)
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		detail := extractErrorDetail(respBody)
		retryAfter := resp.Header.Get("Retry-After")
		lastErr = classifyError(resp.StatusCode, detail, retryAfter)

		if (resp.StatusCode == 429 || resp.StatusCode >= 500) && attempt < c.maxRetries {
			if retryAfter != "" {
				if secs, err := strconv.Atoi(retryAfter); err == nil {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(time.Duration(secs) * time.Second):
					}
					continue
				}
			}
			continue
		}

		return lastErr
	}

	return lastErr
}

func (c *Client) doRaw(ctx context.Context, method, path string) ([]byte, error) {
	req, err := c.newRequest(ctx, method, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return io.ReadAll(resp.Body)
	}

	respBody, _ := io.ReadAll(resp.Body)
	detail := extractErrorDetail(respBody)
	return nil, classifyError(resp.StatusCode, detail, resp.Header.Get("Retry-After"))
}

func (c *Client) doStream(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	req, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}

	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	detail := extractErrorDetail(respBody)
	return nil, classifyError(resp.StatusCode, detail, resp.Header.Get("Retry-After"))
}

func (c *Client) doWithQuery(ctx context.Context, path string, params url.Values, result interface{}) error {
	if len(params) > 0 {
		path = path + "?" + params.Encode()
	}
	return c.do(ctx, http.MethodGet, path, nil, result)
}

func extractErrorDetail(body []byte) string {
	var envelope struct {
		Detail string `json:"detail"`
		Error  struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil {
		if envelope.Error.Message != "" {
			return envelope.Error.Message
		}
		if envelope.Detail != "" {
			return envelope.Detail
		}
	}
	s := string(body)
	if len(s) > 500 {
		s = s[:500]
	}
	if s == "" {
		return "unknown error"
	}
	return s
}
