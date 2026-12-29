package aiutils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
)

// FileService provides access to the files API.
type FileService struct {
	client *Client
}

// Upload uploads a local file for use with other API endpoints.
func (s *FileService) Upload(ctx context.Context, filePath string, purpose string) (*FileObject, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("aiutils: open file: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("aiutils: create form file: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("aiutils: copy file contents: %w", err)
	}
	if err := writer.WriteField("purpose", purpose); err != nil {
		return nil, fmt.Errorf("aiutils: write purpose field: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("aiutils: close multipart writer: %w", err)
	}

	req, err := s.client.newRequest(ctx, "POST", "/v1/files", nil)
	if err != nil {
		return nil, err
	}
	req.Body = io.NopCloser(&buf)
	bufLen := int64(buf.Len())
	req.ContentLength = bufLen
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("aiutils: read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := extractErrorDetail(respBody)
		return nil, classifyError(resp.StatusCode, detail, resp.Header.Get("Retry-After"))
	}

	var result FileObject
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("aiutils: decode response: %w", err)
	}
	return &result, nil
}

// List returns all files previously uploaded by the developer.
func (s *FileService) List(ctx context.Context) ([]FileObject, error) {
	var wrapper struct {
		Files []FileObject `json:"files"`
		Data  []FileObject `json:"data"`
	}
	if err := s.client.do(ctx, "GET", "/v1/files", nil, &wrapper); err != nil {
		return nil, err
	}
	if len(wrapper.Files) > 0 {
		return wrapper.Files, nil
	}
	return wrapper.Data, nil
}

// Artifacts returns the research decks this account has published, newest
// first. Pass limit as 0 for the server default of 50.
func (s *FileService) Artifacts(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	query := url.Values{}
	if limit != 0 {
		query.Set("limit", strconv.Itoa(limit))
	}

	var wrapper struct {
		Artifacts []map[string]interface{} `json:"artifacts"`
	}
	if err := s.client.doWithQuery(ctx, "/v1/artifacts", query, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Artifacts, nil
}

// Metadata returns the full record for one file. Owner-scoped: a file owned
// by another account returns 404, not 403, so this never confirms another
// tenant's file exists.
func (s *FileService) Metadata(ctx context.Context, id string) (*FileMetadata, error) {
	var result FileMetadata
	if err := s.client.do(ctx, "GET", "/v1/files/"+id, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Download returns a file's ORIGINAL bytes. Decryption and decompression
// happen server-side and the checksum is verified before the bytes are
// returned, so the result is byte-identical to what was uploaded.
func (s *FileService) Download(ctx context.Context, id string) ([]byte, error) {
	return s.client.doRaw(ctx, "GET", "/v1/files/"+id+"/content")
}

// Delete removes a file and releases any vault space it held.
func (s *FileService) Delete(ctx context.Context, id string) error {
	return s.client.do(ctx, "DELETE", "/v1/files/"+id, nil, nil)
}
