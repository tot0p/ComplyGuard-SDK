package agentsdk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestClient creates a Client pointed at the given test server and pre-sets a token.
func newTestClient(baseURL string) *Client {
	c := NewClient(baseURL)
	c.SetAccessToken("test-token")
	return c
}

// --- NewClient / SetAccessToken ---------------------------------------------

func TestNewClient_StripTrailingSlash(t *testing.T) {
	c := NewClient("https://example.com/")
	if c.baseURL != "https://example.com" {
		t.Errorf("expected trailing slash stripped, got %q", c.baseURL)
	}
}

func TestSetGetAccessToken(t *testing.T) {
	c := NewClient("https://example.com")
	c.SetAccessToken("my-token")
	if got := c.getAccessToken(); got != "my-token" {
		t.Errorf("expected my-token, got %q", got)
	}
}

// --- CreateAutoJob ----------------------------------------------------------

func TestCreateAutoJob_EmptyPolicyIDs(t *testing.T) {
	var received struct {
		PolicyIDs []uint `json:"policy_ids"`
		ScanType  string `json:"scan_type"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ScanJobOrderResponse{NoJob: false, JobID: 1, ScanType: "full"})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	resp, err := c.CreateAutoJob(context.Background(), []uint{}, "full")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.JobID != 1 {
		t.Errorf("expected job id 1, got %d", resp.JobID)
	}
	if received.PolicyIDs == nil {
		t.Error("expected policy_ids to be an empty array, not null")
	}
	if len(received.PolicyIDs) != 0 {
		t.Errorf("expected 0 policy IDs, got %d", len(received.PolicyIDs))
	}
}

func TestCreateAutoJob_WithPolicyIDs(t *testing.T) {
	var received struct {
		PolicyIDs []uint `json:"policy_ids"`
		ScanType  string `json:"scan_type"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ScanJobOrderResponse{NoJob: false, JobID: 42, ScanType: "quick"})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.CreateAutoJob(context.Background(), []uint{1, 2, 3}, "quick")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(received.PolicyIDs) != 3 {
		t.Errorf("expected 3 policy IDs, got %d", len(received.PolicyIDs))
	}
	if received.ScanType != "quick" {
		t.Errorf("expected scan_type='quick', got %q", received.ScanType)
	}
}

func TestCreateAutoJob_NilBecomesEmpty(t *testing.T) {
	var received struct {
		PolicyIDs []uint `json:"policy_ids"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ScanJobOrderResponse{})
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	// Pass nil — should be normalised to empty slice before sending.
	_, _ = c.CreateAutoJob(context.Background(), nil, "full")
	if received.PolicyIDs == nil {
		t.Error("nil policyIDs should be sent as empty array, not JSON null")
	}
}

func TestCreateAutoJob_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal error"}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	_, err := c.CreateAutoJob(context.Background(), nil, "full")
	if err == nil {
		t.Error("expected error on 500, got nil")
	}
}
