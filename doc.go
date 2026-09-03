// Package agentsdk is the Go client used by a ComplyGuard agent to talk to the
// ComplyGuard backend.
//
// # Agent lifecycle
//
//  1. First startup: call Register with the organisation enrollment key.
//     Store the returned AgentID and DeviceSecret securely (RefreshToken is
//
// returned for forward compatibility: the API currently renews through a new
// /agents/login, there is no agent refresh endpoint).
//
//	   The AccessToken is usable right away and lasts one hour.
//
//	2. Later startups: call Login with the stored AgentID and DeviceSecret.
//	   It returns a fresh AccessToken and a rotated RefreshToken.
//
//	3. While running: call Heartbeat periodically (60s is a reasonable
//	   interval). When it fails with a 401 APIError, call Login again.
//
// # Example
//
//	c := agentsdk.NewClient("https://api.example.com")
//
//	// First startup.
//	reg, err := c.Register(ctx, &agentsdk.RegisterRequest{
//	    EnrollmentKey: "ORG-BOOTSTRAP-SECRET",
//	    MachineID:     "machine-123",
//	    Hostname:      "PC-HR-07",
//	    OS:            "windows",
//	    Version:       "0.1.0",
//	})
//	// Store reg.AgentID, reg.DeviceSecret and reg.RefreshToken.
//	c.SetAccessToken(reg.AccessToken)
//
//	// Later runs.
//	login, err := c.Login(ctx, &agentsdk.LoginRequest{
//	    AgentID:      stored.AgentID,
//	    DeviceSecret: stored.DeviceSecret,
//	})
//	c.SetAccessToken(login.AccessToken)
//
//	// Periodic heartbeat.
//	_, err = c.Heartbeat(ctx, &agentsdk.HeartbeatRequest{
//	    Status:   "online",
//	    Hostname: hostname,
//	    Username: currentUser,
//	})
package agentsdk
