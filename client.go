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

// --- internal ---------------------------------------------------------------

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

	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("agentsdk decode response: %w", err)
	}
	return nil
}
