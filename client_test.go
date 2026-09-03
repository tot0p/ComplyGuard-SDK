package agentsdk

import "testing"

func TestNewClient_StripsTrailingSlash(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "trailing slash", in: "https://example.com/", want: "https://example.com"},
		{name: "no trailing slash", in: "https://example.com", want: "https://example.com"},
		{name: "several trailing slashes", in: "https://example.com//", want: "https://example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewClient(tt.in).baseURL; got != tt.want {
				t.Errorf("NewClient(%q).baseURL = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSetAccessToken(t *testing.T) {
	c := NewClient("https://example.com")
	if got := c.token(); got != "" {
		t.Errorf("token() before SetAccessToken = %q, want %q", got, "")
	}
	c.SetAccessToken("my-token")
	if got, want := c.token(), "my-token"; got != want {
		t.Errorf("token() after SetAccessToken(%q) = %q, want %q", want, got, want)
	}
}
