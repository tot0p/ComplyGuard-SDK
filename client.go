package agentsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultTimeout     = 30 * time.Second
	inventoryChunkSize = 200
)

// Client is an HTTP client for the ComplyGuard agent API.
//
// A Client is safe for concurrent use by multiple goroutines: the access token
// is guarded by a mutex and the underlying http.Client is itself concurrent.
// Every request is bounded both by the ctx passed to the method and by a fixed
// 30 second transport timeout, whichever ends first. A Client holds no
// resources that need closing.
type Client struct {
	baseURL    string
	httpClient *http.Client

	mu          sync.RWMutex
	accessToken string
}

// NewClient returns a Client targeting the given base URL, for example
// "https://api.example.com".
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
}

// SetAccessToken stores the bearer token used for authenticated requests.
// Safe to call concurrently.
func (c *Client) SetAccessToken(token string) {
	c.mu.Lock()
	c.accessToken = token
	c.mu.Unlock()
}

// token returns the current bearer token, or "" when none was set.
func (c *Client) token() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.accessToken
}

// IsUnauthorized reports whether err is a 401 APIError, which means the access
// token expired and Login should be called again.
func IsUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized
}

// Register enrolls a new agent. A 409 APIError means the machine is already
// registered, so call Login instead.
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
func (c *Client) Heartbeat(ctx context.Context, req *HeartbeatRequest) (*HeartbeatResponse, error) {
	var resp HeartbeatResponse
	if err := c.post(ctx, "/api/v1/agents/heartbeat", req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// FetchPolicies returns every active scan policy for this agent.
func (c *Client) FetchPolicies(ctx context.Context) (*AgentPoliciesResponse, error) {
	var resp AgentPoliciesResponse
	if err := c.get(ctx, "/api/v1/agents/policies", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// FetchNextScanJob polls for the next pending scan job for this agent.
// The response has NoJob set to true when the queue is empty.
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
	return c.post(ctx, path, update, nil, true)
}

// ReportFinal sends the final report of a completed or failed scan job.
func (c *Client) ReportFinal(ctx context.Context, jobID uint, report *FinalReport) error {
	path := fmt.Sprintf("/api/v1/agents/scan-jobs/%d/report", jobID)
	return c.post(ctx, path, report, nil, true)
}

// InventoryChunkError reports a failed inventory upload: the chunks before
// Offset were persisted by the backend, items[Offset:] were not. Callers
// that retry must resend from Offset only, or the backend (which has no
// inventory dedup) stores duplicates.
type InventoryChunkError struct {
	Offset int
	Err    error
}

// Error implements the error interface.
func (e *InventoryChunkError) Error() string {
	return fmt.Sprintf("agentsdk inventory upload failed at item %d: %v", e.Offset, e.Err)
}

// Unwrap returns the underlying transport or API error so that errors.Is and
// errors.As see through the chunk error.
func (e *InventoryChunkError) Unwrap() error { return e.Err }

// ReportInventoryBatch uploads scanned inventory items, in chunks, to keep
// request bodies small. An empty list is a no-op (no request is sent). On
// failure the returned error is an *InventoryChunkError carrying the offset
// of the first item that was not persisted.
func (c *Client) ReportInventoryBatch(ctx context.Context, jobID uint, items []InventoryItem) error {
	path := fmt.Sprintf("/api/v1/agents/scan-jobs/%d/inventory", jobID)
	for i := 0; i < len(items); i += inventoryChunkSize {
		end := min(i+inventoryChunkSize, len(items))
		body := struct {
			Items []InventoryItem `json:"items"`
		}{Items: items[i:end]}
		if err := c.post(ctx, path, body, nil, true); err != nil {
			return &InventoryChunkError{Offset: i, Err: err}
		}
	}
	return nil
}

// maxResponseBytes caps a single API response read into memory (policies of
// a large tenant fit comfortably; nothing legitimate approaches it).
const maxResponseBytes = 16 * 1024 * 1024

var errNoToken = errors.New("agentsdk: no access token, call SetAccessToken first")

func (c *Client) get(ctx context.Context, path string, out any) error {
	tok := c.token()
	if tok == "" {
		return errNoToken
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("agentsdk build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	return c.doRequest(req, path, out)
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
		tok := c.token()
		if tok == "" {
			return errNoToken
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return c.doRequest(req, path, out)
}

// doRequest runs req, turns a non-2xx status into an APIError, and decodes the
// body into out. out may be nil when the caller ignores the response.
func (c *Client) doRequest(req *http.Request, path string, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("agentsdk request %s: %w", path, err)
	}
	defer resp.Body.Close()

	// Bounded: the agent runs on end-user workstations and must not buffer
	// an arbitrarily large (or hostile) response body in memory.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("agentsdk read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Message: errorMessage(resp.StatusCode, raw)}
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("agentsdk decode response: %w", err)
		}
	}
	return nil
}

// errorMessage extracts the backend's {"error": "..."} message from a non-2xx
// body. A body that is not such an envelope (a proxy's HTML page, an empty
// body) falls back to the standard status text.
func errorMessage(status int, raw []byte) string {
	var envelope struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil || envelope.Error == "" {
		return http.StatusText(status)
	}
	return envelope.Error
}
