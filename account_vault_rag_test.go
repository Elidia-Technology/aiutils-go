package aiutils

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// ── Account ────────────────────────────────────────────────────

func TestAccount_Me(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/account" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		name := "Ada Lovelace"
		jsonResponse(w, 200, Account{
			ID:          "11111111-2222-3333-4444-555555555555",
			DisplayName: &name,
			AccountType: "payg",
			IsSandbox:   false,
			Status:      "active",
			CreatedAt:   "2026-08-01T10:00:00Z",
		})
	})
	defer ts.Close()

	account, err := c.Account.Me(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "11111111-2222-3333-4444-555555555555" {
		t.Errorf("got id=%q", account.ID)
	}
	if account.DisplayName == nil || *account.DisplayName != "Ada Lovelace" {
		t.Errorf("got display_name=%v", account.DisplayName)
	}
	if account.AccountType != "payg" {
		t.Errorf("got account_type=%q", account.AccountType)
	}
}

func TestAccount_Profile(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/account/profile" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		email := "ada@example.com"
		jsonResponse(w, 200, AccountProfile{
			ID:     "11111111-2222-3333-4444-555555555555",
			Email:  &email,
			Status: "active",
		})
	})
	defer ts.Close()

	profile, err := c.Account.Profile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if profile.Email == nil || *profile.Email != "ada@example.com" {
		t.Errorf("got email=%v", profile.Email)
	}
}

func TestAccount_Audit(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/audit" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("limit") != "25" {
			t.Errorf("got limit=%q", q.Get("limit"))
		}
		if q.Get("resource_type") != "vault" {
			t.Errorf("got resource_type=%q", q.Get("resource_type"))
		}
		jsonResponse(w, 200, map[string]interface{}{
			"count": 1,
			"entries": []map[string]interface{}{
				{"id": "audit-1", "action": "vault.subscribe", "resource_type": "vault"},
			},
		})
	})
	defer ts.Close()

	entries, err := c.Account.Audit(context.Background(), &AuditParams{Limit: 25, ResourceType: "vault"})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries", len(entries))
	}
	if entries[0]["action"] != "vault.subscribe" {
		t.Errorf("got action=%v", entries[0]["action"])
	}
}

func TestAccount_Notifications(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/notifications" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("unread_only") != "true" {
			t.Errorf("got unread_only=%q", q.Get("unread_only"))
		}
		if q.Get("limit") != "10" {
			t.Errorf("got limit=%q", q.Get("limit"))
		}
		jsonResponse(w, 200, NotificationList{
			Count:  1,
			Unread: 1,
			Items: []Notification{{
				ID: "n-1", Type: "vault.renewal_failed",
				Title: "Renewal failed", Body: "Top up to keep your vault.",
				IsRead: false, CreatedAt: "2026-08-01T10:00:00Z",
			}},
		})
	})
	defer ts.Close()

	list, err := c.Account.Notifications(context.Background(), true, 10)
	if err != nil {
		t.Fatal(err)
	}
	if list.Unread != 1 {
		t.Errorf("got unread=%d", list.Unread)
	}
	if len(list.Items) != 1 || list.Items[0].ID != "n-1" {
		t.Errorf("got items=%v", list.Items)
	}
}

func TestAccount_MarkNotificationsRead(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/notifications/read" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["notification_id"] != "n-1" {
			t.Errorf("got notification_id=%q", body["notification_id"])
		}
		jsonResponse(w, 200, map[string]interface{}{"marked": 1})
	})
	defer ts.Close()

	marked, err := c.Account.MarkNotificationsRead(context.Background(), "n-1")
	if err != nil {
		t.Fatal(err)
	}
	if marked != 1 {
		t.Errorf("got marked=%d", marked)
	}
}

func TestAccount_MarkNotificationsReadAll(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if len(body) != 0 {
			t.Errorf("expected empty body, got %v", body)
		}
		jsonResponse(w, 200, map[string]interface{}{"marked": 3})
	})
	defer ts.Close()

	marked, err := c.Account.MarkNotificationsRead(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if marked != 3 {
		t.Errorf("got marked=%d", marked)
	}
}

func TestAccount_DisplayLabel(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		name := "Ada Lovelace"
		jsonResponse(w, 200, Account{ID: "11111111-2222-3333-4444-555555555555", DisplayName: &name})
	})
	defer ts.Close()

	label, err := c.Account.DisplayLabel(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if label != "Ada Lovelace" {
		t.Errorf("got label=%q", label)
	}
}

func TestAccount_DisplayLabelFallback(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, Account{ID: "11111111-2222-3333-4444-555555555555"})
	})
	defer ts.Close()

	label, err := c.Account.DisplayLabel(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if label != "Account 11111111" {
		t.Errorf("got label=%q", label)
	}
}

// ── Vault ───────────────────────────────────────────────────────

func TestVault_Tiers(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/vault/tiers" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"period_days": 30,
			"tiers": []map[string]interface{}{
				{"tier": "vault_15", "capacity_bytes": int64(16106127360), "capacity_gb": 15, "monthly_dt": 2000},
				{"tier": "vault_500", "capacity_bytes": int64(536870912000), "capacity_gb": 500, "monthly_dt": 25000},
			},
		})
	})
	defer ts.Close()

	tiers, err := c.Vault.Tiers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tiers) != 2 {
		t.Fatalf("got %d tiers", len(tiers))
	}
	if tiers[0]["tier"] != "vault_15" {
		t.Errorf("got tier=%v", tiers[0]["tier"])
	}
}

func TestVault_Get(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/vault" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"vault": Vault{
				ID: "vault-1", Tier: "vault_50",
				CapacityBytes: int64(53687091200), BytesUsed: int64(1048576),
				BytesAvailable: int64(53686042624), Status: "active",
				MonthlyDT: 5000, CurrentPeriodEnd: "2026-09-01T00:00:00Z",
			},
		})
	})
	defer ts.Close()

	vault, err := c.Vault.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if vault == nil {
		t.Fatal("expected a vault")
	}
	if vault.Tier != "vault_50" {
		t.Errorf("got tier=%q", vault.Tier)
	}
	if vault.BytesAvailable != int64(53686042624) {
		t.Errorf("got bytes_available=%d", vault.BytesAvailable)
	}
}

func TestVault_GetNone(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]interface{}{"vault": nil})
	})
	defer ts.Close()

	vault, err := c.Vault.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if vault != nil {
		t.Errorf("expected nil vault, got %+v", vault)
	}
}

func TestVault_Subscribe(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/vault" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["tier"] != "vault_15" {
			t.Errorf("got tier=%q", body["tier"])
		}
		jsonResponse(w, 200, Vault{
			VaultID: "vault-1", Tier: "vault_15", Status: "active",
			MonthlyDT: 2000, DtCharged: 2000,
		})
	})
	defer ts.Close()

	vault, err := c.Vault.Subscribe(context.Background(), "vault_15")
	if err != nil {
		t.Fatal(err)
	}
	if vault.Tier != "vault_15" {
		t.Errorf("got tier=%q", vault.Tier)
	}
	if vault.VaultID != "vault-1" {
		t.Errorf("got vault_id=%q", vault.VaultID)
	}
}

func TestVault_SubscribeInvalidTier(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach server for an invalid tier")
	})
	defer ts.Close()

	if _, err := c.Vault.Subscribe(context.Background(), "vault_999"); err == nil {
		t.Fatal("expected an error for an unknown tier")
	}
	if _, err := c.Vault.ChangeTier(context.Background(), ""); err == nil {
		t.Fatal("expected an error for an empty tier")
	}
}

func TestVault_ChangeTier(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" || r.URL.Path != "/v1/vault" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["tier"] != "vault_50" {
			t.Errorf("got tier=%q", body["tier"])
		}
		jsonResponse(w, 200, Vault{
			VaultID: "vault-1", Tier: "vault_50",
			PreviousTier: "vault_15", Change: "upgrade",
			DtCharged: 3000, CurrentPeriodEnd: "2026-09-01T00:00:00Z",
		})
	})
	defer ts.Close()

	vault, err := c.Vault.ChangeTier(context.Background(), "vault_50")
	if err != nil {
		t.Fatal(err)
	}
	if vault.Change != "upgrade" {
		t.Errorf("got change=%q", vault.Change)
	}
}

func TestVault_Cancel(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/vault" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{"status": "active"})
	})
	defer ts.Close()

	if err := c.Vault.Cancel(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestVault_Resume(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/vault/resume" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, Vault{
			VaultID: "vault-1", Tier: "vault_50", CancelAtPeriodEnd: boolPtr(false),
		})
	})
	defer ts.Close()

	vault, err := c.Vault.Resume(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if vault.CancelAtPeriodEnd == nil || *vault.CancelAtPeriodEnd {
		t.Errorf("got cancel_at_period_end=%v", vault.CancelAtPeriodEnd)
	}
}

func TestVault_Charges(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/vault/charges" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "20" {
			t.Errorf("got limit=%q", r.URL.Query().Get("limit"))
		}
		jsonResponse(w, 200, map[string]interface{}{
			"count": 1,
			"charges": []map[string]interface{}{
				{"vault_id": "vault-1", "tier": "vault_15", "dt_amount": 2000, "reason": "subscribe"},
			},
		})
	})
	defer ts.Close()

	charges, err := c.Vault.Charges(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(charges) != 1 {
		t.Fatalf("got %d charges", len(charges))
	}
	if charges[0]["reason"] != "subscribe" {
		t.Errorf("got reason=%v", charges[0]["reason"])
	}
}

// ── RAG ─────────────────────────────────────────────────────────

func TestRAG_CreateCollection(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/rag/collections" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["name"] != "kb" || body["kind"] != "user" {
			t.Errorf("got body=%v", body)
		}
		jsonResponse(w, 200, RAGCollection{
			ID: "col-1", Name: "kb", Kind: "user",
			Dimension: 1024, EmbeddingModel: "bge-m3",
			CreatedAt: "2026-08-01T10:00:00Z",
		})
	})
	defer ts.Close()

	col, err := c.RAG.CreateCollection(context.Background(), "kb", "user", "")
	if err != nil {
		t.Fatal(err)
	}
	if col.Name != "kb" {
		t.Errorf("got name=%q", col.Name)
	}
	if col.Dimension != 1024 {
		t.Errorf("got dimension=%d", col.Dimension)
	}
}

func TestRAG_ListCollections(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/rag/collections" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"collections": []RAGCollection{{
				ID: "col-1", Name: "kb", Kind: "user",
				DocumentCount: 3, ChunkCount: 12, CreatedAt: "2026-08-01T10:00:00Z",
			}},
			"total": 1,
		})
	})
	defer ts.Close()

	cols, err := c.RAG.ListCollections(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 {
		t.Fatalf("got %d collections", len(cols))
	}
	if cols[0].ChunkCount != 12 {
		t.Errorf("got chunk_count=%d", cols[0].ChunkCount)
	}
}

func TestRAG_DeleteCollection(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/rag/collections/kb" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{"deleted": true, "collection": "kb"})
	})
	defer ts.Close()

	if err := c.RAG.DeleteCollection(context.Background(), "kb"); err != nil {
		t.Fatal(err)
	}
}

func TestRAG_Ingest(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/rag/ingest" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["collection"] != "kb" || body["content"] != "Some content" {
			t.Errorf("got body=%v", body)
		}
		jsonResponse(w, 200, RAGIngestResult{
			DocumentID: "doc-1", Collection: "kb", Chunks: 4, Skipped: false,
		})
	})
	defer ts.Close()

	result, err := c.RAG.Ingest(context.Background(), &IngestParams{Collection: "kb", Content: "Some content"})
	if err != nil {
		t.Fatal(err)
	}
	if result.DocumentID != "doc-1" {
		t.Errorf("got document_id=%q", result.DocumentID)
	}
	if result.Skipped {
		t.Error("expected skipped=false")
	}
}

func TestRAG_Search(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/rag/search" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["query"] != "renewal policy" {
			t.Errorf("got query=%v", body["query"])
		}
		title := "Vault policies"
		jsonResponse(w, 200, map[string]interface{}{
			"results": []RAGHit{{
				ID: "chunk-1", Content: "The vault renews every 30 days.",
				Score: 0.92, SemanticScore: 0.9, KeywordScore: 0.05,
				Collection: "kb", Title: &title,
				ChunkIndex: 2, DocumentID: "doc-1",
			}},
			"count": 1,
			"query": "renewal policy",
		})
	})
	defer ts.Close()

	hits, err := c.RAG.Search(context.Background(), &SearchParams{Query: "renewal policy", Collection: "kb", TopK: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("got %d hits", len(hits))
	}
	if hits[0].ChunkIndex != 2 {
		t.Errorf("got chunk_index=%d", hits[0].ChunkIndex)
	}
	if hits[0].Title == nil || *hits[0].Title != "Vault policies" {
		t.Errorf("got title=%v", hits[0].Title)
	}
}

func TestRAG_Search_SemanticWeightZero(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/rag/search" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		sw, ok := body["semantic_weight"].(float64)
		if !ok || sw != 0.0 {
			t.Errorf("got semantic_weight=%v, want explicit 0.0", body["semantic_weight"])
		}
		jsonResponse(w, 200, map[string]interface{}{"results": []RAGHit{}, "count": 0, "query": "q"})
	})
	defer ts.Close()

	weight := 0.0
	if _, err := c.RAG.Search(context.Background(), &SearchParams{Query: "q", SemanticWeight: &weight}); err != nil {
		t.Fatal(err)
	}
}

func TestRAG_Corpora(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/rag/corpora" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("samples") != "true" {
			t.Errorf("got samples=%q", q.Get("samples"))
		}
		if q.Get("family") != "legal" {
			t.Errorf("got family=%q", q.Get("family"))
		}
		jsonResponse(w, 200, map[string]interface{}{
			"count": 1,
			"corpora": []map[string]interface{}{
				{"name": "indian_statutes", "family": "legal", "approx_rows": 1200},
			},
		})
	})
	defer ts.Close()

	corpora, err := c.RAG.Corpora(context.Background(), "legal", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(corpora) != 1 {
		t.Fatalf("got %d corpora", len(corpora))
	}
	if corpora[0]["family"] != "legal" {
		t.Errorf("got family=%v", corpora[0]["family"])
	}
}

func TestRAG_SearchCorpora(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/rag/corpora/search" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["query"] != "refund rule" {
			t.Errorf("got query=%v", body["query"])
		}
		if body["top_k"] != float64(3) {
			t.Errorf("got top_k=%v", body["top_k"])
		}
		jsonResponse(w, 200, map[string]interface{}{
			"hits":  []interface{}{},
			"count": 0,
		})
	})
	defer ts.Close()

	result, err := c.RAG.SearchCorpora(context.Background(), "refund rule", []string{"indian_statutes"}, 3, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestRAG_SearchCorporaEmpty(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach server with no corpora")
	})
	defer ts.Close()

	if _, err := c.RAG.SearchCorpora(context.Background(), "query", nil, 5, 0.0); err == nil {
		t.Fatal("expected an error with no corpora")
	}
}

func TestRAG_ListDocuments(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/rag/documents" {
			t.Errorf("got path=%s", r.URL.Path)
		}
		if r.URL.Query().Get("collection") != "kb" {
			t.Errorf("got collection=%q", r.URL.Query().Get("collection"))
		}
		jsonResponse(w, 200, map[string]interface{}{
			"documents": []RAGDocument{{
				ID: "doc-1", Collection: "kb", SourceType: "text",
				ChunkCount: 4, CreatedAt: "2026-08-01T10:00:00Z",
			}},
			"total": 1,
		})
	})
	defer ts.Close()

	docs, err := c.RAG.ListDocuments(context.Background(), "kb")
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 {
		t.Fatalf("got %d documents", len(docs))
	}
	if docs[0].SourceType != "text" {
		t.Errorf("got source_type=%q", docs[0].SourceType)
	}
}

func TestRAG_DeleteDocument(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/rag/documents/doc-1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{"deleted": true, "document_id": "doc-1"})
	})
	defer ts.Close()

	if err := c.RAG.DeleteDocument(context.Background(), "doc-1"); err != nil {
		t.Fatal(err)
	}
}

// ── Files: artifacts ────────────────────────────────────────────

func TestFiles_Artifacts(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/artifacts" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("got limit=%q", r.URL.Query().Get("limit"))
		}
		jsonResponse(w, 200, map[string]interface{}{
			"count": 1,
			"artifacts": []map[string]interface{}{
				{"id": "file-1", "filename": "deck.html", "vaulted": true, "question": "What is X?"},
			},
		})
	})
	defer ts.Close()

	artifacts, err := c.Files.Artifacts(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(artifacts) != 1 {
		t.Fatalf("got %d artifacts", len(artifacts))
	}
	if artifacts[0]["filename"] != "deck.html" {
		t.Errorf("got filename=%v", artifacts[0]["filename"])
	}
}

func TestFiles_Metadata(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/files/file-1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"id":               "file-1",
			"filename":         "report.pdf",
			"content_type":     "application/pdf",
			"bytes_stored":     512,
			"bytes_original":   1024,
			"compression":      "zstd",
			"checksum_sha256":  "abc123",
			"encrypted":        true,
			"created_at":       1750000000,
			"expires_at":       nil,
			"vaulted":          true,
			"project_id":       "proj-1",
			"uploaded_by_key_id": "key-1",
			"purpose":          "general",
		})
	})
	defer ts.Close()

	meta, err := c.Files.Metadata(context.Background(), "file-1")
	if err != nil {
		t.Fatal(err)
	}
	if meta.Filename != "report.pdf" {
		t.Errorf("got filename=%q", meta.Filename)
	}
	if meta.ChecksumSHA256 != "abc123" {
		t.Errorf("got checksum=%q", meta.ChecksumSHA256)
	}
	if !meta.Encrypted || !meta.Vaulted {
		t.Errorf("got encrypted=%v vaulted=%v", meta.Encrypted, meta.Vaulted)
	}
	if meta.ExpiresAt != nil {
		t.Errorf("expected nil expires_at, got %d", *meta.ExpiresAt)
	}
}

func TestFiles_Download(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/files/file-1/content" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="report.pdf"`)
		w.WriteHeader(200)
		_, _ = w.Write([]byte("%PDF-1.4 fake contents"))
	})
	defer ts.Close()

	data, err := c.Files.Download(context.Background(), "file-1")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "%PDF-1.4 fake contents" {
		t.Errorf("got body=%q", string(data))
	}
}

func TestFiles_Delete(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/v1/files/file-1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{"id": "file-1", "deleted": true})
	})
	defer ts.Close()

	if err := c.Files.Delete(context.Background(), "file-1"); err != nil {
		t.Fatal(err)
	}
}

func boolPtr(b bool) *bool { return &b }
