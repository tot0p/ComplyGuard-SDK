package agentsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const defaultTimeout = 30 * time.Second

// Client is an HTTP client for the ComplySentinel agent API.
// It is safe for concurrent use.
type Client struct {
	baseURL    string
	httpClient *http.Client

	mu          sync.RWMutex
	accessToken string
}

// NewClient creates a Client targeting the given base URL (e.g. "https://api.example.com").
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
}

// SetAccessToken stores the Bearer token used for authenticated requests.
// Safe to call concurrently with Heartbeat.
func (c *Client) SetAccessToken(token string) {
	c.mu.Lock()
	c.accessToken = token
	c.mu.Unlock()
}

func (c *Client) getAccessToken() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.accessToken
}

// Register sends a registration request for a new agent.
// Returns a 409 APIError when the machine is already registered — call Login instead.
func (c *Client) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	var resp RegisterResponse
	if err := c.post(ctx, "/api/v1/agents/register", req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Login authenticates an existing agent and returns fresh tokens.
// The refresh token is rotated on every successful login.
func (c *Client) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	var resp LoginResponse
	if err := c.post(ctx, "/api/v1/agents/login", req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Heartbeat sends an authenticated status ping.
// Requires SetAccessToken to have been called with a valid access token.
// Returns a 401 APIError when the token is expired — call Login to renew.
func (c *Client) Heartbeat(ctx context.Context, req *HeartbeatRequest) (*HeartbeatResponse, error) {
	var resp HeartbeatResponse
	if err := c.post(ctx, "/api/v1/agents/heartbeat", req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// FetchPolicies retrieves all active scan policies from the backend.
// Requires SetAccessToken to have been called with a valid access token.
// Returns a 401 APIError when the token is expired — call Login to renew.
func (c *Client) FetchPolicies(ctx context.Context) (*AgentPoliciesResponse, error) {
	var resp AgentPoliciesResponse
	if err := c.get(ctx, "/api/v1/agents/policies", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// FetchNextScanJob polls for the next pending scan job for this agent.
// Returns (nil, nil) when no job is currently queued.
func (c *Client) FetchNextScanJob(ctx context.Context) (*ScanJobOrderResponse, error) {
	var resp ScanJobOrderResponse
	if err := c.get(ctx, "/api/v1/agents/scan-jobs/next", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReportProgress sends an incremental progress update for a running scan job.
func (c *Client) ReportProgress(ctx context.Context, jobID uint, update *ProgressUpdate) error {
	path := fmt.Sprintf("/api/v1/agents/scan-jobs/%d/progress", jobID)
	var out struct{}
	return c.post(ctx, path, update, &out, true)
}

// ReportFinal sends the final report for a completed or failed scan job.
func (c *Client) ReportFinal(ctx context.Context, jobID uint, report *FinalReport) error {
	path := fmt.Sprintf("/api/v1/agents/scan-jobs/%d/report", jobID)
	var out struct{}
	return c.post(ctx, path, report, &out, true)
}

// FetchAutoScanConfig retrieves the global auto-scan schedule configuration.
func (c *Client) FetchAutoScanConfig(ctx context.Context) (*AutoScanConfig, error) {
	var resp AutoScanConfig
	if err := c.get(ctx, "/api/v1/agents/auto-scan/config", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateAutoJob asks the backend to create a self-initiated scan job for this agent
// and returns the order immediately (no poll required).
// An empty policyIDs slice means the backend will use all currently active policies.
func (c *Client) CreateAutoJob(ctx context.Context, policyIDs []uint, scanType string) (*ScanJobOrderResponse, error) {
	if policyIDs == nil {
		policyIDs = []uint{}
	}
	body := struct {
		PolicyIDs []uint `json:"policy_ids"`
		ScanType  string `json:"scan_type"`
	}{PolicyIDs: policyIDs, ScanType: scanType}
	var resp ScanJobOrderResponse
	if err := c.post(ctx, "/api/v1/agents/scan-jobs/self", body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReportInventoryBatch sends a batch of scanned inventory items to the backend.
// Items are sent in chunks of 200 to keep individual request sizes manageable.
func (c *Client) ReportInventoryBatch(ctx context.Context, jobID uint, items []InventoryItem) error {
	const chunkSize = 200
	for i := 0; i < len(items); i += chunkSize {
		end := i + chunkSize
		if end > len(items) {
			end = len(items)
		}
		body := struct {
			Items []InventoryItem `json:"items"`
		}{Items: items[i:end]}
		path := fmt.Sprintf("/api/v1/agents/scan-jobs/%d/inventory", jobID)
		var out struct{}
		if err := c.post(ctx, path, body, &out, true); err != nil {
			return err
		}
	}
	return nil
}

// --- internal ---------------------------------------------------------------

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("agentsdk build request: %w", err)
	}

	tok := c.getAccessToken()
	if tok == "" {
		return fmt.Errorf("agentsdk: access token not set — call SetAccessToken first")
	}
	req.Header.Set("Authorization", "Bearer "+tok)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("agentsdk request %s: %w", path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("agentsdk read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(raw, &apiErr)
		msg := apiErr.Error
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return &APIError{StatusCode: resp.StatusCode, Message: msg}
	}

	if len(raw) > 0 && out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("agentsdk decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) post(ctx context.Context, path string, body, out any, withAuth bool) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("agentsdk marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("agentsdk build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	if withAuth {
		tok := c.getAccessToken()
		if tok == "" {
			return fmt.Errorf("agentsdk: access token not set — call SetAccessToken first")
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("agentsdk request %s: %w", path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("agentsdk read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(raw, &apiErr)
		msg := apiErr.Error
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return &APIError{StatusCode: resp.StatusCode, Message: msg}
	}

	if len(raw) > 0 && out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("agentsdk decode response: %w", err)
		}
	}
	return nil
}
