package aiutils

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// RAGService provides access to the retrieval-augmented generation store.
type RAGService struct {
	client *Client
}

// CreateCollection creates a collection, or returns the existing one with that
// name. kind is one of "user", "self_learning" or "admin"; description is
// optional.
func (s *RAGService) CreateCollection(ctx context.Context, name, kind, description string) (*RAGCollection, error) {
	body := map[string]interface{}{
		"name":        name,
		"kind":        kind,
		"description": description,
	}
	var result RAGCollection
	if err := s.client.do(ctx, "POST", "/v1/rag/collections", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListCollections returns the account's collections with document and chunk
// counts.
func (s *RAGService) ListCollections(ctx context.Context) ([]RAGCollection, error) {
	var wrapper struct {
		Collections []RAGCollection `json:"collections"`
	}
	if err := s.client.do(ctx, "GET", "/v1/rag/collections", nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Collections, nil
}

// DeleteCollection removes a collection with all its documents and chunks.
func (s *RAGService) DeleteCollection(ctx context.Context, name string) error {
	return s.client.do(ctx, "DELETE", "/v1/rag/collections/"+name, nil, nil)
}

// Ingest chunks, embeds and stores content in a collection. Re-ingesting
// identical content is a no-op and reports Skipped=true.
func (s *RAGService) Ingest(ctx context.Context, params *IngestParams) (*RAGIngestResult, error) {
	if params == nil {
		return nil, fmt.Errorf("aiutils: ingest params are required")
	}
	var result RAGIngestResult
	if err := s.client.do(ctx, "POST", "/v1/rag/ingest", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Search runs a hybrid semantic + keyword search over the account's chunks and
// returns the matching chunks with scores.
func (s *RAGService) Search(ctx context.Context, params *SearchParams) ([]RAGHit, error) {
	if params == nil {
		return nil, fmt.Errorf("aiutils: search params are required")
	}
	var wrapper struct {
		Results []RAGHit `json:"results"`
	}
	if err := s.client.do(ctx, "POST", "/v1/rag/search", params, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Results, nil
}

// Corpora lists the platform's curated corpora, optionally filtered to one
// family and including a real excerpt from each when samples is true.
func (s *RAGService) Corpora(ctx context.Context, family string, samples bool) ([]map[string]interface{}, error) {
	query := url.Values{}
	query.Set("samples", strconv.FormatBool(samples))
	if family != "" {
		query.Set("family", family)
	}

	var wrapper struct {
		Corpora []map[string]interface{} `json:"corpora"`
	}
	if err := s.client.doWithQuery(ctx, "/v1/rag/corpora", query, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Corpora, nil
}

// SearchCorpora runs a semantic search across the named platform corpora and
// returns the raw result map (passages with similarity scores, plus the corpora
// that returned no hits). At least one corpus name is required.
func (s *RAGService) SearchCorpora(ctx context.Context, query string, corpora []string, topK int, minSimilarity float64) (map[string]interface{}, error) {
	if len(corpora) == 0 {
		return nil, fmt.Errorf("aiutils: at least one corpus name is required")
	}
	body := map[string]interface{}{
		"query":          query,
		"corpora":        corpora,
		"min_similarity": minSimilarity,
	}
	if topK != 0 {
		body["top_k"] = topK
	}

	var result map[string]interface{}
	if err := s.client.do(ctx, "POST", "/v1/rag/corpora/search", body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListDocuments returns the account's ingested documents, optionally filtered
// to one collection.
func (s *RAGService) ListDocuments(ctx context.Context, collection string) ([]RAGDocument, error) {
	query := url.Values{}
	if collection != "" {
		query.Set("collection", collection)
	}

	var wrapper struct {
		Documents []RAGDocument `json:"documents"`
	}
	if err := s.client.doWithQuery(ctx, "/v1/rag/documents", query, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Documents, nil
}

// DeleteDocument removes one document and its chunks.
func (s *RAGService) DeleteDocument(ctx context.Context, documentID string) error {
	return s.client.do(ctx, "DELETE", "/v1/rag/documents/"+documentID, nil, nil)
}
