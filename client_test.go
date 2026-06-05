package agentsdk

import "testing"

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
