package aiutils

import (
	"context"
	"fmt"
)

// ── Quantum types ─────────────────────────────────────────────

// QuantumBackend describes one available quantum backend with its
// availability and billing model ("free" | "paid" | "disabled").
type QuantumBackend struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Type        string `json:"type"`
	IsAvailable bool   `json:"is_available"`
	CostModel   struct {
		Billing     string `json:"billing"`
		Description string `json:"description"`
	} `json:"cost_model"`
}

// QuantumBackendsResponse is the result of GET /v1/quantum/backends.
type QuantumBackendsResponse struct {
	Backends []QuantumBackend `json:"backends"`
	Count    int              `json:"count"`
}

// QuantumGate is one gate in a circuit. Allowed types: h, x, rx, ry, rz,
// cx, zz. rx/ry/rz/zz carry Angle; cx/zz take two targets [control, target].
type QuantumGate struct {
	Type    string  `json:"type"`
	Targets []int   `json:"targets"`
	Angle   *float64 `json:"angle,omitempty"`
}

// QuantumCircuitRequest is the body of POST /v1/quantum/circuits.
type QuantumCircuitRequest struct {
	Backend      string        `json:"backend"`
	NumQubits    int           `json:"num_qubits"`
	Gates        []QuantumGate `json:"gates"`
	Measurements []int         `json:"measurements"`
	Shots        int           `json:"shots"`
	Seed         int           `json:"seed"`
}

// QuantumCircuitResponse is the submit/anneal result. Counts are keyed by
// bitstring; qubit 0 is the rightmost bit ("01" = qubit 0 = 1).
type QuantumCircuitResponse struct {
	JobID       string                 `json:"job_id"`
	Status      string                 `json:"status"`
	Backend     string                 `json:"backend"`
	DTReserved  float64                `json:"dt_reserved"`
	DTConsumed  float64                `json:"dt_consumed"`
	Result      map[string]interface{} `json:"result,omitempty"`
}

// QuantumCircuitJob is the result of GET /v1/quantum/circuits/{job_id}.
type QuantumCircuitJob struct {
	ID          string                 `json:"id"`
	BackendID   string                 `json:"backend_id"`
	ProblemType string                 `json:"problem_type"`
	Status      string                 `json:"status"`
	Shots       int                    `json:"shots"`
	DTReserved  float64                `json:"dt_reserved"`
	DTConsumed  float64                `json:"dt_consumed"`
	Result      map[string]interface{} `json:"result,omitempty"`
	ErrorCode   *string                `json:"error_code,omitempty"`
	CreatedAt   *string                `json:"created_at,omitempty"`
	CompletedAt *string                `json:"completed_at,omitempty"`
}

// QuantumAnnealRequest is the body of POST /v1/quantum/anneal. QUBO is the
// upper-triangular matrix of the objective (min x^T Q x).
type QuantumAnnealRequest struct {
	Backend string      `json:"backend"`
	QUBO    [][]float64 `json:"qubo"`
	P       int         `json:"p"`
	TopK    int         `json:"top_k"`
}

// QuantumService provides access to the quantum computing API.
type QuantumService struct {
	client *Client
}

// Backends lists quantum backends with real availability + billing model.
func (s *QuantumService) Backends(ctx context.Context) (*QuantumBackendsResponse, error) {
	var result QuantumBackendsResponse
	if err := s.client.do(ctx, "GET", "/v1/quantum/backends", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SubmitCircuit runs a portable circuit on the chosen backend. A malformed
// gate is rejected with 422; an unavailable backend with 503.
func (s *QuantumService) SubmitCircuit(ctx context.Context, req QuantumCircuitRequest) (*QuantumCircuitResponse, error) {
	if req.Backend == "" {
		req.Backend = "local"
	}
	if req.Shots == 0 {
		req.Shots = 1024
	}
	if req.Measurements == nil {
		req.Measurements = []int{}
	}
	var result QuantumCircuitResponse
	if err := s.client.do(ctx, "POST", "/v1/quantum/circuits", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetCircuit fetches a submitted circuit job (status, counts, dt_consumed).
func (s *QuantumService) GetCircuit(ctx context.Context, jobID string) (*QuantumCircuitJob, error) {
	var result QuantumCircuitJob
	if err := s.client.do(ctx, "GET", fmt.Sprintf("/v1/quantum/circuits/%s", jobID), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Anneal solves a QUBO on the QAOA engine. A non-local backend is rejected
// with 422.
func (s *QuantumService) Anneal(ctx context.Context, req QuantumAnnealRequest) (*QuantumCircuitResponse, error) {
	if req.Backend == "" {
		req.Backend = "local"
	}
	if req.P == 0 {
		req.P = 1
	}
	if req.TopK == 0 {
		req.TopK = 1
	}
	var result QuantumCircuitResponse
	if err := s.client.do(ctx, "POST", "/v1/quantum/anneal", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
