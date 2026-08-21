# ComplyGuard-SDK

Go client shared by the ComplyGuard agent and the ComplyGuard API. It covers
enrollment, agent authentication, heartbeats, policy retrieval, scan jobs,
reports and inventory uploads.

The module depends on the Go standard library only. Please keep it that way.

## Install

```
go get github.com/tot0p/ComplyGuard-SDK
```

## Usage

```go
import agentsdk "github.com/tot0p/ComplyGuard-SDK"

client := agentsdk.NewClient("https://api.example.com")

// First startup: enroll the machine and keep the returned credentials.
reg, err := client.Register(ctx, &agentsdk.RegisterRequest{
    EnrollmentKey: enrollmentKey,
    MachineID:     machineID,
    Hostname:      hostname,
    OS:            runtime.GOOS,
    Version:       version,
})
if err != nil {
    return err
}
client.SetAccessToken(reg.AccessToken)

// Later startups: log in with the stored agent ID and device secret.
login, err := client.Login(ctx, &agentsdk.LoginRequest{
    AgentID:      stored.AgentID,
    DeviceSecret: stored.DeviceSecret,
})
if err != nil {
    return err
}
client.SetAccessToken(login.AccessToken)
```

Access tokens last one hour. When a call fails, check for an expired token and
log in again:

```go
if _, err := client.Heartbeat(ctx, req); agentsdk.IsUnauthorized(err) {
    // renew the access token with Login, then retry
}
```

Every backend error is an `*APIError` carrying the HTTP status code, so a 409
on Register (machine already enrolled) can be handled on its own.

## Main types

`RegisterRequest` / `RegisterResponse`, `LoginRequest` / `LoginResponse`,
`HeartbeatRequest`, `AgentPolicy` and `AgentPolicyRule`, `ScanJobOrderResponse`,
`ProgressUpdate`, `FinalReport`, `InventoryItem`, `APIError`.

See the package documentation for the full agent lifecycle.

## Development

Tasks are defined in `mise.toml`:

```
mise run lint
mise run test
mise run ci
```

`mise run install-hooks` installs the pre-commit hook that runs the linter and
the tests before each commit.
