# AiUtils Go SDK

> **Build v1.0.0** — download `aiutils-go-1.0.0.tar.gz` from the [GitHub Release](https://github.com/Elidia-Technology/aiutils-sdk-go/releases/tag/v1.0.0). Registry publishing (Go module proxy) is planned for a later stage.


Go client for the [AiUtils Developer API](https://developer.aiutils.io). Zero external dependencies — stdlib only (`net/http`, `encoding/json`).

## Install

```bash
go get github.com/Elidia-Technology/aiutils-go
```

Requires Go 1.21+.

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    aiutils "github.com/Elidia-Technology/aiutils-go"
)

func main() {
    client := aiutils.NewClient("ak-dev-YOUR_KEY")

    resp, err := client.Chat.Create(context.Background(), aiutils.ChatRequest{
        Model:    "gpt-4o",
        Messages: []aiutils.ChatMessage{{Role: "user", Content: "Hello!"}},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(resp.Choices[0].Message.Content)
}
```

## Configuration

```go
client := aiutils.NewClient("ak-dev-YOUR_KEY",
    aiutils.WithBaseURL("https://custom-gateway.example.com"),
    aiutils.WithTimeout(120 * time.Second),
    aiutils.WithMaxRetries(3),
    aiutils.WithHTTPClient(customHTTPClient),
)
```

## Namespaces

| Namespace       | Methods |
|-----------------|---------|
| `Chat`          | `Create`, `Stream` |
| `Images`        | `Generate` |
| `Embeddings`    | `Create` |
| `Generations`   | `Create`, `Get`, `Stream` |
| `Models`        | `List`, `Get`, `Pricing` |
| `Wallet`        | `Balance`, `Transactions`, `SetAlertThreshold`, `EstimateCost` |
| `Billing`       | `ListPacks`, `Checkout`, `GetInvoice` |
| `Webhooks`      | `GetConfig`, `SetConfig`, `DeleteConfig`, `ListDeliveries` |
| `Files`         | `Upload`, `List` |
| `Tools`         | `Genres`, `Execute` |
| `Batch`         | `Create`, `Status` |
| `Teams`         | `Create`, `List`, `Get`, `AddMember`, `RemoveMember`, `AssignKey`, `ListKeys` |
| `Usage`         | `Requests`, `ByKey`, `AnalyticsDaily`, `AnalyticsByModel`, `AnalyticsByProvider`, `AnalyticsTopEndpoints` |
| `Referrals`     | `Status`, `Enroll`, `Claim` |

## Streaming

### Chat

```go
reader, err := client.Chat.Stream(ctx, aiutils.ChatRequest{
    Model:    "gpt-4o",
    Messages: []aiutils.ChatMessage{{Role: "user", Content: "Tell me a story"}},
})
if err != nil {
    log.Fatal(err)
}
defer reader.Close()

for {
    chunk, err := reader.Next()
    if err == io.EOF {
        break
    }
    if err != nil {
        log.Fatal(err)
    }
    fmt.Print(chunk.Choices[0].Delta.Content)
}
```

### Generations

```go
reader, err := client.Generations.Stream(ctx, "gen-abc123")
if err != nil {
    log.Fatal(err)
}
defer reader.Close()

for {
    event, err := reader.Next()
    if err == io.EOF {
        break
    }
    fmt.Printf("Status: %v\n", event["status"])
}
```

## Error Handling

All API errors are typed:

```go
resp, err := client.Chat.Create(ctx, req)
if err != nil {
    switch e := err.(type) {
    case *aiutils.AuthenticationError:
        // 401 — invalid or expired API key
    case *aiutils.InsufficientDTError:
        // 402 — not enough DT balance
    case *aiutils.ForbiddenError:
        // 403 — missing required scope
    case *aiutils.RateLimitError:
        // 429 — rate limited; e.RetryAfter has the wait time
    case *aiutils.ProviderError:
        // 502/503 — upstream provider issue
    case *aiutils.APIError:
        // other 4xx/5xx; e.StatusCode, e.Message
    default:
        // network/transport error
    }
}
```

Auto-retry on 429 and 5xx with exponential backoff is built in (default 2 retries). Respects the `Retry-After` header.

## Auto-Pagination

Wallet transactions and webhook deliveries support auto-pagination:

```go
txns, err := client.Wallet.Transactions(ctx, &aiutils.TransactionParams{
    AutoPaginate: true,
})
// txns.Transactions contains ALL pages accumulated
```

## License

MIT
