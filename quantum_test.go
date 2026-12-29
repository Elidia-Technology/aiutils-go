package aiutils

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestQuantum_Backends(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/quantum/backends" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"backends": []map[string]interface{}{{
				"name": "local", "label": "Local simulator", "type": "local",
				"is_available": true,
				"cost_model":   map[string]string{"billing": "free", "description": "statevector"},
			}},
			"count": 1,
		})
	})
	defer ts.Close()

	resp, err := c.Quantum.Backends(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Count != 1 || len(resp.Backends) != 1 {
		t.Fatalf("got count=%d backends=%d", resp.Count, len(resp.Backends))
	}
	if resp.Backends[0].Name != "local" || !resp.Backends[0].IsAvailable {
		t.Errorf("got backend=%+v", resp.Backends[0])
	}
	if resp.Backends[0].CostModel.Billing != "free" {
		t.Errorf("got billing=%q", resp.Backends[0].CostModel.Billing)
	}
}

func TestQuantum_SubmitCircuit(t *testing.T) {
	var gotBody QuantumCircuitRequest
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/quantum/circuits" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("bad body: %v", err)
		}
		jsonResponse(w, 200, QuantumCircuitResponse{
			JobID: "job-1", Status: "completed", Backend: "local",
			DTReserved: 0, DTConsumed: 0,
			Result: map[string]interface{}{"counts": map[string]interface{}{"00": 512, "11": 512}},
		})
	})
	defer ts.Close()

	angle := 0.5
	resp, err := c.Quantum.SubmitCircuit(context.Background(), QuantumCircuitRequest{
		NumQubits: 2,
		Gates: []QuantumGate{
			{Type: "h", Targets: []int{0}},
			{Type: "cx", Targets: []int{0, 1}},
			{Type: "rz", Targets: []int{1}, Angle: &angle},
		},
		Shots: 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "completed" || resp.JobID != "job-1" {
		t.Errorf("got status=%q job_id=%q", resp.Status, resp.JobID)
	}
	if gotBody.Backend != "local" {
		t.Errorf("got backend=%q (default expected)", gotBody.Backend)
	}
	if gotBody.NumQubits != 2 || gotBody.Shots != 1024 {
		t.Errorf("got num_qubits=%d shots=%d", gotBody.NumQubits, gotBody.Shots)
	}
	if len(gotBody.Gates) != 3 || gotBody.Gates[1].Type != "cx" {
		t.Errorf("got gates=%+v", gotBody.Gates)
	}
	if gotBody.Gates[2].Angle == nil || *gotBody.Gates[2].Angle != 0.5 {
		t.Errorf("got angle=%v", gotBody.Gates[2].Angle)
	}
	if gotBody.Measurements == nil {
		t.Errorf("measurements must be an empty slice, not null")
	}
}

func TestQuantum_GetCircuit(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/quantum/circuits/job-1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(w, 200, map[string]interface{}{
			"id": "job-1", "backend_id": "local", "problem_type": "circuit",
			"status": "completed", "shots": 1024, "dt_reserved": 0, "dt_consumed": 0,
		})
	})
	defer ts.Close()

	job, err := c.Quantum.GetCircuit(context.Background(), "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if job.ID != "job-1" || job.Status != "completed" {
		t.Errorf("got id=%q status=%q", job.ID, job.Status)
	}
}

func TestQuantum_Anneal(t *testing.T) {
	var gotBody QuantumAnnealRequest
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/quantum/anneal" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("bad body: %v", err)
		}
		jsonResponse(w, 200, QuantumCircuitResponse{JobID: "job-2", Status: "completed", Backend: "local"})
	})
	defer ts.Close()

	resp, err := c.Quantum.Anneal(context.Background(), QuantumAnnealRequest{
		QUBO: [][]float64{{-1, 2}, {2, -1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "completed" {
		t.Errorf("got status=%q", resp.Status)
	}
	if gotBody.Backend != "local" || gotBody.P != 1 || gotBody.TopK != 1 {
		t.Errorf("got defaults backend=%q p=%d top_k=%d", gotBody.Backend, gotBody.P, gotBody.TopK)
	}
	if len(gotBody.QUBO) != 2 || gotBody.QUBO[0][0] != -1 {
		t.Errorf("got qubo=%v", gotBody.QUBO)
	}
}

func TestQuantum_MalformedGate422(t *testing.T) {
	ts, c := testServer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"error":{"code":"invalid_parameters","message":"gate type missing"}}`))
	})
	defer ts.Close()

	_, err := c.Quantum.SubmitCircuit(context.Background(), QuantumCircuitRequest{
		NumQubits: 1,
		Gates:     []QuantumGate{{Type: "", Targets: []int{0}}},
	})
	if err == nil {
		t.Fatal("expected an error for a malformed gate")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 422 {
		t.Errorf("got status=%d", apiErr.StatusCode)
	}
}
