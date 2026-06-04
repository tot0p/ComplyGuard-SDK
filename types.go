package agentsdk

import "time"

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

// ─── Policy types ─────────────────────────────────────────────────────────────

// AgentPolicyRule is a single detection rule inside an AgentPolicy.
type AgentPolicyRule struct {
	Name             string  `json:"name"`
	Type             string  `json:"type"`              // "builtin" | "regex"
	Pattern          *string `json:"pattern,omitempty"` // non-nil for regex rules
	SeverityOverride *string `json:"severity_override,omitempty"`
}

// AgentPolicy is the compact, agent-facing representation of a scan policy.
// Only enabled policies and their enabled rules are included.
type AgentPolicy struct {
	ID               uint              `json:"id"`
	Name             string            `json:"name"`
	Severity         string            `json:"severity"`
	MaxFileSizeBytes *int64            `json:"max_file_size_bytes,omitempty"`
	Extensions       []string          `json:"extensions"`
	IncludePaths     []string          `json:"include_paths"`
	ExcludePaths     []string          `json:"exclude_paths"`
	Rules            []AgentPolicyRule `json:"rules"`
}

// AgentPoliciesResponse is returned by GET /api/v1/agents/policies.
type AgentPoliciesResponse struct {
	Policies []AgentPolicy `json:"policies"`
}

// ─── Scan job types ───────────────────────────────────────────────────────────

// ScanJobOrderResponse is returned by GET /api/v1/agents/scan-jobs/next.
type ScanJobOrderResponse struct {
	NoJob    bool          `json:"no_job"`
	JobID    uint          `json:"job_id,omitempty"`
	ScanType string        `json:"scan_type,omitempty"`
	Policies []AgentPolicy `json:"policies,omitempty"`
}

// ProgressUpdate is sent by the agent during a scan to report incremental state.
type ProgressUpdate struct {
	Status       string  `json:"status"`
	Progress     int     `json:"progress"` // 0–100
	ScannedFiles int     `json:"scanned_files"`
	AlertsCount  int     `json:"alerts_count"`
	CurrentFile  *string `json:"current_file,omitempty"`
	ErrorMessage *string `json:"error_message,omitempty"`
}

// AlertItem is a single detected finding in the final report.
type AlertItem struct {
	FilePath string `json:"file_path"`
	RuleName string `json:"rule_name"`
	RuleType string `json:"rule_type"`
	Severity string `json:"severity"`
	Line     int    `json:"line"`
	Match    string `json:"match"`
}

// FinalReport is sent by the agent at the end of a scan.
type FinalReport struct {
	Status       string      `json:"status"` // "completed" | "failed"
	ScannedFiles int         `json:"scanned_files"`
	AlertsCount  int         `json:"alerts_count"`
	DurationMs   int64       `json:"duration_ms"`
	PolicyIDs    []uint      `json:"policy_ids"`
	Alerts       []AlertItem `json:"alerts"`
	ErrorMessage *string     `json:"error_message,omitempty"`
}

// ─── Auto-scan types ──────────────────────────────────────────────────────────

// AutoScanConfig is the global scheduled-scan configuration fetched from the backend.
type AutoScanConfig struct {
	Enabled         bool       `json:"enabled"`
	IntervalSeconds int        `json:"interval_seconds"`
	PolicyIDs       []uint     `json:"policy_ids"`
	ScanType        string     `json:"scan_type"`
	LastAutoScanAt  *time.Time `json:"last_auto_scan_at"`
	NextAutoScanAt  *time.Time `json:"next_auto_scan_at"`
}

// ─── Inventory types ──────────────────────────────────────────────────────────

// InventoryItem records a single scanned path (file or folder) for compliance tracing.
type InventoryItem struct {
	Path         string `json:"path"`
	ItemType     string `json:"item_type"` // "file" | "folder"
	Owner        string `json:"owner,omitempty"`
	WarningCount int    `json:"warning_count"`
	Status       string `json:"status"` // "scanned_clean" | "scanned_warning" | "skipped" | "inaccessible" | "failed"
	SizeBytes    *int64 `json:"size_bytes,omitempty"`
	Extension    string `json:"extension,omitempty"`
	ParentPath   string `json:"parent_path,omitempty"`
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
