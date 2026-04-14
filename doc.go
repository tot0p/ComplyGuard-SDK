// Package agentsdk provides a Go client for the ComplySentinel agent API.
//
// The SDK is the canonical way for a workstation agent to interact with the
// ComplySentinel backend without duplicating HTTP or serialisation logic.
//
// # Agent lifecycle
//
//  1. First startup — call Register with the organisation enrollment key.
//     Persist the returned AgentID, DeviceSecret, and RefreshToken securely.
//     The AccessToken can be used immediately and is valid for one hour.
//
//  2. Subsequent startups — call Login with the stored AgentID and DeviceSecret.
//     A fresh AccessToken and a rotated RefreshToken are returned.
//
//  3. While running — call Heartbeat periodically (e.g. every 60 s) using the
//     current AccessToken. Call Login again when Heartbeat returns a 401 APIError.
//
// # Example
//
//	c := agentsdk.NewClient("https://api.example.com")
//
//	// First startup
//	reg, err := c.Register(ctx, &agentsdk.RegisterRequest{
//	    EnrollmentKey: "ORG-BOOTSTRAP-SECRET",
//	    MachineID:     "machine-123",
//	    Hostname:      "PC-RH-07",
//	    OS:            "windows",
//	    Version:       "0.1.0",
//	})
//	// store reg.AgentID, reg.DeviceSecret, reg.RefreshToken
//	c.SetAccessToken(reg.AccessToken)
//
//	// Later runs
//	login, err := c.Login(ctx, &agentsdk.LoginRequest{
//	    AgentID:      stored.AgentID,
//	    DeviceSecret: stored.DeviceSecret,
//	})
//	c.SetAccessToken(login.AccessToken)
//
//	// Periodic heartbeat
//	_, err = c.Heartbeat(ctx, &agentsdk.HeartbeatRequest{
//	    Status:   "online",
//	    Hostname: hostname,
//	    Username: currentUser,
//	})
package agentsdk
