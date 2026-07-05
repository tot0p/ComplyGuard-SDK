# ComplyGuard-SDK

Client Go minimal (stdlib uniquement) partagé entre l'agent ComplyGuard et
l'API : enrôlement, auth agent, heartbeat, récupération des policies, scan
jobs, rapports et inventaire.

## Utilisation

```go
import agentsdk "github.com/tot0p/ComplyGuard-SDK"

client := agentsdk.NewClient("https://api.example.com")
resp, err := client.Register(ctx, &agentsdk.RegisterRequest{ ... })
```

Types principaux : `RegisterRequest/Response`, `AgentPolicy`,
`AgentPolicyRule` (severity par règle), `ScanJobOrderResponse`, `FinalReport`,
`InventoryItem`, `APIError`.

Le module est consommé via `replace github.com/tot0p/ComplyGuard-SDK =>
../ComplyGuard-SDK` par l'agent. Zéro dépendance externe : ne pas en ajouter.
