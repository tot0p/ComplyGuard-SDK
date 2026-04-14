package agentsdk

// RegisterRequest is the payload sent by a new agent on its very first startup.
type RegisterRequest struct {
	EnrollmentKey string `json:"enrollment_key"`
	MachineID     string `json:"machine_id"`
	Hostname      string `json:"hostname"`
	OS            string `json:"os"`
	Version       string `json:"version"`
	Domain        string `json:"domain,omitempty"`
	Username      string `json:"username,omitempty"`
}

// RegisterResponse is returned after a successful registration.
// DeviceSecret and RefreshToken are shown only once — store them securely.
type RegisterResponse struct {
	AgentID      string `json:"agent_id"`
	DeviceSecret string `json:"device_secret"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// LoginRequest is the payload sent on every subsequent startup.
type LoginRequest struct {
	AgentID      string `json:"agent_id"`
	DeviceSecret string `json:"device_secret"`
}

// LoginResponse is returned after a successful login.
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// HeartbeatRequest is the body of an authenticated status ping.
type HeartbeatRequest struct {
	Status   string `json:"status"`
	Hostname string `json:"hostname,omitempty"`
	Username string `json:"username,omitempty"`
}

// HeartbeatResponse confirms the heartbeat was accepted.
type HeartbeatResponse struct {
	Recorded bool `json:"recorded"`
}

// APIError represents a structured error returned by the backend.
// Check StatusCode to distinguish recoverable errors (e.g. 401 → renew token,
// 409 → already registered).
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return e.Message
}
