package aiutils

// ── Chat ────────────────────────────────────────────────────────

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type ChatUsage struct {
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	DTConsumed       float64 `json:"dt_consumed"`
}

type ChatResponse struct {
	ID       string       `json:"id"`
	Object   string       `json:"object"`
	Created  int64        `json:"created"`
	Model    string       `json:"model"`
	Provider string       `json:"provider"`
	Usage    ChatUsage    `json:"usage"`
	Choices  []ChatChoice `json:"choices"`
}

type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature *float64      `json:"temperature,omitempty"`
	MaxTokens   *int          `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
	TopP        *float64      `json:"top_p,omitempty"`
	// ResponseFormat requests a structured (JSON) completion from providers
	// that support it, e.g. &ResponseFormat{Type: "json_object"}. Passed
	// through to OpenAI-compatible providers; Anthropic ignores it.
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
}

// ResponseFormat requests a structured completion (OpenAI JSON mode).
type ResponseFormat struct {
	Type string `json:"type"`
}

type ChatStreamDelta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

type ChatStreamChoice struct {
	Index        int             `json:"index"`
	Delta        ChatStreamDelta `json:"delta"`
	FinishReason *string         `json:"finish_reason"`
}

type ChatStreamChunk struct {
	ID      string             `json:"id"`
	Object  string             `json:"object"`
	Created int64              `json:"created"`
	Model   string             `json:"model"`
	Choices []ChatStreamChoice `json:"choices"`
}

// ── Images ──────────────────────────────────────────────────────

type ImageData struct {
	URL string `json:"url"`
}

type ImageResponse struct {
	Created int64       `json:"created"`
	Data    []ImageData `json:"data"`
}

type ImageRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	N      int    `json:"n,omitempty"`
	Size   string `json:"size,omitempty"`
}

// ── Embeddings ──────────────────────────────────────────────────

type EmbeddingData struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float64 `json:"embedding"`
}

type EmbeddingUsage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type EmbeddingResponse struct {
	Object string          `json:"object"`
	Data   []EmbeddingData `json:"data"`
	Model  string          `json:"model"`
	Usage  EmbeddingUsage  `json:"usage"`
}

type EmbeddingRequest struct {
	Model          string      `json:"model,omitempty"`
	Input          interface{} `json:"input"`
	EncodingFormat string      `json:"encoding_format,omitempty"`
}

// ── Generations ─────────────────────────────────────────────────

// GenerationError is the machine-readable failure reason on a generation.
// Code is a closed set: "provider_error", "timeout", "cancelled",
// "not_found", "invalid_request", "internal".
type GenerationError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type GenerationResponse struct {
	ID           string                 `json:"id"`
	Status       string                 `json:"status"`
	Model        string                 `json:"model"`
	Output       map[string]interface{} `json:"output,omitempty"`
	DownloadURLs []string               `json:"download_urls"`
	DTConsumed   *float64               `json:"dt_consumed,omitempty"`
	DTReserved   *float64               `json:"dt_reserved,omitempty"`
	Error        *GenerationError       `json:"error,omitempty"`
	WebhookURL   string                 `json:"webhook_url,omitempty"`
	CreatedAt    string                 `json:"created_at"`
	CompletedAt  *string                `json:"completed_at,omitempty"`
	Progress     int                    `json:"progress"`
	Step         *string                `json:"step,omitempty"`
}

type GenerationRequest struct {
	Model             string                 `json:"model"`
	Parameters        map[string]interface{} `json:"parameters"`
	WaitForCompletion bool                   `json:"wait_for_completion"`
	Timeout           int                    `json:"timeout,omitempty"`
	WebhookURL        string                 `json:"webhook_url,omitempty"`
}

type GenerationEvent struct {
	Status   string                 `json:"status"`
	ElapsedS float64                `json:"elapsed_s,omitempty"`
	Extra    map[string]interface{} `json:"-"`
}

// ── Models ──────────────────────────────────────────────────────

type ModelPricing struct {
	Credits *float64 `json:"credits,omitempty"`
	DTCost  *float64 `json:"dt_cost,omitempty"`
	Unit    string   `json:"unit"`
	Detail  string   `json:"detail,omitempty"`
	Free    bool     `json:"free"`
}

type ModelCapabilities struct {
	Vision    bool `json:"vision,omitempty"`
	Streaming bool `json:"streaming,omitempty"`
	Free      bool `json:"free,omitempty"`
}

type ModelInfo struct {
	ID           string             `json:"id"`
	Source       string             `json:"source"`
	Vendor       string             `json:"vendor"`
	Name         string             `json:"name"`
	Label        string             `json:"label"`
	Modality     string             `json:"modality"`
	Category     string             `json:"category,omitempty"`
	Description  string             `json:"description,omitempty"`
	ThumbnailURL *string            `json:"thumbnail_url,omitempty"`
	Pricing      ModelPricing       `json:"pricing"`
	Capabilities *ModelCapabilities `json:"capabilities,omitempty"`
	IsAsync      bool               `json:"is_async,omitempty"`
}

type ModelListResponse struct {
	Models   []ModelInfo `json:"models"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type ModelDetailResponse struct {
	Model        ModelInfo              `json:"model"`
	InputSchema  map[string]interface{} `json:"input_schema,omitempty"`
	OutputSchema map[string]interface{} `json:"output_schema,omitempty"`
}

type PricingEstimate struct {
	Model       string            `json:"model"`
	EstimatedDT float64           `json:"estimated_dt"`
	EstimatedUS float64           `json:"estimated_usd"`
	Unit        string            `json:"unit"`
	Breakdown   *PricingBreakdown `json:"breakdown,omitempty"`
}

type PricingBreakdown struct {
	ProviderCostUSD float64 `json:"provider_cost_usd"`
	PlatformFeeUSD  float64 `json:"platform_fee_usd"`
	PlatformFeePct  float64 `json:"platform_fee_pct"`
}

// ModelCatalogPricing is the response of GET /v1/models/{model_id}/pricing:
// the model's per-unit catalog price card plus the current USD→DT conversion.
type ModelCatalogPricing struct {
	ModelID string       `json:"model_id"`
	Pricing ModelPricing `json:"pricing"`
	USDtoDT float64      `json:"usd_to_dt"`
}

// ── Wallet ──────────────────────────────────────────────────────

type WalletBalance struct {
	BalanceDT      float64  `json:"balance_dt"`
	SubscriptionDT float64  `json:"subscription_dt"`
	PaygDT         float64  `json:"payg_dt"`
	DailyDTLimit   *float64 `json:"daily_dt_limit"`
	DailyDTUsed    float64  `json:"daily_dt_used"`
	LifetimeEarned float64  `json:"lifetime_earned_dt"`
	LifetimeSpent  float64  `json:"lifetime_spent_dt"`
}

type Transaction struct {
	ID           string  `json:"id"`
	AmountDT     float64 `json:"amount_dt"`
	BalanceAfter float64 `json:"balance_after_dt"`
	Type         string  `json:"type"`
	Description  string  `json:"description"`
	ReferenceID  *string `json:"reference_id"`
	CreatedAt    string  `json:"created_at"`
}

type TransactionList struct {
	Transactions []Transaction `json:"transactions"`
	HasMore      bool          `json:"has_more"`
}

// ── Billing ─────────────────────────────────────────────────────

type BillingPack struct {
	Slug     string  `json:"slug"`
	Name     string  `json:"name"`
	DTAmount int     `json:"dt_amount"`
	BonusDT  int     `json:"bonus_dt"`
	TotalDT  int     `json:"total_dt"`
	PriceUSD float64 `json:"price_usd"`
	PriceINR float64 `json:"price_inr"`
	GstINR   float64 `json:"gst_inr"`
	TotalINR float64 `json:"total_inr"`
	BonusPct int     `json:"bonus_pct"`
}

type PackListResponse struct {
	Packs []BillingPack `json:"packs"`
}

type CheckoutResponse struct {
	CheckoutURL string  `json:"checkout_url"`
	OrderID     string  `json:"order_id"`
	SessionID   string  `json:"session_id"`
	PackSlug    string  `json:"pack_slug"`
	AmountINR   float64 `json:"amount_inr"`
	DTAmount    int     `json:"dt_amount"`
}

// ReconcileResult is the response of POST /v1/billing/checkout/reconcile:
// how many pending orders were re-verified, which completed, and the total DT
// credited. Idempotent.
type ReconcileResult struct {
	Checked    int      `json:"checked"`
	Completed  []string `json:"completed"`
	DTCredited float64  `json:"dt_credited"`
}

// ── Webhooks ────────────────────────────────────────────────────

type WebhookConfig struct {
	URL      *string  `json:"url"`
	Events   []string `json:"events"`
	Secret   *string  `json:"secret"`
	IsActive bool     `json:"is_active"`
}

type WebhookDelivery struct {
	ID           string  `json:"id"`
	Event        string  `json:"event"`
	URL          string  `json:"url"`
	Status       string  `json:"status"`
	ResponseCode *int    `json:"response_code"`
	CreatedAt    string  `json:"created_at"`
	GenerationID *string `json:"generation_id"`
}

type WebhookDeliveryList struct {
	Deliveries []WebhookDelivery `json:"deliveries"`
	HasMore    bool              `json:"has_more"`
}

// ── Files ───────────────────────────────────────────────────────

type FileObject struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Purpose   string `json:"purpose"`
	Bytes     int64  `json:"bytes"`
	CreatedAt string `json:"created_at"`
}

// FileMetadata is the full record for one file (GET /v1/files/{id}).
// created_at and expires_at are Unix seconds; expires_at is nil when the file
// is kept indefinitely (vaulted).
type FileMetadata struct {
	ID              string `json:"id"`
	Filename        string `json:"filename"`
	ContentType     string `json:"content_type"`
	BytesStored     int64  `json:"bytes_stored"`
	BytesOriginal   int64  `json:"bytes_original"`
	Compression     string `json:"compression"`
	ChecksumSHA256  string `json:"checksum_sha256"`
	Encrypted       bool   `json:"encrypted"`
	CreatedAt       int64  `json:"created_at"`
	ExpiresAt       *int64 `json:"expires_at"`
	Vaulted         bool   `json:"vaulted"`
	ProjectID       string `json:"project_id"`
	UploadedByKeyID string `json:"uploaded_by_key_id"`
	Purpose         string `json:"purpose"`
}

// ── Audio ───────────────────────────────────────────────────────

// TranscriptionRequest is the body of POST /v1/audio/transcriptions. The
// gateway accepts an audio URL (public https URL or data URI) — it never
// accepts a local file path. Only FAL speech-to-text models are supported.
type TranscriptionRequest struct {
	Model    string `json:"model"`
	AudioURL string `json:"audio_url"`
	Language string `json:"language,omitempty"`
	Prompt   string `json:"prompt,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
}

// TranscriptionResponse is the result of POST /v1/audio/transcriptions.
type TranscriptionResponse struct {
	ID         string  `json:"id"`
	Object     string  `json:"object"`
	Text       string  `json:"text"`
	Model      string  `json:"model"`
	DTConsumed float64 `json:"dt_consumed"`
	CreatedAt  float64 `json:"created_at"`
}

// ── Tools ───────────────────────────────────────────────────────

type ToolInfo struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type ToolGenre struct {
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Tools       []ToolInfo `json:"tools"`
}

type ToolExecutionResult struct {
	Status       string                 `json:"status"`
	GenerationID string                 `json:"generation_id,omitempty"`
	Output       map[string]interface{} `json:"output,omitempty"`
	Error        string                 `json:"error,omitempty"`
}

// ── Batch ───────────────────────────────────────────────────────

type BatchRequestItem struct {
	Method string                 `json:"method"`
	Path   string                 `json:"path"`
	Body   map[string]interface{} `json:"body,omitempty"`
}

type BatchResultItem struct {
	Status int                    `json:"status"`
	Body   map[string]interface{} `json:"body"`
}

type BatchResponse struct {
	BatchID   string            `json:"batch_id"`
	Status    string            `json:"status"`
	Results   []BatchResultItem `json:"results,omitempty"`
	CreatedAt string            `json:"created_at"`
}

// ── Teams ───────────────────────────────────────────────────────

type TeamMember struct {
	DeveloperID string `json:"developer_id"`
	Role        string `json:"role"`
	JoinedAt    string `json:"joined_at,omitempty"`
}

type Team struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	OwnerID   string       `json:"owner_id"`
	Members   []TeamMember `json:"members"`
	CreatedAt string       `json:"created_at"`
}

type TeamKey struct {
	KeyID     string   `json:"key_id"`
	Prefix    string   `json:"prefix"`
	Label     string   `json:"label,omitempty"`
	Scopes    []string `json:"scopes"`
	CreatedAt string   `json:"created_at"`
}

// ── Usage ───────────────────────────────────────────────────────

type UsageRequestEntry struct {
	ID           string  `json:"id"`
	Model        *string `json:"model"`
	Endpoint     string  `json:"endpoint"`
	Status       int     `json:"status"`
	DTConsumed   float64 `json:"dt_consumed"`
	TokensInput  int     `json:"tokens_input"`
	TokensOutput int     `json:"tokens_output"`
	LatencyMs    int     `json:"latency_ms"`
	CreatedAt    *string `json:"created_at"`
	ErrorType    *string `json:"error_type"`
}

type UsageRequestList struct {
	Requests []UsageRequestEntry `json:"requests"`
	HasMore  bool                `json:"has_more"`
}

type KeyUsage struct {
	KeyID        string  `json:"key_id"`
	Prefix       string  `json:"prefix"`
	RequestCount int     `json:"request_count"`
	DTConsumed   float64 `json:"dt_consumed"`
	TokensTotal  int     `json:"tokens_total"`
	Errors       int     `json:"errors"`
	LastUsed     *string `json:"last_used"`
}

type KeyUsageReport struct {
	Keys       []KeyUsage `json:"keys"`
	PeriodDays int        `json:"period_days"`
}

// ── Referrals ───────────────────────────────────────────────────

type ReferredDev struct {
	DeveloperID string `json:"developer_id"`
	ClaimedAt   string `json:"claimed_at"`
}

type ReferralStatus struct {
	ReferralCode       string        `json:"referral_code"`
	ReferralURL        string        `json:"referral_url"`
	RewardDT           int           `json:"reward_dt"`
	TotalReferrals     int           `json:"total_referrals"`
	TotalEarnedDT      int           `json:"total_earned_dt"`
	ReferredDevelopers []ReferredDev `json:"referred_developers"`
}

type ReferralEnrollResult struct {
	Status       string `json:"status"`
	ReferralCode string `json:"referral_code"`
	ReferralURL  string `json:"referral_url"`
}

type ReferralClaimResult struct {
	Status       string `json:"status"`
	RewardDT     int    `json:"reward_dt,omitempty"`
	ReferralCode string `json:"referral_code"`
	Message      string `json:"message,omitempty"`
}

// ── Account ─────────────────────────────────────────────────────

type Account struct {
	ID                  string  `json:"id"`
	PortalUserID        *int64  `json:"portal_user_id"`
	DisplayName         *string `json:"display_name"`
	AvatarURL           *string `json:"avatar_url"`
	AccountType         string  `json:"account_type"`
	IsSandbox           bool    `json:"is_sandbox"`
	IsVerifiedDeveloper bool    `json:"is_verified_developer"`
	Status              string  `json:"status"`
	CreatedAt           string  `json:"created_at"`
	Note                *string `json:"note"`
}

type AccountProfile struct {
	ID                  string  `json:"id"`
	PortalUserID        *int64  `json:"portal_user_id"`
	Email               *string `json:"email"`
	Phone               *string `json:"phone"`
	FullName            *string `json:"full_name"`
	AvatarURL           *string `json:"avatar_url"`
	Bio                 *string `json:"bio"`
	Country             *string `json:"country"`
	State               *string `json:"state"`
	City                *string `json:"city"`
	AccountType         string  `json:"account_type"`
	IsSandbox           bool    `json:"is_sandbox"`
	IsVerifiedDeveloper bool    `json:"is_verified_developer"`
	Status              string  `json:"status"`
	ProfileSyncedAt     *string `json:"profile_synced_at"`
	CreatedAt           string  `json:"created_at"`
}

// AuditParams filters the account's audit trail.
type AuditParams struct {
	Limit        int
	ResourceType string
	Action       string
}

type Notification struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	IsRead    bool    `json:"is_read"`
	ActionURL *string `json:"action_url"`
	CreatedAt string  `json:"created_at"`
}

type NotificationList struct {
	Count  int            `json:"count"`
	Unread int            `json:"unread"`
	Items  []Notification `json:"items"`
}

// ── Vault ───────────────────────────────────────────────────────

// Vault describes the account's file vault. GET /vault returns the "id"
// form; the subscription lifecycle endpoints (subscribe, change tier, resume,
// cancel) return the "vault_id" form with action-specific fields. Both sets
// are confirmed gateway responses, so the struct carries the union.
type Vault struct {
	ID                 string `json:"id,omitempty"`
	VaultID            string `json:"vault_id,omitempty"`
	Tier               string `json:"tier,omitempty"`
	CapacityBytes      int64  `json:"capacity_bytes,omitempty"`
	BytesUsed          int64  `json:"bytes_used,omitempty"`
	BytesAvailable     int64  `json:"bytes_available,omitempty"`
	Status             string `json:"status,omitempty"`
	MonthlyDT          int64  `json:"monthly_dt,omitempty"`
	CurrentPeriodStart string `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   string `json:"current_period_end,omitempty"`
	CancelAtPeriodEnd  *bool  `json:"cancel_at_period_end,omitempty"`
	DtCharged          int64  `json:"dt_charged,omitempty"`
	Reason             string `json:"reason,omitempty"`
	PreviousTier       string `json:"previous_tier,omitempty"`
	Change             string `json:"change,omitempty"`
	ActiveUntil        string `json:"active_until,omitempty"`
	Note               string `json:"note,omitempty"`
}

// ── RAG ─────────────────────────────────────────────────────────

type RAGCollection struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Kind           string  `json:"kind"`
	Description    *string `json:"description"`
	Dimension      int     `json:"dimension"`
	EmbeddingModel string  `json:"embedding_model"`
	DocumentCount  int     `json:"document_count"`
	ChunkCount     int     `json:"chunk_count"`
	CreatedAt      string  `json:"created_at"`
}

type RAGDocument struct {
	ID         string  `json:"id"`
	Title      *string `json:"title"`
	Collection string  `json:"collection"`
	SourceType string  `json:"source_type"`
	SourceRef  *string `json:"source_ref"`
	ChunkCount int     `json:"chunk_count"`
	CreatedAt  string  `json:"created_at"`
}

type RAGIngestResult struct {
	DocumentID string `json:"document_id"`
	Collection string `json:"collection"`
	Chunks     int    `json:"chunks"`
	Skipped    bool   `json:"skipped"`
	Reason     string `json:"reason,omitempty"`
}

type RAGHit struct {
	ID            string   `json:"id"`
	Content       string   `json:"content"`
	Score         float64  `json:"score"`
	SemanticScore float64  `json:"semantic_score"`
	KeywordScore  float64  `json:"keyword_score"`
	RerankScore   *float64 `json:"rerank_score"`
	Collection    string   `json:"collection"`
	Title         *string  `json:"title"`
	SourceRef     *string  `json:"source_ref"`
	ChunkIndex    int      `json:"chunk_index"`
	DocumentID    string   `json:"document_id"`
}

type IngestParams struct {
	Collection string                 `json:"collection"`
	Content    string                 `json:"content"`
	Title      *string                `json:"title,omitempty"`
	SourceType string                 `json:"source_type,omitempty"`
	SourceRef  *string                `json:"source_ref,omitempty"`
	Kind       string                 `json:"kind,omitempty"`
	Meta       map[string]interface{} `json:"meta,omitempty"`
}

type SearchParams struct {
	Query      string `json:"query"`
	Collection string `json:"collection,omitempty"`
	TopK       int    `json:"top_k,omitempty"`
	// SemanticWeight shifts the blend between semantic and keyword matching:
	// 1.0 is pure vector search, 0.0 pure keyword. It is a pointer so that a
	// caller can explicitly request pure keyword search (0.0); nil leaves the
	// field out and the server applies its own default of 0.7.
	SemanticWeight      *float64 `json:"semantic_weight,omitempty"`
	Rerank              bool     `json:"rerank,omitempty"`
	IncludeSelfLearning bool     `json:"include_self_learning,omitempty"`
}
